package postgres_test

import (
	"testing"

	"Look_your_pet/pkg/app/user/domain"
	Storage "Look_your_pet/pkg/app/user/storage/postgres"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/lib/pq"
	"github.com/stretchr/testify/assert"
)

func TestUserUpdateName(t *testing.T) {
	testCases := []struct {
		Name      string
		setUp     func(MockDB sqlmock.Sqlmock)
		assertion func(err error, subTest *testing.T)
	}{
		{
			Name: "Success - Username Updated",
			setUp: func(MockDB sqlmock.Sqlmock) {

				MockDB.ExpectExec(`update users set username=\$1 where id=\$2`).
					WithArgs("new_username", 123).
					WillReturnResult(sqlmock.NewResult(1, 1))
			},
			assertion: func(err error, subTest *testing.T) {
				assert.Nil(subTest, err, "Expected no error but got one")
			},
		},
		{
			Name: "Error - Database Failure",
			setUp: func(MockDB sqlmock.Sqlmock) {
				pgErr := &pq.Error{
					Code:    "generic",
					Message: "database generic error",
				}

				MockDB.ExpectExec(`update users set username=\$1 where id=\$2`).
					WithArgs("new_username", 123).
					WillReturnError(pgErr)
			},
			assertion: func(err error, subTest *testing.T) {
				assert.Equal(subTest, domain.DatabaseError, err, "Expected DatabaseError but got a different error")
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

			err := storage.UserUpdateName(domain.UserUpdateName{Username: "new_username"}, 123)

			test.assertion(err, subTest)
		})
	}
}
