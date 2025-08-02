package service

import (
	"Look_your_pet/pkg/app/user/port"
)

type UserService struct {
	UserStorage port.UserStorageInterface
}
