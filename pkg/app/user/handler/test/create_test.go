package handler_test

import (
	mocks "Look_your_pet/mocks/user"
	"Look_your_pet/pkg/app/user/domain"
	"Look_your_pet/pkg/app/user/handler"
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
)

func TestCreateUserHandler(t *testing.T) {
	testCases := []struct {
		Name      string
		setUp     func(MockUserService *mocks.MockUserServiceInterface) (*httptest.ResponseRecorder, *http.Request)
		assertion func(w *httptest.ResponseRecorder, subTest *testing.T)
	}{
		{
			Name: "Success",
			setUp: func(MockUserService *mocks.MockUserServiceInterface) (*httptest.ResponseRecorder, *http.Request) {

				reqBody := `{
					"username": "steve",
					"email": "steve@gmail.com",
					"password": "clave123",
					"password_validation": "clave123"
				}
				`
				r, err := http.NewRequest(http.MethodPost, "user/",
					bytes.NewBuffer([]byte(reqBody)))

				if err != nil {
					t.Fatal("unexpected error creating request ", err.Error())
				}

				r.Header.Set("Content-Type", "application/json")

				w := httptest.NewRecorder()

				MockUserService.EXPECT().CreateUserService(gomock.Any()).Return(nil)
				return w, r
			},
			assertion: func(w *httptest.ResponseRecorder, subTest *testing.T) {
				assert.Equal(subTest, 201, w.Code)
			},
		},
		{
			Name: "Different password",
			setUp: func(MockUserService *mocks.MockUserServiceInterface) (*httptest.ResponseRecorder, *http.Request) {

				reqBody := `{
					"username": "steve",
					"email": "steve@gmail.com",
					"password": "clave123",
					"password_validation": "other password"
				}`

				r, err := http.NewRequest(http.MethodPost, "user/",
					bytes.NewBuffer([]byte(reqBody)))

				if err != nil {
					t.Fatal("unexpected error creating request ", err.Error())
				}

				r.Header.Set("Content-Type", "application/json")

				w := httptest.NewRecorder()

				MockUserService.EXPECT().CreateUserService(gomock.Any()).Return(domain.DiferentPasswordError)
				return w, r
			},
			assertion: func(w *httptest.ResponseRecorder, subTest *testing.T) {
				assert.Equal(subTest, 400, w.Code)
				assert.Equal(subTest, "{\"error\":{\"code\":\"password_diferents\",\"message\":\"the passwords are diferents\"}}\n", w.Body.String())
			},
		},
		{
			Name: "Invalid JSON",
			setUp: func(MockUserService *mocks.MockUserServiceInterface) (*httptest.ResponseRecorder, *http.Request) {
				reqBody := `{"username": "steve", "email": "steve@gmail.com", "password": "clave123"` // Malformed JSON

				r, err := http.NewRequest(http.MethodPost, "/user/",
					bytes.NewBuffer([]byte(reqBody)))

				if err != nil {
					t.Fatal("unexpected error creating request ", err.Error())
				}

				r.Header.Set("Content-Type", "application/json")

				w := httptest.NewRecorder()
				return w, r
			},
			assertion: func(w *httptest.ResponseRecorder, subTest *testing.T) {
				assert.Equal(subTest, http.StatusBadRequest, w.Code)
			},
		},
		{
			Name: "Email already exists",
			setUp: func(MockUserService *mocks.MockUserServiceInterface) (*httptest.ResponseRecorder, *http.Request) {
				reqBody := `{
					"username": "steve",
					"email": "existingemail@gmail.com",
					"password": "clave123",
					"password_validation": "clave123"
				}`

				r, err := http.NewRequest(http.MethodPost, "/user/",
					bytes.NewBuffer([]byte(reqBody)))

				if err != nil {
					t.Fatal("unexpected error creating request ", err.Error())
				}

				r.Header.Set("Content-Type", "application/json")

				w := httptest.NewRecorder()

				MockUserService.EXPECT().CreateUserService(gomock.Any()).Return(domain.EmailAlreadyExistError)
				return w, r
			},
			assertion: func(w *httptest.ResponseRecorder, subTest *testing.T) {
				assert.Equal(subTest, http.StatusBadRequest, w.Code)
			},
		},
		{
			Name: "Database error",
			setUp: func(MockUserService *mocks.MockUserServiceInterface) (*httptest.ResponseRecorder, *http.Request) {
				reqBody := `{
					"username": "steve",
					"email": "steve@gmail.com",
					"password": "clave123",
					"password_validation": "clave123"
				}`

				r, err := http.NewRequest(http.MethodPost, "/user/",
					bytes.NewBuffer([]byte(reqBody)))

				if err != nil {
					t.Fatal("unexpected error creating request ", err.Error())
				}

				r.Header.Set("Content-Type", "application/json")

				w := httptest.NewRecorder()

				MockUserService.EXPECT().CreateUserService(gomock.Any()).Return(domain.DatabaseError)
				return w, r
			},
			assertion: func(w *httptest.ResponseRecorder, subTest *testing.T) {
				assert.Equal(subTest, http.StatusInternalServerError, w.Code)
			},
		},
	}

	ctrl := gomock.NewController(t)
	mockUserService := mocks.NewMockUserServiceInterface(ctrl)
	handler := handler.UserHandler{
		UserService: mockUserService,
	}

	for _, test := range testCases {
		t.Run(test.Name, func(subTest *testing.T) {

			w, r := test.setUp(mockUserService)

			handler.CreateUserHandler(w, r)
			test.assertion(w, subTest)

		})
	}
}
