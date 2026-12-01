package listing

import (
	"fmt"

	"github.com/rthomazel/mcp/pkg/apperr"
)

// The limit of a list that does not say, and the most it may ask for.
const (
	DefaultLimit = 100
	MaxLimit     = 500
)

// ResolveLimit applies the default and the cap to a list limit.
func ResolveLimit(limit int) int {
	if limit == 0 {
		limit = DefaultLimit
	}

	return min(limit, MaxLimit)
}

// ValidateLimit rejects a negative limit.
func ValidateLimit(limit int) error {
	if limit < 0 {
		return fmt.Errorf("%w: limit must not be negative", apperr.ErrInvalidInput)
	}

	return nil
}
