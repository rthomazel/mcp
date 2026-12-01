-- Business calendar and the accrual functions of the valuation, for the Investments BR MCP.
-- See spc/rates/spec.md and spc/valuation/spec.md. Calculations on money run here, in NUMERIC.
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

-- Growth of a holding that accrues against an index over the business days in [p_from, p_to):
-- the money works from the first day and the last day it is valued is not yet counted.
--   CDI and SELIC: the daily rate times the percent of the index, day by day, over the rate
--     rows stored for the business days; a missing row counts as no growth (see accrual_gaps).
--   IPCA: the whole monthly figures that fall in the window, lagged two months so that every
--     figure is published: the months from the one before the start month to two months
--     before the end month.
--   All of them, and FIXED alone: the annual spread, as 252 business days a year.
-- Same function for the valuation of a lot and of the flows out of it.
CREATE FUNCTION accrual_growth(
    p_index   TEXT,
    p_percent NUMERIC,
    p_spread  NUMERIC,
    p_from    DATE,
    p_to      DATE
) RETURNS NUMERIC
LANGUAGE sql STABLE AS $$
    SELECT CASE WHEN p_to <= p_from THEN 1::NUMERIC ELSE
        daily.product * ipca.product
        * power(1 + p_spread / 100, days.count::NUMERIC / 252)
    END
    FROM
        (SELECT count(*) AS count FROM business_days WHERE date >= p_from AND date < p_to) days,
        (SELECT COALESCE(exp(sum(ln(1 + r.value / 100 * p_percent / 100))), 1) AS product
           FROM business_days b
           JOIN index_rates r ON r.index_name = p_index AND r.date = b.date
          WHERE p_index IN ('CDI', 'SELIC') AND b.date >= p_from AND b.date < p_to) daily,
        (SELECT COALESCE(exp(sum(ln(1 + r.value / 100))), 1) AS product
           FROM index_rates r
          WHERE p_index = 'IPCA' AND r.index_name = 'IPCA'
            AND r.date >= (date_trunc('month', p_from) - interval '1 month')::DATE
            AND r.date <= (date_trunc('month', p_to) - interval '2 months')::DATE) ipca
$$;

-- How many figures accrual_growth needed and did not find: business days without a daily rate,
-- or months without an IPCA figure. Zero means the growth is complete.
CREATE FUNCTION accrual_gaps(
    p_index TEXT,
    p_from  DATE,
    p_to    DATE
) RETURNS INTEGER
LANGUAGE sql STABLE AS $$
    SELECT CASE
        WHEN p_to <= p_from THEN 0
        WHEN p_index IN ('CDI', 'SELIC') THEN
            (SELECT count(*)::INTEGER FROM business_days b
              WHERE b.date >= p_from AND b.date < p_to
                AND NOT EXISTS (SELECT 1 FROM index_rates r WHERE r.index_name = p_index AND r.date = b.date))
        WHEN p_index = 'IPCA' THEN
            (SELECT count(*)::INTEGER
               FROM generate_series(date_trunc('month', p_from) - interval '1 month',
                                    date_trunc('month', p_to) - interval '2 months', interval '1 month') m
              WHERE NOT EXISTS (SELECT 1 FROM index_rates r WHERE r.index_name = 'IPCA' AND r.date = m::DATE))
        ELSE 0
    END
$$;
