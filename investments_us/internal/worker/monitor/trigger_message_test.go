package monitor

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/rthomazel/mcp/investments_us/internal/notification"
)

func TestTriggerGivesTheMessageTheWorkerWouldSend(t *testing.T) {
	store := &fakeStore{created: true, high: newHigh(day(11, 20))}
	list := []Monitor{NewPortfolioATH(store, NewCapturingEvents(source{store}))}

	path := filepath.Join(t.TempDir(), "monitors.yml")
	require.NoError(t, os.WriteFile(path, []byte(enabledATH), 0o600))

	trigger := NewTrigger(list, NewConfigLoader(path, list), WithRenderers(notification.NewRenderers(nil)))

	run, err := trigger.Run(context.Background(), "portfolio.ath", nil, true)
	require.NoError(t, err)
	require.Len(t, run.Events, 1)
	require.NotEmpty(t, run.Events[0].Message)
	require.Contains(t, run.Events[0].Message, "1100")
	require.Empty(t, run.Events[0].MessageFailure)
	require.Empty(t, store.recorded)
}
