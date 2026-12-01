package domain

import (
	"fmt"

	"github.com/rthomazel/mcp/pkg/apperr"
	"github.com/rthomazel/mcp/pkg/updatelog"
)

// Update data types and statuses. The updates log lives in pkg/updatelog,
// shared with the other servers; the data types are this server's own.
const (
	UpdateDataPrices          = "prices"
	UpdateDataSnapshots       = "snapshots"
	UpdateDataSnapshotRebuild = "snapshot_rebuild"

	UpdateStatusCompleted  = updatelog.StatusCompleted
	UpdateStatusIncomplete = updatelog.StatusIncomplete
	UpdateStatusFailed     = updatelog.StatusFailed
)

// UpdateDataTypes lists the update data types.
var UpdateDataTypes = []string{UpdateDataPrices, UpdateDataSnapshots, UpdateDataSnapshotRebuild}

type (
	// Update is one row of the updates log. A snapshot run records DateFrom and
	// DateTo as the same date; a completed one is the idempotency marker for that
	// date. A rebuild records its range and reason.
	Update = updatelog.Update
	// UpdateFilter selects updates log rows.
	UpdateFilter = updatelog.Filter
)

// ValidateUpdateFilter checks the data type, status and limit.
func ValidateUpdateFilter(f UpdateFilter) error {
	if f.DataType != "" && !validUpdateDataType(f.DataType) {
		return fmt.Errorf("%w: unknown update data type %q", ErrInvalidInput, f.DataType)
	}

	return f.Validate()
}

func validUpdateDataType(value string) bool {
	return value == UpdateDataPrices || value == UpdateDataSnapshots || value == UpdateDataSnapshotRebuild
}

// ValidateUpdate mirrors the updates table checks.
func ValidateUpdate(u Update) error {
	if !validUpdateDataType(u.DataType) {
		return fmt.Errorf("%w: unknown update data type %q", apperr.ErrInvalidInput, u.DataType)
	}

	if err := u.Validate(); err != nil {
		return err
	}

	if u.DataType == UpdateDataSnapshotRebuild && (u.DateFrom == nil || u.DateTo == nil || u.Reason == "") {
		return fmt.Errorf("%w: a rebuild needs a date range and a reason", ErrInvalidInput)
	}

	return nil
}
