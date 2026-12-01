# Types

## Update, UpdateFilter

Aliases of Update and Filter in pkg/updatelog, shared with the other servers; see its model. A rebuild records its range and reason.

# Constants

UpdateDataPrices = "prices", UpdateDataSnapshots = "snapshots", UpdateDataSnapshotRebuild = "snapshot_rebuild", this server's data types, listed in UpdateDataTypes.
UpdateStatusCompleted, UpdateStatusIncomplete and UpdateStatusFailed are the statuses of pkg/updatelog.

# Functions

## ValidateUpdateFilter(f UpdateFilter) error

1. if the data type is not empty and not one of UpdateDataTypes, return ErrInvalidInput.
2. Return f.Validate().

## ValidateUpdate(u Update) error

1. if the data type is not one of UpdateDataTypes, return ErrInvalidInput.
2. Return u.Validate() when it fails.
3. if the data type is a rebuild and the range or the reason is missing, return ErrInvalidInput.

Mirrors the updates table checks, including the one that a rebuild is logged with its range and reason.
