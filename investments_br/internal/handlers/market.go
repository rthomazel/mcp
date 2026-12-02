package handlers

import (
	"context"

	"github.com/mark3labs/mcp-go/mcp"

	"github.com/rthomazel/mcp/investments_br/internal/domain"
)

// HandleGetPrices lists stored prices, newest first.
func (h *Handler) HandleGetPrices(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	const tool = "get_prices"

	id, err := instrumentID(req)
	if err != nil {
		return h.failure(ctx, tool, err), nil
	}

	filter := domain.PriceFilter{InstrumentID: id, Limit: req.GetInt("limit", 0)}

	if filter.From, err = optionalDate(req, "from"); err != nil {
		return h.failure(ctx, tool, err), nil
	}

	if filter.To, err = optionalDate(req, "to"); err != nil {
		return h.failure(ctx, tool, err), nil
	}

	ctx, cancel := h.withTimeout(ctx, false)
	defer cancel()

	prices, err := h.stores.Prices.ListPrices(ctx, filter)
	if err != nil {
		return h.failure(ctx, tool, err), nil
	}

	views := make([]priceView, 0, len(prices))
	for _, price := range prices {
		views = append(views, toPriceView(price))
	}

	return jsonResult(views)
}

// HandleRecordPrice stores the price of a marked instrument on a date.
func (h *Handler) HandleRecordPrice(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	const tool = "record_price"

	price, err := parsePrice(req)
	if err != nil {
		return h.failure(ctx, tool, err), nil
	}

	ctx, cancel := h.withTimeout(ctx, false)
	defer cancel()

	if _, err := h.stores.Prices.UpsertPrices(ctx, []domain.Price{price}); err != nil {
		return h.failure(ctx, tool, err), nil
	}

	return jsonResult(h.rebuildNote(ctx, price.Date))
}

func parsePrice(req mcp.CallToolRequest) (domain.Price, error) {
	var price domain.Price

	var err error

	if price.InstrumentID, err = instrumentID(req); err != nil {
		return price, err
	}

	if price.Date, err = requireDate(req, "date"); err != nil {
		return price, err
	}

	if price.Price, err = requireDecimal(req, "price"); err != nil {
		return price, err
	}

	price.High = decimalText(req, "high")
	price.Low = decimalText(req, "low")

	if volume, ok := req.GetArguments()["volume"]; ok && volume != nil {
		value := int64(req.GetInt("volume", 0))
		price.Volume = &value
	}

	return price, nil
}

// HandleGetRates lists stored rates, with the gaps of the range when an index and a range are named.
func (h *Handler) HandleGetRates(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	const tool = "get_rates"

	filter := domain.RateFilter{IndexName: text(req, "index_name"), Limit: req.GetInt("limit", 0)}

	var err error

	if filter.From, err = optionalDate(req, "from"); err != nil {
		return h.failure(ctx, tool, err), nil
	}

	if filter.To, err = optionalDate(req, "to"); err != nil {
		return h.failure(ctx, tool, err), nil
	}

	ctx, cancel := h.withTimeout(ctx, false)
	defer cancel()

	rates, err := h.stores.Rates.ListRates(ctx, filter)
	if err != nil {
		return h.failure(ctx, tool, err), nil
	}

	view := ratesView{Rates: make([]rateView, 0, len(rates))}
	for _, rate := range rates {
		view.Rates = append(view.Rates, rateView{IndexName: rate.IndexName, Date: formatDate(rate.Date), Value: string(rate.Value)})
	}

	if filter.IndexName != "" && filter.From != nil && filter.To != nil {
		gaps, err := h.stores.Rates.RateGaps(ctx, filter.IndexName, *filter.From, *filter.To)
		if err != nil {
			return h.failure(ctx, tool, err), nil
		}

		view.Gaps = &gapsView{Missing: dateTexts(gaps.Missing), Unexpected: dateTexts(gaps.Unexpected)}
	}

	return jsonResult(view)
}

// HandleRecordRate stores one index rate.
func (h *Handler) HandleRecordRate(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	const tool = "record_rate"

	rate := domain.Rate{IndexName: text(req, "index_name")}

	var err error

	if rate.IndexName, err = requireString(req, "index_name"); err != nil {
		return h.failure(ctx, tool, err), nil
	}

	if rate.Date, err = requireDate(req, "date"); err != nil {
		return h.failure(ctx, tool, err), nil
	}

	if rate.Value, err = requireDecimal(req, "value"); err != nil {
		return h.failure(ctx, tool, err), nil
	}

	ctx, cancel := h.withTimeout(ctx, false)
	defer cancel()

	if _, err := h.stores.Rates.UpsertRates(ctx, []domain.Rate{rate}); err != nil {
		return h.failure(ctx, tool, err), nil
	}

	return jsonResult(h.rebuildNote(ctx, rate.Date))
}

// HandleRefreshRates runs the rates job now.
func (h *Handler) HandleRefreshRates(ctx context.Context, _ mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	return h.refresh(ctx, "refresh_rates", h.jobs.Rates, domain.DataTypeRates)
}

// HandleRefreshPrices runs the price job now.
func (h *Handler) HandleRefreshPrices(ctx context.Context, _ mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	return h.refresh(ctx, "refresh_prices", h.jobs.Prices, domain.DataTypePrices)
}

// refresh runs a job and reports its latest update.
func (h *Handler) refresh(ctx context.Context, tool string, job Runner, dataType string) (*mcp.CallToolResult, error) {
	ctx, cancel := h.withTimeout(ctx, true)
	defer cancel()

	if err := job.Run(ctx); err != nil {
		return h.failure(ctx, tool, err), nil
	}

	return h.latestUpdate(ctx, tool, dataType)
}
