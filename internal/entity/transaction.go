package entity

import (
	"time"

	"github.com/google/uuid"
)

type TransactionType string

const (
	TransactionTypeWithdraw TransactionType = "withdraw"
	TransactionTypeDeposit  TransactionType = "deposit"
)

type Transaction struct {
	ID        uuid.UUID       `json:"id" gorm:"type:varchar(36);primaryKey"`
	UserID    uuid.UUID       `json:"user_id" gorm:"type:varchar(36);index"`
	Type      TransactionType `json:"type" gorm:"type:enum('withdraw','deposit')"`
	Amount    float64         `json:"amount" gorm:"type:decimal(10,2)"`
	Balance   float64         `json:"balance" gorm:"type:decimal(10,2)"`
	CreatedAt time.Time       `json:"created_at"`
}

func (t *Transaction) TableName() string {
	return "transactions"
}
