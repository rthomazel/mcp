package postgres

import (
	"database/sql"
	"time"

	"github.com/jmoiron/sqlx"

	"github.com/rthomazel/mcp/investments_br/internal/domain"
	"github.com/rthomazel/mcp/pkg/outbox"
	"github.com/rthomazel/mcp/pkg/pgdb"
	"github.com/rthomazel/mcp/pkg/updatelog"
)

var (
	_ domain.InstrumentStore = (*Store)(nil)
	_ domain.LedgerStore     = (*Store)(nil)
	_ domain.RateStore       = (*Store)(nil)
	_ domain.PriceStore      = (*Store)(nil)
	_ domain.SnapshotStore   = (*Store)(nil)
	_ domain.ValuationStore  = (*Store)(nil)
)

// Store implements the domain store interfaces and holds what they share: the
// connection. Its methods are spread across files by concern.
type Store struct {
	db       *sqlx.DB
	settings domain.ValuationSettings
	events   *outbox.PGStore
}

// Settings are the store's tunables, taken from the server configuration.
type Settings = domain.ValuationSettings

// Open connects to the database and returns the store and a cleanup function.
func Open(dsn string, settings Settings, events domain.EventPolicy) (*Store, func() error, error) {
	handle, err := pgdb.Open(dsn)
	if err != nil {
		return nil, nil, err
	}

	store := &Store{db: handle, settings: settings}
	store.events = outbox.NewPGStore(handle, events, domain.Events.NotificationFailed, time.Now)

	return store, handle.Close, nil
}

// Events returns the events outbox over the same connection.
func (s *Store) Events() *outbox.PGStore { return s.events }

// DB returns the underlying handle, used by the migration runner.
func (s *Store) DB() *sql.DB {
	return s.db.DB
}

// UpdateLog returns the updates log over the same connection, accepting this server's data types.
func (s *Store) UpdateLog() *updatelog.PGStore {
	return updatelog.NewPGStore(s.db, domain.UpdateDataTypes)
}
