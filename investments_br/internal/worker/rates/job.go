package rates

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/rthomazel/mcp/investments_br/internal/domain"
	"github.com/rthomazel/mcp/pkg/decimal"
	"github.com/rthomazel/mcp/pkg/scheduler"
	"github.com/rthomazel/mcp/pkg/updatelog"
)

const (
	// calendarYearsAhead is how many years past the current one the business calendar is kept.
	calendarYearsAhead = 2
	// taskTimeout covers every index waiting out the longest retries of the provider, an hour each.
	taskTimeout = 4 * time.Hour
)

// Job is the routine that loads the rate history and then keeps it current, without scheduling.
type Job struct {
	rates        domain.RateStore
	updates      updatelog.Store
	provider     domain.RateProvider
	historyStart decimal.Date
	timezone     *time.Location
	clock        func() time.Time
}

// NewJob builds a Job that loads each index from historyStart and reads the date in timezone.
func NewJob(rates domain.RateStore, updates updatelog.Store, provider domain.RateProvider, historyStart decimal.Date, timezone *time.Location) *Job {
	return &Job{rates: rates, updates: updates, provider: provider, historyStart: historyStart, timezone: timezone, clock: time.Now}
}

// Task schedules the job at the times of day.
func Task(job *Job, at []scheduler.ClockTime) scheduler.Task {
	return scheduler.Task{Name: "rates", At: at, Timeout: taskTimeout, Run: job.Run}
}

// Run brings every index up to the date, one update logged per index. An index that fails does not
// stop the others; the errors are returned together.
func (j *Job) Run(ctx context.Context) error {
	today := j.today()

	if err := j.rates.EnsureCalendar(ctx, j.historyStart, today.AddDate(calendarYearsAhead, 0, 0)); err != nil {
		return fmt.Errorf("ensuring the calendar: %w", err)
	}

	var failures []error

	for _, index := range domain.RateIndexes {
		if err := j.refresh(ctx, index, today); err != nil {
			slog.ErrorContext(ctx, "refreshing rates failed", "index", index, "err", err)
			failures = append(failures, fmt.Errorf("%s: %w", index, err))
		}
	}

	return errors.Join(failures...)
}

func (j *Job) today() decimal.Date {
	now := j.clock().In(j.timezone)

	return time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
}

// refresh fetches the rates after the newest stored one, up to today, stores them and logs the outcome.
func (j *Job) refresh(ctx context.Context, index string, today decimal.Date) error {
	started := j.clock()

	from, err := j.nextDate(ctx, index)
	if err != nil {
		return err
	}

	update := updatelog.Update{
		Provider: ptr(j.provider.Name()), DataType: domain.DataTypeRates, StartedAt: started,
		Status: updatelog.StatusCompleted, DateFrom: &from, DateTo: &today, Reason: index,
	}

	if from.After(today) {
		return j.record(ctx, update)
	}

	fetched, err := j.provider.FetchRates(ctx, index, from, today)
	if err == nil {
		update.RecordsUpdated, err = j.rates.UpsertRates(ctx, fetched)
	}

	if err != nil {
		update.Status, update.ErrorMessage = updatelog.StatusFailed, err.Error()

		return errors.Join(err, j.record(ctx, update))
	}

	if gaps := j.gaps(ctx, index, from); gaps != "" {
		update.Status, update.ErrorMessage = updatelog.StatusIncomplete, gaps
		slog.WarnContext(ctx, "rate history has gaps", "index", index, "gaps", gaps)
	}

	slog.InfoContext(ctx, "rates refreshed", "index", index, "records", update.RecordsUpdated, "status", update.Status)

	return j.record(ctx, update)
}

// nextDate is the first date still to fetch: the history start, or the day after the newest stored rate
// (the month after it for a monthly index).
func (j *Job) nextDate(ctx context.Context, index string) (decimal.Date, error) {
	latest, err := j.rates.LatestRateDate(ctx, index)
	if err != nil {
		return time.Time{}, err
	}

	switch {
	case latest == nil:
		return j.historyStart, nil
	case domain.IsDailyIndex(index):
		return latest.AddDate(0, 0, 1), nil
	}

	return latest.AddDate(0, 1, 0), nil
}

// gaps describes the missing rates between from and the newest stored one, empty when there are none.
func (j *Job) gaps(ctx context.Context, index string, from decimal.Date) string {
	latest, err := j.rates.LatestRateDate(ctx, index)
	if err != nil || latest == nil || latest.Before(from) {
		return ""
	}

	found, err := j.rates.RateGaps(ctx, index, from, *latest)
	if err != nil {
		return fmt.Sprintf("checking gaps failed: %v", err)
	}

	var text string

	if len(found.Missing) > 0 {
		text = fmt.Sprintf("%d missing from %s", len(found.Missing), found.Missing[0].Format(time.DateOnly))
	}

	if len(found.Unexpected) > 0 {
		if text != "" {
			text += "; "
		}

		text += fmt.Sprintf("%d on days the calendar calls holidays, first %s", len(found.Unexpected), found.Unexpected[0].Format(time.DateOnly))
	}

	return text
}

func (j *Job) record(ctx context.Context, update updatelog.Update) error {
	update.CompletedAt = j.clock()

	if err := j.updates.Record(ctx, update); err != nil {
		return fmt.Errorf("recording update: %w", err)
	}

	return nil
}

func ptr[T any](value T) *T { return &value }
