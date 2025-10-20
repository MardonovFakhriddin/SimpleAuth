package db

import (
	"fmt"
	"myProjects/internal/configs"
	"myProjects/logger"
	"os"
	"time"

	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"
)

var db *sqlx.DB

func ConnectDB() error {
	cfg := configs.AppSettings.PostgresParams

	dsn := fmt.Sprintf(`host=%s port=%s user=%s password=%s dbname=%s sslmode=disable`,
		cfg.Host,
		cfg.Port,
		cfg.User,
		os.Getenv("DB_PASSWORD"),
		cfg.Database,
	)

	//fmt.Println("Postgres DSN:", dsn)
	var err error
	db, err = sqlx.Connect("postgres", dsn)
	if err != nil {
		logger.Error.Printf("[db] ConnectDB(): error during connect to postgres: %s", err.Error())
		return err
	}

	db.SetMaxOpenConns(10)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(time.Hour)

	logger.Info.Println("Успешно подключено")
	return nil
}

func CloseDB() error {
	return db.Close()
}

func GetDBConn() *sqlx.DB {
	return db
}
