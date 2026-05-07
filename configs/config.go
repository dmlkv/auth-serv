package configs

import (
	"os"
	"time"
)

// Config - параметры конфигурации приложения
type Config struct {
	Port string
	JWTSecret string
	TokenTTL time.Duration
	DatabaseDSN string
}

func LoadConfig() Config {
	return Config{
		Port: getEnv("PORT", "8080"),
		JWTSecret: getEnv("JWT_SECRET", "change-me-in-production"),
		TokenTTL: 60 * time.Minute,
		DatabaseDSN: getEnv("DATABASE_DSN", "postgres://postgres:postgres@localhost:5434/authdb?sslmode=disable"),
	}
}

func getEnv(key, defaultValue string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return defaultValue
}