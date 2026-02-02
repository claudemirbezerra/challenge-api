package config

import (
	"os"
)

type Config struct {
	Port        string
	LogLevel    string
	DatabaseURL string
	RedisURL    string
	KafkaBrokers []string
	KafkaTopic  string
}

func Load() *Config {
	return &Config{
		Port:        getEnv("PORT", "8080"),
		LogLevel:    getEnv("LOG_LEVEL", "info"),
		DatabaseURL: getEnv("DATABASE_URL", "postgres://postgres:postgres@localhost:5432/challenge_api?sslmode=disable"),
		RedisURL:    getEnv("REDIS_URL", "localhost:6379"),
		KafkaBrokers: []string{getEnv("KAFKA_BROKERS", "localhost:9092")},
		KafkaTopic:   getEnv("KAFKA_TOPIC", "challenge-api-events"),
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
