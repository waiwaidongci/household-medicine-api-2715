package config

import (
	"os"
	"strconv"
)

const (
	defaultPort           = "18004"
	defaultDBPath         = "household-medicine.db"
	defaultNearExpiryDays = 90
	defaultGinMode        = "release"
)

type Config struct {
	Port           string
	DBPath         string
	NearExpiryDays int
	GinMode        string
}

func Load() Config {
	return Config{
		Port:           getEnv("PORT", defaultPort),
		DBPath:         getEnv("DB_PATH", defaultDBPath),
		NearExpiryDays: getEnvInt("NEAR_EXPIRY_DAYS", defaultNearExpiryDays),
		GinMode:        getEnv("GIN_MODE", defaultGinMode),
	}
}

func getEnv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func getEnvInt(key string, fallback int) int {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}

	parsed, err := strconv.Atoi(value)
	if err != nil {
		return fallback
	}
	return parsed
}
