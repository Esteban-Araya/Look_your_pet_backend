package handler_test

import (
	"Look_your_pet/internal/jwt"
	mocks "Look_your_pet/mocks/user"
	"Look_your_pet/pkg/app/user/handler"
	"bytes"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
)

func TestLoginUserHandler(t *testing.T) {
	testCases := []struct {
		Name      string
		setUp     func(MockUserService *mocks.MockUserServiceInterface) (*httptest.ResponseRecorder, *http.Request)
		assertion func(w *httptest.ResponseRecorder, subTest *testing.T)
	}{
		{
			Name: "Success - Valid Credentials",
			setUp: func(MockUserService *mocks.MockUserServiceInterface) (*httptest.ResponseRecorder, *http.Request) {
				reqBody := `{
					"email": "steve@gmail.com",
					"password": "clave123"
				}`

				r, err := http.NewRequest(http.MethodPost, "/login/",
					bytes.NewBuffer([]byte(reqBody)))
				if err != nil {
					t.Fatal("unexpected error creating request ", err.Error())
				}

				r.Header.Set("Content-Type", "application/json")
				w := httptest.NewRecorder()

				expectedToken := jwt.RefreshAndAccessTokens{
					Refresh: "refresh_token123",
					Access:  "access_token123",
				}
				MockUserService.EXPECT().LoginUserService(gomock.Any()).Return(&expectedToken, nil)

				return w, r
			},
			assertion: func(w *httptest.ResponseRecorder, subTest *testing.T) {
				assert.Equal(subTest, http.StatusOK, w.Code)
				assert.JSONEq(subTest, "{\"refresh_token\":\"refresh_token123\",\"access_token\":\"access_token123\"}\n", w.Body.String())
			},
		},
		{
			Name: "Invalid JSON",
			setUp: func(MockUserService *mocks.MockUserServiceInterface) (*httptest.ResponseRecorder, *http.Request) {
				reqBody := `{"email": "steve@gmail.com", "password":` // Malformed JSON

				r, err := http.NewRequest(http.MethodPost, "/login/",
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
			Name: "Validation Error - Missing Fields",
			setUp: func(MockUserService *mocks.MockUserServiceInterface) (*httptest.ResponseRecorder, *http.Request) {
				reqBody := `{"email": "steve@gmail.com"}` // Missing password

				r, err := http.NewRequest(http.MethodPost, "/login/",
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
			Name: "Internal Server Error - Service Failure",
			setUp: func(MockUserService *mocks.MockUserServiceInterface) (*httptest.ResponseRecorder, *http.Request) {
				reqBody := `{
					"email": "steve@gmail.com",
					"password": "clave123"
				}`

				r, err := http.NewRequest(http.MethodPost, "/login/",
					bytes.NewBuffer([]byte(reqBody)))
				if err != nil {
					t.Fatal("unexpected error creating request ", err.Error())
				}

				r.Header.Set("Content-Type", "application/json")
				w := httptest.NewRecorder()

				MockUserService.EXPECT().LoginUserService(gomock.Any()).Return(nil, errors.New("database error"))

				return w, r
			},
			assertion: func(w *httptest.ResponseRecorder, subTest *testing.T) {
				assert.Equal(subTest, http.StatusInternalServerError, w.Code)
			},
		},
	}

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockUserService := mocks.NewMockUserServiceInterface(ctrl)
	handler := handler.UserHandler{
		UserService: mockUserService,
	}

	for _, test := range testCases {
		t.Run(test.Name, func(subTest *testing.T) {
			w, r := test.setUp(mockUserService)
			handler.LoginUserHandler(w, r)
			test.assertion(w, subTest)
		})
	}
}
