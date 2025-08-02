package handler

import (
	"Look_your_pet/internal/api"
	"Look_your_pet/pkg/app/user/domain"
	"encoding/json"
	"fmt"
	"net/http"

	"gopkg.in/validator.v2"
)

func (h UserHandler) UserUpdateHandler(w http.ResponseWriter, r *http.Request) {
	var userUpdate domain.UserUpdateName

	body := r.Body
	defer body.Close()

	decoder := json.NewDecoder(body)
	decoder.DisallowUnknownFields()
	err := decoder.Decode(&userUpdate)

	if err != nil {
		api.Error(err, http.StatusBadRequest).Send(w)
		return
	}

	if err := validator.Validate(userUpdate); err != nil {
		api.Error(err, http.StatusBadRequest).Send(w)
		return
	}
	user_any := r.Context().Value("user")
	fmt.Println(user_any)
	user := user_any.(*domain.User)
	err = h.UserService.UserUpdateNameService(userUpdate, user.ID)

	if err != nil {
		ManageError(err, w)
		return
	}

	api.Success(http.StatusCreated).Send(w)
}
