package main

import (
	"log"
	_ "myProjects/docs"
	"myProjects/internal/configs"
	"myProjects/internal/controller"
	"myProjects/internal/db"
	"myProjects/logger"
)

// @title My API
// @version 1.0
// @description This is a sample API with Bearer Authentication
// @host localhost:8080
// @BasePath /

// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
func main() {
	if err := configs.ReadSettings(); err != nil {
		logger.Error.Fatalf("ошибка чтения конфигов: %v", err)
	}
	if err := logger.Init(); err != nil {
		log.Fatalf("ошибка инициализации Логера: %v", err)
	}
	logger.Info.Println("Инициализация логеров успешно завершена")

	if err := db.ConnectDB(); err != nil {
		logger.Error.Fatalf("ошибка подключения к БД: %v", err)
	}
	logger.Info.Println("одключение к БД прошло успешно")

	defer db.CloseDB()
	logger.Info.Println("Подключение к БД прошло успешно")

	if err := db.InitMigrations(); err != nil {
		logger.Error.Fatalf("Ошибка миграции БД: %v", err)
	}
	logger.Info.Println("Инициализация миграции успешно завершена")

	if err := controller.RunServer(); err != nil {
		logger.Error.Fatalf("ошибка при запуске сервера: %v", err)
	}
}
