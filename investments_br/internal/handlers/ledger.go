package handlers

import (
	"context"
	"fmt"

	"github.com/mark3labs/mcp-go/mcp"

	"github.com/rthomazel/mcp/investments_br/internal/domain"
	"github.com/rthomazel/mcp/pkg/mcptool"
)

// addTransactionView is the add_transaction result.
type addTransactionView struct {
	Transaction transactionView `json:"transaction"`
	RebuildFrom *string         `json:"rebuild_from"`
	Note        *string         `json:"note"`
}

// HandleAddTransaction appends one ledger entry.
func (h *Handler) HandleAddTransaction(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	const tool = "add_transaction"

	draft, err := parseDraft(req)
	if err != nil {
		return h.failure(ctx, tool, err), nil
	}

	ctx, cancel := h.withTimeout(ctx, false)
	defer cancel()

	result, err := h.stores.Ledger.RecordTransaction(ctx, draft)
	if err != nil {
		return h.failure(ctx, tool, err), nil
	}

	view := addTransactionView{Transaction: toTransactionView(result.Transaction)}

	latest, err := h.stores.Snapshots.LatestSnapshotDate(ctx)
	if err != nil {
		return h.failure(ctx, tool, fmt.Errorf("the entry is recorded, reading the latest snapshot failed: %w", err)), nil
	}

	if latest != nil && !draft.EffectiveDate.After(*latest) {
		view.RebuildFrom = optionalDateText(draft.EffectiveDate)
		note := fmt.Sprintf("snapshots from %s are stale until rebuild_snapshots runs", formatDate(draft.EffectiveDate))
		view.Note = &note
	}

	return jsonResult(view)
}

func parseDraft(req mcp.CallToolRequest) (domain.DraftTransaction, error) {
	var draft domain.DraftTransaction

	var err error

	if draft.InstrumentID, err = instrumentID(req); err != nil {
		return draft, err
	}

	if draft.EventType, err = requireString(req, "event_type"); err != nil {
		return draft, err
	}

	if draft.EffectiveDate, err = requireDate(req, "effective_date"); err != nil {
		return draft, err
	}

	executedAt, err := requireString(req, "executed_at")
	if err != nil {
		return draft, err
	}

	if draft.ExecutedAt, err = mcptool.ParseTimestamp("executed_at", executedAt); err != nil {
		return draft, err
	}

	lot := req.GetInt("lot_id", 0)
	if lot < 0 {
		return draft, fmt.Errorf("%w: lot_id must be 1 or more", domain.ErrInvalidInput)
	}

	draft.LotID = int64(lot)

	draft.QuantityChange = decimalText(req, "quantity_change")
	draft.CashAmount = decimalText(req, "cash_amount")
	draft.Fee = decimalText(req, "fee")
	draft.YieldAtPurchase = decimalText(req, "yield_at_purchase")
	draft.Notes = text(req, "notes")

	return draft, nil
}

// HandleListTransactions lists ledger entries, newest first.
func (h *Handler) HandleListTransactions(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	const tool = "list_transactions"

	filter := domain.TransactionFilter{EventType: text(req, "event_type"), Limit: req.GetInt("limit", 0)}

	var err error

	if filter.InstrumentID, err = optionalInstrumentID(req); err != nil {
		return h.failure(ctx, tool, err), nil
	}

	if lot := int64(req.GetInt("lot_id", 0)); lot != 0 {
		filter.LotID = &lot
	}

	if filter.From, err = optionalDate(req, "from"); err != nil {
		return h.failure(ctx, tool, err), nil
	}

	if filter.To, err = optionalDate(req, "to"); err != nil {
		return h.failure(ctx, tool, err), nil
	}

	ctx, cancel := h.withTimeout(ctx, false)
	defer cancel()

	transactions, err := h.stores.Ledger.ListTransactions(ctx, filter)
	if err != nil {
		return h.failure(ctx, tool, err), nil
	}

	views := make([]transactionView, 0, len(transactions))
	for _, transaction := range transactions {
		views = append(views, toTransactionView(transaction))
	}

	return jsonResult(views)
}

// HandleListLots lists the lots, oldest first.
func (h *Handler) HandleListLots(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	const tool = "list_lots"

	id, err := optionalInstrumentID(req)
	if err != nil {
		return h.failure(ctx, tool, err), nil
	}

	ctx, cancel := h.withTimeout(ctx, false)
	defer cancel()

	lots, err := h.stores.Ledger.ListLots(ctx, domain.LotFilter{InstrumentID: id})
	if err != nil {
		return h.failure(ctx, tool, err), nil
	}

	views := make([]lotView, 0, len(lots))
	for _, lot := range lots {
		views = append(views, toLotView(lot))
	}

	return jsonResult(views)
}
