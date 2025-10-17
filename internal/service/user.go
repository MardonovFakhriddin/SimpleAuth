package service

import (
	"errors"
	"fmt"
	"myProjects/internal/errs"
	"myProjects/internal/models"
	"myProjects/internal/repository"
	"myProjects/internal/utils"
)

func GetAllUsers() ([]models.User, error) {
	return repository.GetAllUsers()
}

func GetUserByID(id int) (models.User, error) {
	if id <= 0 {
		return models.User{}, errs.ErrIncorrectID
	}
	return repository.GetUserByID(id)
}

func CreateUser(user *models.User) (int, error) {
	if user.FullName == "" || user.Password == "" {
		return 0, errors.New("Имя и пароль обязательны")
	}

	hashedPassword, err := utils.HashPassword(user.Password)
	if err != nil {
		return 0, fmt.Errorf("не удалось захешировать пароль: %w", err)
	}
	user.Password = hashedPassword

	id, err := repository.CreateUser(user)
	{
		if err != nil {
			return 0, fmt.Errorf("Не удалось создать пользователя: %w", err)
		}
		return id, nil
	}
}

func UpdateUser(user *models.UserUpdate) error {
	if user.ID == 0 {
		return errs.ErrNotSpecifiedID
	}
	if user.FullName == "" {
		return errors.New("поле имя не может быть пустым")
	}
	return repository.UpdateUser(user)
}

func DeleteUser(id int) error {
	if id <= 0 {
		return errs.ErrIncorrectID
	}
	return repository.DeleteUser(id)
}
