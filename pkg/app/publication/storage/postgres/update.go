package postgres

import (
	"Look_your_pet/pkg/app/publication/domain"
)

func (s PublicationStorage) PublicationUpdate(p domain.PublicationUpdate) error {

	_, err := s.DB.Exec("update publication set content=$1 where id=$2",
		p.Content, p.ID)

	if err != nil {
		return ManageError(err)
	}

	return nil
}
