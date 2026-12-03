package domain

import "github.com/rthomazel/mcp/pkg/decimal"

// HoldingMaturityData is the payload of Events.HoldingMaturity. DaysRemaining is negative after the maturity date.
type HoldingMaturityData struct {
	InstrumentID  int             `json:"instrument_id"`
	Name          string          `json:"name"`
	Step          int             `json:"step"`
	Date          decimal.Date    `json:"date"`
	MaturityDate  decimal.Date    `json:"maturity_date"`
	DaysRemaining int             `json:"days_remaining"`
	GrossValue    decimal.Decimal `json:"gross_value"`
	NetValue      decimal.Decimal `json:"net_value,omitempty"`
	FX            *FXRate         `json:"fx,omitempty"`
}

// HoldingCouponDueData is the payload of Events.HoldingCouponDue. Expected is the coupon the terms give, when they do.
type HoldingCouponDueData struct {
	InstrumentID  int             `json:"instrument_id"`
	Name          string          `json:"name"`
	Date          decimal.Date    `json:"date"`
	ScheduledDate decimal.Date    `json:"scheduled_date"`
	DaysAgo       int             `json:"days_ago"`
	Expected      decimal.Decimal `json:"expected,omitempty"`
	FX            *FXRate         `json:"fx,omitempty"`
}

// ReportStaleData is the payload of Events.ReportStale. ReportDate is nil when the holding has no report yet, and
// DaysOld then counts from its first lot.
type ReportStaleData struct {
	InstrumentID int             `json:"instrument_id"`
	Name         string          `json:"name"`
	Date         decimal.Date    `json:"date"`
	ReportDate   *decimal.Date   `json:"report_date,omitempty"`
	ReportValue  decimal.Decimal `json:"report_value,omitempty"`
	DaysOld      int             `json:"days_old"`
	FX           *FXRate         `json:"fx,omitempty"`
}
