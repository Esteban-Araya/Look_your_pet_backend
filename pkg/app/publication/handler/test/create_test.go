package handler_test

import (
	mocks "Look_your_pet/mocks/publication"
	"Look_your_pet/pkg/app/publication/domain"
	"Look_your_pet/pkg/app/publication/handler"
	userDomain "Look_your_pet/pkg/app/user/domain"
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
)

func TestCreatePublicationHandler(t *testing.T) {
	testCases := []struct {
		Name      string
		setUp     func(MockPublicationService *mocks.MockPublicationServiceInterface) (*httptest.ResponseRecorder, *http.Request)
		assertion func(w *httptest.ResponseRecorder, subTest *testing.T)
	}{
		{
			Name: "Success - Publication Created",
			setUp: func(MockPublicationService *mocks.MockPublicationServiceInterface) (*httptest.ResponseRecorder, *http.Request) {
				reqBody := `{
					"content": "contendido",
					"longitude": 54.324,
					"latitude": 123.131
				}`

				r, err := http.NewRequest(http.MethodPost, "/publication/",
					bytes.NewBuffer([]byte(reqBody)))
				if err != nil {
					t.Fatal("unexpected error creating request ", err.Error())
				}
				r.Header.Set("Content-Type", "application/json")

				// Mock user in context
				user := &userDomain.User{ID: 123}
				ctx := context.WithValue(r.Context(), "user", user)
				r = r.WithContext(ctx)

				w := httptest.NewRecorder()

				MockPublicationService.EXPECT().CreatePublicationService(gomock.Any(), user.ID).Return(nil)

				return w, r
			},
			assertion: func(w *httptest.ResponseRecorder, subTest *testing.T) {
				assert.Equal(subTest, http.StatusCreated, w.Code)
			},
		},
		{
			Name: "Error - Invalid JSON",
			setUp: func(MockPublicationService *mocks.MockPublicationServiceInterface) (*httptest.ResponseRecorder, *http.Request) {
				reqBody := `{"title": "Lost Dog", "description":` // Malformed JSON

				r, err := http.NewRequest(http.MethodPost, "/publication/",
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
			Name: "Error - Validation Failure",
			setUp: func(MockPublicationService *mocks.MockPublicationServiceInterface) (*httptest.ResponseRecorder, *http.Request) {
				reqBody := `{"title": ""}` // Missing description

				r, err := http.NewRequest(http.MethodPost, "/publication/",
					bytes.NewBuffer([]byte(reqBody)))
				if err != nil {
					t.Fatal("unexpected error creating request ", err.Error())
				}
				r.Header.Set("Content-Type", "application/json")

				// Mock user in context
				user := &userDomain.User{ID: 123}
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
			Name: "Error - User Not in Context",
			setUp: func(MockPublicationService *mocks.MockPublicationServiceInterface) (*httptest.ResponseRecorder, *http.Request) {
				reqBody := `{
					"title": "Lost Dog",
					"description": "Small brown dog lost near park."
				}`

				r, err := http.NewRequest(http.MethodPost, "/publication/",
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
			Name: "Error - Access Denied (YouHaveNotAccessError)",
			setUp: func(MockPublicationService *mocks.MockPublicationServiceInterface) (*httptest.ResponseRecorder, *http.Request) {
				reqBody := `{
					"title": "Lost Dog",
					"description": "Small brown dog lost near park."
				}`

				r, err := http.NewRequest(http.MethodPost, "/publication/",
					bytes.NewBuffer([]byte(reqBody)))
				if err != nil {
					t.Fatal("unexpected error creating request ", err.Error())
				}
				r.Header.Set("Content-Type", "application/json")

				// Mock user in context
				user := &userDomain.User{ID: 123}
				ctx := context.WithValue(r.Context(), "user", user)
				r = r.WithContext(ctx)

				w := httptest.NewRecorder()

				MockPublicationService.EXPECT().CreatePublicationService(gomock.Any(), user.ID).Return(domain.YouHaveNotAccessError)

				return w, r
			},
			assertion: func(w *httptest.ResponseRecorder, subTest *testing.T) {
				assert.Equal(subTest, http.StatusBadRequest, w.Code)
			},
		},
		{
			Name: "Error - Database Failure",
			setUp: func(MockPublicationService *mocks.MockPublicationServiceInterface) (*httptest.ResponseRecorder, *http.Request) {
				reqBody := `{
					"content": "contendido",
					"longitude": 54.324,
					"latitude": 123.131
				}`

				r, err := http.NewRequest(http.MethodPost, "/publication/",
					bytes.NewBuffer([]byte(reqBody)))
				if err != nil {
					t.Fatal("unexpected error creating request ", err.Error())
				}
				r.Header.Set("Content-Type", "application/json")

				// Mock user in context
				user := &userDomain.User{ID: 124}
				ctx := context.WithValue(r.Context(), "user", user)
				r = r.WithContext(ctx)

				w := httptest.NewRecorder()

				MockPublicationService.EXPECT().CreatePublicationService(gomock.Any(), gomock.Any()).Return(domain.DatabaseError)

				return w, r
			},
			assertion: func(w *httptest.ResponseRecorder, subTest *testing.T) {
				assert.Equal(subTest, http.StatusInternalServerError, w.Code)
			},
		},
	}

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockPublicationService := mocks.NewMockPublicationServiceInterface(ctrl)
	handler := handler.PublicationHandler{
		PublicationService: mockPublicationService,
	}

	for _, test := range testCases {
		t.Run(test.Name, func(subTest *testing.T) {
			w, r := test.setUp(mockPublicationService)
			handler.CreatePublicationHandler(w, r)
			test.assertion(w, subTest)
		})
	}
}
