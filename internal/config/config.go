package config

import (
    "fmt"
    "os"
    "strconv"
)

type Config struct {
    DBType           string // "memory" or "postgres"
    PostgresDSN      string
    HTTPPort         string
    JWTSecret        string
    OTPExpirySeconds int
    OTPMaxRequests   int
    OTPWindowMinutes int
    JWT_EXPIRY_HOURS int
}

func Load() *Config {
    return &Config{
        DBType:           getEnv("DB_TYPE", "memory"),
        PostgresDSN:      getEnv("DATABASE_DSN", "host=postgres user=postgres password=postgres dbname=otp_service sslmode=disable"),
        HTTPPort:         getEnv("HTTP_PORT", "8080"),
        JWTSecret:        getEnv("JWT_SECRET", "dev-secret-change-me"),
        OTPExpirySeconds: getEnvInt("OTP_EXPIRY_SECONDS", 120),
        OTPMaxRequests:   getEnvInt("OTP_MAX_REQUESTS", 3),
        OTPWindowMinutes: getEnvInt("OTP_WINDOW_MINUTES", 10),
        JWT_EXPIRY_HOURS: getEnvInt("JWT_EXPIRY_HOURS", 24),
    }
}

func getEnv(key, fallback string) string {
    if v := os.Getenv(key); v != "" {
        return v
    }
    return fallback
}

func getEnvInt(key string, fallback int) int {
    if v := os.Getenv(key); v != "" {
        n, err := strconv.Atoi(v)
        if err == nil {
            return n
        }
        fmt.Printf("WARN: %s=%q not an int, using default %d\n", key, v, fallback)
    }
    return fallback
}
