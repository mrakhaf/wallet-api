# Wallet API

A digital wallet application built with Golang using clean architecture and Echo framework.

## Features

- Create wallet for users
- Check wallet balance
- Withdraw funds from wallet
- Transaction history (planned)

## Architecture

This project follows clean architecture principles:

- **Domain Layer**: Contains business logic and entities
- **Application Layer**: Contains use cases and services
- **Infrastructure Layer**: Contains database, HTTP handlers, and external dependencies

## API Endpoints

### Wallet Management

- `POST /wallets` - Create a new wallet
- `GET /wallets/:user_id/balance` - Get wallet balance
- `POST /wallets/:user_id/withdraw` - Withdraw funds
- `GET /wallets/:user_id/transactions` - Get transaction history

## Setup

1. Clone the repository
2. Copy `.env.example` to `.env` and configure your database settings
3. Run database migrations
4. Start the server

## Running Migrations

The application uses GORM's automatic migration feature. Migrations are run automatically when the server starts:

```bash
go run main.go
```

Alternatively, you can run migrations using the separate migration script:

```bash
go run migrate.go
```

Or you can create a migration command in your main application:

```go
// Add this to your main.go or create a separate command
func runMigrations() {
    cfg := config.LoadConfig()
    db := database.NewMySQLConnection(cfg.Database)
    defer db.Close()

    err := db.GetDB().AutoMigrate(&entity.User{}, &entity.Transaction{})
    if err != nil {
        panic("Failed to run migrations")
    }
    
    println("Migrations completed successfully!")
}
```

## Database

The application uses MySQL database with the following tables:

- `users`: Stores user information and wallet balance
- `transactions`: Stores transaction history

## Dependencies

- Echo framework for HTTP server
- MySQL driver for database connection
- UUID for generating unique identifiers
- Validator for request validation
- Godotenv for environment variable management