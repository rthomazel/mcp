package postgres

import (
	"database/sql"

	"github.com/jmoiron/sqlx"

	"github.com/rthomazel/mcp/investments_br/internal/domain"
	"github.com/rthomazel/mcp/pkg/pgdb"
)

var (
	_ domain.InstrumentStore = (*Store)(nil)
	_ domain.LedgerStore     = (*Store)(nil)
)

// Store implements the domain store interfaces and holds what they share: the
// connection. Its methods are spread across files by concern.
type Store struct {
	db *sqlx.DB
}

// Open connects to the database and returns the store and a cleanup function.
func Open(dsn string) (*Store, func() error, error) {
	handle, err := pgdb.Open(dsn)
	if err != nil {
		return nil, nil, err
	}

	return &Store{db: handle}, handle.Close, nil
}

// DB returns the underlying handle, used by the migration runner.
func (s *Store) DB() *sql.DB {
	return s.db.DB
}
