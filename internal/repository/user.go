package repository

import (
	"myProjects/internal/db"
	"myProjects/internal/models"
)

func GetAllUsers() ([]models.User, error) {
	var users []models.User

	err := db.GetDBConn().Select(&users, `
	SELECT id, full_name, created_at, updated_at, deleted_at, is_deleted
	FROM users
	WHERE is_deleted = FALSE AND deleted_at IS NULL `)
	return users, err
}

func GetUserByFullName(fullName string) (*models.User, error) {
	var user models.User
	err := db.GetDBConn().Get(&user, `
	SELECT id, full_name, password, created_at, updated_at, deleted_at, is_deleted
	FROM users
	WHERE full_name = $1 AND is_deleted = FALSE and deleted_at IS NULL `, fullName)
	return &user, err
}

func GetUserByID(id int) (models.User, error) {
	var user models.User

	err := db.GetDBConn().Get(&user, `
	SELECT id, full_name, created_at, updated_at,deleted_at, is_deleted
	FROM users
	WHERE id = $1 AND is_deleted = FALSE AND deleted_at IS NULL`, id)
	return user, err
}

func CreateUser(user *models.User) (int, error) {
	var id int

	err := db.GetDBConn().QueryRow(`
	INSERT INTO users (full_name, password)
	VALUES ($1,$2) RETURNING id`,
		user.FullName, user.Password).Scan(&id)
	return id, err
}

func UpdateUser(user *models.UserUpdate) error {
	_, err := db.GetDBConn().Exec(`
	UPDATE users
	SET full_name = $1, password =$2, updated_at = CURRENT_TIMESTAMP
	WHERE id = $3 AND deleted_at IS NULL AND is_deleted = FALSE`,
		user.FullName, user.Password, user.ID)
	return err
}

func DeleteUser(id int) error {
	_, err := db.GetDBConn().Exec(`
	UPDATE users
	SET deleted_at = CURRENT_TIMESTAMP, is_deleted = TRUE 
	WHERE id = $1`, id)
	return err
}
