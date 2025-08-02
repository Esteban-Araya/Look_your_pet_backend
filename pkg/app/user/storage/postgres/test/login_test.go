package postgres_test

import (
	"Look_your_pet/pkg/app/user/domain"
	Storage "Look_your_pet/pkg/app/user/storage/postgres"
	"database/sql"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/assert"
)

func TestGetUserByEmail(t *testing.T) {
	testCases := []struct {
		Name      string
		setUp     func(MockDB sqlmock.Sqlmock)
		assertion func(result *domain.User, err error, subTest *testing.T)
	}{
		{
			Name: "Success - User Found",
			setUp: func(MockDB sqlmock.Sqlmock) {

				email := "test@gmail.com"
				expectedUser := domain.User{
					ID:            1,
					Email:         email,
					EncryptedCode: "mock_encrypted_code",
					Password:      "mock_hashed_password",
				}

				rows := sqlmock.NewRows([]string{"id", "email", "encrypted_code", "password"}).
					AddRow(expectedUser.ID, expectedUser.Email, expectedUser.EncryptedCode, expectedUser.Password)

				MockDB.ExpectQuery(`select id, email, encrypted_code, password from users where email=\$1`).
					WithArgs(email).
					WillReturnRows(rows)
			},
			assertion: func(result *domain.User, err error, subTest *testing.T) {
				assert.Nil(subTest, err, "Expected no error but got one")
				assert.NotNil(subTest, result, "Expected a valid user but got nil")
			},
		},
		{
			Name: "Error - User Not Found",
			setUp: func(MockDB sqlmock.Sqlmock) {

				email := "test@gmail.com"

				// Step 3: Mock query result
				rows := sqlmock.NewRows([]string{"id", "email", "encrypted_code", "password"})

				MockDB.ExpectQuery(`select id, email, encrypted_code, password from users where email=\$1`).
					WithArgs(email).
					WillReturnRows(rows)
			},
			assertion: func(result *domain.User, err error, subTest *testing.T) {
				assert.Nil(subTest, result, "Expected nil user but got a result")
				assert.Equal(subTest, domain.EmailOrPasswordIsWrong, err, "Expected EmailOrPasswordIsWrong error")
			},
		},
		{
			Name: "Error - Database Query Failure",
			setUp: func(MockDB sqlmock.Sqlmock) {
				email := "test@gmail.com"

				MockDB.ExpectQuery(`select id, email, encrypted_code, password from users where email=\$1`).
					WithArgs(email).
					WillReturnError(sql.ErrConnDone)
			},
			assertion: func(result *domain.User, err error, subTest *testing.T) {
				assert.Nil(subTest, result, "Expected nil user but got a result")
				assert.Equal(subTest, err, domain.DatabaseError, "Expected DatabaseError error")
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
			test.setUp(mockDB)

			result, err := storage.GetUserByEmail("test@gmail.com")

			test.assertion(result, err, subTest)
		})
	}
}
