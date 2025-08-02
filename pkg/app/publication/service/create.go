package service

import (
	"Look_your_pet/pkg/app/publication/domain"

	"time"
)

func (s PublicationService) CreatePublicationService(p domain.CreatePublicationModel, user_id int) (err error) {

	p.CreatedAt = time.Now().UTC()
	p.UserID = user_id
	err = s.PublicationStorage.Create(p)

	return err
}
