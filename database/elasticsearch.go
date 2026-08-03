package database

import (
	"analytics-backend/config"
	"analytics-backend/models"
	"context"
	"fmt"
	"net/http"
	"strings"
	"time"
)

const DefaultElasticsearchIndex = "events-search"

type ElasticsearchClient struct {
	baseURL    string
	index      string
	username   string
	password   string
	httpClient *http.Client
}

var ES *ElasticsearchClient

func InitElasticsearch(cfg config.ElasticsearchConfig) error {
	indexName := strings.TrimSpace(cfg.Index)
	if indexName == "" {
		indexName = DefaultElasticsearchIndex
	}

	ES = &ElasticsearchClient{
		baseURL:  strings.TrimRight(cfg.Addr, "/"),
		index:    indexName,
		username: cfg.Username,
		password: cfg.Password,
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
	}

	if ES.baseURL == "" {
		return fmt.Errorf("elasticsearch addr is required")
	}

	if err := ES.ping(context.Background()); err != nil {
		return err
	}

	return ES.ensureIndex(context.Background())
}

func BulkIndexEvents(ctx context.Context, events []models.Event) error {
	if ES == nil || len(events) == 0 {
		return nil
	}
	return ES.bulkIndexEvents(ctx, events)
}

func SearchEvents(ctx context.Context, params SearchEventsParams) (*SearchEventsResponse, error) {
	if ES == nil {
		return nil, fmt.Errorf("elasticsearch client not initialized")
	}
	return ES.searchEvents(ctx, params)
}

func BackfillEventsToElasticsearch(ctx context.Context, batchSize int) error {
	if ES == nil {
		return fmt.Errorf("elasticsearch client not initialized")
	}

	return FindEventsInBatches(batchSize, func(events []models.Event) error {
		return BulkIndexEvents(ctx, events)
	})
}
