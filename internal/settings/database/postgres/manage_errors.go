package postgres

import (
	"errors"

	"github.com/lib/pq"
)

func ManageError(err error) error {
	var pgErr *pq.Error
	if errors.As(err, &pgErr) {
		switch pgErr.Code {
		case "432":
			return errors.New("sad")
		case "234":
			return errors.New("sad")
		default:
			return errors.New("sad")
		}
	}

	return errors.New("sad")
}
