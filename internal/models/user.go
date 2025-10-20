package models

import "time"

type User struct {
	ID        int        `db:"id" json:"id"`
	FullName  string     `db:"full_name" json:"full_name"`
	Password  string     `db:"password" json:"-"`
	CreatedAt time.Time  `db:"created_at" json:"created_at"`
	UpdatedAt *time.Time `db:"updated_at" json:"updated_at"`
	DeletedAt *time.Time `db:"deleted_at" json:"deleted_at"`
	IsDeleted bool       `db:"is_deleted" json:"is_deleted"`
}

type UserSignIn struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type UserSignUp struct {
	FullName string `json:"full_name"`
	Password string `json:"password"`
}

type UserUpdate struct {
	ID       int    `json:"id"`
	FullName string `json:"full_name"`
	Password string `json:"password"`
}
