package postgres

import (
	"database/sql"
)

type PublicationStorage struct {
	DB *sql.DB
}
