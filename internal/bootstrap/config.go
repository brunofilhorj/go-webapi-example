package bootstrap

import (
	"os"
	"strconv"
)

// Config holds application startup settings.
type Config struct {
	HTTPAddr string
	Database DatabaseConfig
	Cache    CacheConfig
	Queue    QueueConfig
}

// DatabaseConfig controls optional database startup.
type DatabaseConfig struct {
	Enabled bool
	URL     string
}

// CacheConfig controls optional cache startup.
type CacheConfig struct {
	Enabled bool
	Addr    string
}

// QueueConfig controls optional queue startup.
type QueueConfig struct {
	Enabled bool
	Region  string
	URL     string
}

// LoadConfig reads application settings from the environment.
func LoadConfig() Config {
	return Config{
		HTTPAddr: os.Getenv("HTTP_ADDR"),
		Database: DatabaseConfig{
			Enabled: envBool("DATABASE_ENABLED"),
			URL:     os.Getenv("DATABASE_URL"),
		},
		Cache: CacheConfig{
			Enabled: envBool("CACHE_ENABLED"),
			Addr:    os.Getenv("CACHE_ADDR"),
		},
		Queue: QueueConfig{
			Enabled: envBool("QUEUE_ENABLED"),
			Region:  os.Getenv("AWS_REGION"),
			URL:     os.Getenv("QUEUE_URL"),
		},
	}
}

func envBool(key string) bool {
	value, err := strconv.ParseBool(os.Getenv(key))
	return err == nil && value
}
