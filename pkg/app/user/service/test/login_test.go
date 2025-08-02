package service_test

import (
	"Look_your_pet/internal/encryption"
	"Look_your_pet/internal/jwt"
	"Look_your_pet/internal/settings"
	mocks "Look_your_pet/mocks/user"
	"Look_your_pet/pkg/app/user/domain"
	"Look_your_pet/pkg/app/user/service"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
)

func TestLoginUserService(t *testing.T) {
	testCases := []struct {
		Name      string
		setUp     func(MockUserStorage *mocks.MockUserStorageInterface)
		assertion func(tokens *jwt.RefreshAndAccessTokens, err error, subTest *testing.T)
	}{
		{
			Name: "Success - Valid Credentials",
			setUp: func(MockUserStorage *mocks.MockUserStorageInterface) {

				encrypted_password, err := encryption.Encrypt([]byte("password123"))

				if err != nil {
					t.Fatal("unexpected error creating request ", err.Error())
				}

				mockUser := domain.User{
					ID:       1,
					Email:    "test@gmail.com",
					Password: encrypted_password,
				}

				MockUserStorage.EXPECT().GetUserByEmail("test@gmail.com").Return(&mockUser, nil)
			},
			assertion: func(tokens *jwt.RefreshAndAccessTokens, err error, subTest *testing.T) {
				assert.Nil(subTest, err)
				assert.NotNil(subTest, tokens)
				assert.NotNil(subTest, tokens.Access)
				assert.NotNil(subTest, tokens.Refresh)
			},
		},
		{
			Name: "Error - User Not Found",
			setUp: func(MockUserStorage *mocks.MockUserStorageInterface) {
				MockUserStorage.EXPECT().GetUserByEmail("test@gmail.com").Return(nil, errors.New("user not found"))
			},
			assertion: func(tokens *jwt.RefreshAndAccessTokens, err error, subTest *testing.T) {
				assert.Nil(subTest, tokens)
				assert.EqualError(subTest, err, "user not found")
			},
		},
		{
			Name: "Error - Decryption Failure",
			setUp: func(MockUserStorage *mocks.MockUserStorageInterface) {

				mockUser := domain.User{
					ID:       1,
					Email:    "test@gmail.com",
					Password: "password123",
				}

				MockUserStorage.EXPECT().GetUserByEmail("test@gmail.com").Return(&mockUser, nil)
			},
			assertion: func(tokens *jwt.RefreshAndAccessTokens, err error, subTest *testing.T) {
				assert.Nil(subTest, tokens)
				assert.EqualError(subTest, err, "ciphertext too short")
			},
		},
		{
			Name: "Error - Incorrect Password",
			setUp: func(MockUserStorage *mocks.MockUserStorageInterface) {
				encrypted_password, err := encryption.Encrypt([]byte("other_password"))

				if err != nil {
					t.Fatal("unexpected error creating request ", err.Error())
				}

				mockUser := domain.User{
					ID:       1,
					Email:    "test@gmail.com",
					Password: encrypted_password,
				}

				MockUserStorage.EXPECT().GetUserByEmail("test@gmail.com").Return(&mockUser, nil)
			},
			assertion: func(tokens *jwt.RefreshAndAccessTokens, err error, subTest *testing.T) {
				assert.Nil(subTest, tokens)
				assert.Equal(subTest, domain.EmailOrPasswordIsWrong, err)
			},
		},
	}

	// Setup mock controller
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockUserStorage := mocks.NewMockUserStorageInterface(ctrl)

	settings.LoadEnvVariables()
	userService := service.UserService{
		UserStorage: mockUserStorage,
	}

	for _, test := range testCases {
		t.Run(test.Name, func(subTest *testing.T) {
			// Setup mocks
			test.setUp(mockUserStorage)

			// Call the function
			tokens, err := userService.LoginUserService(domain.LoginUserModel{
				Email:    "test@gmail.com",
				Password: "password123",
			})

			// Validate results
			test.assertion(tokens, err, subTest)
		})
	}
}
