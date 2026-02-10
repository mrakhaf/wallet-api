package handlers

import (
	"net/http"
	"strconv"
	"time"

	"wallet-api/internal/dto"
	"wallet-api/internal/service"
	"wallet-api/internal/shared/constant"

	"github.com/go-playground/validator/v10"
	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
)

type WalletHandler struct {
	walletService *service.WalletService
	validator     *validator.Validate
}

func NewWalletHandler(walletService *service.WalletService) *WalletHandler {
	return &WalletHandler{
		walletService: walletService,
		validator:     validator.New(),
	}
}

func (h *WalletHandler) CreateWallet(c echo.Context) error {
	var req dto.CreateWalletRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, dto.ErrorResponse{Error: "Invalid request format"})
	}

	if err := h.validator.Struct(req); err != nil {
		return c.JSON(http.StatusBadRequest, dto.ErrorResponse{Error: err.Error()})
	}

	user, err := h.walletService.CreateWallet(c.Request().Context(), req.Name, req.Email)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, dto.ErrorResponse{Error: err.Error()})
	}

	resp := dto.CreateWalletResponse{
		ID:            user.ID.String(),
		AccountNumber: user.AccountNumber,
		Name:          user.Name,
		Email:         user.Email,
		Balance:       user.Balance,
		CreatedAt:     time.Now(),
	}

	return c.JSON(http.StatusCreated, resp)
}

func (h *WalletHandler) GetBalance(c echo.Context) error {
	userID := c.Param("user_id")

	// Validate UUID format
	if _, err := uuid.Parse(userID); err != nil {
		return c.JSON(http.StatusBadRequest, dto.ErrorResponse{Error: constant.ErrInvalidUserIDFormat})
	}

	user, err := h.walletService.GetBalance(c.Request().Context(), userID)
	if err != nil {
		if err.Error() == constant.ErrUserNotFound {
			return c.JSON(http.StatusNotFound, dto.ErrorResponse{Error: err.Error()})
		}
		return c.JSON(http.StatusInternalServerError, dto.ErrorResponse{Error: err.Error()})
	}

	resp := dto.GetBalanceResponse{
		ID:            user.ID.String(),
		AccountNumber: user.AccountNumber,
		Name:          user.Name,
		Email:         user.Email,
		Balance:       user.Balance,
		CreatedAt:     time.Now(),
	}

	return c.JSON(http.StatusOK, resp)
}

func (h *WalletHandler) Withdraw(c echo.Context) error {
	userID := c.Param("user_id")

	// Validate UUID format
	if _, err := uuid.Parse(userID); err != nil {
		return c.JSON(http.StatusBadRequest, dto.ErrorResponse{Error: constant.ErrInvalidUserIDFormat})
	}

	var req dto.WithdrawRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, dto.ErrorResponse{Error: "Invalid request format"})
	}

	if err := h.validator.Struct(req); err != nil {
		return c.JSON(http.StatusBadRequest, dto.ErrorResponse{Error: err.Error()})
	}

	transaction, user, err := h.walletService.Withdraw(c.Request().Context(), userID, req.Amount)
	if err != nil {
		if err.Error() == constant.ErrUserNotFound {
			return c.JSON(http.StatusNotFound, dto.ErrorResponse{Error: err.Error()})
		}
		if err.Error() == "insufficient balance" {
			return c.JSON(http.StatusBadRequest, dto.ErrorResponse{Error: err.Error()})
		}
		if err.Error() == "withdrawal amount must be greater than zero" {
			return c.JSON(http.StatusBadRequest, dto.ErrorResponse{Error: err.Error()})
		}
		return c.JSON(http.StatusInternalServerError, dto.ErrorResponse{Error: err.Error()})
	}

	resp := dto.WithdrawResponse{
		ID:            transaction.ID.String(),
		UserID:        transaction.UserID.String(),
		AccountNumber: user.AccountNumber,
		Type:          string(transaction.Type),
		Amount:        transaction.Amount,
		Balance:       transaction.Balance,
		CreatedAt:     transaction.CreatedAt,
	}

	return c.JSON(http.StatusOK, resp)
}

func (h *WalletHandler) GetTransactions(c echo.Context) error {
	userID := c.Param("user_id")

	// Validate UUID format
	if _, err := uuid.Parse(userID); err != nil {
		return c.JSON(http.StatusBadRequest, dto.ErrorResponse{Error: constant.ErrInvalidUserIDFormat})
	}

	// Get pagination parameters
	page, _ := strconv.Atoi(c.QueryParam("page"))
	limit, _ := strconv.Atoi(c.QueryParam("limit"))

	if page <= 0 {
		page = 1
	}
	if limit <= 0 {
		limit = 10
	}

	// TODO: Implement transaction service and repository
	// transactions, err := h.walletService.GetTransactions(c.Request().Context(), userID, page, limit)
	// if err != nil {
	// 	return c.JSON(http.StatusInternalServerError, ErrorResponse{Error: err.Error()})
	// }

	return c.JSON(http.StatusOK, map[string]interface{}{
		"transactions": []interface{}{},
		"page":         page,
		"limit":        limit,
		"total":        0,
	})
}
