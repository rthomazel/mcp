package notify

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/rthomazel/mcp/pkg/outbox"
)

const validConfig = `
version: 1
channels:
  telegram:
    categories:
      portfolio: {chat_id: "1"}
      system: {chat_id: "2"}
  stub: {}
notifications:
  notification.snapshot.incomplete:
    format: plain
    channels:
      telegram: portfolio
      stub:
`

func writeConfig(t *testing.T, content string) string {
	t.Helper()

	path := filepath.Join(t.TempDir(), "notifications.yaml")
	require.NoError(t, os.WriteFile(path, []byte(content), 0o600))

	return path
}

func TestLoaderReadsAValidFile(t *testing.T) {
	cfg, err := NewConfigLoader(writeConfig(t, validConfig)).Current()

	require.NoError(t, err)
	assert.Equal(t, 1, cfg.Version)
	assert.Equal(t, map[string]string{"chat_id": "2"}, cfg.Channels["telegram"].Categories["system"])
	assert.Equal(t, map[string]map[string]string{"default": {}}, cfg.Channels["stub"].Categories)
	assert.Equal(t, "portfolio", cfg.Notifications["notification.snapshot.incomplete"].Channels["telegram"])
}

func TestChannelWrittenAsInlineSettingsHasOneDefaultCategory(t *testing.T) {
	cfg, err := NewConfigLoader(writeConfig(t, `
version: 1
channels:
  telegram: {chat_id: 123}
  stub:
notifications:
  notification.failed:
    format: plain
    channels:
      telegram:
      stub: default
`)).Current()

	require.NoError(t, err)
	assert.Equal(t, map[string]map[string]string{"default": {"chat_id": "123"}}, cfg.Channels["telegram"].Categories)
	assert.Equal(t, map[string]map[string]string{"default": {}}, cfg.Channels["stub"].Categories)
}

func TestLoaderTreatsMissingFileAsUnconfigured(t *testing.T) {
	for _, path := range []string{"", filepath.Join(t.TempDir(), "missing.yaml")} {
		cfg, err := NewConfigLoader(path).Current()
		require.NoError(t, err)
		assert.Empty(t, cfg.Notifications)
	}
}

func TestLoaderKeepsTheLastValidConfiguration(t *testing.T) {
	path := writeConfig(t, validConfig)
	loader := NewConfigLoader(path)

	_, err := loader.Current()
	require.NoError(t, err)

	require.NoError(t, os.WriteFile(path, []byte("version: 2"), 0o600))

	cfg, err := loader.Current()
	require.NoError(t, err)
	assert.Equal(t, 1, cfg.Version)

	fresh := NewConfigLoader(path)
	_, err = fresh.Current()
	assert.Error(t, err)
}

func TestConfigValidateRejects(t *testing.T) {
	const head = "version: 1\nchannels:\n  telegram:\n    categories: {a: {chat_id: '1'}, b: {chat_id: '2'}}\n  stub: {}\n"

	tests := map[string]string{
		"version":             "version: 2",
		"parse error":         "version: [",
		"unknown channel":     "version: 1\nchannels: {sms: {}}",
		"empty categories":    "version: 1\nchannels: {stub: {categories: {}}}",
		"mixed shape":         "version: 1\nchannels: {stub: {categories: {a: {}}, other: x}}",
		"blank category":      "version: 1\nchannels: {stub: {categories: {' ': {}}}}",
		"telegram no chat":    "version: 1\nchannels: {telegram: {categories: {a: {}}}}",
		"inline telegram":     "version: 1\nchannels: {telegram: {}}",
		"duplicate key":       "version: 1\nchannels: {stub: {}, stub: {}}",
		"unknown event":       head + "notifications: {other.thing: {format: plain, channels: {stub: ''}}}",
		"missing format":      head + "notifications: {notification.snapshot.incomplete: {channels: {stub: ''}}}",
		"other format":        head + "notifications: {notification.snapshot.incomplete: {format: html, channels: {stub: ''}}}",
		"no channels":         head + "notifications: {notification.snapshot.incomplete: {format: plain}}",
		"empty channels":      head + "notifications: {notification.snapshot.incomplete: {format: plain, channels: {}}}",
		"undeclared channel":  head + "notifications: {notification.snapshot.incomplete: {format: plain, channels: {email: ''}}}",
		"undeclared category": head + "notifications: {notification.snapshot.incomplete: {format: plain, channels: {telegram: c}}}",
		"category left out":   head + "notifications: {notification.snapshot.incomplete: {format: plain, channels: {telegram: ''}}}",
	}

	for name, content := range tests {
		_, err := NewConfigLoader(writeConfig(t, content)).Current()
		assert.Error(t, err, name)
	}
}

func TestTelegramSendsPlainTextToTheCategoryChat(t *testing.T) {
	var path string

	var body map[string]string

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		path = r.URL.Path
		raw, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(raw, &body)
	}))
	defer server.Close()

	cfg, err := NewConfigLoader(writeConfig(t, validConfig)).Current()
	require.NoError(t, err)

	channel := NewTelegramChannel("telegram", cfg.Channels["telegram"], "secret")
	channel.baseURL = server.URL

	require.NoError(t, channel.SendPlainText(context.Background(), "system", "hello"))
	assert.Equal(t, "/botsecret/sendMessage", path)
	assert.Equal(t, map[string]string{"chat_id": "2", "text": "hello"}, body)

	require.NoError(t, channel.SendPlainText(context.Background(), "system", strings.Repeat("é", 5000)))
	assert.Len(t, []rune(body["text"]), telegramMaxText)
	assert.True(t, strings.HasSuffix(body["text"], "…"))
}

func TestTelegramWithoutCredentialsWarnsAndSucceeds(t *testing.T) {
	cfg, err := NewConfigLoader(writeConfig(t, validConfig)).Current()
	require.NoError(t, err)

	noToken := NewTelegramChannel("telegram", cfg.Channels["telegram"], "")
	assert.NoError(t, noToken.SendPlainText(context.Background(), "system", "x"))

	noChat := NewTelegramChannel("telegram", cfg.Channels["telegram"], "secret")
	assert.NoError(t, noChat.SendPlainText(context.Background(), "unknown", "x"))
}

func TestTelegramFailuresDoNotLeakTheToken(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusTooManyRequests)
		_, _ = w.Write([]byte(`{"description":"Too Many Requests"}`))
	}))

	cfg, err := NewConfigLoader(writeConfig(t, validConfig)).Current()
	require.NoError(t, err)

	channel := NewTelegramChannel("telegram", cfg.Channels["telegram"], "secret")
	channel.baseURL = server.URL

	err = channel.SendPlainText(context.Background(), "system", "x")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "429")
	assert.Contains(t, err.Error(), "Too Many Requests")

	server.Close()

	err = channel.SendPlainText(context.Background(), "system", "x")
	require.Error(t, err)
	assert.NotContains(t, err.Error(), "secret")
}

type stubRenderer struct{}

func (stubRenderer) RenderPlainText(_ context.Context, event outbox.Event) (string, error) {
	return "rendered " + event.Type, nil
}

func newTestSource(path string) *Source {
	return NewSource(NewConfigLoader(path), map[string]map[string]Renderer{
		"notification.snapshot.incomplete": {DefaultFormat: stubRenderer{}},
	}, "")
}

func TestSourceExpandsChannelsAndFallsBackToNoChannel(t *testing.T) {
	handlers, err := newTestSource(writeConfig(t, validConfig)).Handlers(context.Background())
	require.NoError(t, err)

	names := func(eventType string) []string {
		var out []string
		for _, handler := range handlers(eventType) {
			out = append(out, handler.Name())
		}

		return out
	}

	assert.Equal(t, []string{"notification.stub.default", "notification.telegram.portfolio"}, names("notification.snapshot.incomplete"))
	assert.Equal(t, []string{"notification.none"}, names("notification.failed"))

	handlers, err = newTestSource("").Handlers(context.Background())
	require.NoError(t, err)
	assert.NoError(t, handlers("notification.snapshot.incomplete")[0].Handle(context.Background(), outbox.Event{}))
	assert.Nil(t, handlers("price.moved"), "an event that is not a notification has no handler here")
}

func TestSourceFailsOnInvalidConfigurationWithoutAFallback(t *testing.T) {
	_, err := newTestSource(writeConfig(t, "version: 9")).Handlers(context.Background())
	assert.Error(t, err)
}

type recordingChannel struct {
	category, text string
	err            error
}

func (c *recordingChannel) SendPlainText(_ context.Context, category, text string) error {
	c.category, c.text = category, text

	return c.err
}

func TestChannelHandlerRendersThenSends(t *testing.T) {
	channel := &recordingChannel{}
	handler := &channelHandler{name: "notification.x.y", channel: channel, category: "y", renderer: stubRenderer{}}
	event := outbox.Event{Type: "notification.snapshot.incomplete"}

	require.NoError(t, handler.Handle(context.Background(), event))
	assert.Equal(t, "y", channel.category)
	assert.Equal(t, "rendered notification.snapshot.incomplete", channel.text)

	channel.err = errors.New("down")
	assert.Error(t, handler.Handle(context.Background(), event))
	assert.Equal(t, "notification.x.y", handler.Name())
}
