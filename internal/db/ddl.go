package db

import (
	"errors"
	"fmt"
)

func InitMigrations() error {
	if db == nil {
		return errors.New("database connection is not initialized")
	}
	usersTableQuery := `
	CREATE TABLE IF NOT EXISTS users(
		id SERIAL PRIMARY KEY,
		full_name VARCHAR NOT NULL,
		password VARCHAR NOT NULL,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		updated_at TIMESTAMP NULL,
		deleted_at TIMESTAMP NULL,
		is_deleted BOOLEAN NOT NULL DEFAULT FALSE
	);`
	_, err := db.Exec(usersTableQuery)
	if err != nil {
		return fmt.Errorf("[db] InitMigrations(): error during create users table: %v", err)

	}
	return nil
}
