package snapshots

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/rthomazel/mcp/investments_br/internal/domain"
	"github.com/rthomazel/mcp/pkg/decimal"
	"github.com/rthomazel/mcp/pkg/scheduler"
	"github.com/rthomazel/mcp/pkg/updatelog"
)

const (
	taskTimeout = 30 * time.Minute
	// reasonDaily and reasonRebuild are the reasons of the updates the job logs.
	reasonDaily   = "daily"
	reasonRebuild = "rebuild"
)

// Job is the routine that values the holdings on each business day and saves the snapshots, without scheduling.
type Job struct {
	valuations domain.ValuationStore
	snapshots  domain.SnapshotStore
	updates    updatelog.Store
	lookback   int
	timezone   *time.Location
	clock      func() time.Time
}

// NewJob builds a Job that rewrites the last lookback calendar days on each run and reads today's date in timezone.
func NewJob(valuations domain.ValuationStore, snapshots domain.SnapshotStore, updates updatelog.Store, lookbackDays int, timezone *time.Location) *Job {
	return &Job{
		valuations: valuations, snapshots: snapshots, updates: updates, lookback: lookbackDays, timezone: timezone, clock: time.Now,
	}
}

// Task schedules the job at the times of day.
func Task(job *Job, at []scheduler.ClockTime) scheduler.Task {
	return scheduler.Task{Name: "snapshots", At: at, Timeout: taskTimeout, Run: job.Run}
}

// Run saves the snapshots of every business day from the lookback before the newest snapshot, or from the first
// lot when there is none, up to today. Nothing is saved or logged when there is no lot.
func (j *Job) Run(ctx context.Context) error {
	first, err := j.snapshots.FirstLotDate(ctx)
	if err != nil {
		return fmt.Errorf("reading the first lot: %w", err)
	}

	if first == nil {
		return nil
	}

	from := *first

	latest, err := j.snapshots.LatestSnapshotDate(ctx)
	if err != nil {
		return fmt.Errorf("reading the latest snapshot: %w", err)
	}

	if latest != nil {
		if back := latest.AddDate(0, 0, -j.lookback); back.After(from) {
			from = back
		}
	}

	return j.save(ctx, from, j.today(), reasonDaily)
}

// Rebuild saves the snapshots of every business day from the first date to the last, inclusive, to correct
// history after a rule or a price changed.
func (j *Job) Rebuild(ctx context.Context, from, to decimal.Date) error {
	if from.After(to) {
		return fmt.Errorf("%w: from is after to", domain.ErrInvalidInput)
	}

	if len(businessDays(from, to)) == 0 {
		return fmt.Errorf("%w: there is no business day from %s to %s", domain.ErrInvalidInput,
			from.Format(time.DateOnly), to.Format(time.DateOnly))
	}

	return j.save(ctx, from, to, reasonRebuild)
}

func (j *Job) today() decimal.Date {
	now := j.clock().In(j.timezone)

	return time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
}

func businessDays(from, to decimal.Date) []decimal.Date {
	var days []decimal.Date

	for date := from; !date.After(to); date = date.AddDate(0, 0, 1) {
		if domain.IsBusinessDay(date) {
			days = append(days, date)
		}
	}

	return days
}

// save values and stores each business day of the range, and logs the outcome.
func (j *Job) save(ctx context.Context, from, to decimal.Date, reason string) error {
	update := updatelog.Update{
		DataType: domain.DataTypeSnapshots, StartedAt: j.clock(), Status: updatelog.StatusCompleted,
		DateFrom: &from, DateTo: &to, Reason: reason,
	}

	var (
		incomplete       int
		firstBusinessDay decimal.Date
	)

	for _, businessDay := range businessDays(from, to) {
		valuations, err := j.valuations.GetValuations(ctx, businessDay, domain.ValuationFilter{})
		if err != nil {
			return j.fail(ctx, update, fmt.Errorf("valuing %s: %w", businessDay.Format(time.DateOnly), err))
		}

		changed, err := j.snapshots.SaveSnapshots(ctx, businessDay, valuations)
		if err != nil {
			return j.fail(ctx, update, fmt.Errorf("saving %s: %w", businessDay.Format(time.DateOnly), err))
		}

		update.RecordsUpdated += changed

		for _, valuation := range valuations {
			if len(valuation.Incomplete) == 0 {
				continue
			}

			if incomplete == 0 {
				firstBusinessDay = businessDay
			}

			incomplete++
		}
	}

	if incomplete > 0 {
		update.Status = updatelog.StatusIncomplete
		update.ErrorMessage = fmt.Sprintf("%d snapshots could not be trusted, first on %s", incomplete, firstBusinessDay.Format(time.DateOnly))
		slog.WarnContext(ctx, "snapshots are incomplete", "count", incomplete, "first", firstBusinessDay.Format(time.DateOnly))
	}

	slog.InfoContext(ctx, "snapshots saved", "reason", reason, "records", update.RecordsUpdated, "status", update.Status)

	return j.record(ctx, update)
}

func (j *Job) fail(ctx context.Context, update updatelog.Update, cause error) error {
	update.Status, update.ErrorMessage = updatelog.StatusFailed, cause.Error()

	if err := j.record(ctx, update); err != nil {
		return fmt.Errorf("%w; %w", cause, err)
	}

	return cause
}

func (j *Job) record(ctx context.Context, update updatelog.Update) error {
	update.CompletedAt = j.clock()

	if err := j.updates.Record(ctx, update); err != nil {
		return fmt.Errorf("recording update: %w", err)
	}

	return nil
}
