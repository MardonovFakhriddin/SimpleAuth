package configs

import (
	"encoding/json"
	"fmt"
	"myProjects/internal/models"
	"os"

	"github.com/joho/godotenv"
)

var AppSettings models.Configs

func ReadSettings() error {
	fmt.Println("Загрузка .env файла")

	if err := godotenv.Load(); err != nil {
		fmt.Println(".env file not found, using system environment variables")
	}

	configPath := os.Getenv("internal/configs/configs.json")
	if configPath == "" {
		configPath = "internal/configs/configs.json"
	}

	fmt.Println("Чтение файла настроек:", configPath)
	configFile, err := os.Open(configPath)
	if err != nil {
		return fmt.Errorf("не удалось открыть файл конфигурации: %w", err)
	}
	defer func() {
		if cerr := configFile.Close(); cerr != nil {
			fmt.Println("Не удалось закрыть файл конфигурации:", cerr.Error())
		}
	}()

	if err := json.NewDecoder(configFile).Decode(&AppSettings); err != nil {
		return fmt.Errorf("не удалось декодировать JSON конфиг: %w", err)
	}

	return nil
}
