package repository

import (
	"context"
	"fmt"
	"wallet-api/internal/entity"

	"gorm.io/gorm"
)

type transactionRepositoryImpl struct {
	db *gorm.DB
}

func NewTransactionRepository(db *gorm.DB) *transactionRepositoryImpl {
	return &transactionRepositoryImpl{db: db}
}

func (r *transactionRepositoryImpl) Create(ctx context.Context, transaction *entity.Transaction) error {
	if err := r.db.Create(transaction).Error; err != nil {
		return fmt.Errorf("failed to create transaction: %w", err)
	}
	return nil
}

func (r *transactionRepositoryImpl) FindByUserID(ctx context.Context, userID string) ([]*entity.Transaction, error) {
	var transactions []*entity.Transaction
	if err := r.db.WithContext(ctx).Where("user_id = ?", userID).Order("created_at DESC").Find(&transactions).Error; err != nil {
		return nil, fmt.Errorf("failed to find transactions: %w", err)
	}
	return transactions, nil
}

func (r *transactionRepositoryImpl) WithTx(tx *gorm.DB) TransactionRepository {
	return &transactionRepositoryImpl{db: tx}
}

func (r *transactionRepositoryImpl) GetDB() *gorm.DB {
	return r.db
}
