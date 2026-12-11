# Constants

MinVolatilityMovePercent = "0.2", the smallest move in percent, up or down, a price volatility monitor announces.

# Functions

## MoveReachesMinimum(movePercent Decimal) bool

Return false when the text is not a decimal number. Return true when the absolute value of the move is at least MinVolatilityMovePercent.
