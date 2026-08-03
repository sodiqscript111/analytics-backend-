package main

import (
	"analytics-backend/config"
	"analytics-backend/database"
	"analytics-backend/demo"
	"analytics-backend/handlers"
	"analytics-backend/metrics"
	"analytics-backend/utils"
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

var ctx = context.Background()

func main() {
	cfg, err := config.LoadConfig("config.yaml")
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	database.InitRedis(cfg.Redis)
	database.Initdb(cfg.Postgres)
	database.InitClickHouse(cfg.ClickHouse)
	if err := database.InitElasticsearch(cfg.Elasticsearch); err != nil {
		log.Fatalf("Failed to initialize Elasticsearch: %v", err)
	}
	utils.InitSnowflake(1)

	if err := database.EnsureConsumerGroup(); err != nil {
		log.Fatalf("Failed to create consumer group: %v", err)
	}
	if err := database.EnsureIndexerGroup(); err != nil {
		log.Fatalf("Failed to create indexer group: %v", err)
	}
	log.Println("Consumer group created successfully")
	go database.StartMetricsCollector(ctx)

	log.Println("Starting demo-aware worker supervisor...")
	workerSupervisor := demo.NewWorkerSupervisor(4, 2)
	workerSupervisor.StartDefaults()
	demo.Init(cfg.Server.Demo, workerSupervisor)

	router := gin.Default()

	// Enforce max JSON payload size if configured
	if cfg.Server.MaxJSONSizeMB > 0 {
		router.Use(func(c *gin.Context) {
			c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, int64(cfg.Server.MaxJSONSizeMB)*1024*1024)
			c.Next()
		})
	}

	router.Use(func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Content-Type")
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}
		c.Next()
	})

	router.Use(metrics.PrometheusMiddleware())

	router.MaxMultipartMemory = 32 << 20

	router.GET("/metrics", gin.WrapH(promhttp.Handler()))
	handlers.RegisterDemoRoutes(router, cfg.Server.Demo)

	router.POST("/event", handlers.GetEvent)
	router.GET("/events", handlers.FetchEvents)
	router.GET("/events/recent", handlers.GetRecentFeed)
	router.GET("/events/stream", handlers.GetEventsStream)
	router.GET("/search/events", handlers.SearchEvents)
	router.GET("/analytics/clickhouse", handlers.GetAnalyticsClickHouse)
	router.GET("/analytics/sequential", handlers.GetAnalyticsSequential)
	router.GET("/analytics/mapreduce", handlers.GetAnalyticsMapReduce)

	addr := fmt.Sprintf(":%d", cfg.Server.Port)
	srv := &http.Server{
		Addr:           addr,
		Handler:        router,
		ReadTimeout:    10 * time.Second,
		WriteTimeout:   10 * time.Second,
		IdleTimeout:    60 * time.Second,
		MaxHeaderBytes: 1 << 20,
	}

	go func() {
		log.Printf("Server starting on %s", addr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server failed to start: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down server...")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Printf("Server forced to shutdown: %v", err)
	}

	log.Println("Server exited gracefully")
}
