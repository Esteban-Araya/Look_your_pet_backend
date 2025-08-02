package postgres

import (
	"Look_your_pet/pkg/app/user/domain"
)

func (s UserStorage) UserUpdateName(u domain.UserUpdateName, id_user int) error {

	_, err := s.DB.Exec("update users set username=$1 where id=$2",
		u.Username, id_user)

	if err != nil {
		return ManageError(err)
	}

	return nil
}
