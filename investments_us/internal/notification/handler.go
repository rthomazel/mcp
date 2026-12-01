package notification

import (
	"github.com/rthomazel/mcp/investments_us/internal/domain"
	"github.com/rthomazel/mcp/pkg/fileloader"
	"github.com/rthomazel/mcp/pkg/notify"
)

// The notifications file, channels and handler source live in pkg/notify, shared
// with the other servers.
type (
	Config   = notify.Config
	Renderer = notify.Renderer
)

const defaultFormat = notify.DefaultFormat

// NewConfigLoader builds the loader of the notifications file; an empty path
// means notifications are unconfigured.
func NewConfigLoader(path string) *fileloader.Loader[Config] { return notify.NewConfigLoader(path) }

// NewSource builds the notify.Source with the renderers from NewRenderers.
func NewSource(loader *fileloader.Loader[Config], updates domain.UpdateStore, telegramToken string) *notify.Source {
	return notify.NewSource(loader, NewRenderers(updates), telegramToken)
}
