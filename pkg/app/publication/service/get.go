package service

import "Look_your_pet/pkg/app/publication/domain"

func (s PublicationService) GetPublicationByIdService(id_publication int) (*domain.GetPublication, error) {
	publication, err := s.PublicationStorage.GetPublicationById(id_publication)
	if err != nil {
		return nil, err
	}

	return publication, nil
}

func (s PublicationService) GetAllPublicationService() (*[]domain.GetPublication, error) {
	publication, err := s.PublicationStorage.GetAllPublication()
	if err != nil {
		return nil, err
	}

	return publication, nil
}
