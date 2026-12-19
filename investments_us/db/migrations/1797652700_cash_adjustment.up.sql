-- ADJUSTMENT supports signed cash corrections without changing the existing
-- kinds' sign rules. Keep the constraint aligned with domain validation.
ALTER TABLE cash_transactions
    DROP CONSTRAINT cash_transactions_kind_signs;

ALTER TABLE cash_transactions
    ADD CONSTRAINT cash_transactions_kind_signs CHECK (
        (kind = 'OPENING_BALANCE') OR
        (kind = 'ADJUSTMENT') OR
        (kind IN ('DEPOSIT', 'INTEREST') AND amount > 0) OR
        (kind IN ('WITHDRAWAL', 'FEE') AND amount < 0)
    );
