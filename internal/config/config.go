package config

import (
	"errors"
	"os"
	"strconv"
)

type Config struct {
	AppPort    string
	CORSOrigin string
	DBHost     string
	DBPort     string
	DBUser     string
	DBPassword string
	DBName     string
	DBTLS      bool
}

func Load() (Config, error) {
	cfg := Config{
		AppPort:    getEnv("PORT", getEnv("APP_PORT", "8080")),
		CORSOrigin: getEnv("CORS_ORIGIN", "http://localhost:5173"),
		DBHost:     getEnv("DB_HOST", "127.0.0.1"),
		DBPort:     getEnv("DB_PORT", "3306"),
		DBUser:     getEnv("DB_USER", "root"),
		DBPassword: os.Getenv("DB_PASSWORD"),
		DBName:     getEnv("DB_NAME", "article"),
	}
	if cfg.DBPassword == "" {
		return Config{}, errors.New("DB_PASSWORD is required")
	}

	dbTLS, err := strconv.ParseBool(getEnv("DB_TLS", "false"))
	if err != nil {
		return Config{}, errors.New("DB_TLS must be true or false")
	}
	cfg.DBTLS = dbTLS
	return cfg, nil
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
