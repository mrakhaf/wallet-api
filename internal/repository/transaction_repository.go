package repository

import (
	"context"
	"wallet-api/internal/entity"

	"gorm.io/gorm"
)

type TransactionRepository interface {
	WithTx(tx *gorm.DB) TransactionRepository
	GetDB() *gorm.DB
	Create(ctx context.Context, transaction *entity.Transaction) error
	FindByUserID(ctx context.Context, userID string) ([]*entity.Transaction, error)
}
