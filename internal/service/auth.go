package service

import (
	"database/sql"
	"errors"
	"myProjects/internal/errs"
	"myProjects/internal/models"
	"myProjects/internal/repository"
	"myProjects/internal/utils"
)

func AuthenticateUser(fullName, password string) (string, *models.User, error) {
	user, err := repository.GetUserByFullName(fullName)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "", nil, errs.ErrNotFound
		}
		return "", nil, err
	}

	if !utils.CheckPasswordHash(password, user.Password) {
		return "", nil, errs.ErrInvalidPassword
	}

	token, err := utils.GenerateToken(user.ID, user.FullName)
	if err != nil {
		return "", nil, errs.ErrGenerateToken
	}
	return token, user, nil
}
