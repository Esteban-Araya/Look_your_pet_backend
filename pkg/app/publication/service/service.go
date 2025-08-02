package service

import (
	"Look_your_pet/pkg/app/publication/port"
)

type PublicationService struct {
	PublicationStorage port.PublicationStorageInterface
}
