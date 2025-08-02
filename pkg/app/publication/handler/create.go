package handler

import (
	"Look_your_pet/internal/api"
	"Look_your_pet/pkg/app/publication/domain"
	userDomain "Look_your_pet/pkg/app/user/domain"
	"encoding/json"
	"net/http"

	"gopkg.in/validator.v2"
)

func (h PublicationHandler) CreatePublicationHandler(w http.ResponseWriter, r *http.Request) {
	var publication domain.CreatePublicationModel

	body := r.Body
	defer body.Close()

	decoder := json.NewDecoder(body)
	decoder.DisallowUnknownFields()
	err := decoder.Decode(&publication)

	if err != nil {
		api.Error(err, http.StatusBadRequest).Send(w)
		return
	}

	if err := validator.Validate(publication); err != nil {
		api.Error(err, http.StatusBadRequest).Send(w)
		return
	}

	user_any := r.Context().Value("user")
	user := user_any.(*userDomain.User)

	err = h.PublicationService.CreatePublicationService(publication, user.ID)

	if err != nil {
		ManageError(err, w)
		return
	}

	api.Success(http.StatusCreated).Send(w)
}
