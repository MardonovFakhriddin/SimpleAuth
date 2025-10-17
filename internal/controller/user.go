package controller

import (
	"myProjects/internal/errs"
	"myProjects/internal/models"
	"myProjects/internal/service"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

// GetAllUsersHandler godoc
// @Summary      Получить список всех пользователей
// @Description  Возвращает массив всех пользователей из базы данных
// @Tags         users
// @Security     BearerAuth
// @Produce      json
// @Success      200  {array}   models.User
// @Failure      500  {object}  map[string]string
// @Router       /users [get]
func GetAllUsersHandler(c *gin.Context) {
	users, err := service.GetAllUsers()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, users)
}

// GetUserByIDHandler godoc
// @Summary      Получить пользователя по ID
// @Description  Возвращает информацию о пользователе по указанному ID
// @Tags         users
// @Security     BearerAuth
// @Produce      json
// @Param        id   path      int  true  "ID пользователя"
// @Success      200  {object}  models.User
// @Failure      400  {object}  map[string]string
// @Failure      404  {object}  map[string]string
// @Router       /users/{id} [get]
func GetUserByIDHandler(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil || id <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": errs.ErrIncorrectID.Error()})
		return
	}

	user, err := service.GetUserByID(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, user)
}

// CreateUserHandler godoc
// @Summary      Регистрация
// @Description  Добавляет нового пользователя в базу данных
// @Tags         auth
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        input  body      models.User  true  "Данные нового пользователя"
// @Success      201  {object}  map[string]interface{}
// @Failure      400  {object}  map[string]string
// @Router       /users [post]
func CreateUserHandler(c *gin.Context) {
	var user models.User
	if err := c.ShouldBindJSON(&user); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	id, err := service.CreateUser(&user)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, gin.H{
		"message": "Пользователь успешно создан",
		"id":      id,
	})
}

// UpdateUserHandler godoc
// @Summary      Обновить пользователя
// @Description  Обновляет данные существующего пользователя
// @Tags         users
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        input  body      models.UserUpdate  true  "Обновлённые данные пользователя"
// @Success      200  {object}  map[string]string
// @Failure      400  {object}  map[string]string
// @Router       /users [put]
func UpdateUserHandler(c *gin.Context) {
	var user models.UserUpdate
	if err := c.ShouldBindJSON(&user); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Некорректное тело запроса"})
		return
	}

	if err := service.UpdateUser(&user); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"Message": "Пользователь успешно обновлен"})
}

// DeleteUserHandler godoc
// @Summary      Удалить пользователя
// @Description  Удаляет пользователя по ID
// @Tags         users
// @Security     BearerAuth
// @Produce      json
// @Param        id   path      int  true  "ID пользователя"
// @Success      200  {object}  map[string]string
// @Failure      400  {object}  map[string]string
// @Failure      500  {object}  map[string]string
// @Router       /users/{id} [delete]
func DeleteUserHandler(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil || id <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": errs.ErrIncorrectID.Error()})
		return
	}
	if err := service.DeleteUser(id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"Message": "Пользователь удален успешно"})
}
