package publication

import (
	"Look_your_pet/internal/jwt"
	JwtStorage "Look_your_pet/internal/jwt/storage/postgres"

	Handler "Look_your_pet/pkg/app/publication/handler"
	Service "Look_your_pet/pkg/app/publication/service"
	Storage "Look_your_pet/pkg/app/publication/storage/postgres"
	"net/http"

	"database/sql"

	"github.com/go-chi/chi"
)

func PublicationRout(db *sql.DB, rout *chi.Mux) {
	jwtStorages := JwtStorage.JwtStorage{DB: db}

	jwtService := jwt.JwtService{JwtStorage: jwtStorages}

	JwtMiddleware := jwt.JwtMiddleware{JwtService: jwtService}

	publicationStorage := Storage.PublicationStorage{DB: db}

	publicationService := Service.PublicationService{PublicationStorage: publicationStorage}

	publicationHandler := Handler.PublicationHandler{PublicationService: publicationService}

	rout.Post("/publication", JwtMiddleware.MiddlewareIsAccessTokenValid(http.HandlerFunc(publicationHandler.CreatePublicationHandler)))
	rout.Put("/publication", JwtMiddleware.MiddlewareIsAccessTokenValid(http.HandlerFunc(publicationHandler.PublicationUpdateHandler)))
	rout.Get("/publication/{id}", JwtMiddleware.MiddlewareIsAccessTokenValid(http.HandlerFunc(publicationHandler.GetPublicationByIdHandler)))
	rout.Get("/publication", http.HandlerFunc(publicationHandler.GetAllPublicationHandler))
}
