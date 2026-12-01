package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"

	"github.com/jmoiron/sqlx"

	"github.com/rthomazel/mcp/investments_br/internal/domain"
	"github.com/rthomazel/mcp/pkg/pgdb"
)

const (
	// lockInstrumentSQL serializes the writers of one instrument.
	lockInstrumentSQL = `SELECT id FROM instruments WHERE id = $1 FOR UPDATE`

	lotSQL = `
SELECT l.instrument_id, o.effective_date
FROM lots l JOIN transactions o ON o.id = l.opening_transaction_id
WHERE l.id = $1`

	insertTransactionSQL = `
INSERT INTO transactions (instrument_id, lot_id, event_type, quantity_change, cash_amount, fee, executed_at,
	effective_date, notes)
VALUES ($1, NULLIF($2, 0), $3, $4::numeric, $5::numeric, $6::numeric, $7, $8, NULLIF($9, ''))
RETURNING id`

	insertLotSQL = `
INSERT INTO lots (instrument_id, opening_transaction_id, yield_at_purchase)
VALUES ($1, $2, NULLIF($3, '')::numeric)
RETURNING id`

	// lowestBalanceSQL is the lowest running units of a lot over its history in ledger order.
	lowestBalanceSQL = `
SELECT COALESCE(MIN(running), 0)::text FROM (
	SELECT SUM(t.quantity_change) OVER (ORDER BY t.effective_date, t.executed_at, t.id) AS running
	FROM transactions t
	WHERE t.lot_id = $1 OR t.id = (SELECT opening_transaction_id FROM lots WHERE id = $1)
) history`

	transactionColumns = `t.id, t.instrument_id, COALESCE(t.lot_id, opened.id, 0), t.event_type, t.quantity_change,
	t.cash_amount, t.fee, t.executed_at, t.effective_date, COALESCE(t.notes, '')`

	getTransactionSQL = `
SELECT ` + transactionColumns + `
FROM transactions t LEFT JOIN lots opened ON opened.opening_transaction_id = t.id
WHERE t.id = $1`

	listTransactionsSQL = `
SELECT ` + transactionColumns + `
FROM transactions t LEFT JOIN lots opened ON opened.opening_transaction_id = t.id
WHERE ($1::int IS NULL OR t.instrument_id = $1)
  AND ($2::bigint IS NULL OR t.lot_id = $2 OR opened.id = $2)
  AND ($3 = '' OR t.event_type = $3)
  AND ($4::date IS NULL OR t.effective_date >= $4)
  AND ($5::date IS NULL OR t.effective_date <= $5)
ORDER BY t.effective_date DESC, t.executed_at DESC, t.id DESC
LIMIT $6`

	listLotsSQL = `
SELECT l.id, l.instrument_id, o.effective_date, COALESCE(l.yield_at_purchase::text, ''), abs(o.cash_amount),
	o.quantity_change + COALESCE(SUM(t.quantity_change), 0)
FROM lots l
JOIN transactions o ON o.id = l.opening_transaction_id
LEFT JOIN transactions t ON t.lot_id = l.id
WHERE ($1::int IS NULL OR l.instrument_id = $1)
GROUP BY l.id, o.id
ORDER BY o.effective_date, l.id`
)

// RecordTransaction normalizes, validates and stores draft, with the lot it opens, in one transaction.
func (s *Store) RecordTransaction(ctx context.Context, draft domain.DraftTransaction) (domain.RecordResult, error) {
	draft = draft.Normalize()
	if err := draft.Validate(); err != nil {
		return domain.RecordResult{}, err
	}

	var id int64

	err := pgdb.WithTx(ctx, s.db, func(tx *sqlx.Tx) error {
		var err error

		id, err = recordTransaction(ctx, tx, draft)

		return err
	})
	if err != nil {
		switch {
		case errors.Is(err, domain.ErrInvalidInput), errors.Is(err, domain.ErrInstrumentNotFound),
			errors.Is(err, domain.ErrNegativeBalance):
			return domain.RecordResult{}, err
		case pgdb.IsCheckViolation(err):
			return domain.RecordResult{}, fmt.Errorf("%w: rejected by database check: %w", domain.ErrInvalidInput, err)
		}

		return domain.RecordResult{}, fmt.Errorf("recording transaction: %w", err)
	}

	var entry domain.Transaction

	if err := scanTransaction(s.db.QueryRowxContext(ctx, getTransactionSQL, id), &entry); err != nil {
		return domain.RecordResult{}, fmt.Errorf("reading transaction %d: %w", id, err)
	}

	slog.InfoContext(ctx, "transaction recorded", "id", id, "instrument_id", entry.InstrumentID, "event_type", entry.EventType, "lot_id", entry.LotID)

	return domain.RecordResult{Transaction: entry}, nil
}

func recordTransaction(ctx context.Context, tx *sqlx.Tx, draft domain.DraftTransaction) (int64, error) {
	if err := tx.QueryRowContext(ctx, lockInstrumentSQL, draft.InstrumentID).Scan(new(int)); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return 0, fmt.Errorf("%w: id %d", domain.ErrInstrumentNotFound, draft.InstrumentID)
		}

		return 0, fmt.Errorf("locking instrument: %w", err)
	}

	instrument, err := getInstrument(ctx, tx, draft.InstrumentID)
	if err != nil {
		return 0, err
	}

	if err := draft.ValidateFor(instrument); err != nil {
		return 0, err
	}

	if err := checkLot(ctx, tx, draft); err != nil {
		return 0, err
	}

	var id int64

	if err := tx.QueryRowContext(ctx, insertTransactionSQL, draft.InstrumentID, draft.LotID, draft.EventType,
		draft.QuantityChange, draft.CashAmount, draft.Fee, draft.ExecutedAt, draft.EffectiveDate, draft.Notes).Scan(&id); err != nil {
		return 0, err
	}

	lotID := draft.LotID

	if draft.Opens() {
		if err := tx.QueryRowContext(ctx, insertLotSQL, draft.InstrumentID, id, draft.YieldAtPurchase).Scan(&lotID); err != nil {
			return 0, err
		}
	}

	return id, checkBalance(ctx, tx, lotID)
}

// checkLot makes sure the lot an event names exists, is the instrument's and was opened by then.
func checkLot(ctx context.Context, tx *sqlx.Tx, draft domain.DraftTransaction) error {
	if draft.LotID == 0 {
		return nil
	}

	var (
		instrumentID int
		openedOn     sql.NullTime
	)

	err := tx.QueryRowContext(ctx, lotSQL, draft.LotID).Scan(&instrumentID, &openedOn)

	switch {
	case errors.Is(err, sql.ErrNoRows):
		return fmt.Errorf("%w: lot %d does not exist", domain.ErrInvalidInput, draft.LotID)
	case err != nil:
		return fmt.Errorf("reading lot: %w", err)
	case instrumentID != draft.InstrumentID:
		return fmt.Errorf("%w: lot %d belongs to another instrument", domain.ErrInvalidInput, draft.LotID)
	case draft.EffectiveDate.Before(openedOn.Time):
		return fmt.Errorf("%w: lot %d was opened after the effective date", domain.ErrInvalidInput, draft.LotID)
	}

	return nil
}

// checkBalance fails when the lot ever holds fewer than zero units in ledger order.
func checkBalance(ctx context.Context, tx *sqlx.Tx, lotID int64) error {
	if lotID == 0 {
		return nil
	}

	var lowest string

	if err := tx.QueryRowContext(ctx, lowestBalanceSQL, lotID).Scan(&lowest); err != nil {
		return fmt.Errorf("checking lot balance: %w", err)
	}

	if lowest[0] == '-' {
		return fmt.Errorf("%w: lot %d would hold %s units", domain.ErrNegativeBalance, lotID, lowest)
	}

	return nil
}

// ListTransactions returns the entries matching filter, newest first in ledger order.
func (s *Store) ListTransactions(ctx context.Context, filter domain.TransactionFilter) ([]domain.Transaction, error) {
	filter, err := filter.Normalize()
	if err != nil {
		return nil, err
	}

	rows, err := s.db.QueryxContext(ctx, listTransactionsSQL, filter.InstrumentID, filter.LotID, filter.EventType,
		filter.From, filter.To, filter.Limit)
	if err != nil {
		return nil, fmt.Errorf("listing transactions: %w", err)
	}
	defer func() { _ = rows.Close() }()

	transactions := []domain.Transaction{}

	for rows.Next() {
		var entry domain.Transaction
		if err := scanTransaction(rows, &entry); err != nil {
			return nil, fmt.Errorf("scanning transaction: %w", err)
		}

		transactions = append(transactions, entry)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("listing transactions: %w", err)
	}

	return transactions, nil
}

func scanTransaction(row scanner, entry *domain.Transaction) error {
	return row.Scan(&entry.ID, &entry.InstrumentID, &entry.LotID, &entry.EventType, &entry.QuantityChange,
		&entry.CashAmount, &entry.Fee, &entry.ExecutedAt, &entry.EffectiveDate, &entry.Notes)
}

// ListLots returns the lots matching filter, oldest first.
func (s *Store) ListLots(ctx context.Context, filter domain.LotFilter) ([]domain.Lot, error) {
	rows, err := s.db.QueryxContext(ctx, listLotsSQL, filter.InstrumentID)
	if err != nil {
		return nil, fmt.Errorf("listing lots: %w", err)
	}
	defer func() { _ = rows.Close() }()

	lots := []domain.Lot{}

	for rows.Next() {
		var lot domain.Lot
		if err := rows.Scan(&lot.ID, &lot.InstrumentID, &lot.OpenedOn, &lot.YieldAtPurchase, &lot.Principal, &lot.Units); err != nil {
			return nil, fmt.Errorf("scanning lot: %w", err)
		}

		lots = append(lots, lot)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("listing lots: %w", err)
	}

	return lots, nil
}
