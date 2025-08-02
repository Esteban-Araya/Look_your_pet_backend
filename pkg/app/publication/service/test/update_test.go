package service_test

import (
	"errors"
	"testing"

	mocks "Look_your_pet/mocks/publication"
	"Look_your_pet/pkg/app/publication/domain"
	"Look_your_pet/pkg/app/publication/service"

	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
)

func TestPublicationUpdateService(t *testing.T) {
	testCases := []struct {
		Name      string
		setUp     func(MockPublicationStorage *mocks.MockPublicationStorageInterface) domain.PublicationUpdate
		assertion func(err error, subTest *testing.T)
	}{
		{
			Name: "Success - Publication Updated",
			setUp: func(MockPublicationStorage *mocks.MockPublicationStorageInterface) domain.PublicationUpdate {
				p := domain.PublicationUpdate{
					ID:      1,
					UserID:  123,
					Content: "Updated Content",
				}

				// Expect a successful update in the database
				MockPublicationStorage.EXPECT().PublicationUpdate(p).Return(nil)

				return p
			},
			assertion: func(err error, subTest *testing.T) {
				assert.Nil(subTest, err, "Expected no error but got one")
			},
		},
		{
			Name: "Error - User Not Authorized",
			setUp: func(MockPublicationStorage *mocks.MockPublicationStorageInterface) domain.PublicationUpdate {
				p := domain.PublicationUpdate{
					ID:      1,
					UserID:  999, // Wrong user ID
					Content: "Updated Content",
				}
				// No storage call expected because authorization fails first
				return p
			},
			assertion: func(err error, subTest *testing.T) {
				assert.Equal(subTest, domain.YouHaveNotAccessError, err, "Expected YouHaveNotAccessError but got a different error")
			},
		},
		{
			Name: "Error - Database Failure",
			setUp: func(MockPublicationStorage *mocks.MockPublicationStorageInterface) domain.PublicationUpdate {
				p := domain.PublicationUpdate{
					ID:      1,
					UserID:  123,
					Content: "Updated Content",
				}

				// Simulate a database error
				MockPublicationStorage.EXPECT().PublicationUpdate(p).Return(errors.New("database error"))

				return p
			},
			assertion: func(err error, subTest *testing.T) {
				assert.EqualError(subTest, err, "database error", "Expected a database error")
			},
		},
	}

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockPublicationStorage := mocks.NewMockPublicationStorageInterface(ctrl)
	publicationService := service.PublicationService{
		PublicationStorage: mockPublicationStorage,
	}

	for _, test := range testCases {
		t.Run(test.Name, func(subTest *testing.T) {
			p := test.setUp(mockPublicationStorage)

			// Call the service function
			err := publicationService.PublicationUpdateService(p, 123)

			// Validate assertions
			test.assertion(err, subTest)
		})
	}
}
