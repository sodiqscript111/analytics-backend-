package database

import (
	"net"
	"testing"
	"time"

	"analytics-backend/config"
)

func TestInitRedis(t *testing.T) {
	conn, err := net.DialTimeout("tcp", "localhost:6379", 1*time.Second)
	if err != nil {
		t.Skip("Redis not available, skipping test")
	}
	conn.Close()

	cfg := config.RedisConfig{
		Addr: "localhost:6379",
		DB:   0,
	}

	InitRedis(cfg)

	if Rdb == nil {
		t.Error("expected Rdb to be initialized")
	}
}
