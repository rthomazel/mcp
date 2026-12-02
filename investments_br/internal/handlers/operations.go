package handlers

import (
	"context"
	"fmt"
	"time"

	"github.com/mark3labs/mcp-go/mcp"

	"github.com/rthomazel/mcp/investments_br/internal/domain"
	"github.com/rthomazel/mcp/pkg/decimal"
	"github.com/rthomazel/mcp/pkg/updatelog"
)

// HandleListUpdates reads the updates log, newest first.
func (h *Handler) HandleListUpdates(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	ctx, cancel := h.withTimeout(ctx, false)
	defer cancel()

	updates, err := h.stores.Updates.List(ctx, updatelog.Filter{
		DataType: text(req, "data_type"), Status: text(req, "status"), Limit: req.GetInt("limit", 0),
	})
	if err != nil {
		return h.failure(ctx, "list_updates", err), nil
	}

	return jsonResult(toUpdateViews(updates))
}

// latestUpdate reports the newest updates log row of a data type, which is the run just made.
func (h *Handler) latestUpdate(ctx context.Context, tool, dataType string) (*mcp.CallToolResult, error) {
	updates, err := h.stores.Updates.List(ctx, updatelog.Filter{DataType: dataType, Limit: 1})
	if err != nil {
		return h.failure(ctx, tool, fmt.Errorf("the run finished, reading its update failed: %w", err)), nil
	}

	if len(updates) == 0 {
		return jsonResult(map[string]any{"update": nil})
	}

	return jsonResult(map[string]any{"update": toUpdateView(updates[0])})
}

// statusView is the get_status result.
type statusView struct {
	Healthy         bool                   `json:"healthy"`
	Problems        []string               `json:"problems"`
	Today           string                 `json:"today"`
	Instruments     int                    `json:"instruments"`
	LatestRates     map[string]*string     `json:"latest_rate_dates"`
	LatestPrice     *string                `json:"latest_price_date"`
	LatestSnapshot  *string                `json:"latest_snapshot_date"`
	ExpectedSnapDay string                 `json:"snapshots_expected_through"`
	LatestRuns      map[string]*updateView `json:"latest_runs"`
	GivenUpEvents   []eventView            `json:"given_up_events"`
	ExpiredEvents   []eventView            `json:"expired_events"`
}

// eventView is an outbox event that needs the operator. It never carries the event's own data.
type eventView struct {
	ID         int64   `json:"id"`
	Type       string  `json:"type"`
	Subject    *string `json:"subject"`
	RecordedAt string  `json:"recorded_at"`
	Failures   int     `json:"failures"`
}

func toEventViews(events []domain.Event) []eventView {
	views := make([]eventView, 0, len(events))
	for _, event := range events {
		views = append(views, eventView{
			ID: event.ID, Type: event.Type, Subject: event.Subject, RecordedAt: event.CreatedAt.Format(time.RFC3339),
			Failures: event.Failures,
		})
	}

	return views
}

// HandleGetStatus says whether the data is healthy.
func (h *Handler) HandleGetStatus(ctx context.Context, _ mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	const tool = "get_status"

	ctx, cancel := h.withTimeout(ctx, false)
	defer cancel()

	today := h.today()
	view := statusView{
		Problems: []string{}, Today: formatDate(today), ExpectedSnapDay: formatDate(domain.PreviousBusinessDay(today)),
		LatestRates: map[string]*string{}, LatestRuns: map[string]*updateView{},
	}

	instruments, err := h.stores.Instruments.ListInstruments(ctx)
	if err != nil {
		return h.failure(ctx, tool, err), nil
	}

	view.Instruments = len(instruments)

	if err := h.statusRates(ctx, &view); err != nil {
		return h.failure(ctx, tool, err), nil
	}

	if err := h.statusPrices(ctx, &view); err != nil {
		return h.failure(ctx, tool, err), nil
	}

	if err := h.statusSnapshots(ctx, &view, domain.PreviousBusinessDay(today)); err != nil {
		return h.failure(ctx, tool, err), nil
	}

	if err := h.statusRuns(ctx, &view); err != nil {
		return h.failure(ctx, tool, err), nil
	}

	if err := h.statusEvents(ctx, &view); err != nil {
		return h.failure(ctx, tool, err), nil
	}

	view.Healthy = len(view.Problems) == 0

	return jsonResult(view)
}

func (h *Handler) statusRates(ctx context.Context, view *statusView) error {
	for _, index := range domain.RateIndexes {
		latest, err := h.stores.Rates.LatestRateDate(ctx, index)
		if err != nil {
			return fmt.Errorf("reading the latest %s rate: %w", index, err)
		}

		view.LatestRates[index] = optionalDatePointer(latest)

		if latest == nil {
			view.Problems = append(view.Problems, fmt.Sprintf("no %s rate is stored", index))
		}
	}

	return nil
}

func (h *Handler) statusPrices(ctx context.Context, view *statusView) error {
	priced, err := h.stores.Prices.PricedInstruments(ctx)
	if err != nil {
		return fmt.Errorf("listing priced instruments: %w", err)
	}

	var newest decimal.Date

	for _, instrument := range priced {
		latest, err := h.stores.Prices.LatestPrice(ctx, instrument.ID)
		if err != nil {
			return fmt.Errorf("reading the latest price of %d: %w", instrument.ID, err)
		}

		if latest == nil {
			view.Problems = append(view.Problems, fmt.Sprintf("%s (id %d) has no price", instrument.Name, instrument.ID))

			continue
		}

		if latest.Date.After(newest) {
			newest = latest.Date
		}
	}

	view.LatestPrice = optionalDateText(newest)

	return nil
}

func (h *Handler) statusSnapshots(ctx context.Context, view *statusView, expected decimal.Date) error {
	first, err := h.stores.Snapshots.FirstLotDate(ctx)
	if err != nil {
		return fmt.Errorf("reading the first lot: %w", err)
	}

	latest, err := h.stores.Snapshots.LatestSnapshotDate(ctx)
	if err != nil {
		return fmt.Errorf("reading the latest snapshot: %w", err)
	}

	view.LatestSnapshot = optionalDatePointer(latest)

	switch {
	case first == nil || first.After(expected):
		// nothing is held yet on the day snapshots are expected through
	case latest == nil:
		view.Problems = append(view.Problems, "no snapshot is stored")
	case latest.Before(expected):
		view.Problems = append(view.Problems, fmt.Sprintf("the latest snapshot is %s, before %s", formatDate(*latest), formatDate(expected)))
	}

	return nil
}

// statusEvents lists the events given up on, which make the verdict unhealthy, and the expired ones, which do not.
func (h *Handler) statusEvents(ctx context.Context, view *statusView) error {
	limit := updatelog.Filter{}.ResolvedLimit()

	givenUp, err := h.stores.Events.GivenUp(ctx, limit)
	if err != nil {
		return fmt.Errorf("listing events given up on: %w", err)
	}

	expired, err := h.stores.Events.Expired(ctx, limit)
	if err != nil {
		return fmt.Errorf("listing expired events: %w", err)
	}

	view.GivenUpEvents, view.ExpiredEvents = toEventViews(givenUp), toEventViews(expired)

	if len(givenUp) > 0 {
		view.Problems = append(view.Problems, fmt.Sprintf("%d notification events were given up on", len(givenUp)))
	}

	return nil
}

func (h *Handler) statusRuns(ctx context.Context, view *statusView) error {
	for _, dataType := range domain.UpdateDataTypes {
		updates, err := h.stores.Updates.List(ctx, updatelog.Filter{DataType: dataType, Limit: 1})
		if err != nil {
			return fmt.Errorf("reading the latest %s run: %w", dataType, err)
		}

		if len(updates) == 0 {
			view.LatestRuns[dataType] = nil

			continue
		}

		run := toUpdateView(updates[0])
		view.LatestRuns[dataType] = &run

		if updates[0].Status != updatelog.StatusCompleted {
			view.Problems = append(view.Problems, fmt.Sprintf("the latest %s run %s", dataType, updates[0].Status))
		}
	}

	return nil
}

// HandleRemoveEvent removes an outbox event that was given up on or has expired.
func (h *Handler) HandleRemoveEvent(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	const tool = "remove_event"

	id := req.GetInt("id", 0)
	if id < 1 {
		return h.failure(ctx, tool, fmt.Errorf("%w: missing required parameter: id", domain.ErrInvalidInput)), nil
	}

	ctx, cancel := h.withTimeout(ctx, false)
	defer cancel()

	if err := h.stores.Events.Remove(ctx, int64(id)); err != nil {
		return h.failure(ctx, tool, err), nil
	}

	return jsonResult(map[string]int{"removed": id})
}
