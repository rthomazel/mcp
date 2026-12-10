package handlers

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/mark3labs/mcp-go/mcp"

	"github.com/rthomazel/mcp/investments_br/internal/domain"
	"github.com/rthomazel/mcp/pkg/decimal"
	"github.com/rthomazel/mcp/pkg/mcptool"
	"github.com/rthomazel/mcp/pkg/monitors"
	"github.com/rthomazel/mcp/pkg/updatelog"
)

const (
	// longTimeout bounds the tools that call a provider, rewrite many rows or run a monitor.
	longTimeout = 3 * time.Minute

	dateDescription = "YYYY-MM-DD."
	limitText       = "Optional. Maximum rows to return, default 100, maximum 500."
	instrumentText  = "The instrument id, from add_instrument or list_instruments."
)

// Stores are the stores the tools use.
type Stores struct {
	Instruments domain.InstrumentStore
	Ledger      domain.LedgerStore
	Valuations  domain.ValuationStore
	Prices      domain.PriceStore
	Rates       domain.RateStore
	Snapshots   domain.SnapshotStore
	Updates     updatelog.Store
	Events      Events
}

// Events is the part of the outbox the tools use: the events that need the operator, and removing them.
type Events interface {
	// GivenUp returns up to limit events whose delivery was given up on, newest first.
	GivenUp(ctx context.Context, limit int) ([]domain.Event, error)
	// Expired returns up to limit events that expired without being handled, newest first.
	Expired(ctx context.Context, limit int) ([]domain.Event, error)
	// Remove deletes an event given up on or expired.
	Remove(ctx context.Context, id int64) error
}

// Runner is a job that runs on demand.
type Runner interface {
	Run(ctx context.Context) error
}

// Rebuilder values and saves the snapshots of a range of dates again.
type Rebuilder interface {
	Rebuild(ctx context.Context, from, to decimal.Date) error
}

// MonitorRunner runs a monitor on demand; given are the settings the caller gave, nil when it gave none.
type MonitorRunner interface {
	// Names are the monitors the server has, sorted.
	Names() []string
	Run(ctx context.Context, name string, given monitors.Params, dryRun bool) (domain.MonitorRun, error)
}

// Jobs are the jobs the tools start.
type Jobs struct {
	Rates     Runner
	Prices    Runner
	Snapshots Rebuilder
	Monitors  MonitorRunner
}

// Handler is the MCP tool layer. It holds no state beyond its dependencies.
type Handler struct {
	stores       Stores
	jobs         Jobs
	location     *time.Location
	queryTimeout time.Duration
	clock        func() time.Time
	foreign      ForeignRates
}

// New builds a Handler. The location names today's date.
func New(stores Stores, jobs Jobs, location *time.Location, queryTimeout time.Duration) *Handler {
	return &Handler{stores: stores, jobs: jobs, location: location, queryTimeout: queryTimeout, clock: time.Now}
}

// today is the current date in the market timezone.
func (h *Handler) today() decimal.Date {
	now := h.clock().In(h.location)

	return time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
}

// withTimeout derives ctx with the long timeout when long, the query timeout otherwise.
func (h *Handler) withTimeout(ctx context.Context, long bool) (context.Context, context.CancelFunc) {
	if long {
		return context.WithTimeout(ctx, longTimeout)
	}

	return context.WithTimeout(ctx, h.queryTimeout)
}

// failure turns an error into a tool error. Caller mistakes carry their message and are not logged; anything
// else is logged and hidden.
func (h *Handler) failure(ctx context.Context, tool string, err error) *mcp.CallToolResult {
	return mcptool.Failure(ctx, tool, err, isCallerError)
}

// isCallerError matches this server's errors that are the caller's to fix.
func isCallerError(err error) bool {
	return errors.Is(err, domain.ErrInstrumentNotFound) || errors.Is(err, domain.ErrInstrumentExists) ||
		errors.Is(err, domain.ErrNegativeBalance) || errors.Is(err, domain.ErrEventNotFound) ||
		errors.Is(err, domain.ErrEventNotRemovable)
}

// instrumentID reads a required instrument id.
func instrumentID(req mcp.CallToolRequest) (int, error) {
	id := req.GetInt("instrument_id", 0)
	if id < 1 {
		return 0, fmt.Errorf("%w: instrument_id is required and must be 1 or more", domain.ErrInvalidInput)
	}

	return id, nil
}

// optionalInstrumentID reads an optional instrument id, nil when absent.
func optionalInstrumentID(req mcp.CallToolRequest) (*int, error) {
	id := req.GetInt("instrument_id", 0)

	switch {
	case id < 0:
		return nil, fmt.Errorf("%w: instrument_id must be 1 or more", domain.ErrInvalidInput)
	case id == 0:
		return nil, nil //nolint:nilnil // nil means absent
	}

	return &id, nil
}

// text reads an optional string, trimmed.
func text(req mcp.CallToolRequest, name string) string {
	return strings.TrimSpace(req.GetString(name, ""))
}

// decimalText reads an optional decimal parameter, which clients may send as text or as a number.
func decimalText(req mcp.CallToolRequest, name string) decimal.Decimal {
	value, ok := req.GetArguments()[name]
	if !ok || value == nil {
		return ""
	}

	switch typed := value.(type) {
	case string:
		return decimal.Decimal(strings.TrimSpace(typed))
	case float64:
		return decimal.Decimal(strconv.FormatFloat(typed, 'f', -1, 64))
	default:
		return decimal.Decimal(fmt.Sprint(typed))
	}
}

func requireDecimal(req mcp.CallToolRequest, name string) (decimal.Decimal, error) {
	value := decimalText(req, name)
	if value == "" {
		return "", fmt.Errorf("%w: missing required parameter: %s", domain.ErrInvalidInput, name)
	}

	return value, nil
}

var (
	requireString = mcptool.RequireString
	requireDate   = mcptool.RequireDate
	optionalDate  = mcptool.OptionalDate
	jsonResult    = mcptool.JSONResult
)
