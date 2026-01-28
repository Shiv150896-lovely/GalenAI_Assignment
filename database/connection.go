package database

import (
	"database/sql"
	"fmt"

	_ "github.com/lib/pq"
	"galenai-assignment/config"
)

var DB *sql.DB

func ConnectDB(cfg *config.Config) error {
	connStr := cfg.GetDBConnectionString()
	
	var err error
	DB, err = sql.Open("postgres", connStr)
	if err != nil {
		return fmt.Errorf("failed to open database connection: %w", err)
	}

	if err = DB.Ping(); err != nil {
		return fmt.Errorf("failed to ping database: %w", err)
	}

	return nil
}

func CloseDB() error {
	if DB != nil {
		return DB.Close()
	}
	return nil
}
