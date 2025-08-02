package port

import (
	"Look_your_pet/internal/jwt"
	"Look_your_pet/pkg/app/user/domain"
)

type UserServiceInterface interface {
	CreateUserService(u domain.CreateUserModel) (err error)
	LoginUserService(u domain.LoginUserModel) (*jwt.RefreshAndAccessTokens, error)
	UserUpdateNameService(u domain.UserUpdateName, id_user int) error
}

type UserStorageInterface interface {
	Create(u domain.CreateUserModel) error
	GetUserByEmail(email string) (*domain.User, error)
	UserUpdateName(u domain.UserUpdateName, id_user int) error
}
