package main

import (
	"fmt"
	"log"
	_ "myProjects/docs"
	"myProjects/internal/configs"
	"myProjects/internal/controller"
	"myProjects/internal/db"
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
		log.Fatalf("шибка чтения конфигов: %v", err)
	}

	if err := db.ConnectDB(); err != nil {
		log.Fatalf("Ошибка поделючения к БД: %v", err)
	}
	fmt.Println("Подключение к БД прошло успешно")

	if err := db.InitMigrations(); err != nil {
		log.Fatalf("Ошибка миграции БД: %v", err)
	}
	fmt.Println("Инициализация миграции успешно завершена")

	controller.RunServer()
}
