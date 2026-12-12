package db_test

import (
	"database/sql"
	"errors"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/JoseAmauriOP/rastro/server/internal/db"
	"github.com/JoseAmauriOP/rastro/server/internal/dbtest"
)

func TestCreateUser(t *testing.T) {
	q := db.New(dbtest.Tx(t))

	created, err := q.CreateUser(t.Context(), db.CreateUserParams{
		GoogleSub: "google-sub-1",
		Email:     "ana@example.com",
	})
	require.NoError(t, err)

	found, err := q.GetUserByGoogleSub(t.Context(), "google-sub-1")
	require.NoError(t, err)
	assert.Equal(t, created, found)
}

func TestCreateUserDuplicateGoogleSub(t *testing.T) {
	q := db.New(dbtest.Tx(t))
	params := db.CreateUserParams{GoogleSub: "google-sub-1", Email: "ana@example.com"}

	_, err := q.CreateUser(t.Context(), params)
	require.NoError(t, err)

	_, err = q.CreateUser(t.Context(), params)

	var pgErr *pgconn.PgError
	require.ErrorAs(t, err, &pgErr)
	assert.Equal(t, "23505", pgErr.Code)
}

func TestGetUserByGoogleSubNotFound(t *testing.T) {
	q := db.New(dbtest.Tx(t))

	_, err := q.GetUserByGoogleSub(t.Context(), "missing")

	assert.True(t, errors.Is(err, sql.ErrNoRows))
}
