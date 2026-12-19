# Functions

## migrate(stores *postgres.Stores) error

Return pgdb.Migrate over the store's connection, the embedded db.Migrations and its migrations directory.

It reuses the store's connection so migrations run exactly as the server connects.
golang-migrate holds a Postgres advisory lock while migrating, so concurrent starts are safe.
Only timestamped up migrations exist; there is no down path. Schema changes use
a new migration rather than editing an applied migration. Constraint changes
replace the named constraint in place.
