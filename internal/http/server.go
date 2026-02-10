package http

import (
	"fmt"
	"wallet-api/internal/config"
	"wallet-api/internal/http/handlers"
	"wallet-api/internal/infrastructure/database"
	"wallet-api/internal/repository"
	"wallet-api/internal/service"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
)

type Server struct {
	config       *config.Config
	db           *database.MySQLConnection
	walletServer *service.WalletService
}

func NewServer(config *config.Config, db *database.MySQLConnection) *Server {
	return &Server{
		config: config,
		db:     db,
	}
}

func (s *Server) Start() {

	// Initialize repositories
	userRepo := repository.NewUserRepository(s.db.GetDB())
	transactionRepo := repository.NewTransactionRepository(s.db.GetDB())

	// Initialize services
	walletService := service.NewWalletService(userRepo, transactionRepo)

	// Initialize Echo server and register routes
	e := echo.New()
	e.Use(middleware.Logger())
	e.Use(middleware.Recover())

	// Register routes
	walletHandler := handlers.NewWalletHandler(walletService)
	apiGroup := e.Group("/api")
	walletGroup := apiGroup.Group("/wallets")

	walletGroup.POST("/", walletHandler.CreateWallet)
	walletGroup.GET("/:user_id/balance", walletHandler.GetBalance)
	walletGroup.POST("/:user_id/withdraw", walletHandler.Withdraw)
	// walletGroup.GET("/:user_id/transactions", walletHandler.GetTransactions)

	// Start server
	port := s.config.Server.Port
	fmt.Printf("Server starting on port %s\n", port)
	e.Logger.Fatal(e.Start(":" + port))
}
