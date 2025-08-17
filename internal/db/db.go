package db

import (
    "otp-service/internal/config"
    "otp-service/internal/models"

    "gorm.io/gorm"
    "gorm.io/driver/postgres"
    "github.com/glebarez/sqlite"
)

func Connect(cfg *config.Config) (*gorm.DB, error) {
    if cfg.DBType == "postgres" {
        return gorm.Open(postgres.Open(cfg.PostgresDSN), &gorm.Config{})
    }
    // default: in-memory sqlite (pure go driver)
    return gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
}

func Migrate(db *gorm.DB) error {
    return db.AutoMigrate(&models.User{})
}
