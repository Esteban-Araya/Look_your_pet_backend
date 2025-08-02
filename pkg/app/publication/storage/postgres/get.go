package postgres

import "Look_your_pet/pkg/app/publication/domain"

func (s PublicationStorage) GetPublicationById(id_publication int) (*domain.GetPublication, error) {

	rows, err := s.DB.Query("select id, user_id, content, created_at from publication where id=$1", id_publication)

	if err != nil {
		return nil, ManageError(err)
	}
	var publication domain.GetPublication
	for rows.Next() {
		if err := rows.Scan(&publication.ID, &publication.UserID, &publication.Content, &publication.CreatedAt); err != nil {
			return nil, ManageError(err)
		}
	}
	return &publication, nil
}

func (s PublicationStorage) GetAllPublication() (*[]domain.GetPublication, error) {

	rows, err := s.DB.Query("select id, user_id, content, created_at from publication")
	if err != nil {
		return nil, ManageError(err)
	}
	var publications []domain.GetPublication
	for rows.Next() {
		var publication domain.GetPublication
		if err := rows.Scan(&publication.ID, &publication.UserID, &publication.Content, &publication.CreatedAt); err != nil {
			return nil, ManageError(err)
		}
		publications = append(publications, publication)
	}

	return &publications, nil

}
