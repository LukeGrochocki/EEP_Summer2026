package config

import (
    "os"
)

type Config struct {
    DatabaseURL string
    Port        string
    AppHost     string
}

func LoadFromEnv() *Config {
    cfg := &Config{
        DatabaseURL: getenv("DATABASE_URL", "postgres://postgres:password@localhost:5432/eep?sslmode=disable"),
        Port:        getenv("PORT", "8080"),
        AppHost:     getenv("APP_HOST", "http://localhost:8080"),
    }
    return cfg
}

func getenv(k, d string) string {
    v := os.Getenv(k)
    if v == "" {
        return d
    }
    return v
}
