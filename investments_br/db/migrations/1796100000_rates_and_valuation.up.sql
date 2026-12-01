-- Business calendar of the valuation, for the Investments BR MCP.
-- See spc/rates/spec.md and spc/valuation/spec.md. The growth of the accrual holdings is worked out in Go, from the rows of this table and of index_rates.
--
-- Same conventions as the initial schema: plain TEXT for names, CHECK only on numbers and logic.

-- Business days of the national fixed income calendar, written by the application, which
-- computes the holidays. Each year is stored whole, and recorded in calendar_years so a year
-- is written once.
CREATE TABLE business_days (
    date DATE PRIMARY KEY
);

CREATE TABLE calendar_years (
    year INTEGER PRIMARY KEY CHECK (year > 0)
);
