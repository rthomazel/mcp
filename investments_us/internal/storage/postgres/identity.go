package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/jmoiron/sqlx"

	"github.com/rthomazel/mcp/investments_us/internal/domain"
)

const (
	// Serializes identity writers, so the cross-instrument identifier check
	// cannot race with another writer.
	lockIdentitiesSQL = `SELECT pg_advisory_xact_lock(hashtext('instrument_identities'))`

	currentIdentitySQL = `
SELECT id, name, valid_from FROM instrument_identities
WHERE instrument_id = $1 AND valid_to IS NULL`

	closeIdentitySQL = `UPDATE instrument_identities SET valid_to = $2::date - 1 WHERE id = $1`

	identifierHolderSQL = `
SELECT i.symbol, i.exchange
FROM instrument_identifiers f
JOIN instrument_identities d ON d.id = f.identity_id
JOIN instruments i ON i.id = d.instrument_id
WHERE f.id_type = $1 AND f.value = $2 AND d.instrument_id <> $3
  AND (d.valid_to IS NULL OR d.valid_to >= $4::date)
LIMIT 1`

	insertIdentitySQL = `
INSERT INTO instrument_identities (instrument_id, name, valid_from, note)
VALUES ($1, $2, $3, NULLIF($4, ''))
RETURNING id`

	insertIdentifierSQL = `INSERT INTO instrument_identifiers (identity_id, id_type, value) VALUES ($1, $2, $3)`

	renameInstrumentSQL = `UPDATE instruments SET name = $2 WHERE id = $1`

	identityIdentifiersSQL = `SELECT id_type, value FROM instrument_identifiers WHERE identity_id = $1 ORDER BY id_type`

	listIdentitiesSQL = `
SELECT id, name, valid_from, valid_to, COALESCE(note, '')
FROM instrument_identities
WHERE instrument_id = $1
ORDER BY valid_from`

	listIdentifiersSQL = `
SELECT f.identity_id, f.id_type, f.value
FROM instrument_identifiers f
JOIN instrument_identities d ON d.id = f.identity_id
WHERE d.instrument_id = $1
ORDER BY f.id_type`

	currentIdentifiersSQL = `
SELECT d.instrument_id, f.id_type, f.value
FROM instrument_identities d
JOIN instrument_identifiers f ON f.identity_id = d.id
WHERE d.valid_to IS NULL
ORDER BY d.instrument_id, f.id_type`

	findByIdentifierSQL = `
SELECT i.id, i.symbol, i.exchange, i.name, i.currency, i.instrument_type
FROM instrument_identifiers f
JOIN instrument_identities d ON d.id = f.identity_id
JOIN instruments i ON i.id = d.instrument_id
WHERE f.id_type = $1 AND f.value = $2
  AND d.valid_from <= $3::date AND (d.valid_to IS NULL OR d.valid_to >= $3::date)`
)

// RecordInstrumentIdentity validates draft and appends it to the instrument's
// identity chain, closing the current identity the day before.
func (s *Store) RecordInstrumentIdentity(ctx context.Context, draft domain.DraftIdentity) (domain.Identity, error) {
	draft = draft.Normalize()
	if err := draft.Validate(); err != nil {
		return domain.Identity{}, err
	}

	err := s.withTx(ctx, func(tx *sqlx.Tx) error {
		var lockedID int
		if err := tx.QueryRowxContext(ctx, lockInstrumentSQL, draft.InstrumentID).Scan(&lockedID); err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return fmt.Errorf("%w: id %d", domain.ErrInstrumentNotFound, draft.InstrumentID)
			}

			return fmt.Errorf("locking instrument: %w", err)
		}

		if _, err := tx.ExecContext(ctx, lockIdentitiesSQL); err != nil {
			return fmt.Errorf("locking identities: %w", err)
		}

		if err := closeCurrentIdentity(ctx, tx, draft); err != nil {
			return err
		}

		if err := checkIdentifiersFree(ctx, tx, draft); err != nil {
			return err
		}

		return insertIdentity(ctx, tx, draft)
	})
	if err != nil {
		return domain.Identity{}, err
	}

	return domain.Identity{
		Name: draft.Name, Identifiers: draft.Identifiers, ValidFrom: draft.EffectiveDate, Note: draft.Note,
	}, nil
}

// closeCurrentIdentity ends the instrument's open identity the day before the
// draft starts. It rejects a draft that does not start after it or repeats it.
func closeCurrentIdentity(ctx context.Context, tx *sqlx.Tx, draft domain.DraftIdentity) error {
	var (
		currentID   int64
		currentName string
		validFrom   time.Time
	)

	err := tx.QueryRowxContext(ctx, currentIdentitySQL, draft.InstrumentID).Scan(&currentID, &currentName, &validFrom)
	if errors.Is(err, sql.ErrNoRows) {
		return nil
	}

	if err != nil {
		return fmt.Errorf("reading current identity: %w", err)
	}

	if !draft.EffectiveDate.After(validFrom) {
		return fmt.Errorf("%w: the current identity starts %s, a change must take effect after it",
			domain.ErrInvalidInput, validFrom.Format(time.DateOnly))
	}

	current, err := identityIdentifiers(ctx, tx, currentID)
	if err != nil {
		return err
	}

	if draft.SameAs(currentName, current) {
		return fmt.Errorf("%w: the name and identifiers are those of the current identity", domain.ErrInvalidInput)
	}

	if _, err := tx.ExecContext(ctx, closeIdentitySQL, currentID, draft.EffectiveDate); err != nil {
		return fmt.Errorf("closing current identity: %w", err)
	}

	return nil
}

func identityIdentifiers(ctx context.Context, tx *sqlx.Tx, identityID int64) ([]domain.Identifier, error) {
	var identifiers []domain.Identifier

	rows, err := tx.QueryxContext(ctx, identityIdentifiersSQL, identityID)
	if err != nil {
		return nil, fmt.Errorf("reading identifiers: %w", err)
	}
	defer func() { _ = rows.Close() }()

	for rows.Next() {
		var identifier domain.Identifier
		if err := rows.Scan(&identifier.Type, &identifier.Value); err != nil {
			return nil, fmt.Errorf("scanning identifier: %w", err)
		}

		identifiers = append(identifiers, identifier)
	}

	return identifiers, rows.Err()
}

// checkIdentifiersFree rejects an identifier another instrument holds at any
// time from the draft's effective date on.
func checkIdentifiersFree(ctx context.Context, tx *sqlx.Tx, draft domain.DraftIdentity) error {
	for _, identifier := range draft.Identifiers {
		var symbol, exchange string

		err := tx.QueryRowxContext(ctx, identifierHolderSQL,
			identifier.Type, identifier.Value, draft.InstrumentID, draft.EffectiveDate).Scan(&symbol, &exchange)
		if errors.Is(err, sql.ErrNoRows) {
			continue
		}

		if err != nil {
			return fmt.Errorf("checking identifier %s: %w", identifier.Type, err)
		}

		return fmt.Errorf("%w: %s %s is held by %s on %s from %s on",
			domain.ErrInvalidInput, identifier.Type, identifier.Value, symbol, exchange, draft.EffectiveDate.Format(time.DateOnly))
	}

	return nil
}

func insertIdentity(ctx context.Context, tx *sqlx.Tx, draft domain.DraftIdentity) error {
	var identityID int64
	if err := tx.QueryRowxContext(ctx, insertIdentitySQL,
		draft.InstrumentID, draft.Name, draft.EffectiveDate, draft.Note).Scan(&identityID); err != nil {
		return fmt.Errorf("inserting identity: %w", err)
	}

	for _, identifier := range draft.Identifiers {
		if _, err := tx.ExecContext(ctx, insertIdentifierSQL, identityID, identifier.Type, identifier.Value); err != nil {
			return fmt.Errorf("inserting identifier: %w", err)
		}
	}

	if _, err := tx.ExecContext(ctx, renameInstrumentSQL, draft.InstrumentID, draft.Name); err != nil {
		return fmt.Errorf("renaming instrument: %w", err)
	}

	return nil
}

// ListInstrumentIdentities returns the instrument's identities, oldest first.
func (s *Store) ListInstrumentIdentities(ctx context.Context, instrumentID int) ([]domain.Identity, error) {
	var identities []domain.Identity

	err := s.withTx(ctx, func(tx *sqlx.Tx) error {
		var found int
		if err := tx.QueryRowxContext(ctx, `SELECT id FROM instruments WHERE id = $1`, instrumentID).Scan(&found); err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return fmt.Errorf("%w: id %d", domain.ErrInstrumentNotFound, instrumentID)
			}

			return fmt.Errorf("reading instrument: %w", err)
		}

		var err error

		identities, err = readIdentities(ctx, tx, instrumentID)

		return err
	})
	if err != nil {
		return nil, err
	}

	return identities, nil
}

func readIdentities(ctx context.Context, tx *sqlx.Tx, instrumentID int) ([]domain.Identity, error) {
	identifiers := map[int64][]domain.Identifier{}

	idRows, err := tx.QueryxContext(ctx, listIdentifiersSQL, instrumentID)
	if err != nil {
		return nil, fmt.Errorf("listing identifiers: %w", err)
	}
	defer func() { _ = idRows.Close() }()

	for idRows.Next() {
		var (
			identityID int64
			identifier domain.Identifier
		)

		if err := idRows.Scan(&identityID, &identifier.Type, &identifier.Value); err != nil {
			return nil, fmt.Errorf("scanning identifier: %w", err)
		}

		identifiers[identityID] = append(identifiers[identityID], identifier)
	}

	if err := idRows.Err(); err != nil {
		return nil, fmt.Errorf("listing identifiers: %w", err)
	}

	rows, err := tx.QueryxContext(ctx, listIdentitiesSQL, instrumentID)
	if err != nil {
		return nil, fmt.Errorf("listing identities: %w", err)
	}
	defer func() { _ = rows.Close() }()

	identities := []domain.Identity{}

	for rows.Next() {
		var (
			identityID int64
			identity   domain.Identity
			validTo    sql.NullTime
		)

		if err := rows.Scan(&identityID, &identity.Name, &identity.ValidFrom, &validTo, &identity.Note); err != nil {
			return nil, fmt.Errorf("scanning identity: %w", err)
		}

		if validTo.Valid {
			identity.ValidTo = &validTo.Time
		}

		identity.Identifiers = identifiers[identityID]
		identities = append(identities, identity)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("listing identities: %w", err)
	}

	return identities, nil
}

// FindInstrumentByIdentifier returns the instrument holding the identifier on date.
func (s *Store) FindInstrumentByIdentifier(ctx context.Context, identifier domain.Identifier, date domain.Date) (*domain.Instrument, error) {
	identifier = domain.NormalizeIdentifiers([]domain.Identifier{identifier})[0]
	if err := identifier.Validate(); err != nil {
		return nil, err
	}

	var instrument domain.Instrument

	err := s.db.QueryRowxContext(ctx, findByIdentifierSQL, identifier.Type, identifier.Value, date).Scan(
		&instrument.ID, &instrument.Symbol, &instrument.Exchange, &instrument.Name,
		&instrument.Currency, &instrument.InstrumentType)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil //nolint:nilnil // nil means no instrument held it
	}

	if err != nil {
		return nil, fmt.Errorf("finding instrument by identifier: %w", err)
	}

	return &instrument, nil
}

// currentIdentifiers maps instrument ids to the identifiers of their open identity.
func (s *Store) currentIdentifiers(ctx context.Context) (map[int][]domain.Identifier, error) {
	rows, err := s.db.QueryxContext(ctx, currentIdentifiersSQL)
	if err != nil {
		return nil, fmt.Errorf("listing current identifiers: %w", err)
	}
	defer func() { _ = rows.Close() }()

	current := map[int][]domain.Identifier{}

	for rows.Next() {
		var (
			instrumentID int
			identifier   domain.Identifier
		)

		if err := rows.Scan(&instrumentID, &identifier.Type, &identifier.Value); err != nil {
			return nil, fmt.Errorf("scanning identifier: %w", err)
		}

		current[instrumentID] = append(current[instrumentID], identifier)
	}

	return current, rows.Err()
}
