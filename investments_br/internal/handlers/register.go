package handlers

import (
	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"

	"github.com/rthomazel/mcp/investments_br/internal/domain"
	"github.com/rthomazel/mcp/pkg/monitortool"
	"github.com/rthomazel/mcp/pkg/updatelog"
)

var (
	classes        = []string{domain.ClassListed, domain.ClassBankFixed, domain.ClassCreditSecurity, domain.ClassFund, domain.ClassPensionPlan, domain.ClassStructuredNote, domain.ClassLiability}
	methods        = []string{domain.MethodMarked, domain.MethodAccrual, domain.MethodManual}
	taxBases       = []string{domain.TaxBasisDocumented, domain.TaxBasisAssumed, domain.TaxBasisUnknown}
	events         = []string{domain.EventPurchase, domain.EventSale, domain.EventRedemption, domain.EventAmortization, domain.EventQuotaCut, domain.EventCoupon, domain.EventTax, domain.EventBorrow, domain.EventRepayment}
	indexes        = []string{domain.IndexCDI, domain.IndexSelic, domain.IndexIPCA, domain.IndexFixed}
	coupons        = []string{domain.CouponNone, domain.CouponMonthly, domain.CouponSemiannual, domain.CouponAnnual}
	amortizations  = []string{domain.AmortizationBullet, domain.AmortizationAmortizing}
	statuses       = []string{updatelog.StatusCompleted, updatelog.StatusIncomplete, updatelog.StatusFailed}
	rangeFrom      = mcp.WithString("from", mcp.Description("Optional. Inclusive start date, "+dateDescription))
	rangeTo        = mcp.WithString("to", mcp.Description("Optional. Inclusive end date, "+dateDescription))
	limitParameter = mcp.WithInteger("limit", mcp.Min(1), mcp.Max(500), mcp.Description(limitText))
)

// Register adds the tools to the server.
func (h *Handler) Register(s *server.MCPServer) {
	h.registerRegistry(s)
	h.registerValues(s)
	h.registerMarket(s)
	h.registerOperations(s)
}

func (h *Handler) registerRegistry(s *server.MCPServer) {
	s.AddTool(mcp.NewTool("add_instrument",
		mcp.WithDescription("Register a holding in reais: a listed instrument, bank fixed income, credit security, fund, pension plan, structured note or liability, with its valuation method, tax category and, for an accrual holding, its contract terms. Returns the instrument with its id, which every other tool takes. Fails without registering when the class does not allow the method, a required field for the class is missing, or the ticker or the fund key is already registered. Nothing is fetched: the prices of a marked holding are loaded by the daily price job, or on demand by refresh_prices once a purchase exists. Call this before add_transaction for a new holding."),
		mcp.WithString("class", mcp.Required(), mcp.Enum(classes...), mcp.Description("Class of the holding; it decides the methods and events allowed.")),
		mcp.WithString("name", mcp.Required(), mcp.Description("Display name.")),
		mcp.WithString("valuation_method", mcp.Required(), mcp.Enum(methods...), mcp.Description("MARKED values units at a price, ACCRUAL grows the principal along its terms, MANUAL takes values the operator reports.")),
		mcp.WithString("tax_category", mcp.Required(), mcp.Description("Category of the tax rules, such as EXEMPT, REGRESSIVE, FUND_FIXED_LONG, FUND_EQUITY or PENSION_REGRESSIVE.")),
		mcp.WithString("tax_basis", mcp.Enum(taxBases...), mcp.Description("Optional. Where the category comes from: DOCUMENTED by the issuer, ASSUMED, or UNKNOWN, which withholds the net value.")),
		mcp.WithString("ticker", mcp.Description("Optional. B3 ticker, for a listed instrument.")),
		mcp.WithString("cnpj", mcp.Description("Optional. CNPJ of a fund, or of the fund a marked pension plan is valued by; punctuation is ignored.")),
		mcp.WithString("subclass", mcp.Description("Optional. Subclass of the fund, with its CNPJ.")),
		mcp.WithString("maturity_class", mcp.Description("Optional. Maturity class of a fund, such as LONG or SHORT, for its tax rule.")),
		mcp.WithString("reference", mcp.Description("Optional. For a manual holding, the index its value tracks, shown only.")),
		mcp.WithInteger("against_instrument_id", mcp.Min(1), mcp.Description("Optional. For a liability, the id of the asset the debt was taken against.")),
		mcp.WithString("index_name", mcp.Enum(indexes...), mcp.Description("Optional. Terms: the index an accrual holding pays against; FIXED is a fixed rate.")),
		mcp.WithString("index_percent", mcp.Description("Optional. Terms: percent of the index, default 100.")),
		mcp.WithString("spread_rate", mcp.Description("Optional. Terms: annual percent over the index, or the fixed rate; default 0.")),
		mcp.WithString("issue_date", mcp.Description("Optional. Terms: issue date, "+dateDescription)),
		mcp.WithString("maturity_date", mcp.Description("Optional. Terms: maturity date, "+dateDescription+" Absent for daily liquidity.")),
		mcp.WithString("face_value", mcp.Description("Optional. Terms: face value per unit.")),
		mcp.WithString("coupon_frequency", mcp.Enum(coupons...), mcp.Description("Optional. Terms: coupon frequency, default NONE.")),
		mcp.WithInteger("coupon_day", mcp.Min(1), mcp.Max(31), mcp.Description("Optional. Terms: day of the month coupons are paid.")),
		mcp.WithString("amortization", mcp.Enum(amortizations...), mcp.Description("Optional. Terms: how the principal is repaid, default BULLET.")),
		mcp.WithReadOnlyHintAnnotation(false),
		mcp.WithDestructiveHintAnnotation(false),
	), h.HandleAddInstrument)

	s.AddTool(mcp.NewTool("list_instruments",
		mcp.WithDescription("List every registered instrument with its id, class, valuation method, tax category and basis, keys and contract terms, ordered by name. Call this to learn the ids the other tools take."),
		mcp.WithReadOnlyHintAnnotation(true),
	), h.HandleListInstruments)

	s.AddTool(mcp.NewTool("add_transaction",
		mcp.WithDescription("Append one ledger entry for an instrument. The event type decides the signs and what must be given: PURCHASE and BORROW open a lot, with quantity_change and cash_amount where the class has units; SALE, REDEMPTION, AMORTIZATION, QUOTA_CUT and REPAYMENT act on a lot named by lot_id; COUPON and TAX may name a lot or apply to the whole holding; a TAX naming a lot of a fund counts as come-cotas already withheld from it, with no units cut. Only entries that take one may carry a fee, which is part of cash_amount and never added to it. A purchase of a holding with a yield fixed at purchase carries yield_at_purchase. A lot cannot go below zero units: such an entry fails and writes nothing. Entries cannot be edited or deleted. Returns the stored entry. When the entry changes days the snapshots already cover, the result includes rebuild_from, the date to pass to rebuild_snapshots; recording never rebuilds on its own."),
		mcp.WithInteger("instrument_id", mcp.Required(), mcp.Min(1), mcp.Description(instrumentText)),
		mcp.WithString("event_type", mcp.Required(), mcp.Enum(events...), mcp.Description("Kind of event.")),
		mcp.WithString("effective_date", mcp.Required(), mcp.Description("Date the event economically applies to, "+dateDescription)),
		mcp.WithString("executed_at", mcp.Required(), mcp.Description("When the event happened, RFC 3339.")),
		mcp.WithInteger("lot_id", mcp.Min(1), mcp.Description("Optional. The lot the event acts on; absent for an event that opens a lot.")),
		mcp.WithString("quantity_change", mcp.Description("Optional. Decimal units, signed per the event type; zero when absent.")),
		mcp.WithString("cash_amount", mcp.Description("Optional. Decimal reais, signed per the event type; zero when absent.")),
		mcp.WithString("fee", mcp.Description("Optional. Non-negative decimal reais, inside cash_amount.")),
		mcp.WithString("yield_at_purchase", mcp.Description("Optional. Annual percent fixed when the lot was bought.")),
		mcp.WithString("notes", mcp.Description("Optional. Free text.")),
		mcp.WithReadOnlyHintAnnotation(false),
		mcp.WithDestructiveHintAnnotation(false),
	), h.HandleAddTransaction)

	s.AddTool(mcp.NewTool("list_transactions",
		mcp.WithDescription("List ledger entries newest first, optionally for one instrument, one lot, one event type and an inclusive range of effective dates."),
		mcp.WithInteger("instrument_id", mcp.Min(1), mcp.Description("Optional. Restrict to one instrument.")),
		mcp.WithInteger("lot_id", mcp.Min(1), mcp.Description("Optional. Restrict to one lot.")),
		mcp.WithString("event_type", mcp.Enum(events...), mcp.Description("Optional. Restrict to one event type.")),
		rangeFrom, rangeTo, limitParameter,
		mcp.WithReadOnlyHintAnnotation(true),
	), h.HandleListTransactions)

	s.AddTool(mcp.NewTool("list_lots",
		mcp.WithDescription("List the lots, oldest first, each with the date it opened, its principal, its yield at purchase and the units it holds now, optionally for one instrument. A lot is one investment; tax is worked out per lot."),
		mcp.WithInteger("instrument_id", mcp.Min(1), mcp.Description("Optional. Restrict to one instrument.")),
		mcp.WithReadOnlyHintAnnotation(true),
	), h.HandleListLots)
}

func (h *Handler) registerValues(s *server.MCPServer) {
	s.AddTool(mcp.NewTool("get_portfolio",
		mcp.WithDescription("Value every holding opened on or before a date, default today in the São Paulo timezone. Each holding carries its method, units, gross value, estimated tax and net value if every lot were redeemed that day, the reason when the net is withheld, the market value of a credit security, the date of the price, quota, rate or report the value rests on, whether that was carried forward, the tax of each lot, the check of the curve derived from the terms against the operator's own figure, and the reasons the value cannot be trusted as it stands. A liability has a negative value. The totals give gross_value (every holding at its own value), assets_gross (assets only, a credit security at market value, comparable to a broker app), liabilities and net_worth. Every BRL amount is rounded to cents. With a foreign currency on (USD by default), each holding and each totals object also carries the figures under its lower case code (usd, eur), and fx gives the currency, the rate in BRL per unit and the date of the close it used. Totals cover the whole portfolio and each class; a total is empty when any holding it covers lacks the figure, and the counts say how many were left out, so a total is never partial. Fix missing or stale data with refresh_prices, refresh_rates, record_price, record_rate or record_value."),
		mcp.WithString("date", mcp.Description("Optional. Valuation date, "+dateDescription+" Today in São Paulo when absent.")),
		mcp.WithReadOnlyHintAnnotation(true),
	), h.HandleGetPortfolio)

	s.AddTool(mcp.NewTool("record_value",
		mcp.WithDescription("Store a value the operator reports on a date, for a holding with no source: the value of a manual holding, the curve value and market value of a credit security as the app shows them, or the debt of a liability, entered as a positive amount. A report for the same holding and date replaces the earlier one. Returns recorded, and rebuild_from when the snapshots already cover the date; recording never rebuilds on its own."),
		mcp.WithInteger("instrument_id", mcp.Required(), mcp.Min(1), mcp.Description(instrumentText)),
		mcp.WithString("date", mcp.Required(), mcp.Description("Date of the report, "+dateDescription)),
		mcp.WithString("gross_value", mcp.Required(), mcp.Description("Decimal reais above zero: the reported value, or the curve value of a credit security.")),
		mcp.WithString("market_value", mcp.Description("Optional. Decimal reais a sale would fetch, for a credit security.")),
		mcp.WithString("notes", mcp.Description("Optional. Free text.")),
		mcp.WithReadOnlyHintAnnotation(false),
		mcp.WithDestructiveHintAnnotation(false),
		mcp.WithIdempotentHintAnnotation(true),
	), h.HandleRecordValue)

	s.AddTool(mcp.NewTool("get_snapshots",
		mcp.WithDescription("Read the stored daily snapshots, newest business day first, grouped by day with each day's totals and each holding's units, gross value, estimated tax, net value, the reason a net is withheld, market value, value date, carried forward and the reasons it could not be trusted. A snapshot is the value as it was calculated that day and never changes unless the day is saved again by a daily run or rebuild_snapshots. Totals, including assets_gross, liabilities and net_worth, follow the same rule as get_portfolio, and so do the BRL cents and the foreign figures: each day carries its own fx and usd (or eur) blocks, at that day's close. The limit counts rows, so the last day listed can be partial. Use it for history and trends; get_portfolio gives the value now."),
		mcp.WithInteger("instrument_id", mcp.Min(1), mcp.Description("Optional. Restrict to one instrument; each day's totals then cover only it.")),
		rangeFrom, rangeTo, limitParameter,
		mcp.WithReadOnlyHintAnnotation(true),
	), h.HandleGetSnapshots)

	s.AddTool(mcp.NewTool("rebuild_snapshots",
		mcp.WithDescription("Value and save again every business day of a range, replacing the stored rows that differ, to correct history after a backdated entry, a changed price or rate, or a new tax rule. Use it from the rebuild_from date a record tool returned. A range with no business day is refused and nothing changes. The run is logged in the updates log with the reason rebuild. Returns that update."),
		mcp.WithString("from", mcp.Required(), mcp.Description("Inclusive start date, "+dateDescription)),
		mcp.WithString("to", mcp.Required(), mcp.Description("Inclusive end date, "+dateDescription)),
		mcp.WithReadOnlyHintAnnotation(false),
		mcp.WithDestructiveHintAnnotation(true),
		mcp.WithIdempotentHintAnnotation(true),
	), h.HandleRebuildSnapshots)
}

func (h *Handler) registerMarket(s *server.MCPServer) {
	s.AddTool(mcp.NewTool("get_prices",
		mcp.WithDescription("Read the stored daily prices of one marked instrument, newest first: the unadjusted close of a listed instrument or the quota of a fund. A quota equal to the previous one is flagged carried forward. Reads stored data only; refresh_prices fetches newer ones."),
		mcp.WithInteger("instrument_id", mcp.Required(), mcp.Min(1), mcp.Description(instrumentText)),
		rangeFrom, rangeTo, limitParameter,
		mcp.WithReadOnlyHintAnnotation(true),
	), h.HandleGetPrices)

	s.AddTool(mcp.NewTool("record_price",
		mcp.WithDescription("Store the price of a marked instrument on a date by hand, for a day the sources lack or got wrong; a price already stored for the day is replaced. Only marked instruments have prices. The price must be above zero, the high not below it and the low not above it. Returns recorded, and rebuild_from when the snapshots already cover the date; recording never rebuilds on its own."),
		mcp.WithInteger("instrument_id", mcp.Required(), mcp.Min(1), mcp.Description(instrumentText)),
		mcp.WithString("date", mcp.Required(), mcp.Description("Date of the price, "+dateDescription)),
		mcp.WithString("price", mcp.Required(), mcp.Description("Decimal reais: the close, or the quota.")),
		mcp.WithString("high", mcp.Description("Optional. Decimal reais, the day's high.")),
		mcp.WithString("low", mcp.Description("Optional. Decimal reais, the day's low.")),
		mcp.WithInteger("volume", mcp.Min(0), mcp.Description("Optional. Shares traded.")),
		mcp.WithReadOnlyHintAnnotation(false),
		mcp.WithDestructiveHintAnnotation(false),
		mcp.WithIdempotentHintAnnotation(true),
	), h.HandleRecordPrice)

	s.AddTool(mcp.NewTool("get_rates",
		mcp.WithDescription("Read stored index rates, newest first: CDI and SELIC as the percent per business day, IPCA as the percent of the month dated its first day. When an index and both ends of a range are given, the result also lists the missing business days or months and the dates with a rate that are not business days, which points at the calendar."),
		mcp.WithString("index_name", mcp.Enum(domain.RateIndexes...), mcp.Description("Optional. Restrict to one index.")),
		rangeFrom, rangeTo, limitParameter,
		mcp.WithReadOnlyHintAnnotation(true),
	), h.HandleGetRates)

	s.AddTool(mcp.NewTool("record_rate",
		mcp.WithDescription("Store one index rate by hand, for a day the source lacks; a rate already stored for the date is replaced. CDI and SELIC are the percent per business day on that day, IPCA the percent of the month dated its first day. Returns recorded, and rebuild_from when the snapshots already cover the date; recording never rebuilds on its own."),
		mcp.WithString("index_name", mcp.Required(), mcp.Enum(domain.RateIndexes...), mcp.Description("The index.")),
		mcp.WithString("date", mcp.Required(), mcp.Description("Date of the rate, "+dateDescription)),
		mcp.WithString("value", mcp.Required(), mcp.Description("Decimal percent.")),
		mcp.WithReadOnlyHintAnnotation(false),
		mcp.WithDestructiveHintAnnotation(false),
		mcp.WithIdempotentHintAnnotation(true),
	), h.HandleRecordRate)

	s.AddTool(mcp.NewTool("refresh_rates",
		mcp.WithDescription("Run the rates job now: fetch the CDI, SELIC and IPCA series from the central bank from each series' next missing date through today and store them. Returns the updates log row of the run, with its status and records stored; a run that fails is logged and reported as an error, and list_updates has the reason. Follow a refresh that corrects history with rebuild_snapshots."),
		mcp.WithReadOnlyHintAnnotation(false),
		mcp.WithDestructiveHintAnnotation(false),
		mcp.WithIdempotentHintAnnotation(true),
	), h.HandleRefreshRates)

	s.AddTool(mcp.NewTool("refresh_prices",
		mcp.WithDescription("Run the price job now: for every held marked instrument with a ticker or a fund key, fetch the closes from brapi or the quotas from the CVM daily files from the day after its newest stored price, or from its first lot, and store them. Returns the latest updates log row of the run, with its status and records stored; an instrument that fails does not stop the others and leaves the run incomplete, and list_updates has the reasons. The sources publish with a lag, so a recent quota can be absent. Follow a refresh that corrects history with rebuild_snapshots."),
		mcp.WithReadOnlyHintAnnotation(false),
		mcp.WithDestructiveHintAnnotation(false),
		mcp.WithIdempotentHintAnnotation(true),
	), h.HandleRefreshPrices)
}

func (h *Handler) registerOperations(s *server.MCPServer) {
	s.AddTool(mcp.NewTool("list_updates",
		mcp.WithDescription("Read the updates log of the rates and price refreshes and the snapshot runs and rebuilds, newest first. Each entry has its data type, status, start and end time, records written, the date range it covers, the provider, the reason (daily or rebuild for snapshots) and the error when it did not complete. Incomplete means the run finished but could not do everything: a holding that could not be valued completely, or an instrument that could not be refreshed. Use it to check freshness, then the refresh tools or rebuild_snapshots to fix it."),
		mcp.WithString("data_type", mcp.Enum(domain.UpdateDataTypes...), mcp.Description("Optional. Restrict to one kind of run.")),
		mcp.WithString("status", mcp.Enum(statuses...), mcp.Description("Optional. Restrict to one outcome.")),
		limitParameter,
		mcp.WithReadOnlyHintAnnotation(true),
	), h.HandleListUpdates)

	s.AddTool(mcp.NewTool("get_status",
		mcp.WithDescription("Check whether the data is healthy, as of today in São Paulo. Returns one verdict, healthy or not, with a reason for each problem, and the facts behind it: the number of instruments, the latest date of each rate series, the latest stored price date, the latest snapshot date against the business day before today that snapshots are expected through, and the latest run of each data type, the notification events given up on, each with the id remove_event takes, and the expired events that were never handled. It is unhealthy when a rate series is empty, a priced instrument has no price, the snapshots lag, a data type's latest run failed or was incomplete, or an event was given up on; expired events are reported apart from the verdict. Use refresh_rates and refresh_prices for missing data, rebuild_snapshots for snapshots, remove_event for an event dealt with, and list_updates for the raw log."),
		mcp.WithReadOnlyHintAnnotation(true),
	), h.HandleGetStatus)

	s.AddTool(mcp.NewTool("remove_event",
		mcp.WithDescription("Remove a notification event from the outbox once its failed delivery has been dealt with, by the id get_status lists for an event given up on or expired. Only those two can be removed: an event that is pending, backing off or already handled is refused and nothing is deleted. Removing deletes the record permanently and does not resend it, and a problem that is still unresolved can be announced again by its monitor. Returns the removed id."),
		mcp.WithInteger("id", mcp.Required(), mcp.Min(1), mcp.Description("The event id from get_status.")),
		mcp.WithReadOnlyHintAnnotation(false),
		mcp.WithDestructiveHintAnnotation(true),
		mcp.WithIdempotentHintAnnotation(false),
	), h.HandleRemoveEvent)

	if h.jobs.Monitors != nil {
		s.AddTool(monitortool.Tool(h.jobs.Monitors.Names()), h.HandleRunMonitor)
	}
}
