package handlers

import (
	"analytics-backend/database"
	"analytics-backend/demo"
	"analytics-backend/metrics"
	"analytics-backend/models"
	"analytics-backend/utils"
	"context"
	"errors"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

var eventPool = sync.Pool{
	New: func() interface{} {
		return &models.Event{}
	},
}

func GetEvent(c *gin.Context) {
	metrics.EventsReceived.Inc()

	eventPtr := eventPool.Get().(*models.Event)
	defer func() {
		*eventPtr = models.Event{}
		eventPool.Put(eventPtr)
	}()

	if err := c.ShouldBind(eventPtr); err != nil {
		metrics.EventsFailed.WithLabelValues("parse").Inc()
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	eventPtr.ID = utils.GenerateID()
	if eventPtr.Timestamp.IsZero() {
		eventPtr.Timestamp = time.Now()
	}

	ip := c.ClientIP()
	if country := c.GetHeader("Cf-Ipcountry"); country != "" {
		eventPtr.Location = country
	} else {
		eventPtr.Location = utils.GetCountryFromIP(ip)
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	if err := demo.ApplyIngestFault(ctx); err != nil {
		switch {
		case errors.Is(err, demo.ErrInjectedIngestFailure):
			metrics.EventsFailed.WithLabelValues("demo_ingest_error").Inc()
			c.JSON(503, gin.H{"error": err.Error()})
		case errors.Is(err, context.DeadlineExceeded), errors.Is(err, context.Canceled):
			metrics.EventsFailed.WithLabelValues("demo_ingest_timeout").Inc()
			c.JSON(504, gin.H{"error": err.Error()})
		default:
			metrics.EventsFailed.WithLabelValues("demo_ingest_fault").Inc()
			c.JSON(500, gin.H{"error": err.Error()})
		}
		return
	}

	if err := database.AddToStreamWithContext(ctx, *eventPtr); err != nil {
		metrics.EventsFailed.WithLabelValues("ingest").Inc()
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}

	metrics.EventsIngested.Inc()
	c.JSON(202, gin.H{"status": "accepted", "event": *eventPtr})
}
