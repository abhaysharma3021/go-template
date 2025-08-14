package config

import (
	"os"
	"strconv"
	"time"
)

type Config struct {
	App     AppConfig
	Log     LogConfig
	DB      DBConfig
	Metrics MetricConfig
	Tracing TracingConfig
}

type AppConfig struct {
	Name    string
	Version string
	Env     string
	Port    string
}

type LogConfig struct {
	Directory string
	MaxSizeMB int64
	Level     string
}

type DBConfig struct {
	DBSource       string
	DBSourceValue  string
	MaxConnections int
	Timeout        time.Duration
}

type MetricConfig struct {
	Port string
}

type TracingConfig struct {
	Endpoint string
	Sample   float64
}

func NewConfig() (*Config, error) {
	var cfg Config

	// App settings
	cfg.App = AppConfig{
		Name:    getEnv("APP_NAME", "myapp"),
		Version: getEnv("APP_VERSION", "1.0.0"),
		Env:     getEnv("Env", "development"),
		Port:    getEnv("PORT", ":8080"),
	}

	// Logging settings
	maxSize, _ := strconv.ParseInt(getEnv("LOG_MAX_SIZE_MB", "5"), 10, 64)
	cfg.Log = LogConfig{
		Directory: getEnv("LOG_DIR", "logs"),
		MaxSizeMB: maxSize,
		Level:     getEnv("LOG_LEVEL", "info"),
	}

	// Database settings
	maxConns, _ := strconv.Atoi(getEnv("DB_MAX_CONNS", "10"))
	timeoutSec, _ := strconv.Atoi(getEnv("DB_TIMEOUT_SEC", "5"))
	cfg.DB = DBConfig{
		DBSource:       getEnv("DB_SOURCE", "default"),
		DBSourceValue:  getEnv("DB_SOURCE_VALUE", ""),
		MaxConnections: maxConns,
		Timeout:        time.Duration(timeoutSec) * time.Second,
	}

	// Metrics settings
	cfg.Metrics = MetricConfig{
		Port: getEnv("METRICS_PORT", "9090"),
	}

	// Tracing settings
	cfg.Tracing = TracingConfig{
		Endpoint: getEnv("TRACING_ENDPOINT", "http://localhost:4318/v1/traces"),
		Sample:   getEnvFloat("TRACING_SAMPLE", 1.0),
	}
	return &cfg, nil
}

func getEnv(key string, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func getEnvFloat(key string, val float64) float64 {
	if v := os.Getenv(key); v != "" {
		if f, err := strconv.ParseFloat(v, 64); err == nil {
			return f
		}
	}
	return val
}
