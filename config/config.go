package config

import (
	"fmt"
	"os"
	"strconv"
)

const (
	DefaultWorkers   = 4
	DefaultQueueSize = 64
	DefaultHTTPPort  = 8080
)

type Config struct {
	Workers   int
	QueueSize int
	HTTPPort  int
}

func NewConfig() (*Config, error) {
	workers := getEnvAsInt("WORKERS", DefaultWorkers)
	if workers <= 0 {
		return nil, fmt.Errorf("WORKERS must be positive, got: %d", workers)
	}

	queueSize := getEnvAsInt("QUEUE_SIZE", DefaultQueueSize)
	if queueSize <= 0 {
		return nil, fmt.Errorf("QUEUE_SIZE must be positive, got: %d", queueSize)
	}

	httpPort := getEnvAsInt("HTTP_PORT", DefaultHTTPPort)
	if httpPort <= 0 || httpPort > 65535 {
		return nil, fmt.Errorf("HTTP_PORT must be between 1 and 65535, got: %d", httpPort)
	}

	return &Config{
		Workers:   workers,
		QueueSize: queueSize,
		HTTPPort:  httpPort,
	}, nil
}

func getEnvAsInt(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if intValue, err := strconv.Atoi(value); err == nil {
			return intValue
		}
	}
	return defaultValue
}
