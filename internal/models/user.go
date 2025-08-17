package models

import "time"

type User struct {
    ID           uint      `json:"id" gorm:"primaryKey"`
    Phone        string    `json:"phone" gorm:"uniqueIndex;size:32;not null"`
    RegisteredAt time.Time `json:"registered_at"`
    CreatedAt    time.Time `json:"created_at"`
    UpdatedAt    time.Time `json:"updated_at"`
}
