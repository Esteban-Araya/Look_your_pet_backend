package service

import (
	"Look_your_pet/pkg/app/publication/domain"
)

func (s PublicationService) PublicationUpdateService(p domain.PublicationUpdate, id_Publication int) error {

	if p.UserID != id_Publication {
		return domain.YouHaveNotAccessError
	}

	err := s.PublicationStorage.PublicationUpdate(p)

	if err != nil {
		return err
	}

	return nil
}
