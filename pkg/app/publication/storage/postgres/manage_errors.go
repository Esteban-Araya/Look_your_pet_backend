package postgres

import (
	"Look_your_pet/pkg/app/user/domain"
	"errors"

	"github.com/lib/pq"
)

func ManageError(err error) error {

	var pgErr *pq.Error
	if errors.As(err, &pgErr) {
		switch pgErr.Code {
		case "23505":
			return domain.EmailAlreadyExistError
		default:
			return domain.DatabaseError
		}
	}

	return domain.DatabaseError
}
