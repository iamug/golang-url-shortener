package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	Port           string
	DatabaseUrl    string
	MigrationsPath string
	RedisUrl       string
	AppBAseUrl     string
}

func LoadConfig() Config {
	err := godotenv.Load()
	if err != nil {
		log.Printf("Error loading .env file: %v", err)
	}

	return Config{
		Port:           getEnv("PORT", "4000"),
		DatabaseUrl:    getEnv("DATABASE_URL", ""),
		MigrationsPath: getEnv("MIGRATIONS_PATH", ""),
		RedisUrl:       getEnv("REDIS_URL", ""),
		AppBAseUrl:     getEnv("APP_BEASE_URL", ""),
	}
}

func getEnv(key, defaultValue string) string {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	return value
}
