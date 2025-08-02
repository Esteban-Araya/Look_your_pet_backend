package port

import (
	"Look_your_pet/pkg/app/publication/domain"
)

type PublicationServiceInterface interface {
	CreatePublicationService(p domain.CreatePublicationModel, user_id int) (err error)
	GetPublicationByIdService(id_publication int) (*domain.GetPublication, error)
	GetAllPublicationService() (*[]domain.GetPublication, error)
	PublicationUpdateService(p domain.PublicationUpdate, user_id int) error
}

type PublicationStorageInterface interface {
	Create(p domain.CreatePublicationModel) error
	GetPublicationById(id_publication int) (*domain.GetPublication, error)
	GetAllPublication() (*[]domain.GetPublication, error)
	PublicationUpdate(p domain.PublicationUpdate) error
}
