package database

import (
	"fmt"
	"wallet-api/internal/config"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

type MySQLConnection struct {
	db *gorm.DB
}

func NewMySQLConnection(cfg config.DatabaseConfig) *MySQLConnection {
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?parseTime=true",
		cfg.User, cfg.Password, cfg.Host, cfg.Port, cfg.Name)

	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		panic(fmt.Sprintf("Failed to connect to database: %v", err))
	}

	// Test the connection
	sqlDB, err := db.DB()
	if err != nil {
		panic(fmt.Sprintf("Failed to get database instance: %v", err))
	}

	if err := sqlDB.Ping(); err != nil {
		panic(fmt.Sprintf("Failed to ping database: %v", err))
	}

	return &MySQLConnection{db: db}
}

func (m *MySQLConnection) GetDB() *gorm.DB {
	return m.db
}

func (m *MySQLConnection) Close() {
	sqlDB, err := m.db.DB()
	if err == nil {
		sqlDB.Close()
	}
}
