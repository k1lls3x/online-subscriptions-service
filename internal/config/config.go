package config

import (
	"os"
)

type Config struct {
	Port             string
	DatabaseURL        string // БД
	LogFormat        string // "console" | "json"
	LogLevel         string // "debug"|"info"|"warn"|"error"
	CorsAllowOrigin  string // допустимый Origin для CORS
}

func getenv(k, d string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return d
}

func Load() Config {

	databaseURL := getenv("DATABASE_URL", getenv("DATABASE_URL", ""))


	return Config{
		Port:             getenv("PORT", "8080"),
		DatabaseURL:        databaseURL,
		LogFormat:        getenv("LOG_FORMAT", "console"),
		LogLevel:         getenv("LOG_LEVEL", "info"),
		CorsAllowOrigin:  getenv("CORS_ALLOW_ORIGIN", "*"),
	}
}
