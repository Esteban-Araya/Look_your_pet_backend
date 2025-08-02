package handler

import (
	"Look_your_pet/internal/api"
	appError "Look_your_pet/internal/error"
	"Look_your_pet/pkg/app/user/domain"
	"errors"
	"net/http"
)

func ManageError(err error, w http.ResponseWriter) {

	var app_error appError.AppError

	if errors.As(err, &app_error) {
		switch err {
		case domain.DiferentPasswordError:
			api.Error(err, http.StatusBadRequest).Send(w)
		case domain.EmailAlreadyExistError:
			api.Error(err, http.StatusBadRequest).Send(w)
		case domain.DatabaseError:
			api.Error(domain.ServerError, http.StatusInternalServerError).Send(w)
		default:
			api.Error(domain.ServerError, http.StatusInternalServerError).Send(w)
		}
		return
	}

	api.Error(domain.ServerError, http.StatusInternalServerError).Send(w)
}
