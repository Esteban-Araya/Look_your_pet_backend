package service

import (
	"Look_your_pet/internal/encryption"
	"Look_your_pet/pkg/app/user/domain"
	"math/rand"

	"time"
)

var letter = []rune("abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789")

func randomString(size int) string {

	b := make([]rune, size)
	for i := range b {
		b[i] = letter[rand.Intn(len(letter))]
	}
	return string(b)

}

func (s UserService) CreateUserService(u domain.CreateUserModel) (err error) {

	if u.Password != u.PasswordValidation {
		return domain.DiferentPasswordError
	}
	password_encrypted, err := encryption.Encrypt([]byte(u.Password))

	if err != nil {
		return err
	}

	code := randomString(5)
	encrypted_code, err := encryption.Encrypt([]byte(code))

	if err != nil {
		return err
	}

	u.Password = password_encrypted
	u.EncryptedCode = encrypted_code
	u.CreatedAt = time.Now().UTC()

	err = s.UserStorage.Create(u)

	return err
}
