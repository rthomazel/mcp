package domain

import (
	"fmt"
	"time"
)

// InstrumentStatus is the price freshness of one held instrument.
type InstrumentStatus struct {
	InstrumentID    int
	Symbol          string
	Exchange        string
	LatestPriceDate *Date  // nil when the instrument has no stored price
	PriceIssue      string // empty when fresh, otherwise PriceIssueMissing or PriceIssueStale
}

// Outcomes of checking a recorded split against the price series. Status reports only the ones that need attention.
const (
	SplitConfirmed  = "confirmed"  // the price series changes on the recorded date
	SplitMisdated   = "misdated"   // the price series changes on another date than the recorded one
	SplitNoMatch    = "no_match"   // no date near the recorded one fits the split ratio
	SplitUnverified = "unverified" // prices on one side of the date are missing, so it cannot be judged
)

// SplitCheck is the result of checking one recorded split against the price series.
type SplitCheck struct {
	InstrumentID  int
	Symbol        string
	Exchange      string
	EffectiveDate Date
	Ratio         Decimal // shares after the split over shares before
	Outcome       string  // one of the split constants
	MatchedDate   *Date   // where the series changes; nil unless misdated
}

// Status is the health view of the data. The raw log stays available through ListUpdates.
type Status struct {
	Date               Date // today in the market timezone
	Healthy            bool
	Reasons            []string // one per problem, empty when healthy
	Instruments        []InstrumentStatus
	LatestPriceDate    *Date // newest price date across all instruments, nil when none
	LatestSnapshotDate *Date // newest price date covered by a completed run, nil when none
	SnapshotMissing    bool  // LatestPriceDate has no completed snapshot
	NeedsAttention     []Update
	GivenUpEvents      []Event      // outbox events given up on and not yet expired, newest first
	ExpiredEvents      []Event      // outbox events not fully handled and expired; never affect health
	Splits             []SplitCheck // recorded splits that need attention, closed positions included; summarized in Reasons only
}

// Summarize fills Reasons and Healthy from the other fields.
func (s *Status) Summarize() {
	s.Reasons = []string{}

	for _, instrument := range s.Instruments {
		if instrument.PriceIssue == "" {
			continue
		}

		reason := fmt.Sprintf("%s price %s", instrument.Symbol, instrument.PriceIssue)
		if instrument.LatestPriceDate != nil {
			reason += " (latest " + instrument.LatestPriceDate.Format(time.DateOnly) + ")"
		}

		s.Reasons = append(s.Reasons, reason)
	}

	if s.SnapshotMissing && s.LatestPriceDate != nil {
		s.Reasons = append(s.Reasons, "no completed snapshot for "+s.LatestPriceDate.Format(time.DateOnly))
	}

	if count := s.splitsNeedingAttention(); count > 0 {
		s.Reasons = append(s.Reasons, splitHint(count))
	}

	if len(s.NeedsAttention) > 0 {
		s.Reasons = append(s.Reasons, fmt.Sprintf("%d failed or incomplete runs not yet superseded", len(s.NeedsAttention)))
	}

	if len(s.GivenUpEvents) > 0 {
		s.Reasons = append(s.Reasons, fmt.Sprintf("%d events given up on after repeated failures", len(s.GivenUpEvents)))
	}

	s.Healthy = len(s.Reasons) == 0
}

// splitsNeedingAttention counts the misdated and unmatched splits; an unverified one never counts.
func (s Status) splitsNeedingAttention() int {
	count := 0

	for _, split := range s.Splits {
		if split.Outcome == SplitMisdated || split.Outcome == SplitNoMatch {
			count++
		}
	}

	return count
}

func splitHint(count int) string {
	if count == 1 {
		return "1 recorded split needs attention: its price change is on another date or fits no price change; see price_check on the split in list_transactions"
	}

	return fmt.Sprintf("%d recorded splits need attention: their price change is on another date or fits no price change; see price_check on each split in list_transactions", count)
}
