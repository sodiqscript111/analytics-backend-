package config

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

type Config struct {
	Server        ServerConfig        `yaml:"server"`
	Redis         RedisConfig         `yaml:"redis"`
	Postgres      PostgresConfig      `yaml:"postgres"`
	ClickHouse    ClickHouseConfig    `yaml:"clickhouse"`
	Elasticsearch ElasticsearchConfig `yaml:"elasticsearch"`
}

type ServerConfig struct {
	Port          int        `yaml:"port"`
	MaxJSONSizeMB int        `yaml:"max_json_size_mb"`
	Demo          DemoConfig `yaml:"demo"`
}

type DemoConfig struct {
	Enabled                       bool   `yaml:"enabled"`
	PprofEnabled                  bool   `yaml:"pprof_enabled"`
	AllowReset                    bool   `yaml:"allow_reset"`
	RunnerBaseURL                 string `yaml:"runner_base_url"`
	GrafanaEmbedURL               string `yaml:"grafana_embed_url"`
	DefaultScenarioTimeoutSeconds int    `yaml:"default_scenario_timeout_seconds"`
}

type RedisConfig struct {
	Addr         string `yaml:"addr"`
	Password     string `yaml:"password"`
	DB           int    `yaml:"db"`
	PoolSize     int    `yaml:"pool_size"`
	MinIdleConns int    `yaml:"min_idle_conns"`
}

type PostgresConfig struct {
	Host     string `yaml:"host"`
	Port     int    `yaml:"port"`
	User     string `yaml:"user"`
	Password string `yaml:"password"`
	DBName   string `yaml:"dbname"`
	SSLMode  string `yaml:"sslmode"`
}

type ClickHouseConfig struct {
	Addr     []string `yaml:"addr"`
	Database string   `yaml:"database"`
	Username string   `yaml:"username"`
	Password string   `yaml:"password"`
}

type ElasticsearchConfig struct {
	Addr     string `yaml:"addr"`
	Index    string `yaml:"index"`
	Username string `yaml:"username"`
	Password string `yaml:"password"`
}

var AppConfig *Config

func LoadConfig(path string) (*Config, error) {
	file, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	var cfg Config
	if err := yaml.Unmarshal(file, &cfg); err != nil {
		return nil, fmt.Errorf("failed to unmarshal config: %w", err)
	}

	AppConfig = &cfg
	return AppConfig, nil
}
