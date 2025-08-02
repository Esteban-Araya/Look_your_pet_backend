package postgres

import (
	"Look_your_pet/pkg/app/user/domain"
)

func (s UserStorage) Create(u domain.CreateUserModel) error {

	_, err := s.DB.Exec("insert into users (username, email, password, encrypted_code, created_at) values ($1,$2,$3,$4,$5)",
		u.Username, u.Email, u.Password, u.EncryptedCode, u.CreatedAt)

	if err != nil {

		return ManageError(err)
	}

	return nil
}
