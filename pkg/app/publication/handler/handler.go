package handler

import (
	"Look_your_pet/pkg/app/publication/port"
)

type PublicationHandler struct {
	PublicationService port.PublicationServiceInterface
}
