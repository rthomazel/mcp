package domain

import (
	"errors"

	"github.com/rthomazel/mcp/pkg/apperr"
)

var (
	// ErrInvalidInput is shared with the other servers, see pkg/apperr.
	ErrInvalidInput = apperr.ErrInvalidInput
	// ErrInstrumentNotFound is returned for an unknown instrument id.
	ErrInstrumentNotFound = errors.New("instrument not found")
	// ErrInstrumentExists is returned when the ticker or the fund key is already registered.
	ErrInstrumentExists = errors.New("instrument already registered")
)
