package entity

import (
	"time"

	"github.com/google/uuid"
)

type User struct {
	ID            uuid.UUID `json:"id" gorm:"type:varchar(36);primaryKey"`
	AccountNumber string    `json:"account_number" gorm:"type:varchar(20);uniqueIndex;not null"`
	Name          string    `json:"name" gorm:"type:varchar(50);not null"`
	Email         string    `json:"email" gorm:"type:varchar(100);uniqueIndex;not null"`
	Balance       float64   `json:"balance" gorm:"type:decimal(10,2);default:0"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

func (u *User) TableName() string {
	return "users"
}
