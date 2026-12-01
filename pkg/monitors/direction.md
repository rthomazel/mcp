# Constants

DirectionKey = "direction", the setting.
DirectionUp = "up", DirectionDown = "down", DirectionBoth = "both", the values; both when the setting is omitted.

# Types

## Direction string

The side of a move a monitor watches.

# Functions

## DirectionFrom(params Params) (Direction, error)

Read the optional setting with Params.Text, case-insensitive; both when missing; an error naming the setting for any other value.

## Direction.Watches(side Direction) bool

Return true when the direction is both or equals side.
