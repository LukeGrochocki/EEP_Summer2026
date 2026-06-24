package config

import (
    "os"
    "time"
)

type Config struct {
    DatabaseURL      string
    Port             string
    AppHost          string
    JWTSecret        string
    AccessTokenTTL   time.Duration
    RefreshTokenTTL  time.Duration
}

func LoadFromEnv() *Config {
    cfg := &Config{
        DatabaseURL:     getenv("DATABASE_URL", "postgres://postgres:password@localhost:5432/eep?sslmode=disable"),
        Port:            getenv("PORT", "8080"),
        AppHost:         getenv("APP_HOST", "http://localhost:8080"),
        JWTSecret:       getenv("JWT_SECRET", "change-this-secret"),
        AccessTokenTTL:  getenvDuration("ACCESS_TOKEN_TTL", 15*time.Minute),
        RefreshTokenTTL: getenvDuration("REFRESH_TOKEN_TTL", 30*24*time.Hour),
    }
    return cfg
}

func getenvDuration(key string, defaultValue time.Duration) time.Duration {
    v := os.Getenv(key)
    if v == "" {
        return defaultValue
    }
    d, err := time.ParseDuration(v)
    if err != nil {
        return defaultValue
    }
    return d
}

func getenv(k, d string) string {
    v := os.Getenv(k)
    if v == "" {
        return d
    }
    return v
}
