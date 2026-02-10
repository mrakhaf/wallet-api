package repository

import (
	"context"
	"wallet-api/internal/entity"

	"gorm.io/gorm"
)

type UserRepository interface {
	WithTx(tx *gorm.DB) UserRepository
	Create(ctx context.Context, user *entity.User) error
	FindByID(ctx context.Context, id string) (*entity.User, error)
	FindByEmail(ctx context.Context, email string) (*entity.User, error)
	UpdateBalance(ctx context.Context, id string, balance float64) error
	FindByIDForUpdate(ctx context.Context, id string) (*entity.User, error)
}
