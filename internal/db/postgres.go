package db

import (
	"fmt"
	"log"
	"myProjects/internal/configs"
	"os"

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

	var err error
	fmt.Println("Postgres DSN:", dsn)
	db, err = sqlx.Connect("postgres", dsn)
	if err != nil {
		log.Fatalln("Connection error:", err)
	}
	fmt.Println("Connected to PostgreSQL")
	return nil
}

func CloseDB() error {
	return db.Close()
}

func GetDBConn() *sqlx.DB {
	return db
}
