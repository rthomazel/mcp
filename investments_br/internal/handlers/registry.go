package handlers

import (
	"context"

	"github.com/mark3labs/mcp-go/mcp"

	"github.com/rthomazel/mcp/investments_br/internal/domain"
)

// HandleAddInstrument registers an instrument with its terms.
func (h *Handler) HandleAddInstrument(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	const tool = "add_instrument"

	draft, err := parseInstrument(req)
	if err != nil {
		return h.failure(ctx, tool, err), nil
	}

	ctx, cancel := h.withTimeout(ctx, false)
	defer cancel()

	instrument, err := h.stores.Instruments.RegisterInstrument(ctx, draft)
	if err != nil {
		return h.failure(ctx, tool, err), nil
	}

	return jsonResult(toInstrumentView(instrument))
}

func parseInstrument(req mcp.CallToolRequest) (domain.Instrument, error) {
	var draft domain.Instrument

	var err error

	if draft.Class, err = requireString(req, "class"); err != nil {
		return draft, err
	}

	if draft.Name, err = requireString(req, "name"); err != nil {
		return draft, err
	}

	if draft.ValuationMethod, err = requireString(req, "valuation_method"); err != nil {
		return draft, err
	}

	if draft.TaxCategory, err = requireString(req, "tax_category"); err != nil {
		return draft, err
	}

	draft.TaxBasis = text(req, "tax_basis")
	draft.Ticker = text(req, "ticker")
	draft.CNPJ = text(req, "cnpj")
	draft.Subclass = text(req, "subclass")
	draft.MaturityClass = text(req, "maturity_class")
	draft.Reference = text(req, "reference")

	if draft.AgainstInstrumentID, err = againstInstrumentID(req); err != nil {
		return draft, err
	}

	draft.Terms, err = parseTerms(req)

	return draft, err
}

func againstInstrumentID(req mcp.CallToolRequest) (int, error) {
	id := req.GetInt("against_instrument_id", 0)
	if id < 0 {
		return 0, domain.ErrInvalidInput
	}

	return id, nil
}

// termNames are the parameters that make up the contract terms; terms are given when any is present.
var termNames = []string{
	"index_name", "index_percent", "spread_rate", "issue_date", "maturity_date", "face_value", "coupon_frequency",
	"coupon_day", "amortization",
}

// parseTerms reads the contract terms, nil when none of their parameters is given.
func parseTerms(req mcp.CallToolRequest) (*domain.AccrualTerms, error) {
	given := req.GetInt("coupon_day", 0) != 0

	for _, name := range termNames {
		if decimalText(req, name) != "" {
			given = true
		}
	}

	if !given {
		return nil, nil //nolint:nilnil // nil means no terms
	}

	terms := domain.AccrualTerms{
		IndexName: text(req, "index_name"), IndexPercent: decimalText(req, "index_percent"),
		SpreadRate: decimalText(req, "spread_rate"), FaceValue: decimalText(req, "face_value"),
		CouponFrequency: text(req, "coupon_frequency"), CouponDay: req.GetInt("coupon_day", 0),
		Amortization: text(req, "amortization"),
	}

	issued, err := optionalDate(req, "issue_date")
	if err != nil {
		return nil, err
	}

	if issued != nil {
		terms.IssueDate = *issued
	}

	matures, err := optionalDate(req, "maturity_date")
	if err != nil {
		return nil, err
	}

	if matures != nil {
		terms.MaturityDate = *matures
	}

	return &terms, nil
}

// HandleListInstruments lists every instrument with its terms.
func (h *Handler) HandleListInstruments(ctx context.Context, _ mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	ctx, cancel := h.withTimeout(ctx, false)
	defer cancel()

	instruments, err := h.stores.Instruments.ListInstruments(ctx)
	if err != nil {
		return h.failure(ctx, "list_instruments", err), nil
	}

	views := make([]instrumentView, 0, len(instruments))
	for _, instrument := range instruments {
		views = append(views, toInstrumentView(instrument))
	}

	return jsonResult(views)
}
