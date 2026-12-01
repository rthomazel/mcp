package postgres

import (
	"database/sql"
	"fmt"
	"time"

	"github.com/jmoiron/sqlx"

	"github.com/rthomazel/mcp/investments_us/internal/domain"
	"github.com/rthomazel/mcp/pkg/outbox"
	"github.com/rthomazel/mcp/pkg/pgdb"
	"github.com/rthomazel/mcp/pkg/updatelog"
)

var (
	_ domain.GenericStore  = (*Store)(nil)
	_ domain.CashStore     = (*Cash)(nil)
	_ domain.PriceStore    = (*Prices)(nil)
	_ domain.SnapshotStore = (*Snapshots)(nil)
	_ domain.UpdateStore   = (*Updates)(nil)
	_ domain.MonitorStore  = (*Monitors)(nil)
)

// Store implements domain.GenericStore and holds what every store shares: the
// connection and the settings. Its methods are spread across files by concern.
type Store struct {
	db               *sqlx.DB
	stalePriceDays   int
	marketLocation   *time.Location
	maxHistoryPoints int
	events           domain.EventPolicy
	outbox           *outbox.PGStore
	clock            func() time.Time // replaceable in tests
}

// Cash, Prices, Snapshots, Updates and Monitors implement the narrower stores.
// Each shares the Store's connection and settings.
type (
	Cash      struct{ *Store }
	Prices    struct{ *Store }
	Snapshots struct{ *Store }
	Updates   struct {
		*Store
		log *updatelog.PGStore
	}
	Monitors struct{ *Store }
)

// Stores is every store over one connection. The embedded Store is the generic
// one, so Stores itself also implements domain.GenericStore.
type Stores struct {
	*Store

	Cash      *Cash
	Prices    *Prices
	Snapshots *Snapshots
	Updates   *Updates
	Events    *outbox.PGStore
	Monitors  *Monitors
}

// Domain returns the stores as the domain bundle.
func (s *Stores) Domain() domain.Stores {
	return domain.Stores{Generic: s.Store, Cash: s.Cash, Prices: s.Prices, Snapshots: s.Snapshots, Updates: s.Updates, Events: s.Events, Monitors: s.Monitors}
}

// Settings are the store's tunables, taken from the server configuration.
type Settings struct {
	StalePriceDays   int
	MarketTimezone   string
	MaxHistoryPoints int
	Events           domain.EventPolicy
}

// Open connects to the database and returns the stores and a cleanup function.
func Open(dsn string, settings Settings) (*Stores, func() error, error) {
	handle, err := pgdb.Open(dsn)
	if err != nil {
		return nil, nil, err
	}

	location, err := time.LoadLocation(settings.MarketTimezone)
	if err != nil {
		_ = handle.Close()

		return nil, nil, fmt.Errorf("loading timezone %s: %w", settings.MarketTimezone, err)
	}

	store := &Store{
		db: handle, stalePriceDays: settings.StalePriceDays, marketLocation: location,
		maxHistoryPoints: settings.MaxHistoryPoints, events: settings.Events, clock: time.Now,
	}

	store.outbox = outbox.NewPGStore(handle, settings.Events, domain.Events.NotificationFailed, func() time.Time { return store.clock() })

	return &Stores{
		Store: store, Cash: &Cash{store}, Prices: &Prices{store}, Snapshots: &Snapshots{store},
		Updates: &Updates{Store: store, log: updatelog.NewPGStore(handle, domain.UpdateDataTypes)}, Events: store.outbox, Monitors: &Monitors{store},
	}, handle.Close, nil
}

// DB returns the underlying handle, used by the migration runner.
func (s *Store) DB() *sql.DB {
	return s.db.DB
}

func isUniqueViolation(err error) bool { return pgdb.IsUniqueViolation(err) }

func isForeignKeyViolation(err error) bool { return pgdb.IsForeignKeyViolation(err) }

func isCheckViolation(err error) bool { return pgdb.IsCheckViolation(err) }
