package config

import (
	"os"
	"strings"
)

type Config struct {
	DBDSN       string
	JWTSecret   string
	Port        string
	CORSOrigins []string
}

func Load() Config {
	return Config{
		DBDSN:       os.Getenv("DB_DSN"),
		JWTSecret:   os.Getenv("JWT_SECRET"),
		Port:        getEnv("PORT", "8080"),
		CORSOrigins: strings.Split(getEnv("CORS_ORIGINS", "http://localhost:*"), ","),
	}
}

func getEnv(key string, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}

	return value
}
