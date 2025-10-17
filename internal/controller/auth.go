package controller

import (
	"errors"
	"myProjects/internal/errs"
	"myProjects/internal/service"
	"net/http"

	"github.com/gin-gonic/gin"
)

type authenticateRequest struct {
	FullName string `json:"full_name" binding:"required"`
	Password string `json:"password" binding:"required"`
}

// AuthenticateHandler godoc
// @Summary      Вход
// @Description  Проверяет учетные данные пользователя и возвращает JWT-токен при успешной аутентификации
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        input  body      authenticateRequest  true  "Данные для входа"
// @Success      200  {object}  map[string]interface{}  "Возвращает токен и данные пользователя"
// @Failure      400  {object}  map[string]string  "Неверные данные или пользователь не найден"
// @Failure      500  {object}  map[string]string  "Внутренняя ошибка сервера"
// @Router       /auth/sign-in [post]
func AuthenticateHandler(ctx *gin.Context) {
	const op = "authenticateHandler"

	var req authenticateRequest

	err := ctx.ShouldBindJSON(&req)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "failed to read sent data"})
		return
	}

	token, user, err := service.AuthenticateUser(req.FullName, req.Password)
	if err != nil {
		switch {
		case errors.Is(err, errs.ErrNotFound):
			ctx.JSON(http.StatusBadRequest, gin.H{"error": "user not found"})
		case errors.Is(err, errs.ErrInvalidPassword):
			ctx.JSON(http.StatusBadRequest, gin.H{"error": "incorrect password was entered"})
		default:
			ctx.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		}
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"user": user, "token": token})
}
