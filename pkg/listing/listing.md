# Constants

DefaultLimit = 100, the rows of a list that does not say.
MaxLimit = 500, the most a list may ask for.

# Functions

## ResolveLimit(limit int) int

Return DefaultLimit for zero, otherwise the limit capped at MaxLimit.

## ValidateLimit(limit int) error

Return apperr.ErrInvalidInput for a negative limit, otherwise nil.
