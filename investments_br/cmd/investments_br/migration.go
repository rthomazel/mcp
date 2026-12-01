package main

import (
	"github.com/rthomazel/mcp/investments_br/db"
	"github.com/rthomazel/mcp/investments_br/internal/storage/postgres"
	"github.com/rthomazel/mcp/pkg/pgdb"
)

// migrate applies pending up migrations over the store's own connection.
func migrate(store *postgres.Store) error {
	return pgdb.Migrate(store.DB(), db.Migrations, "migrations")
}
