package postgres

import (
	"context"

	"github.com/jmoiron/sqlx"

	"github.com/rthomazel/mcp/pkg/pgdb"
)

// withTx runs fn in a read committed transaction. Writers that need a
// consistent ledger take the instrument row lock before reading it.
func (s *Store) withTx(ctx context.Context, fn func(tx *sqlx.Tx) error) error {
	return pgdb.WithTx(ctx, s.db, fn)
}
