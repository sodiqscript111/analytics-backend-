package handlers

import (
	"analytics-backend/database"
	"analytics-backend/models"
	"sync"

	"github.com/gin-gonic/gin"
)

type AnalyticsResult struct {
	ActionCounts map[string]int `json:"action_counts"`
	AvgDuration  float64        `json:"avg_duration"`
	TotalEvents  int            `json:"total_events"`
	Processing   string         `json:"processing_type"`
}

const FetchLimit = 1000000

func GetAnalyticsSequential(c *gin.Context) {
	counts := make(map[string]int)
	var totalDuration float64
	var totalEvents int

	err := database.FindEventsInBatches(10000, func(batch []models.Event) error {
		for _, e := range batch {
			counts[e.Action]++
			totalDuration += e.Duration
			totalEvents++
		}
		return nil
	})

	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}

	avgDuration := 0.0
	if totalEvents > 0 {
		avgDuration = totalDuration / float64(totalEvents)
	}

	c.JSON(200, AnalyticsResult{
		ActionCounts: counts,
		AvgDuration:  avgDuration,
		TotalEvents:  totalEvents,
		Processing:   "sequential",
	})
}

func GetAnalyticsMapReduce(c *gin.Context) {
	numWorkers := 8
	type partialResult struct {
		counts   map[string]int
		duration float64
		events   int
	}

	workChan := make(chan []models.Event, numWorkers)
	resultsChan := make(chan partialResult, numWorkers)
	var wg sync.WaitGroup

	for i := 0; i < numWorkers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			localCounts := make(map[string]int)
			localDuration := 0.0
			localEvents := 0

			for batch := range workChan {
				for _, e := range batch {
					localCounts[e.Action]++
					localDuration += e.Duration
					localEvents++
				}
			}
			resultsChan <- partialResult{counts: localCounts, duration: localDuration, events: localEvents}
		}()
	}

	err := database.FindEventsInBatches(10000, func(batch []models.Event) error {
		workChan <- batch
		return nil
	})

	close(workChan)
	wg.Wait()
	close(resultsChan)

	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}

	finalCounts := make(map[string]int)
	totalDuration := 0.0
	totalEvents := 0

	for res := range resultsChan {
		for action, count := range res.counts {
			finalCounts[action] += count
		}
		totalDuration += res.duration
		totalEvents += res.events
	}

	avgDuration := 0.0
	if totalEvents > 0 {
		avgDuration = totalDuration / float64(totalEvents)
	}

	c.JSON(200, AnalyticsResult{
		ActionCounts: finalCounts,
		AvgDuration:  avgDuration,
		TotalEvents:  totalEvents,
		Processing:   "mapreduce",
	})
}
