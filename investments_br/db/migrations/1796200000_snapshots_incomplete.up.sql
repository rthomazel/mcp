-- Daily snapshots keep what the valuation said about their own trust, for the Investments BR MCP.
-- See spc/snapshots/spec.md.
--
-- A snapshot is never silently wrong: the reasons the value cannot be trusted stay with the row, and so does
-- the reason a net value was withheld. A holding with no source value at all still has a row, with no gross.

ALTER TABLE snapshots ADD COLUMN incomplete TEXT NULL;
ALTER TABLE snapshots ADD COLUMN net_withheld TEXT NULL;
ALTER TABLE snapshots ALTER COLUMN gross_value DROP NOT NULL;
