package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"

	"github.com/jmoiron/sqlx"

	"github.com/rthomazel/mcp/investments_br/internal/domain"
	"github.com/rthomazel/mcp/pkg/decimal"
	"github.com/rthomazel/mcp/pkg/pgdb"
)

const (
	instrumentColumns = `i.id, i.class, i.name, i.valuation_method, i.tax_category, i.tax_basis,
	COALESCE(i.ticker, ''), COALESCE(i.cnpj, ''), COALESCE(i.subclass, ''),
	COALESCE(i.maturity_class, ''), COALESCE(i.reference, ''), COALESCE(i.against_instrument_id, 0)`

	termsColumns = `t.instrument_id, t.index_name, t.index_percent, t.spread_rate, t.issue_date,
	t.maturity_date, t.face_value, t.coupon_frequency, COALESCE(t.coupon_day, 0), t.amortization`

	insertInstrumentSQL = `
INSERT INTO instruments (class, name, valuation_method, tax_category, tax_basis, ticker, cnpj, subclass,
	maturity_class, reference, against_instrument_id)
VALUES ($1, $2, $3, $4, $5, NULLIF($6, ''), NULLIF($7, ''), NULLIF($8, ''), NULLIF($9, ''), NULLIF($10, ''), NULLIF($11, 0))
RETURNING id`

	insertTermsSQL = `
INSERT INTO accrual_terms (instrument_id, index_name, index_percent, spread_rate, issue_date, maturity_date,
	face_value, coupon_frequency, coupon_day, amortization)
VALUES ($1, $2, $3::numeric, $4::numeric, $5, $6, NULLIF($7, '')::numeric, $8, NULLIF($9, 0), $10)`

	againstClassSQL = `SELECT class FROM instruments WHERE id = $1`

	getInstrumentSQL = `SELECT ` + instrumentColumns + ` FROM instruments i WHERE i.id = $1`

	listInstrumentsSQL = `SELECT ` + instrumentColumns + ` FROM instruments i ORDER BY i.name, i.id`

	getTermsSQL = `SELECT ` + termsColumns + ` FROM accrual_terms t WHERE t.instrument_id = $1`

	listTermsSQL = `SELECT ` + termsColumns + ` FROM accrual_terms t`
)

// RegisterInstrument normalizes, validates and inserts draft with its terms, or none of them.
func (s *Store) RegisterInstrument(ctx context.Context, draft domain.Instrument) (domain.Instrument, error) {
	draft = draft.Normalize()
	if err := draft.Validate(); err != nil {
		return domain.Instrument{}, err
	}

	var id int

	err := pgdb.WithTx(ctx, s.db, func(tx *sqlx.Tx) error {
		if err := checkAgainst(ctx, tx, draft); err != nil {
			return err
		}

		if err := tx.QueryRowContext(ctx, insertInstrumentSQL, draft.Class, draft.Name, draft.ValuationMethod,
			draft.TaxCategory, draft.TaxBasis, draft.Ticker, draft.CNPJ, draft.Subclass, draft.MaturityClass,
			draft.Reference, draft.AgainstInstrumentID).Scan(&id); err != nil {
			return err
		}

		if draft.Terms == nil {
			return nil
		}

		terms := draft.Terms
		_, err := tx.ExecContext(ctx, insertTermsSQL, id, terms.IndexName, terms.IndexPercent, terms.SpreadRate,
			terms.IssueDate, nullDate(terms.MaturityDate), terms.FaceValue, terms.CouponFrequency, terms.CouponDay,
			terms.Amortization)

		return err
	})
	if err != nil {
		switch {
		case errors.Is(err, domain.ErrInvalidInput):
			return domain.Instrument{}, err
		case pgdb.IsUniqueViolation(err):
			return domain.Instrument{}, fmt.Errorf("%w: %s", domain.ErrInstrumentExists, draft.Name)
		case pgdb.IsCheckViolation(err):
			return domain.Instrument{}, fmt.Errorf("%w: rejected by database check: %w", domain.ErrInvalidInput, err)
		}

		return domain.Instrument{}, fmt.Errorf("registering instrument: %w", err)
	}

	slog.InfoContext(ctx, "instrument registered", "id", id, "class", draft.Class, "name", draft.Name)

	return s.GetInstrument(ctx, id)
}

// checkAgainst makes sure the asset a debt is against exists and is not a liability.
func checkAgainst(ctx context.Context, tx *sqlx.Tx, draft domain.Instrument) error {
	if draft.AgainstInstrumentID == 0 {
		return nil
	}

	var class string

	err := tx.QueryRowContext(ctx, againstClassSQL, draft.AgainstInstrumentID).Scan(&class)

	switch {
	case errors.Is(err, sql.ErrNoRows):
		return fmt.Errorf("%w: against instrument %d is not registered", domain.ErrInvalidInput, draft.AgainstInstrumentID)
	case err != nil:
		return err
	case class == domain.ClassLiability:
		return fmt.Errorf("%w: against instrument %d is a liability", domain.ErrInvalidInput, draft.AgainstInstrumentID)
	}

	return nil
}

// GetInstrument returns the instrument with its terms, or ErrInstrumentNotFound.
func (s *Store) GetInstrument(ctx context.Context, id int) (domain.Instrument, error) {
	return getInstrument(ctx, s.db, id)
}

func getInstrument(ctx context.Context, queryer sqlx.QueryerContext, id int) (domain.Instrument, error) {
	var instrument domain.Instrument

	err := scanInstrument(queryer.QueryRowxContext(ctx, getInstrumentSQL, id), &instrument)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.Instrument{}, fmt.Errorf("%w: id %d", domain.ErrInstrumentNotFound, id)
	}

	if err != nil {
		return domain.Instrument{}, fmt.Errorf("getting instrument: %w", err)
	}

	terms := &domain.AccrualTerms{}

	switch _, err := scanTerms(queryer.QueryRowxContext(ctx, getTermsSQL, id), terms); {
	case errors.Is(err, sql.ErrNoRows):
		return instrument, nil
	case err != nil:
		return domain.Instrument{}, fmt.Errorf("getting terms: %w", err)
	}

	instrument.Terms = terms

	return instrument, nil
}

// ListInstruments returns every instrument with its terms, ordered by name, then id.
func (s *Store) ListInstruments(ctx context.Context) ([]domain.Instrument, error) {
	rows, err := s.db.QueryxContext(ctx, listInstrumentsSQL)
	if err != nil {
		return nil, fmt.Errorf("listing instruments: %w", err)
	}
	defer func() { _ = rows.Close() }()

	instruments := []domain.Instrument{}

	for rows.Next() {
		var instrument domain.Instrument
		if err := scanInstrument(rows, &instrument); err != nil {
			return nil, fmt.Errorf("scanning instrument: %w", err)
		}

		instruments = append(instruments, instrument)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("listing instruments: %w", err)
	}

	terms, err := s.listTerms(ctx)
	if err != nil {
		return nil, err
	}

	for index := range instruments {
		instruments[index].Terms = terms[instruments[index].ID]
	}

	return instruments, nil
}

// listTerms returns the terms of every instrument that has them, by instrument id.
func (s *Store) listTerms(ctx context.Context) (map[int]*domain.AccrualTerms, error) {
	rows, err := s.db.QueryxContext(ctx, listTermsSQL)
	if err != nil {
		return nil, fmt.Errorf("listing terms: %w", err)
	}
	defer func() { _ = rows.Close() }()

	terms := map[int]*domain.AccrualTerms{}

	for rows.Next() {
		item := &domain.AccrualTerms{}

		id, err := scanTerms(rows, item)
		if err != nil {
			return nil, fmt.Errorf("scanning terms: %w", err)
		}

		terms[id] = item
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("listing terms: %w", err)
	}

	return terms, nil
}

type scanner interface{ Scan(dest ...any) error }

func scanInstrument(row scanner, instrument *domain.Instrument) error {
	return row.Scan(&instrument.ID, &instrument.Class, &instrument.Name, &instrument.ValuationMethod,
		&instrument.TaxCategory, &instrument.TaxBasis, &instrument.Ticker, &instrument.CNPJ, &instrument.Subclass,
		&instrument.MaturityClass, &instrument.Reference, &instrument.AgainstInstrumentID)
}

// scanTerms reads one terms row into terms and returns its instrument id.
func scanTerms(row scanner, terms *domain.AccrualTerms) (int, error) {
	var (
		id       int
		maturity sql.NullTime
		face     sql.NullString
	)

	err := row.Scan(&id, &terms.IndexName, &terms.IndexPercent, &terms.SpreadRate, &terms.IssueDate, &maturity,
		&face, &terms.CouponFrequency, &terms.CouponDay, &terms.Amortization)
	if err != nil {
		return 0, err
	}

	if maturity.Valid {
		terms.MaturityDate = maturity.Time
	}

	terms.FaceValue = decimal.Decimal(face.String)

	return id, nil
}

// nullDate is NULL for the zero date.
func nullDate(date decimal.Date) sql.NullTime {
	return sql.NullTime{Time: date, Valid: !date.IsZero()}
}
