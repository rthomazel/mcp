-- A tax reversal refunds withheld cash without changing ownership. Preserve the
-- existing non-zero requirement while allowing either sign for TAX entries.
ALTER TABLE transactions
    DROP CONSTRAINT transactions_event_signs,
    ADD CONSTRAINT transactions_event_signs CHECK (
        (event_type = 'BUY'        AND quantity_change > 0 AND cash_amount < 0) OR
        (event_type = 'SELL'       AND quantity_change < 0 AND cash_amount > 0) OR
        (event_type = 'DIVIDEND'   AND quantity_change = 0 AND cash_amount > 0) OR
        (event_type = 'TAX'        AND quantity_change = 0 AND cash_amount <> 0) OR
        (event_type = 'SPLIT'      AND quantity_change <> 0 AND cash_amount = 0) OR
        (event_type = 'ADJUSTMENT' AND quantity_change <> 0)
    );
