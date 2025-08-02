package handler

import (
	"Look_your_pet/internal/api"
	"net/http"
)

func (s PublicationHandler) GetAllPublicationHandler(w http.ResponseWriter, r *http.Request) {

	publication, err := s.PublicationService.GetAllPublicationService()
	if err != nil {
		ManageError(err, w)
		return
	}

	api.Success(http.StatusOK, publication).Send(w)
}
