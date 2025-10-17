package configs

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"myProjects/internal/models"
	"os"

	"github.com/joho/godotenv"
)

var AppSettings models.Configs

func ReadSettings() error {
	fmt.Println("Загрузка .env файла")

	err := godotenv.Load()
	if err != nil {
		fmt.Println(",env file not found, using system environment variables")
	}

	fmt.Println("Чтение файла настроек: configs/configs.json")
	configFile, err := os.Open("internal/configs/configs.json")
	if err != nil {
		return errors.New(fmt.Sprintf("Не удалось открыть файл конфигурации: %s", err.Error()))
	}
	defer func(configFile *os.File) {
		err = configFile.Close()
		if err != nil {
			log.Fatal("Не удалось закрыть файл конфиграции: ", err.Error())
		}
	}(configFile)

	if err = json.NewDecoder(configFile).Decode(&AppSettings); err != nil {
		return errors.New(fmt.Sprintf("Не удалось декодировать JSON конфиг: %s", err.Error()))
	}
	return nil
}
