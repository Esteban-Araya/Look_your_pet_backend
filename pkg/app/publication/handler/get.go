package handler

import (
	"Look_your_pet/internal/api"
	"log"
	"net/http"
	"strconv"

	"github.com/go-chi/chi"
)

func (s PublicationHandler) GetPublicationByIdHandler(w http.ResponseWriter, r *http.Request) {

	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil {
		log.Fatal(err.Error())
	}

	publication, err := s.PublicationService.GetPublicationByIdService(id)
	if err != nil {
		ManageError(err, w)
		return
	}

	api.Success(http.StatusOK, publication).Send(w)
}
