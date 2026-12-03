package monitor

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/rthomazel/mcp/investments_br/internal/domain"
	"github.com/rthomazel/mcp/pkg/decimal"
)

const (
	groupsKey         = "groups"
	groupNameKey      = "name"
	groupClassesKey   = "classes"
	groupCategoryKey  = "tax_categories"
	groupInstrumentsK = "instruments"
	groupMinKey       = "min_pct"
	groupMaxKey       = "max_pct"
	maxPercentBand    = "100"
)

// AllocationDrift watches groups of holdings leaving their allocation band.
type AllocationDrift struct {
	store  domain.MonitorStore
	events domain.EventStore
	fx     FX
}

// NewAllocationDrift builds the monitor.
func NewAllocationDrift(store domain.MonitorStore, events domain.EventStore, fx FX) *AllocationDrift {
	return &AllocationDrift{store: store, events: events, fx: fx}
}

// Name is the event type the monitor records without its notification prefix.
func (m *AllocationDrift) Name() string {
	return strings.TrimPrefix(domain.Events.AllocationDrift, domain.NotificationPrefix)
}

// ValidateParams requires a valid list of groups.
func (m *AllocationDrift) ValidateParams(params Params) error {
	_, err := allocationGroupsFrom(params)

	return err
}

// Run records one event per group outside its band, once for each stay.
func (m *AllocationDrift) Run(ctx context.Context, params Params) error {
	groups, err := allocationGroupsFrom(params)
	if err != nil {
		return err
	}

	drift, err := m.store.GetAllocationDrift(ctx, groups)
	if err != nil {
		return fmt.Errorf("reading allocation drift: %w", err)
	}

	if drift == nil {
		slog.InfoContext(ctx, "allocation monitor: no assets to judge")

		return nil
	}

	for _, entry := range drift.Unmatched {
		slog.WarnContext(ctx, "allocation monitor: named in a group but matches no registered asset", "entry", entry)
	}

	bands := make(map[string]domain.AllocationGroup, len(groups))
	for _, group := range groups {
		bands[group.Name] = group
	}

	rate := m.fx.Rate(ctx, drift.Date)

	var recorded int

	for _, group := range drift.Groups {
		if group.Side == "" {
			continue
		}

		created, err := m.record(ctx, drift.Date, rate, bands[group.Name], group)
		if err != nil {
			return err
		}

		if created {
			recorded++
		}
	}

	slog.InfoContext(ctx, "allocation monitor: judged groups", "groups", len(groups), "recorded", recorded)

	return nil
}

func (m *AllocationDrift) record(ctx context.Context, date decimal.Date, rate *domain.FXRate, band domain.AllocationGroup,
	group domain.GroupAllocation,
) (bool, error) {
	data, err := json.Marshal(domain.AllocationDriftData{
		Group: group.Name, Side: group.Side, Date: date, StayStart: *group.StayStart,
		AllocationPercent: group.AllocationPercent, MinPercent: band.MinPercent, MaxPercent: band.MaxPercent,
		Members: group.Members, FX: rate,
	})
	if err != nil {
		return false, fmt.Errorf("encoding event data: %w", err)
	}

	subject := strings.Join([]string{group.Name, group.Side, group.StayStart.Format(time.DateOnly)}, "@")

	created, err := m.events.Record(ctx, domain.DraftEvent{Type: domain.Events.AllocationDrift, Subject: &subject, Data: data})
	if err != nil {
		return false, fmt.Errorf("recording event: %w", err)
	}

	return created, nil
}

func allocationGroupsFrom(params Params) ([]domain.AllocationGroup, error) {
	if err := params.Unknown(groupsKey); err != nil {
		return nil, err
	}

	entries, ok, err := params.Mappings(groupsKey)
	if err != nil {
		return nil, err
	}

	if !ok {
		return nil, fmt.Errorf("setting %q is required", groupsKey)
	}

	var (
		groups      []domain.AllocationGroup
		names       = map[string]bool{}
		instruments = map[int]string{}
	)

	for i, entry := range entries {
		group, err := allocationGroupFrom(entry)
		if err != nil {
			return nil, fmt.Errorf("group %d: %w", i+1, err)
		}

		if names[group.Name] {
			return nil, fmt.Errorf("group %d: the name %q is used by another group", i+1, group.Name)
		}

		names[group.Name] = true

		for _, id := range group.Instruments {
			if other, taken := instruments[id]; taken {
				return nil, fmt.Errorf("group %q: instrument %d is also in group %q, a holding belongs to one group at most", group.Name, id, other)
			}

			instruments[id] = group.Name
		}

		groups = append(groups, group)
	}

	return groups, nil
}

func allocationGroupFrom(entry Params) (domain.AllocationGroup, error) {
	var group domain.AllocationGroup

	if err := entry.Unknown(groupNameKey, groupClassesKey, groupCategoryKey, groupInstrumentsK, groupMinKey, groupMaxKey); err != nil {
		return group, err
	}

	name, ok, err := entry.Text(groupNameKey)
	if err != nil {
		return group, err
	}

	if group.Name = strings.TrimSpace(name); !ok || group.Name == "" {
		return group, fmt.Errorf("setting %q is required and may not be empty", groupNameKey)
	}

	if err := allocationMembersFrom(entry, &group); err != nil {
		return group, err
	}

	if group.MinPercent, err = percentBound(entry, groupMinKey); err != nil {
		return group, err
	}

	if group.MaxPercent, err = percentBound(entry, groupMaxKey); err != nil {
		return group, err
	}

	switch {
	case group.MinPercent == nil && group.MaxPercent == nil:
		return group, fmt.Errorf("at least one of %q and %q is required", groupMinKey, groupMaxKey)
	case group.MinPercent != nil && group.MaxPercent != nil && group.MinPercent.Compare(*group.MaxPercent) > 0:
		return group, fmt.Errorf("%q may not exceed %q", groupMinKey, groupMaxKey)
	}

	return group, nil
}

// allocationMembersFrom reads the classes, tax categories and instrument ids of a group, at least one of them.
func allocationMembersFrom(entry Params, group *domain.AllocationGroup) error {
	var err error

	if group.Classes, _, err = entry.Words(groupClassesKey); err != nil {
		return err
	}

	for _, class := range group.Classes {
		if !domain.IsClass(class) {
			return fmt.Errorf("setting %q lists %q, which is not a class", groupClassesKey, class)
		}
	}

	if group.TaxCategories, _, err = entry.Words(groupCategoryKey); err != nil {
		return err
	}

	if _, present := entry[groupInstrumentsK]; present {
		selection, _, err := entry.InstrumentIDs(groupInstrumentsK)
		if err != nil {
			return err
		}

		if selection.Held {
			return fmt.Errorf("setting %q must be a list of instrument ids", groupInstrumentsK)
		}

		group.Instruments = selection.IDs
	}

	if len(group.Classes)+len(group.TaxCategories)+len(group.Instruments) == 0 {
		return fmt.Errorf("at least one of %q, %q and %q is required", groupClassesKey, groupCategoryKey, groupInstrumentsK)
	}

	return nil
}

// percentBound reads an optional bound, a decimal from 0 to 100.
func percentBound(entry Params, key string) (*decimal.Decimal, error) {
	bound, ok, err := entry.Decimal(key)
	if err != nil || !ok {
		return nil, err
	}

	if bound.Sign() < 0 || bound.Compare(maxPercentBand) > 0 {
		return nil, fmt.Errorf("setting %q must be between 0 and %s, got %q", key, maxPercentBand, bound)
	}

	return &bound, nil
}
