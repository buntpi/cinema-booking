package config

import (
	"os"
	"strconv"
)

type Config struct {
	Port      string
	MongoURI  string
	MongoDB   string
	RedisAddr string
	// JWTSecret             string
	FrontendURL           string
	ShowID                string
	LockTTLSeconds        int
	WorkerIntervalSeconds int
}

func Load() *Config {
	return &Config{
		Port:                  getEnv("PORT", "8080"),
		MongoURI:              getEnv("MONGO_URI", "mongodb://localhost:27017"),
		MongoDB:               getEnv("MONGO_DB", "cinema"),
		RedisAddr:             getEnv("REDIS_ADDR", "localhost:6379"),
		FrontendURL:           getEnv("FRONTEND_URL", "http://localhost:5173"),
		ShowID:                getEnv("SHOW_ID", "show_1"),
		LockTTLSeconds:        getEnvAsInt("LOCK_TTL_SECONDS", 300),
		WorkerIntervalSeconds: getEnvAsInt("WORKER_INTERVAL_SECONDS", 30),
	}
}

func getEnv(key string, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	return value
}

func getEnvAsInt(key string, fallback int) int {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}

	n, err := strconv.Atoi(value)
	if err != nil {
		return fallback
	}

	return n
}
