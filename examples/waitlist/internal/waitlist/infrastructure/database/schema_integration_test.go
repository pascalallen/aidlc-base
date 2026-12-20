//go:build integration

package database_test

import (
	"database/sql"
	"testing"

	"github.com/oklog/ulid/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/pascalallen/aidlc-base/examples/waitlist/internal/waitlist/infrastructure/database"
)

func migratedDatabase(t *testing.T) *sql.DB {
	t.Helper()
	db, databaseURL := newDatabase(t)
	require.NoError(t, database.Migrate(databaseURL))
	return db
}

func insertWaitlist(t *testing.T, db *sql.DB, capacity any) (string, error) {
	t.Helper()
	id := ulid.Make().String()
	_, err := db.Exec(
		`INSERT INTO waitlists (id, name, capacity, created_at) VALUES ($1, $2, $3, now())`,
		id, "Launch", capacity,
	)
	return id, err
}

func insertEntry(db *sql.DB, waitlistID, email, status, joinedAt string) error {
	_, err := db.Exec(
		`INSERT INTO entries (id, waitlist_id, email, status, joined_at, created_at)
		 VALUES ($1, $2, $3, $4, $5::timestamptz, now())`,
		ulid.Make().String(), waitlistID, email, status, joinedAt,
	)
	return err
}

func tableExists(t *testing.T, db *sql.DB, name string) bool {
	t.Helper()
	var exists bool
	require.NoError(t, db.QueryRow(
		`SELECT EXISTS (SELECT 1 FROM information_schema.tables WHERE table_schema = 'public' AND table_name = $1)`,
		name,
	).Scan(&exists))
	return exists
}

func TestSchema(t *testing.T) {
	t.Run("creates the waitlists and entries tables when migrated", func(t *testing.T) {
		db := migratedDatabase(t)

		assert.True(t, tableExists(t, db, "waitlists"))
		assert.True(t, tableExists(t, db, "entries"))
	})

	t.Run("stores identities as CHAR(26)", func(t *testing.T) {
		db := migratedDatabase(t)

		for _, column := range [][2]string{{"waitlists", "id"}, {"entries", "id"}, {"entries", "waitlist_id"}} {
			var dataType string
			var length int
			require.NoError(t, db.QueryRow(
				`SELECT data_type, character_maximum_length FROM information_schema.columns
				 WHERE table_name = $1 AND column_name = $2`, column[0], column[1],
			).Scan(&dataType, &length))
			assert.Equal(t, "character", dataType, column)
			assert.Equal(t, 26, length, column)
		}
	})

	t.Run("accepts a capacity of 1 and 2147483647", func(t *testing.T) {
		db := migratedDatabase(t)

		_, err := insertWaitlist(t, db, 1)
		assert.NoError(t, err)
		_, err = insertWaitlist(t, db, 2147483647)
		assert.NoError(t, err)
	})

	t.Run("refuses a capacity of 0", func(t *testing.T) {
		db := migratedDatabase(t)

		_, err := insertWaitlist(t, db, 0)

		assert.Error(t, err)
	})

	t.Run("refuses a capacity of 2147483648", func(t *testing.T) {
		db := migratedDatabase(t)

		_, err := insertWaitlist(t, db, int64(2147483648))

		assert.Error(t, err)
	})

	t.Run("refuses a status other than waiting and promoted", func(t *testing.T) {
		db := migratedDatabase(t)
		waitlistID, err := insertWaitlist(t, db, 5)
		require.NoError(t, err)

		assert.NoError(t, insertEntry(db, waitlistID, "a@example.com", "waiting", "2026-12-19T10:00:00Z"))
		assert.NoError(t, insertEntry(db, waitlistID, "b@example.com", "promoted", "2026-12-19T10:00:01Z"))
		assert.Error(t, insertEntry(db, waitlistID, "c@example.com", "banned", "2026-12-19T10:00:02Z"))
	})

	t.Run("refuses a second entry with the same waitlist and email", func(t *testing.T) {
		db := migratedDatabase(t)
		waitlistID, err := insertWaitlist(t, db, 5)
		require.NoError(t, err)
		require.NoError(t, insertEntry(db, waitlistID, "a@example.com", "waiting", "2026-12-19T10:00:00Z"))

		err = insertEntry(db, waitlistID, "a@example.com", "waiting", "2026-12-19T10:00:01Z")

		assert.Error(t, err)
	})

	t.Run("allows the same email on two different waitlists", func(t *testing.T) {
		db := migratedDatabase(t)
		first, err := insertWaitlist(t, db, 5)
		require.NoError(t, err)
		second, err := insertWaitlist(t, db, 5)
		require.NoError(t, err)

		assert.NoError(t, insertEntry(db, first, "a@example.com", "waiting", "2026-12-19T10:00:00Z"))
		assert.NoError(t, insertEntry(db, second, "a@example.com", "waiting", "2026-12-19T10:00:00Z"))
	})

	t.Run("refuses a second entry with the same waitlist and join time", func(t *testing.T) {
		db := migratedDatabase(t)
		waitlistID, err := insertWaitlist(t, db, 5)
		require.NoError(t, err)
		require.NoError(t, insertEntry(db, waitlistID, "a@example.com", "waiting", "2026-12-19T10:00:00Z"))

		err = insertEntry(db, waitlistID, "b@example.com", "waiting", "2026-12-19T10:00:00Z")

		assert.Error(t, err)
	})

	t.Run("refuses an entry whose waitlist does not exist", func(t *testing.T) {
		db := migratedDatabase(t)

		err := insertEntry(db, ulid.Make().String(), "a@example.com", "waiting", "2026-12-19T10:00:00Z")

		assert.Error(t, err)
	})

	t.Run("removes both tables when migrated down", func(t *testing.T) {
		db, databaseURL := newDatabase(t)
		require.NoError(t, database.Migrate(databaseURL))

		require.NoError(t, database.MigrateDown(databaseURL))

		assert.False(t, tableExists(t, db, "waitlists"))
		assert.False(t, tableExists(t, db, "entries"))
	})

	t.Run("treats a second migration of a migrated database as success", func(t *testing.T) {
		_, databaseURL := newDatabase(t)
		require.NoError(t, database.Migrate(databaseURL))

		assert.NoError(t, database.Migrate(databaseURL))
	})
}
