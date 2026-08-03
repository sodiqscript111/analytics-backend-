package database

import (
	"analytics-backend/config"
	"analytics-backend/models"
	"context"
	"fmt"
	"log"
	"sync"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var DB *gorm.DB

var eventSlicePool = sync.Pool{
	New: func() interface{} {
		s := make([]models.Event, 0, 100)
		return &s
	},
}

func Initdb(cfg config.PostgresConfig) {
	dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%d sslmode=%s",
		cfg.Host, cfg.User, cfg.Password, cfg.DBName, cfg.Port, cfg.SSLMode)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})

	if err != nil {
		log.Fatalf("Failed to connect to Postgres: %v", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		log.Fatalf("Failed to get DB instance: %v", err)
	}

	sqlDB.SetMaxOpenConns(200)
	sqlDB.SetMaxIdleConns(20)
	sqlDB.SetConnMaxLifetime(time.Hour)
	sqlDB.SetConnMaxIdleTime(10 * time.Minute)

	log.Println("Connected to Postgres with connection pool configured")

	if err := db.AutoMigrate(
		&models.Event{},
		&models.AggregatedEvent{},
		&models.UserEventMap{},
	); err != nil {
		log.Fatalf("Failed to migrate database: %v", err)
	}

	if err := db.Exec("CREATE EXTENSION IF NOT EXISTS timescaledb_toolkit;").Error; err != nil {
		log.Printf("Note: failed to create timescaledb_toolkit extension: %v", err)
	}

	if err := db.Exec("SELECT create_hypertable('events', 'timestamp', migrate_data => true, if_not_exists => true);").Error; err != nil {
		log.Printf("Note: create_hypertable failed (normal if already created or not running TimescaleDB): %v", err)
	}

	DB = db
}

func AddToDatabase(event models.Event) error {
	started := time.Now()
	err := DB.Create(&event).Error
	observeDBOperation("postgres", "create", "events", started, err)
	return err
}

func AddToDatabaseWithContext(ctx context.Context, event models.Event) error {
	started := time.Now()
	err := DB.WithContext(ctx).Create(&event).Error
	observeDBOperation("postgres", "create", "events", started, err)
	return err
}

func BatchAddToDatabase(events []models.Event) error {
	if len(events) == 0 {
		return nil
	}
	started := time.Now()
	err := DB.CreateInBatches(events, 100).Error
	observeDBOperation("postgres", "batch_create", "events", started, err)
	return err
}

func BatchAddToDatabaseWithContext(ctx context.Context, events []models.Event) error {
	if len(events) == 0 {
		return nil
	}
	started := time.Now()
	err := DB.WithContext(ctx).CreateInBatches(events, 100).Error
	observeDBOperation("postgres", "batch_create", "events", started, err)
	return err
}

func CreateAggregatedEvent(aggEvent *models.AggregatedEvent) error {
	started := time.Now()
	err := DB.Create(aggEvent).Error
	observeDBOperation("postgres", "create", "aggregated_events", started, err)
	return err
}

func BatchCreateAggregatedEvents(aggEvents []*models.AggregatedEvent) error {
	if len(aggEvents) == 0 {
		return nil
	}
	started := time.Now()
	err := DB.CreateInBatches(aggEvents, 100).Error
	observeDBOperation("postgres", "batch_create", "aggregated_events", started, err)
	return err
}

func BatchCreateUserEventMaps(userMaps []models.UserEventMap) error {
	if len(userMaps) == 0 {
		return nil
	}
	started := time.Now()
	err := DB.CreateInBatches(userMaps, 500).Error
	observeDBOperation("postgres", "batch_create", "user_event_maps", started, err)
	return err
}

func GetEvents(limit int) ([]models.Event, error) {
	started := time.Now()
	var events []models.Event
	result := DB.Limit(limit).Order("timestamp desc").Find(&events)
	observeDBOperation("postgres", "select", "events", started, result.Error)
	return events, result.Error
}

func GetEventsWithContext(ctx context.Context, limit int) ([]models.Event, error) {
	started := time.Now()
	var events []models.Event
	result := DB.WithContext(ctx).Limit(limit).Order("timestamp desc").Find(&events)
	observeDBOperation("postgres", "select", "events", started, result.Error)
	return events, result.Error
}

func GetAggregatedEvents(limit int) ([]models.AggregatedEvent, error) {
	started := time.Now()
	var events []models.AggregatedEvent
	result := DB.Limit(limit).Order("window desc").Find(&events)
	observeDBOperation("postgres", "select", "aggregated_events", started, result.Error)
	return events, result.Error
}

func GetUserEvents(userID string) ([]models.AggregatedEvent, error) {
	started := time.Now()
	var events []models.AggregatedEvent
	result := DB.
		Joins("JOIN user_event_maps ON user_event_maps.aggregated_event_id = aggregated_events.id").
		Where("user_event_maps.user_id = ?", userID).
		Find(&events)
	observeDBOperation("postgres", "select_join", "user_event_maps", started, result.Error)
	return events, result.Error
}

func FindEventsInBatches(batchSize int, fn func([]models.Event) error) error {
	if batchSize <= 0 {
		batchSize = 100
	}

	eventsPtr := eventSlicePool.Get().(*[]models.Event)
	defer func() {
		*eventsPtr = (*eventsPtr)[:0]
		eventSlicePool.Put(eventsPtr)
	}()

	started := time.Now()
	err := DB.
		Model(&models.Event{}).
		Order("timestamp asc").
		FindInBatches(eventsPtr, batchSize, func(tx *gorm.DB, batch int) error {
			if len(*eventsPtr) == 0 {
				return nil
			}
			return fn(append([]models.Event(nil), *eventsPtr...))
		}).Error
	observeDBOperation("postgres", "find_in_batches", "events", started, err)
	return err
}

type TimescaleAnalytics struct {
	Action      string  `gorm:"column:action"`
	Count       uint64  `gorm:"column:count"`
	AvgDuration float64 `gorm:"column:avg_duration"`
}

func GetAnalyticsFromTimescaleDB(ctx context.Context) ([]TimescaleAnalytics, int64, error) {
	started := time.Now()
	var results []TimescaleAnalytics
	query := `
		SELECT 
			action, 
			count(*) as count, 
			avg(duration) as avg_duration 
		FROM events 
		GROUP BY action
		ORDER BY count DESC
	`
	if err := DB.WithContext(ctx).Raw(query).Scan(&results).Error; err != nil {
		observeDBOperation("postgres", "select_analytics", "events", started, err)
		return nil, 0, err
	}

	var uniqueUsers int64
	uniqueQuery := `SELECT hyperloglog_approx_count(hyperloglog(16, user_id)) FROM events;`
	if err := DB.WithContext(ctx).Raw(uniqueQuery).Scan(&uniqueUsers).Error; err != nil {
		log.Printf("Warning: failed to get unique users from hyperloglog: %v", err)
		// Fallback to standard COUNT DISTINCT if hyperfunctions fail
		fallbackQuery := `SELECT COUNT(DISTINCT user_id) FROM events;`
		DB.WithContext(ctx).Raw(fallbackQuery).Scan(&uniqueUsers)
	}

	observeDBOperation("postgres", "select_analytics", "events", started, nil)
	return results, uniqueUsers, nil
}
