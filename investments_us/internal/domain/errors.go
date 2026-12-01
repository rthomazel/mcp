package domain

import (
	"errors"
	"fmt"
	"time"

	"github.com/rthomazel/mcp/pkg/apperr"
	"github.com/rthomazel/mcp/pkg/outbox"
)

var (
	// ErrInvalidInput is shared with the other servers, see pkg/apperr.
	ErrInvalidInput = apperr.ErrInvalidInput
	// ErrInstrumentNotFound is returned for an unknown instrument reference.
	ErrInstrumentNotFound = errors.New("instrument not found")
	// ErrInstrumentExists is returned when the symbol and exchange pair already exists.
	ErrInstrumentExists = errors.New("instrument already registered")
	// ErrSymbolNotFound is returned by a PriceProvider that does not cover a symbol.
	ErrSymbolNotFound = errors.New("symbol not found")
	// ErrRateLimited is returned by a PriceProvider that throttles a request.
	ErrRateLimited = errors.New("provider rate limited")
	// ErrNegativeBalance is matched through NegativeBalanceError.
	ErrNegativeBalance = errors.New("transaction would make ownership negative")
	// ErrSnapshotIncomplete is matched through IncompleteSnapshotError.
	ErrSnapshotIncomplete = errors.New("snapshot incomplete")
	// ErrSnapshotExists is returned when snapshot rows exist for a date that is
	// not marked completed.
	ErrSnapshotExists = errors.New("snapshot already exists")
	// ErrEventNotFound is returned for an unknown event id.
	ErrEventNotFound = outbox.ErrEventNotFound
	// ErrEventNotRemovable is returned when removing an event that is neither given up on nor expired.
	ErrEventNotRemovable = outbox.ErrEventNotRemovable
)

// NegativeBalanceError reports the first ledger entry at which ownership goes negative.
type NegativeBalanceError struct {
	InstrumentID int
	OnDate       Date
	Quantity     Decimal
}

func (e *NegativeBalanceError) Error() string {
	return fmt.Sprintf("%s: instrument %d would hold %s on %s",
		ErrNegativeBalance, e.InstrumentID, e.Quantity, e.OnDate.Format(time.DateOnly))
}

// Is reports a match with ErrNegativeBalance.
func (e *NegativeBalanceError) Is(target error) bool {
	return target == ErrNegativeBalance
}
