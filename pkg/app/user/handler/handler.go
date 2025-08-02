package handler

import (
	"Look_your_pet/pkg/app/user/port"
)

type UserHandler struct {
	UserService port.UserServiceInterface
}
