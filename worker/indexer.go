package worker

import (
	"analytics-backend/database"
	"analytics-backend/metrics"
	"analytics-backend/models"
	"context"
	"log"
	"strconv"
	"time"

	"github.com/redis/go-redis/v9"
)

type IndexBatchHook func() error

type IndexStore interface {
	ReadIndexJobs() ([]redis.XMessage, error)
	BulkIndexEvents(ctx context.Context, events []models.Event) error
	AckIndexJobs(ids ...string) error
}

type DefaultIndexStore struct {
	Consumer string
}

func (s *DefaultIndexStore) ReadIndexJobs() ([]redis.XMessage, error) {
	return database.ReadIndexJobsFromGroup(s.Consumer)
}

func (s *DefaultIndexStore) BulkIndexEvents(ctx context.Context, events []models.Event) error {
	return database.BulkIndexEvents(ctx, events)
}

func (s *DefaultIndexStore) AckIndexJobs(ids ...string) error {
	return database.AckIndexJobs(ids...)
}

func StartSearchIndexerWorker(ctx context.Context, control *LoopControl, workerName string, store IndexStore, hook IndexBatchHook) {
	log.Printf("Starting search indexer worker %s...", workerName)
	metrics.ActiveWorkers.WithLabelValues("indexer").Inc()
	defer metrics.ActiveWorkers.WithLabelValues("indexer").Dec()

	for {
		if err := ctx.Err(); err != nil {
			log.Printf("Search indexer worker %s exiting: %v", workerName, err)
			return
		}
		if err := control.WaitIfPaused(ctx); err != nil {
			log.Printf("Search indexer worker %s stopped while paused: %v", workerName, err)
			return
		}

		metrics.WorkerIterations.WithLabelValues("indexer").Inc()
		if err := processIndexBatch(ctx, store, hook); err != nil {
			if err := ctx.Err(); err != nil {
				log.Printf("Search indexer worker %s stopping after batch error: %v", workerName, err)
				return
			}
			metrics.SearchIndexFailures.WithLabelValues("batch").Inc()
			log.Printf("Error processing index batch for %s: %v", workerName, err)
			if err := sleepContext(ctx, time.Second); err != nil {
				log.Printf("Search indexer worker %s stopping during backoff: %v", workerName, err)
				return
			}
			continue
		}
	}
}

func processIndexBatch(ctx context.Context, store IndexStore, hooks ...IndexBatchHook) error {
	started := time.Now()
	var hook IndexBatchHook
	if len(hooks) > 0 {
		hook = hooks[0]
	}
	messages, err := store.ReadIndexJobs()
	if err != nil {
		return err
	}
	if len(messages) == 0 {
		return nil
	}
	metrics.SearchIndexBatchSize.Observe(float64(len(messages)))

	events := make([]models.Event, 0, len(messages))
	ackIDs := make([]string, 0, len(messages))

	for _, msg := range messages {
		event, err := parseIndexEvent(msg)
		if err != nil {
			metrics.SearchIndexFailures.WithLabelValues("parse").Inc()
			log.Printf("Dropping malformed index message %s: %v", msg.ID, err)
			ackIDs = append(ackIDs, msg.ID)
			continue
		}

		events = append(events, event)
		ackIDs = append(ackIDs, msg.ID)
	}

	if len(events) > 0 {
		if hook != nil {
			if err := hook(); err != nil {
				metrics.SearchIndexFailures.WithLabelValues("hook").Inc()
				return err
			}
		}
		if err := store.BulkIndexEvents(ctx, events); err != nil {
			metrics.SearchIndexFailures.WithLabelValues("bulk_index").Inc()
			return err
		}
		metrics.SearchEventsIndexed.Add(float64(len(events)))
	}

	if err := store.AckIndexJobs(ackIDs...); err != nil {
		metrics.SearchIndexFailures.WithLabelValues("ack").Inc()
		return err
	}

	metrics.SearchIndexDuration.Observe(time.Since(started).Seconds())
	return nil
}

func parseIndexEvent(msg redis.XMessage) (models.Event, error) {
	values := msg.Values

	userID, _ := values["user_id"].(string)
	action, _ := values["action"].(string)
	element, _ := values["element"].(string)

	var duration float64
	if d, ok := values["duration"].(string); ok {
		duration, _ = strconv.ParseFloat(d, 64)
	} else if d, ok := values["duration"].(float64); ok {
		duration = d
	}

	timestampString, ok := values["timestamp"].(string)
	if !ok {
		return models.Event{}, strconv.ErrSyntax
	}

	timestamp, err := time.Parse(time.RFC3339Nano, timestampString)
	if err != nil {
		return models.Event{}, err
	}

	var id int64
	switch rawID := values["id"].(type) {
	case string:
		id, err = strconv.ParseInt(rawID, 10, 64)
	case int64:
		id = rawID
	case float64:
		id = int64(rawID)
	default:
		err = strconv.ErrSyntax
	}
	if err != nil {
		return models.Event{}, err
	}

	return models.Event{
		ID:        id,
		UserId:    userID,
		Action:    action,
		Element:   element,
		Duration:  duration,
		Timestamp: timestamp,
	}, nil
}
