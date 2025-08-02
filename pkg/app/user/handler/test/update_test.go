package handler_test

import (
	mocks "Look_your_pet/mocks/user"
	"Look_your_pet/pkg/app/user/domain"
	"Look_your_pet/pkg/app/user/handler"
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
)

func TestUserUpdateHandler(t *testing.T) {
	testCases := []struct {
		Name      string
		setUp     func(MockUserService *mocks.MockUserServiceInterface) (*httptest.ResponseRecorder, *http.Request)
		assertion func(w *httptest.ResponseRecorder, subTest *testing.T)
	}{
		{
			Name: "Success - Valid Request",
			setUp: func(MockUserService *mocks.MockUserServiceInterface) (*httptest.ResponseRecorder, *http.Request) {
				reqBody := `{
					"username": "New Name"
				}`

				r, err := http.NewRequest(http.MethodPut, "/user/update/",
					bytes.NewBuffer([]byte(reqBody)))
				if err != nil {
					t.Fatal("unexpected error creating request ", err.Error())
				}
				r.Header.Set("Content-Type", "application/json")

				// Simulate authenticated user in context
				user := &domain.User{ID: 123}
				ctx := context.WithValue(r.Context(), "user", user)
				r = r.WithContext(ctx)

				w := httptest.NewRecorder()

				MockUserService.EXPECT().UserUpdateNameService(gomock.Any(), user.ID).Return(nil)

				return w, r
			},
			assertion: func(w *httptest.ResponseRecorder, subTest *testing.T) {
				assert.Equal(subTest, http.StatusCreated, w.Code)
			},
		},
		{
			Name: "Invalid JSON",
			setUp: func(MockUserService *mocks.MockUserServiceInterface) (*httptest.ResponseRecorder, *http.Request) {
				reqBody := `{"username": "New Name"` // Malformed JSON

				r, err := http.NewRequest(http.MethodPut, "/user/update/",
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
			Name: "Validation Error - Empty Name",
			setUp: func(MockUserService *mocks.MockUserServiceInterface) (*httptest.ResponseRecorder, *http.Request) {
				reqBody := `{"username": ""}`

				r, err := http.NewRequest(http.MethodPut, "/user/update/",
					bytes.NewBuffer([]byte(reqBody)))
				if err != nil {
					t.Fatal("unexpected error creating request ", err.Error())
				}
				r.Header.Set("Content-Type", "application/json")

				// Simulate authenticated user in context
				user := &domain.User{ID: 123}
				ctx := context.WithValue(r.Context(), "user", user)
				r = r.WithContext(ctx)

				w := httptest.NewRecorder()

				return w, r
			},
			assertion: func(w *httptest.ResponseRecorder, subTest *testing.T) {
				assert.Equal(subTest, http.StatusBadRequest, w.Code)
			},
		},
		{
			Name: "Missing User in Context",
			setUp: func(MockUserService *mocks.MockUserServiceInterface) (*httptest.ResponseRecorder, *http.Request) {
				reqBody := `{"username": "New Name"}`

				r, err := http.NewRequest(http.MethodPut, "/user/update/",
					bytes.NewBuffer([]byte(reqBody)))
				if err != nil {
					t.Fatal("unexpected error creating request ", err.Error())
				}
				r.Header.Set("Content-Type", "application/json")

				// No user in context
				w := httptest.NewRecorder()

				return w, r
			},
			assertion: func(w *httptest.ResponseRecorder, subTest *testing.T) {
				assert.Equal(subTest, http.StatusInternalServerError, w.Code)
			},
		},
		{
			Name: "Internal Server Error - Database Failure",
			setUp: func(MockUserService *mocks.MockUserServiceInterface) (*httptest.ResponseRecorder, *http.Request) {
				reqBody := `{
					"username": "New Name"
				}`

				r, err := http.NewRequest(http.MethodPut, "/user/update/",
					bytes.NewBuffer([]byte(reqBody)))
				if err != nil {
					t.Fatal("unexpected error creating request ", err.Error())
				}
				r.Header.Set("Content-Type", "application/json")

				// Simulate authenticated user in context
				user := &domain.User{ID: 123}
				ctx := context.WithValue(r.Context(), "user", user)
				r = r.WithContext(ctx)

				w := httptest.NewRecorder()

				MockUserService.EXPECT().UserUpdateNameService(gomock.Any(), user.ID).Return(domain.DatabaseError)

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
			handler.UserUpdateHandler(w, r)
			test.assertion(w, subTest)
		})
	}
}
