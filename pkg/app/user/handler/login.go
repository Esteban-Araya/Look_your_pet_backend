package handler

import (
	"Look_your_pet/internal/api"
	"Look_your_pet/pkg/app/user/domain"
	"encoding/json"
	"net/http"

	"gopkg.in/validator.v2"
)

func (h UserHandler) LoginUserHandler(w http.ResponseWriter, r *http.Request) {
	var user domain.LoginUserModel

	body := r.Body
	defer body.Close()

	decoder := json.NewDecoder(body)
	decoder.DisallowUnknownFields()
	err := decoder.Decode(&user)

	if err != nil {
		api.Error(err, http.StatusBadRequest).Send(w)
		return
	}

	if err := validator.Validate(user); err != nil {
		api.Error(err, http.StatusBadRequest).Send(w)
		return
	}

	token, err := h.UserService.LoginUserService(user)
	if err != nil {
		ManageError(err, w)
		return
	}

	api.Success(http.StatusOK, token).Send(w)
}
