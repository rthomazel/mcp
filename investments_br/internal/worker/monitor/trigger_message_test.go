package monitor

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/rthomazel/mcp/investments_br/internal/domain"
	"github.com/rthomazel/mcp/investments_br/internal/notification"
)

func TestTriggerGivesTheMessageTheWorkerWouldSend(t *testing.T) {
	list := holdingInstruments{list: []domain.Instrument{
		{ID: 1, Name: "CDB A", Terms: &domain.AccrualTerms{MaturityDate: day("2026-12-20")}},
	}}
	valuations := holdingValuations{valuations: []domain.Valuation{held(1, domain.MethodAccrual)}}
	stored := &events{}
	monitors := []Monitor{NewHoldingMaturity(valuations, list, NewCapturingEvents(source{stored}), noFX{}, at("2026-12-03"))}

	path := filepath.Join(t.TempDir(), "monitors.yml")
	require.NoError(t, os.WriteFile(path, []byte(enabledMaturity), 0o600))

	trigger := NewTrigger(monitors, NewConfigLoader(path, monitors), WithRenderers(notification.NewRenderers(nil)))

	run, err := trigger.Run(context.Background(), "holding.maturity", nil, true)
	require.NoError(t, err)
	require.Len(t, run.Events, 1)
	require.Contains(t, run.Events[0].Message, "CDB A")
	require.Empty(t, run.Events[0].MessageFailure)
	require.Empty(t, stored.recorded)
}
