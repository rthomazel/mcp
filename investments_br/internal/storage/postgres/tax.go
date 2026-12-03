package postgres

import (
	"context"
	"fmt"
	"time"

	"github.com/rthomazel/mcp/investments_br/internal/domain"
	"github.com/rthomazel/mcp/pkg/decimal"
)

// lotFactsSQL reads each lot opened by the date with what the ledger says of its units: what was bought, what is
// left, what was sold, and the value come-cotas took, at the quota of the day of each QUOTA_CUT.
const lotFactsSQL = `
SELECT l.id, l.instrument_id, o.effective_date, abs(o.cash_amount)::text, o.quantity_change::text,
       (o.quantity_change + COALESCE(sum(x.quantity_change), 0))::text,
       COALESCE(sum(-x.quantity_change) FILTER (WHERE x.event_type IN ('SALE', 'REDEMPTION')), 0)::text,
       COALESCE(sum(-x.quantity_change * p.price) FILTER (WHERE x.event_type = 'QUOTA_CUT'), 0)::text,
       COALESCE(bool_or(x.event_type = 'QUOTA_CUT' AND p.price IS NULL), false),
       COALESCE(sum(-x.cash_amount) FILTER (WHERE x.event_type = 'TAX'), 0)::text
FROM lots l
JOIN transactions o ON o.id = l.opening_transaction_id
LEFT JOIN transactions x ON x.lot_id = l.id AND x.effective_date <= $1
LEFT JOIN LATERAL (
	SELECT price FROM prices WHERE instrument_id = l.instrument_id AND date <= x.effective_date
	ORDER BY date DESC LIMIT 1
) p ON x.event_type = 'QUOTA_CUT'
WHERE o.effective_date <= $1 AND ($2::int IS NULL OR l.instrument_id = $2)
GROUP BY l.id, o.id
ORDER BY l.instrument_id, l.id`

// lotRow is what the ledger says of a lot on a date.
type lotRow struct {
	id          int64
	openedOn    time.Time
	cost        decimal.Decimal
	opened      decimal.Decimal
	units       decimal.Decimal
	sold        decimal.Decimal
	cutValue    decimal.Decimal
	cutUnpriced bool
	// taxPaid is the tax of TAX entries on the lot: come-cotas taken in the past with no units cut on record.
	taxPaid decimal.Decimal
}

func (s *Store) lotsOn(ctx context.Context, date time.Time, instrumentID *int) (map[int][]lotRow, error) {
	rows, err := s.db.QueryxContext(ctx, lotFactsSQL, date, instrumentID)
	if err != nil {
		return nil, fmt.Errorf("reading lots: %w", err)
	}
	defer func() { _ = rows.Close() }()

	lots := map[int][]lotRow{}

	for rows.Next() {
		var (
			instrument int
			lot        lotRow
		)

		if err := rows.Scan(&lot.id, &instrument, &lot.openedOn, &lot.cost, &lot.opened, &lot.units, &lot.sold,
			&lot.cutValue, &lot.cutUnpriced, &lot.taxPaid); err != nil {
			return nil, fmt.Errorf("scanning lot: %w", err)
		}

		lots[instrument] = append(lots[instrument], lot)
	}

	return lots, rows.Err()
}

// applyTax works out the estimated tax and the net value of a valuation from the rule of the instrument's tax
// category, lot by lot; when it cannot, the net is withheld with the reason.
func (s *Store) applyTax(valuation *domain.Valuation, holding held, all books) error {
	reason, err := s.tax(valuation, holding, all)
	if err != nil {
		return err
	}

	if reason != "" {
		valuation.EstimatedTax, valuation.NetValue, valuation.Lots = "", "", nil
		valuation.NetWithheld = reason
	}

	return nil
}

// tax returns why the net is withheld, empty when it was worked out.
func (s *Store) tax(valuation *domain.Valuation, holding held, all books) (string, error) {
	switch {
	case valuation.GrossValue == "":
		return "there is no gross value", nil
	case holding.class == domain.ClassLiability:
		return "", settle(valuation, "0")
	case holding.taxBasis == domain.TaxBasisUnknown:
		return "the tax basis of the instrument is unknown", nil
	}

	rule, ok := s.settings.TaxRules.Rule(holding.taxCategory)

	switch {
	case !ok:
		return fmt.Sprintf("there is no tax rule for the category %s", holding.taxCategory), nil
	case rule.Kind == domain.TaxKindWithheld:
		return fmt.Sprintf("the tax rule of the category %s is withheld", holding.taxCategory), nil
	case rule.Kind == domain.TaxKindExempt:
		return "", settle(valuation, "0")
	}

	var (
		facts  []domain.LotFacts
		reason string
	)

	switch holding.method {
	case domain.MethodMarked:
		facts, reason = markedFacts(rule, all.lots[holding.id], all.marked[holding.id])
	case domain.MethodAccrual:
		facts, reason = accrualFacts(all.accrual[holding.id])
	default:
		reason = "a reported value has no lots to tax"
	}

	if reason != "" {
		return reason, nil
	}

	total := domain.Amount{}

	for _, lot := range facts {
		tax, err := rule.Tax(lot, valuation.Date)
		if err != nil {
			return "", fmt.Errorf("taxing lot %d: %w", lot.LotID, err)
		}

		amount, err := domain.NewAmount(tax.EstimatedTax)
		if err != nil {
			return "", err
		}

		total = total.Plus(amount)
		valuation.Lots = append(valuation.Lots, tax)
	}

	return "", settle(valuation, total.Text())
}

// settle sets the tax and the net, the gross less the tax.
func settle(valuation *domain.Valuation, tax decimal.Decimal) error {
	gross, err := domain.NewAmount(valuation.GrossValue)
	if err != nil {
		return err
	}

	owed, err := domain.NewAmount(tax)
	if err != nil {
		return err
	}

	valuation.EstimatedTax, valuation.NetValue = tax, gross.Minus(owed).Text()

	return nil
}

// markedFacts are the figures of each lot of a marked holding that still has units. With a rule that credits
// come-cotas, the units it took count as sold at the quota of their day, and that value as tax paid, as does any TAX
// entry on the lot; without one they are written off with their cost.
func markedFacts(rule domain.TaxRule, lots []lotRow, row markedRow) ([]domain.LotFacts, string) {
	var facts []domain.LotFacts

	for _, lot := range lots {
		units, err := domain.NewAmount(lot.units)
		if err != nil {
			return nil, err.Error()
		}

		if units.Sign() <= 0 {
			continue
		}

		if !row.price.Valid {
			return nil, "there is no price"
		}

		if lot.cutUnpriced {
			return nil, "a come-cotas has no quota on its date"
		}

		held, err := lotFacts(rule, lot, units, row.price.String)
		if err != nil {
			return nil, err.Error()
		}

		facts = append(facts, held)
	}

	return facts, ""
}

func lotFacts(rule domain.TaxRule, lot lotRow, units domain.Amount, price string) (domain.LotFacts, error) {
	facts := domain.LotFacts{LotID: lot.id, OpenedOn: lot.openedOn, Paid: "0"}

	cost, err := domain.NewAmount(lot.cost)
	if err != nil {
		return facts, err
	}

	opened, err := domain.NewAmount(lot.opened)
	if err != nil {
		return facts, err
	}

	value, err := units.Times(decimal.Decimal(price))
	if err != nil {
		return facts, err
	}

	if !rule.Credit {
		facts.Cost, facts.Value = cost.Ratio(units, opened).Text(), value.Text()

		return facts, nil
	}

	sold, err := domain.NewAmount(lot.sold)
	if err != nil {
		return facts, err
	}

	cut, err := domain.NewAmount(lot.cutValue)
	if err != nil {
		return facts, err
	}

	taxPaid, err := domain.NewAmount(lot.taxPaid)
	if err != nil {
		return facts, err
	}

	kept := opened.Minus(sold)
	facts.Cost, facts.Value, facts.Paid = cost.Ratio(kept, opened).Text(), value.Plus(cut).Text(), cut.Plus(taxPaid).Text()

	return facts, nil
}

// accrualFacts are the figures of each lot of an accrual holding: the value of the lot against its principal.
// A lot that paid anything out, or a coupon placed on no lot, withholds the net.
func accrualFacts(row accrualRow) ([]domain.LotFacts, string) {
	if row.unresolved > 0 {
		return nil, "a coupon is placed on no lot, so the tax of what was paid is not modelled"
	}

	facts := make([]domain.LotFacts, 0, len(row.lots))

	for _, lot := range row.lots {
		if lot.paidOut {
			return nil, "a lot has paid out amortization, redemption or coupons, and the tax of that is not modelled"
		}

		facts = append(facts, domain.LotFacts{LotID: lot.id, OpenedOn: lot.openedOn, Cost: lot.principal, Value: lot.gross, Paid: "0"})
	}

	return facts, ""
}
