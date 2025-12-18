package db

import (
	"database/sql"
	"fmt"

	_ "github.com/denisenkom/go-mssqldb" // SQL Server driver
)

// Config holds the database configuration details
type Config struct {
	Server   string
	Port     int
	User     string
	Password string
	Database string
}

// NewDB initializes and returns a SQL Server database connection
func NewDB(cfg Config) (*sql.DB, error) {
	// Build the connection string
	connString := fmt.Sprintf("sqlserver://%s:%s@%s:%d?database=%s",
		cfg.User, cfg.Password, cfg.Server, cfg.Port, cfg.Database)

	// Open the database connection
	db, err := sql.Open("sqlserver", connString)
	if err != nil {
		return nil, err
	}

	// Test the connection
	if err := db.Ping(); err != nil {
		return nil, err
	}

	return db, nil
}
