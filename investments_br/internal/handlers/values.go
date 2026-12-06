package handlers

import (
	"context"
	"fmt"
	"slices"

	"github.com/mark3labs/mcp-go/mcp"

	"github.com/rthomazel/mcp/investments_br/internal/domain"
	"github.com/rthomazel/mcp/pkg/decimal"
)

// HandleGetPortfolio values every holding on a date.
func (h *Handler) HandleGetPortfolio(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	const tool = "get_portfolio"

	date, err := optionalDate(req, "date")
	if err != nil {
		return h.failure(ctx, tool, err), nil
	}

	day := h.today()
	if date != nil {
		day = *date
	}

	ctx, cancel := h.withTimeout(ctx, false)
	defer cancel()

	names, err := h.names(ctx)
	if err != nil {
		return h.failure(ctx, tool, err), nil
	}

	valuations, err := h.stores.Valuations.GetValuations(ctx, day, domain.ValuationFilter{})
	if err != nil {
		return h.failure(ctx, tool, err), nil
	}

	view, err := toPortfolioView(day, valuations, names, converter{h.foreignRates(ctx, []decimal.Date{day})[day]})
	if err != nil {
		return h.failure(ctx, tool, err), nil
	}

	return jsonResult(view)
}

// names maps the instrument ids to their names.
func (h *Handler) names(ctx context.Context) (map[int]string, error) {
	instruments, err := h.stores.Instruments.ListInstruments(ctx)
	if err != nil {
		return nil, fmt.Errorf("listing instruments: %w", err)
	}

	names := make(map[int]string, len(instruments))
	for _, instrument := range instruments {
		names[instrument.ID] = instrument.Name
	}

	return names, nil
}

func toPortfolioView(day decimal.Date, valuations []domain.Valuation, names map[int]string, c converter) (portfolioView, error) {
	totals, err := domain.SumValuations(valuations)
	if err != nil {
		return portfolioView{}, err
	}

	view := portfolioView{
		Date: formatDate(day), FX: c.view(), Totals: toTotalsView(totals, c), Classes: []classTotalsView{},
		Holdings: make([]holdingView, 0, len(valuations)),
	}

	byClass := map[string][]domain.Valuation{}
	for _, valuation := range valuations {
		byClass[valuation.Class] = append(byClass[valuation.Class], valuation)
		view.Holdings = append(view.Holdings, toHoldingView(valuation, names[valuation.InstrumentID], c))
	}

	classes := make([]string, 0, len(byClass))
	for class := range byClass {
		classes = append(classes, class)
	}

	slices.Sort(classes)

	for _, class := range classes {
		classTotals, err := domain.SumValuations(byClass[class])
		if err != nil {
			return portfolioView{}, err
		}

		view.Classes = append(view.Classes, classTotalsView{Class: class, totalsView: toTotalsView(classTotals, c)})
	}

	return view, nil
}

// HandleRecordValue stores a value the operator reports.
func (h *Handler) HandleRecordValue(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	const tool = "record_value"

	report, err := parseReport(req)
	if err != nil {
		return h.failure(ctx, tool, err), nil
	}

	ctx, cancel := h.withTimeout(ctx, false)
	defer cancel()

	if err := h.stores.Valuations.RecordReportedValue(ctx, report); err != nil {
		return h.failure(ctx, tool, err), nil
	}

	return jsonResult(h.rebuildNote(ctx, report.Date))
}

func parseReport(req mcp.CallToolRequest) (domain.ReportedValue, error) {
	var report domain.ReportedValue

	var err error

	if report.InstrumentID, err = instrumentID(req); err != nil {
		return report, err
	}

	if report.Date, err = requireDate(req, "date"); err != nil {
		return report, err
	}

	if report.GrossValue, err = requireDecimal(req, "gross_value"); err != nil {
		return report, err
	}

	report.MarketValue = decimalText(req, "market_value")
	report.Notes = text(req, "notes")

	return report, nil
}

// recordedView is the result of a record tool: what was stored, and the rebuild it calls for.
type recordedView struct {
	Recorded    bool    `json:"recorded"`
	RebuildFrom *string `json:"rebuild_from"`
	Note        *string `json:"note"`
}

// rebuildNote names the date to rebuild from when the snapshots already cover date. Failing to read them only
// leaves the note out, since the record is made.
func (h *Handler) rebuildNote(ctx context.Context, date decimal.Date) recordedView {
	view := recordedView{Recorded: true}

	latest, err := h.stores.Snapshots.LatestSnapshotDate(ctx)
	if err != nil || latest == nil || date.After(*latest) {
		return view
	}

	view.RebuildFrom = optionalDateText(date)
	note := fmt.Sprintf("snapshots from %s are stale until rebuild_snapshots runs", formatDate(date))
	view.Note = &note

	return view
}

// HandleGetSnapshots lists stored snapshots grouped by business day.
func (h *Handler) HandleGetSnapshots(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	const tool = "get_snapshots"

	filter := domain.SnapshotFilter{Limit: req.GetInt("limit", 0), InstrumentID: req.GetInt("instrument_id", 0)}

	var err error

	if filter.From, err = optionalDate(req, "from"); err != nil {
		return h.failure(ctx, tool, err), nil
	}

	if filter.To, err = optionalDate(req, "to"); err != nil {
		return h.failure(ctx, tool, err), nil
	}

	ctx, cancel := h.withTimeout(ctx, false)
	defer cancel()

	rows, err := h.stores.Snapshots.ListSnapshots(ctx, filter)
	if err != nil {
		return h.failure(ctx, tool, err), nil
	}

	days, err := toSnapshotDays(rows, h.foreignRates(ctx, snapshotDates(rows)))
	if err != nil {
		return h.failure(ctx, tool, err), nil
	}

	return jsonResult(days)
}

// snapshotDates are the distinct business days of the rows.
func snapshotDates(rows []domain.Snapshot) []decimal.Date {
	var dates []decimal.Date

	for _, row := range rows {
		if len(dates) == 0 || !dates[len(dates)-1].Equal(row.BusinessDay) {
			dates = append(dates, row.BusinessDay)
		}
	}

	return dates
}

// toSnapshotDays groups rows, which come newest first, by business day.
func toSnapshotDays(rows []domain.Snapshot, rates map[decimal.Date]*domain.FXRate) ([]snapshotDayView, error) {
	days := []snapshotDayView{}

	for start := 0; start < len(rows); {
		end := start
		for end < len(rows) && rows[end].BusinessDay.Equal(rows[start].BusinessDay) {
			end++
		}

		totals, err := domain.SumSnapshots(rows[start:end])
		if err != nil {
			return nil, err
		}

		c := converter{rates[rows[start].BusinessDay]}

		day := snapshotDayView{
			BusinessDay: formatDate(rows[start].BusinessDay), FX: c.view(), Totals: toTotalsView(totals, c),
			Holdings: make([]snapshotView, 0, end-start),
		}

		for _, row := range rows[start:end] {
			day.Holdings = append(day.Holdings, toSnapshotView(row, c))
		}

		days = append(days, day)
		start = end
	}

	return days, nil
}

// HandleRebuildSnapshots values and saves the snapshots of a range again.
func (h *Handler) HandleRebuildSnapshots(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	const tool = "rebuild_snapshots"

	from, err := requireDate(req, "from")
	if err != nil {
		return h.failure(ctx, tool, err), nil
	}

	to, err := requireDate(req, "to")
	if err != nil {
		return h.failure(ctx, tool, err), nil
	}

	ctx, cancel := h.withTimeout(ctx, true)
	defer cancel()

	if err := h.jobs.Snapshots.Rebuild(ctx, from, to); err != nil {
		return h.failure(ctx, tool, err), nil
	}

	return h.latestUpdate(ctx, tool, domain.DataTypeSnapshots)
}
