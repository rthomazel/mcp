package domain

import "github.com/rthomazel/mcp/pkg/decimal"

// Totals are the sums of a set of holdings on a date. A sum is empty when a holding in the set lacks the
// figure, so a total is never partial: Unvalued and NetWithheld count the holdings left out, Incomplete
// those with reasons.
type Totals struct {
	GrossValue   decimal.Decimal // empty when a holding has no gross value
	EstimatedTax decimal.Decimal // empty when a holding's net is withheld
	NetValue     decimal.Decimal // empty when a holding's net is withheld
	// AssetsGross is the value of the assets as the operator's app counts it: a credit security at its market
	// value, every other holding at its gross value, a liability left out. Empty when a holding has no gross value.
	AssetsGross decimal.Decimal
	// Liabilities is the sum of the liabilities, negative. Empty when a holding has no gross value.
	Liabilities decimal.Decimal
	// NetWorth is AssetsGross plus Liabilities. Empty when a holding has no gross value.
	NetWorth    decimal.Decimal
	Holdings    int
	Unvalued    int
	NetWithheld int
	Incomplete  int
}

// figures are the amounts of one holding that totals add up.
type figures struct {
	gross, tax, net decimal.Decimal
	market          decimal.Decimal
	withheld        bool
	incomplete      bool
}

// SumValuations adds up the valuations. Returns ErrInvalidInput for an amount that is not a number.
func SumValuations(valuations []Valuation) (Totals, error) {
	rows := make([]figures, 0, len(valuations))

	for _, v := range valuations {
		rows = append(rows, figures{
			gross: v.GrossValue, tax: v.EstimatedTax, net: v.NetValue, market: v.MarketValue,
			withheld: v.NetWithheld != "", incomplete: len(v.Incomplete) > 0,
		})
	}

	return sum(rows)
}

// SumSnapshots adds up the snapshots, which are meant to be those of one business day.
// Returns ErrInvalidInput for an amount that is not a number.
func SumSnapshots(snapshots []Snapshot) (Totals, error) {
	rows := make([]figures, 0, len(snapshots))

	for _, s := range snapshots {
		rows = append(rows, figures{
			gross: s.GrossValue, tax: s.EstimatedTax, net: s.NetValue, market: s.MarketValue,
			withheld: s.NetWithheld != "", incomplete: len(s.Incomplete) > 0,
		})
	}

	return sum(rows)
}

func sum(rows []figures) (Totals, error) {
	totals := Totals{Holdings: len(rows)}

	var gross, tax, net, assets, liabilities Amount

	for _, row := range rows {
		if row.incomplete {
			totals.Incomplete++
		}

		if row.gross == "" {
			totals.Unvalued++
		}

		if row.withheld || row.net == "" {
			totals.NetWithheld++
		}

		var err error

		if gross, err = add(gross, row.gross); err != nil {
			return Totals{}, err
		}

		if tax, err = add(tax, row.tax); err != nil {
			return Totals{}, err
		}

		if assets, liabilities, err = addSide(assets, liabilities, row); err != nil {
			return Totals{}, err
		}

		if net, err = add(net, row.net); err != nil {
			return Totals{}, err
		}
	}

	if totals.Unvalued == 0 {
		totals.GrossValue = gross.Text()
		totals.AssetsGross, totals.Liabilities = assets.Text(), liabilities.Text()
		totals.NetWorth = assets.Plus(liabilities).Text()
	}

	if totals.NetWithheld == 0 {
		totals.EstimatedTax, totals.NetValue = tax.Text(), net.Text()
	}

	return totals, nil
}

func add(total Amount, text decimal.Decimal) (Amount, error) {
	amount, err := NewAmount(text)
	if err != nil {
		return total, err
	}

	return total.Plus(amount), nil
}

// addSide adds the holding to the assets, at its market value when it has one, or to the liabilities when its
// gross value is negative. A holding with no gross value adds nothing; the totals are left empty for it.
func addSide(assets, liabilities Amount, row figures) (Amount, Amount, error) {
	if row.gross == "" {
		return assets, liabilities, nil
	}

	gross, err := NewAmount(row.gross)
	if err != nil {
		return assets, liabilities, err
	}

	if gross.Sign() < 0 {
		return assets, liabilities.Plus(gross), nil
	}

	value := gross

	if row.market != "" {
		if value, err = NewAmount(row.market); err != nil {
			return assets, liabilities, err
		}
	}

	return assets.Plus(value), liabilities, nil
}
