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
- `GET /wallets/:user_id/transactions` - Get transaction history (in development)

## Setup

1. Clone the repository
2. Install Go dependencies:
   ```bash
   go mod tidy
   ```
3. Copy `.env.example` to `.env` and configure your database settings
4. Run database migrations:
   ```bash
   go run cmd/api/main.go
   ```
5. Start the server:
   ```bash
   go run cmd/api/main.go
   ```

## Running Migrations

The application uses GORM's automatic migration feature. Migrations are run automatically when the server starts:

```bash
go run cmd/api/main.go
```

The database schema is defined in `db/migrations/001_init.sql` and includes:
- `users` table: Stores user information and wallet balance
- `transactions` table: Stores transaction history

## Database

The application uses MySQL database with the following tables:

- `users`: Stores user information and wallet balance
- `transactions`: Stores transaction history

## Testing

To run tests:
```bash
go test ./...
```

## Dependencies

- Echo framework for HTTP server
- MySQL driver for database connection
- UUID for generating unique identifiers
- Validator for request validation
- Godotenv for environment variable management

## Project Structure

```
internal/
├── entity/           # Domain entities
├── dto/             # Data transfer objects
├── service/         # Business logic
├── repository/      # Data access layer
├── http/            # HTTP handlers and server
└── shared/          # Shared utilities and constants
```
