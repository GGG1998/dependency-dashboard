package config

import (
	"os"
	"time"
)

type Config struct {
	Port           string
	DBPath         string
	RedisURL       string
	DepsDevBaseURL string
	DepsDevSystem  string
	DepsDevTimeout time.Duration
	SyncTTL        time.Duration
}

func Load() Config {
	return Config{
		Port:           getEnv("PORT", "8080"),
		DBPath:         getEnv("DB_PATH", "./data.db"),
		RedisURL:       getEnv("REDIS_URL", "redis://localhost:6379/0"),
		DepsDevBaseURL: getEnv("DEPSDEV_BASE_URL", "https://api.deps.dev"),
		DepsDevSystem:  getEnv("DEPSDEV_SYSTEM", "NPM"),
		DepsDevTimeout: getDuration("DEPSDEV_TIMEOUT", 10*time.Second),
		SyncTTL:        getDuration("SYNC_TTL", 24*time.Hour),
	}
}

func getEnv(key, fallback string) string {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		return v
	}
	return fallback
}

func getDuration(key string, fallback time.Duration) time.Duration {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		if d, err := time.ParseDuration(v); err == nil {
			return d
		}
	}
	return fallback
}
