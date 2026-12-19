package handlers

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/mark3labs/mcp-go/mcp"

	"github.com/rthomazel/mcp/investments_us/internal/domain"
)

// HandleRecordInstrumentIdentity records a legal identity change for an instrument.
func (h *Handler) HandleRecordInstrumentIdentity(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	const tool = "record_instrument_identity"

	name, err := requireString(req, "name")
	if err != nil {
		return h.failure(ctx, tool, err), nil
	}

	effective, err := requireDate(req, "effective_date")
	if err != nil {
		return h.failure(ctx, tool, err), nil
	}

	identifiers, err := parseIdentifiers(req)
	if err != nil {
		return h.failure(ctx, tool, err), nil
	}

	ctx, cancel := h.withTimeout(ctx, false)
	defer cancel()

	instrument, err := h.resolveInstrument(ctx, req.GetString("symbol", ""), req.GetString("exchange", ""))
	if err != nil {
		return h.failure(ctx, tool, err), nil
	}

	identity, err := h.store.RecordInstrumentIdentity(ctx, domain.DraftIdentity{
		InstrumentID: instrument.ID, Name: name, Identifiers: identifiers,
		EffectiveDate: effective, Note: req.GetString("note", ""),
	})
	if err != nil {
		return h.failure(ctx, tool, err), nil
	}

	return jsonResult(toIdentityView(identity))
}

// HandleGetInstrumentIdentities returns one instrument's identity history.
func (h *Handler) HandleGetInstrumentIdentities(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	const tool = "get_instrument_identities"

	ctx, cancel := h.withTimeout(ctx, false)
	defer cancel()

	instrument, err := h.resolveInstrument(ctx, req.GetString("symbol", ""), req.GetString("exchange", ""))
	if err != nil {
		return h.failure(ctx, tool, err), nil
	}

	identities, err := h.store.ListInstrumentIdentities(ctx, instrument.ID)
	if err != nil {
		return h.failure(ctx, tool, err), nil
	}

	views := make([]identityView, 0, len(identities))
	for _, identity := range identities {
		views = append(views, toIdentityView(identity))
	}

	return jsonResult(struct {
		Symbol     string         `json:"symbol"`
		Exchange   string         `json:"exchange"`
		Identities []identityView `json:"identities"`
	}{instrument.Symbol, instrument.Exchange, views})
}

// HandleFindInstrumentByIdentifier resolves a security identifier to the
// instrument that held it on a date.
func (h *Handler) HandleFindInstrumentByIdentifier(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	const tool = "find_instrument_by_identifier"

	idType, err := requireString(req, "type")
	if err != nil {
		return h.failure(ctx, tool, err), nil
	}

	value, err := requireString(req, "value")
	if err != nil {
		return h.failure(ctx, tool, err), nil
	}

	date, err := requireDate(req, "date")
	if err != nil {
		return h.failure(ctx, tool, err), nil
	}

	ctx, cancel := h.withTimeout(ctx, false)
	defer cancel()

	instrument, err := h.store.FindInstrumentByIdentifier(ctx, domain.Identifier{Type: idType, Value: value}, date)
	if err != nil {
		return h.failure(ctx, tool, err), nil
	}

	if instrument == nil {
		return jsonResult(struct {
			Instrument *instrumentView `json:"instrument"`
		}{})
	}

	view := toInstrumentView(*instrument)

	return jsonResult(struct {
		Instrument *instrumentView `json:"instrument"`
	}{&view})
}

// parseIdentifiers reads the optional identifiers array of type and value objects.
func parseIdentifiers(req mcp.CallToolRequest) ([]domain.Identifier, error) {
	raw, present := req.GetArguments()["identifiers"]
	if !present || raw == nil {
		return nil, nil
	}

	encoded, err := json.Marshal(raw)
	if err != nil {
		return nil, fmt.Errorf("%w: identifiers must be an array of type and value objects", domain.ErrInvalidInput)
	}

	var parsed []identifierView
	if err := json.Unmarshal(encoded, &parsed); err != nil {
		return nil, fmt.Errorf("%w: identifiers must be an array of type and value objects", domain.ErrInvalidInput)
	}

	identifiers := make([]domain.Identifier, 0, len(parsed))
	for _, identifier := range parsed {
		identifiers = append(identifiers, domain.Identifier{Type: identifier.Type, Value: identifier.Value})
	}

	return identifiers, nil
}
