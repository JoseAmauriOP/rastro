package dbtest

import (
	"context"
	"database/sql"
	"sync"
	"testing"

	"github.com/caarlos0/env/v11"
	"github.com/stretchr/testify/require"

	"github.com/JoseAmauriOP/rastro/server/internal/config"
	"github.com/JoseAmauriOP/rastro/server/internal/db"
)

var (
	once    sync.Once
	conn    *sql.DB
	openErr error
)

func Tx(t *testing.T) *sql.Tx {
	t.Helper()

	once.Do(func() {
		var cfg config.DBConfig
		cfg, openErr = env.ParseAs[config.DBConfig]()
		if openErr != nil {
			return
		}
		conn, openErr = db.Open(context.Background(), cfg.URL())
	})
	require.NoError(t, openErr, "test database unavailable; run the tests with make test")

	tx, err := conn.BeginTx(context.Background(), nil)
	require.NoError(t, err)

	t.Cleanup(func() {
		_ = tx.Rollback()
	})

	return tx
}
