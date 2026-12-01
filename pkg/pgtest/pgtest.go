package pgtest

import (
	"context"
	"fmt"
	"math/rand/v2"
	"net/url"
	"os"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jmoiron/sqlx"
	"github.com/stretchr/testify/require"

	"github.com/rthomazel/mcp/pkg/pgdb"
)

// DSNEnv names the variable holding the DSN of a server that tests may create databases on.
const DSNEnv = "PKG_TEST_DSN"

// NewDB creates a throwaway database on the server named by PKG_TEST_DSN (a
// role allowed to create databases), runs the SQL files on it and returns a
// handle, dropped when the test ends. It skips the test when the variable is unset.
func NewDB(t *testing.T, sqlFiles ...string) *sqlx.DB {
	t.Helper()

	adminDSN := os.Getenv(DSNEnv)
	if adminDSN == "" {
		t.Skipf("%s not set", DSNEnv)
	}

	ctx := context.Background()
	name := fmt.Sprintf("pkg_test_%d_%d", os.Getpid(), rand.Uint32())

	admin, err := pgx.Connect(ctx, adminDSN)
	require.NoError(t, err)

	_, err = admin.Exec(ctx, "CREATE DATABASE "+name)
	require.NoError(t, err)

	u, err := url.Parse(adminDSN)
	require.NoError(t, err)

	u.Path = "/" + name

	handle, err := pgdb.Open(u.String())
	require.NoError(t, err)

	t.Cleanup(func() {
		_ = handle.Close()
		_, _ = admin.Exec(ctx, "DROP DATABASE "+name+" WITH (FORCE)")
		_ = admin.Close(ctx)
	})

	for _, file := range sqlFiles {
		ddl, err := os.ReadFile(file)
		require.NoError(t, err)

		_, err = handle.ExecContext(ctx, string(ddl))
		require.NoError(t, err)
	}

	return handle
}
