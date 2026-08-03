package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadConfig_Success(t *testing.T) {
	yamlContent := `
server:
  port: 8080
  demo:
    enabled: true
    pprof_enabled: false
    allow_reset: true
    runner_base_url: "http://localhost:8081"
    grafana_embed_url: "http://localhost:3000"
    default_scenario_timeout_seconds: 30
redis:
  addr: "localhost:6379"
  password: ""
  db: 0
  pool_size: 10
  min_idle_conns: 5
postgres:
  host: "localhost"
  port: 5432
  user: "postgres"
  password: "password"
  dbname: "analytics"
  sslmode: "disable"
clickhouse:
  addr:
    - "localhost:9000"
  database: "analytics"
  username: "default"
  password: ""
elasticsearch:
  addr: "http://localhost:9200"
  index: "events-search"
  username: ""
  password: ""
`
	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, "config.yaml")
	if err := os.WriteFile(configPath, []byte(yamlContent), 0644); err != nil {
		t.Fatalf("failed to write config file: %v", err)
	}

	cfg, err := LoadConfig(configPath)
	if err != nil {
		t.Fatalf("LoadConfig failed: %v", err)
	}

	if cfg.Server.Port != 8080 {
		t.Errorf("expected server port 8080, got %d", cfg.Server.Port)
	}
	if !cfg.Server.Demo.Enabled {
		t.Error("expected demo to be enabled")
	}
	if cfg.Redis.Addr != "localhost:6379" {
		t.Errorf("expected redis addr localhost:6379, got %s", cfg.Redis.Addr)
	}
	if cfg.Postgres.Host != "localhost" {
		t.Errorf("expected postgres host localhost, got %s", cfg.Postgres.Host)
	}
	if cfg.ClickHouse.Database != "analytics" {
		t.Errorf("expected clickhouse database analytics, got %s", cfg.ClickHouse.Database)
	}
	if cfg.Elasticsearch.Addr != "http://localhost:9200" {
		t.Errorf("expected elasticsearch addr http://localhost:9200, got %s", cfg.Elasticsearch.Addr)
	}
}

func TestLoadConfig_FileNotFound(t *testing.T) {
	_, err := LoadConfig("/nonexistent/config.yaml")
	if err == nil {
		t.Error("expected error for nonexistent file, got nil")
	}
}

func TestLoadConfig_InvalidYAML(t *testing.T) {
	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, "config.yaml")
	if err := os.WriteFile(configPath, []byte("invalid: yaml: content: ["), 0644); err != nil {
		t.Fatalf("failed to write config file: %v", err)
	}

	_, err := LoadConfig(configPath)
	if err == nil {
		t.Error("expected error for invalid YAML, got nil")
	}
}

func TestLoadConfig_SetsAppConfig(t *testing.T) {
	yamlContent := `
server:
  port: 9090
`
	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, "config.yaml")
	if err := os.WriteFile(configPath, []byte(yamlContent), 0644); err != nil {
		t.Fatalf("failed to write config file: %v", err)
	}

	// Reset AppConfig
	AppConfig = nil

	_, err := LoadConfig(configPath)
	if err != nil {
		t.Fatalf("LoadConfig failed: %v", err)
	}

	if AppConfig == nil {
		t.Error("expected AppConfig to be set")
	}
	if AppConfig.Server.Port != 9090 {
		t.Errorf("expected AppConfig.Server.Port 9090, got %d", AppConfig.Server.Port)
	}
}
