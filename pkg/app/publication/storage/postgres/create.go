package postgres

import (
	"Look_your_pet/pkg/app/publication/domain"
)

func (s PublicationStorage) Create(p domain.CreatePublicationModel) error {

	_, err := s.DB.Exec("insert into publication (user_id, content, latitude, longitude, created_at) values ($1,$2,$3,$4,$5)",
		p.UserID, p.Content, p.Latitude, p.Longitude, p.CreatedAt)

	if err != nil {
		return ManageError(err)
	}

	return nil
}
