package main

import (
	"github.com/rthomazel/mcp/investments_us/db"
	"github.com/rthomazel/mcp/investments_us/internal/storage/postgres"
	"github.com/rthomazel/mcp/pkg/pgdb"
)

// migrate applies pending up migrations over the store's own connection.
func migrate(stores *postgres.Stores) error {
	return pgdb.Migrate(stores.DB(), db.Migrations, "migrations")
}
