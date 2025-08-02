package handler

import (
	"Look_your_pet/internal/api"

	"net/http"
)

func (h UserHandler) GetUser(w http.ResponseWriter, r *http.Request) {
	// var user domain.User
	user := r.Context().Value("user")

	api.Success(http.StatusAccepted, user).Send(w)
}
