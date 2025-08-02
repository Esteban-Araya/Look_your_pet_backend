package postgres_test

import (
	"Look_your_pet/pkg/app/user/domain"
	Storage "Look_your_pet/pkg/app/user/storage/postgres"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/lib/pq"

	"github.com/stretchr/testify/assert"
)

func TestCreate(t *testing.T) {
	testCases := []struct {
		Name      string
		setUp     func(MockDB sqlmock.Sqlmock) domain.CreateUserModel
		assertion func(err error, subTest *testing.T)
	}{
		{
			Name: "Success",
			setUp: func(MockDB sqlmock.Sqlmock) domain.CreateUserModel {
				u := domain.CreateUserModel{
					Email:              "test",
					Password:           "test",
					EncryptedCode:      "abcde",
					Username:           "test",
					PasswordValidation: "test",
				}
				u.CreatedAt = time.Now().UTC()

				MockDB.ExpectExec(`insert into users \(username, email, password, encrypted_code, created_at\) values \(\$1,\$2,\$3,\$4,\$5\)`).
					WithArgs(u.Username, u.Email, u.Password, u.EncryptedCode, u.CreatedAt).
					WillReturnResult(sqlmock.NewResult(1, 1))

				return u
			},
			assertion: func(err error, subTest *testing.T) {
				assert.Nil(subTest, err)
			},
		},
		{
			Name: "Email already exist",
			setUp: func(MockDB sqlmock.Sqlmock) domain.CreateUserModel {
				u := domain.CreateUserModel{
					Email:              "test",
					Password:           "test",
					EncryptedCode:      "abcde",
					Username:           "test",
					PasswordValidation: "test",
				}
				u.CreatedAt = time.Now().UTC()
				pgErr := &pq.Error{
					Code:    "23505",
					Message: "duplicate key value violates unique constraint",
				}

				var err error = pgErr
				MockDB.ExpectExec(`insert into users \(username, email, password, encrypted_code, created_at\) values \(\$1,\$2,\$3,\$4,\$5\)`).
					WithArgs(u.Username, u.Email, u.Password, u.EncryptedCode, u.CreatedAt).
					WillReturnError(err)

				return u
			},
			assertion: func(err error, subTest *testing.T) {
				assert.Equal(subTest, domain.EmailAlreadyExistError, err)
			},
		},
	}

	db, mockDB, err := sqlmock.New()
	if err != nil {
		t.Fatalf("an error '%s' was not expected when opening a stub database connection", err)
	}
	defer db.Close()

	storage := Storage.UserStorage{DB: db}

	for _, test := range testCases {
		t.Run(test.Name, func(subTest *testing.T) {

			u := test.setUp(mockDB)

			err := storage.Create(u)
			test.assertion(err, subTest)

		})
	}
}
