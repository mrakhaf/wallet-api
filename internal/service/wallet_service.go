package service

import (
	"context"
	"errors"
	"fmt"
	"time"
	"wallet-api/internal/entity"
	"wallet-api/internal/repository"
	"wallet-api/internal/shared/constant"
	"wallet-api/internal/shared/helper"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type WalletService struct {
	userRepo        repository.UserRepository
	transactionRepo repository.TransactionRepository
}

func NewWalletService(userRepo repository.UserRepository, transactionRepo repository.TransactionRepository) *WalletService {
	return &WalletService{
		userRepo:        userRepo,
		transactionRepo: transactionRepo,
	}
}

func (s *WalletService) CreateWallet(ctx context.Context, name, email string) (*entity.User, error) {
	// Check if user already exists
	existingUser, err := s.userRepo.FindByEmail(ctx, email)
	if err != nil && err.Error() != constant.ErrUserNotFound {
		return nil, fmt.Errorf("failed to check existing user: %w", err)
	}

	if existingUser != nil {
		return nil, errors.New("user with this email already exists")
	}

	// Create new user
	user := &entity.User{
		ID:            uuid.New(),
		AccountNumber: helper.GenerateAccountNumber(constant.BankCode, constant.BranchCode),
		Name:          name,
		Email:         email,
		Balance:       0,
	}

	if err := s.userRepo.Create(ctx, user); err != nil {
		return nil, fmt.Errorf("failed to create user: %w", err)
	}

	return user, nil
}

func (s *WalletService) GetBalance(ctx context.Context, userID string) (*entity.User, error) {
	user, err := s.userRepo.FindByID(ctx, userID)
	if err != nil {
		if err == constant.ErrNotFound {
			return nil, errors.New("user not found")
		}
		return nil, fmt.Errorf("failed to get user balance: %w", err)
	}

	return user, nil
}

func (s *WalletService) Withdraw(ctx context.Context, userID string, amount float64) (*entity.Transaction, *entity.User, error) {
	var (
		transaction *entity.Transaction
		user        *entity.User
	)

	// Validate amount
	if amount <= 0 {
		return nil, nil, errors.New("withdrawal amount must be greater than zero")
	}

	errTx := s.transactionRepo.GetDB().Transaction(func(tx *gorm.DB) error {

		// Get current user balance
		var err error
		user, err = s.userRepo.WithTx(tx).FindByIDForUpdate(ctx, userID)
		if err != nil {
			if err == constant.ErrNotFound {
				return errors.New("user not found")
			}
			return fmt.Errorf("failed to get user: %w", err)
		}

		// Check if user has sufficient balance
		if user.Balance < amount {
			return errors.New("insufficient balance")
		}

		// Calculate new balance
		newBalance := user.Balance - amount

		// Update user balance
		if err := s.userRepo.WithTx(tx).UpdateBalance(ctx, userID, newBalance); err != nil {
			return fmt.Errorf("failed to update user balance: %w", err)
		}

		// Create transaction record
		transaction = &entity.Transaction{
			ID:        uuid.New(),
			UserID:    uuid.MustParse(userID),
			Type:      entity.TransactionTypeWithdraw,
			Amount:    amount,
			Balance:   newBalance,
			CreatedAt: time.Now(),
		}

		if err := s.transactionRepo.WithTx(tx).Create(ctx, transaction); err != nil {
			// Rollback balance update if transaction creation fails
			return fmt.Errorf("failed to create transaction: %w", err)
		}

		return nil
	})

	if errTx != nil {
		// Rollback balance update if transaction creation fails
		return nil, nil, errTx
	}

	return transaction, user, nil
}
