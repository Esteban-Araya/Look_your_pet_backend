package rout

import (
	"Look_your_pet/internal/jwt"
	"Look_your_pet/pkg/app/publication"
	"Look_your_pet/pkg/app/user"
	"database/sql"
	"net/http"

	"github.com/go-chi/chi"
)

func StartListener(s *http.Server, db *sql.DB, r *chi.Mux) error {
	jwt.JwtRout(db, r)
	user.UserRout(db, r)
	publication.PublicationRout(db, r)
	return s.ListenAndServe()
}
