package prices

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

const taskTimeout = 30 * time.Minute

// Job is the routine that loads the prices of the held marked instruments and keeps them current,
// without scheduling.
type Job struct {
	prices   domain.PriceStore
	updates  updatelog.Store
	quotes   domain.QuoteProvider
	quotas   domain.QuotaProvider
	timezone *time.Location
	clock    func() time.Time
}

// NewJob builds a Job that reads today's date in timezone.
func NewJob(prices domain.PriceStore, updates updatelog.Store, quotes domain.QuoteProvider, quotas domain.QuotaProvider, timezone *time.Location) *Job {
	return &Job{prices: prices, updates: updates, quotes: quotes, quotas: quotas, timezone: timezone, clock: time.Now}
}

// Task schedules the job at the times of day.
func Task(job *Job, at []scheduler.ClockTime) scheduler.Task {
	return scheduler.Task{Name: "prices", At: at, Timeout: taskTimeout, Run: job.Run}
}

// Run brings every priced instrument up to today, one update logged per instrument. An instrument
// that fails does not stop the others; the errors are returned together.
func (j *Job) Run(ctx context.Context) error {
	instruments, err := j.prices.PricedInstruments(ctx)
	if err != nil {
		return fmt.Errorf("listing priced instruments: %w", err)
	}

	today := j.today()

	var (
		failures []error
		funds    []wanted
	)

	for _, instrument := range instruments {
		from, previous, err := j.start(ctx, instrument)
		if err != nil {
			failures = append(failures, fmt.Errorf("%s: %w", instrument.Name, err))

			continue
		}

		if instrument.Ticker == "" {
			funds = append(funds, wanted{instrument: instrument, from: from, previous: previous})

			continue
		}

		if err := j.refreshListed(ctx, instrument, from, today); err != nil {
			slog.ErrorContext(ctx, "refreshing prices failed", "instrument_id", instrument.ID, "ticker", instrument.Ticker, "err", err)
			failures = append(failures, fmt.Errorf("%s: %w", instrument.Ticker, err))
		}
	}

	if err := j.refreshFunds(ctx, funds, today); err != nil {
		failures = append(failures, err)
	}

	return errors.Join(failures...)
}

func (j *Job) today() decimal.Date {
	now := j.clock().In(j.timezone)

	return time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
}

// wanted is a fund to load: where from, and the last price stored, which the first new quota is compared with.
type wanted struct {
	instrument domain.PricedInstrument
	from       decimal.Date
	previous   *domain.Price
}

// start is the first date to fetch of the instrument: the day after its newest stored price, or the date of its first lot.
func (j *Job) start(ctx context.Context, instrument domain.PricedInstrument) (decimal.Date, *domain.Price, error) {
	latest, err := j.prices.LatestPrice(ctx, instrument.ID)
	if err != nil {
		return time.Time{}, nil, err
	}

	if latest == nil {
		return instrument.FirstHeld, nil, nil
	}

	return latest.Date.AddDate(0, 0, 1), latest, nil
}

// refreshListed fetches the closes of a listed instrument from the date to today, stores them and logs the outcome.
func (j *Job) refreshListed(ctx context.Context, instrument domain.PricedInstrument, from, today decimal.Date) error {
	update := j.update(j.quotes.Name(), instrument.Ticker, from, today)

	if from.After(today) {
		return j.record(ctx, update)
	}

	points, err := j.quotes.FetchPrices(ctx, instrument.Ticker, from, today)
	if err != nil {
		return j.fail(ctx, update, err)
	}

	rows := make([]domain.Price, len(points))
	for index, point := range points {
		rows[index] = domain.Price{
			InstrumentID: instrument.ID, Date: point.Date, Price: point.Price, High: point.High, Low: point.Low, Volume: point.Volume,
		}
	}

	return j.store(ctx, update, rows)
}

// refreshFunds fetches the quotas of every fund at once, so a month's file is read once, then stores each
// fund's own rows from its own date.
func (j *Job) refreshFunds(ctx context.Context, funds []wanted, today decimal.Date) error {
	var due []wanted

	earliest := today

	for _, fund := range funds {
		if fund.from.After(today) {
			if err := j.record(ctx, j.update(j.quotas.Name(), fundReason(fund.instrument), fund.from, today)); err != nil {
				return err
			}

			continue
		}

		due = append(due, fund)

		if fund.from.Before(earliest) {
			earliest = fund.from
		}
	}

	if len(due) == 0 {
		return nil
	}

	keys := make([]domain.FundKey, len(due))
	for index, fund := range due {
		keys[index] = domain.FundKey{CNPJ: fund.instrument.CNPJ, Subclass: fund.instrument.Subclass}
	}

	quotas, fetchErr := j.quotas.FetchQuotas(ctx, keys, earliest, today)

	var failures []error

	for index, fund := range due {
		update := j.update(j.quotas.Name(), fundReason(fund.instrument), fund.from, today)

		if fetchErr != nil {
			failures = append(failures, fmt.Errorf("%s: %w", fundReason(fund.instrument), j.fail(ctx, update, fetchErr)))

			continue
		}

		if err := j.store(ctx, update, carried(fund, keys[index], quotas)); err != nil {
			slog.ErrorContext(ctx, "refreshing quotas failed", "instrument_id", fund.instrument.ID, "err", err)
			failures = append(failures, fmt.Errorf("%s: %w", fundReason(fund.instrument), err))
		}
	}

	return errors.Join(failures...)
}

// carried turns the fund's quotas, ascending by date, into prices, flagging each quota equal to the one
// before it, the last stored price standing before the first.
func carried(fund wanted, key domain.FundKey, quotas []domain.FundQuota) []domain.Price {
	var (
		rows     []domain.Price
		previous decimal.Decimal
	)

	if fund.previous != nil {
		previous = fund.previous.Price
	}

	for _, quota := range quotas {
		if quota.Fund != key || quota.Date.Before(fund.from) {
			continue
		}

		rows = append(rows, domain.Price{
			InstrumentID: fund.instrument.ID, Date: quota.Date, Price: quota.Quota,
			CarriedForward: previous != "" && previous.Compare(quota.Quota) == 0,
		})

		previous = quota.Quota
	}

	return rows
}

func fundReason(instrument domain.PricedInstrument) string {
	if instrument.Subclass == "" {
		return instrument.CNPJ
	}

	return instrument.CNPJ + " " + instrument.Subclass
}

func (j *Job) update(provider, reason string, from, to decimal.Date) updatelog.Update {
	return updatelog.Update{
		Provider: &provider, DataType: domain.DataTypePrices, StartedAt: j.clock(), Status: updatelog.StatusCompleted,
		DateFrom: &from, DateTo: &to, Reason: reason,
	}
}

// store saves the prices and logs the update with the count; an error fails the update.
func (j *Job) store(ctx context.Context, update updatelog.Update, rows []domain.Price) error {
	changed, err := j.prices.UpsertPrices(ctx, rows)
	if err != nil {
		return j.fail(ctx, update, err)
	}

	update.RecordsUpdated = changed
	slog.InfoContext(ctx, "prices refreshed", "reason", update.Reason, "records", changed)

	return j.record(ctx, update)
}

func (j *Job) fail(ctx context.Context, update updatelog.Update, cause error) error {
	update.Status, update.ErrorMessage = updatelog.StatusFailed, cause.Error()

	return errors.Join(cause, j.record(ctx, update))
}

func (j *Job) record(ctx context.Context, update updatelog.Update) error {
	update.CompletedAt = j.clock()

	if err := j.updates.Record(ctx, update); err != nil {
		return fmt.Errorf("recording update: %w", err)
	}

	return nil
}
