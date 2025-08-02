package storage

import (
	"database/sql"
)

type RowInterface interface {
	Scan(dest ...any) error
	Next() bool
}

type DBinterface interface {
	Exec(query string, args ...interface{}) (sql.Result, error)
	Query(query string, args ...any) (*sql.Rows, error)
}
