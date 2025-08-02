package handler

import (
	"Look_your_pet/internal/api"
	appError "Look_your_pet/internal/error"
	"Look_your_pet/pkg/app/publication/domain"
	userDomain "Look_your_pet/pkg/app/user/domain"
	"encoding/json"
	"errors"
	"net/http"

	"gopkg.in/validator.v2"
)

func (h PublicationHandler) PublicationUpdateHandler(w http.ResponseWriter, r *http.Request) {
	var publicationUpdate domain.PublicationUpdate

	body := r.Body
	defer body.Close()

	decoder := json.NewDecoder(body)
	decoder.DisallowUnknownFields()
	err := decoder.Decode(&publicationUpdate)

	if err != nil {
		api.Error(err, http.StatusBadRequest).Send(w)
		return
	}

	if err := validator.Validate(publicationUpdate); err != nil {
		api.Error(err, http.StatusBadRequest).Send(w)
		return
	}
	user_any := r.Context().Value("user")
	user := user_any.(*userDomain.User)

	err = h.PublicationService.PublicationUpdateService(publicationUpdate, user.ID)

	if err != nil {
		app_error := appError.AppError{}
		if errors.As(err, &app_error) {
			switch app_error {
			case domain.YouHaveNotAccessError:
				api.Error(err, http.StatusUnauthorized).Send(w)
			case domain.DatabaseError:
				api.Error(domain.ServerError, http.StatusInternalServerError).Send(w)
			default:
				api.Error(domain.ServerError, http.StatusInternalServerError).Send(w)
			}
			return
		}
		api.Error(domain.ServerError, http.StatusInternalServerError).Send(w)
		return
	}

	api.Success(http.StatusCreated).Send(w)
}
