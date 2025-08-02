package domain

import (
	"time"
)

type CreateUserModel struct {
	Username           string    `json:"username" validate:"min=4"`
	Email              string    `json:"email" validate:"regexp=^[a-z0-9_]+[@]+[a-z]+[.]+[a-z]+$"`
	Password           string    `json:"password" validate:"min=5"`
	PasswordValidation string    `json:"password_validation" validate:"min=5"`
	CreatedAt          time.Time `json:"-"`
	EncryptedCode      string    `json:"-"`
}

type LoginUserModel struct {
	Email    string `json:"email" validate:"regexp=^[a-z0-9_]+[@]+[a-z]+[.]+[a-z]+$"`
	Password string `json:"password" validate:"nonzero"`
}

type User struct {
	ID            int    `json:"id"`
	Username      string `json:"username"`
	Email         string `json:"email"`
	EncryptedCode string `json:"-"`
	Password      string `json:"-"`
}

type UserUpdateName struct {
	Username string `json:"username" validate:"min=4"`
}
