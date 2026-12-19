//go:build integration

package database_test

import (
	"context"
	"testing"

	"github.com/oklog/ulid/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/pascalallen/aidlc-base/examples/waitlist/internal/waitlist/application/query"
	"github.com/pascalallen/aidlc-base/examples/waitlist/internal/waitlist/domain"
	"github.com/pascalallen/aidlc-base/examples/waitlist/internal/waitlist/infrastructure/database"
)

func mustEmail(t *testing.T, raw string) domain.Email {
	t.Helper()
	email, err := domain.NewEmail(raw)
	require.NoError(t, err)
	return email
}

func TestPostgresWaitlistReader(t *testing.T) {
	t.Run("reads a 1-based position by counting the waiting entries that sort before", func(t *testing.T) {
		f := newRepositoryFixture(t)
		reader := database.NewPostgresWaitlistReader(f.db)
		id := f.createWaitlist(t, 5)
		for _, email := range []string{"a@example.com", "b@example.com", "c@example.com"} {
			require.NoError(t, f.join(context.Background(), id, email))
		}

		for email, want := range map[string]int{"a@example.com": 1, "b@example.com": 2, "c@example.com": 3} {
			reading, err := reader.ReadPosition(context.Background(), id, mustEmail(t, email))

			require.NoError(t, err)
			assert.True(t, reading.WaitlistFound)
			assert.Equal(t, want, reading.Position, email)
		}
	})

	t.Run("agrees with the domain on every position", func(t *testing.T) {
		f := newRepositoryFixture(t)
		reader := database.NewPostgresWaitlistReader(f.db)
		id := f.createWaitlist(t, 8)
		emails := []string{"e@example.com", "d@example.com", "c@example.com", "b@example.com", "a@example.com"}
		for _, email := range emails {
			require.NoError(t, f.join(context.Background(), id, email))
		}
		require.NoError(t, f.promote(context.Background(), id))
		aggregate := f.load(t, id)

		for _, email := range emails {
			wantPosition, wantFound := aggregate.PositionOf(mustEmail(t, email))
			reading, err := reader.ReadPosition(context.Background(), id, mustEmail(t, email))

			require.NoError(t, err)
			assert.True(t, reading.WaitlistFound)
			if wantFound {
				assert.Equal(t, wantPosition, reading.Position, email)
			} else {
				assert.Zero(t, reading.Position, email)
			}
		}
	})

	t.Run("lowers every position by one and gives the promoted entry none after a promotion", func(t *testing.T) {
		f := newRepositoryFixture(t)
		reader := database.NewPostgresWaitlistReader(f.db)
		id := f.createWaitlist(t, 5)
		require.NoError(t, f.join(context.Background(), id, "a@example.com"))
		require.NoError(t, f.join(context.Background(), id, "b@example.com"))
		require.NoError(t, f.promote(context.Background(), id))

		promoted, err := reader.ReadPosition(context.Background(), id, mustEmail(t, "a@example.com"))
		require.NoError(t, err)
		remaining, err := reader.ReadPosition(context.Background(), id, mustEmail(t, "b@example.com"))
		require.NoError(t, err)

		assert.True(t, promoted.WaitlistFound)
		assert.Zero(t, promoted.Position)
		assert.Equal(t, 1, remaining.Position)
	})

	t.Run("reports no position for an email that never joined", func(t *testing.T) {
		f := newRepositoryFixture(t)
		reader := database.NewPostgresWaitlistReader(f.db)
		id := f.createWaitlist(t, 5)

		reading, err := reader.ReadPosition(context.Background(), id, mustEmail(t, "ghost@example.com"))

		require.NoError(t, err)
		assert.True(t, reading.WaitlistFound)
		assert.Zero(t, reading.Position)
	})

	t.Run("reports an unknown waitlist for a position read", func(t *testing.T) {
		f := newRepositoryFixture(t)
		reader := database.NewPostgresWaitlistReader(f.db)

		reading, err := reader.ReadPosition(context.Background(), ulid.Make(), mustEmail(t, "a@example.com"))

		require.NoError(t, err)
		assert.False(t, reading.WaitlistFound)
	})

	t.Run("reads a summary and does not count a promoted entry", func(t *testing.T) {
		f := newRepositoryFixture(t)
		reader := database.NewPostgresWaitlistReader(f.db)
		id := f.createWaitlist(t, 5)
		require.NoError(t, f.join(context.Background(), id, "a@example.com"))
		require.NoError(t, f.join(context.Background(), id, "b@example.com"))
		require.NoError(t, f.promote(context.Background(), id))

		summary, err := reader.ReadSummary(context.Background(), id)

		require.NoError(t, err)
		assert.Equal(t, &query.WaitlistSummary{ID: id.String(), Name: "Launch", Capacity: 5, WaitingCount: 1}, summary)
	})

	t.Run("reads a waiting count of zero for a new waitlist", func(t *testing.T) {
		f := newRepositoryFixture(t)
		reader := database.NewPostgresWaitlistReader(f.db)
		id := f.createWaitlist(t, 5)

		summary, err := reader.ReadSummary(context.Background(), id)

		require.NoError(t, err)
		assert.Zero(t, summary.WaitingCount)
	})

	t.Run("returns nil and no error for an unknown waitlist summary", func(t *testing.T) {
		f := newRepositoryFixture(t)
		reader := database.NewPostgresWaitlistReader(f.db)

		summary, err := reader.ReadSummary(context.Background(), ulid.Make())

		require.NoError(t, err)
		assert.Nil(t, summary)
	})

	t.Run("does not wait for a lock held by a command in flight", func(t *testing.T) {
		f := newRepositoryFixture(t)
		reader := database.NewPostgresWaitlistReader(f.db)
		id := f.createWaitlist(t, 5)
		tx, err := f.db.Begin()
		require.NoError(t, err)
		defer tx.Rollback()
		_, err = tx.Exec(`SELECT id FROM waitlists WHERE id = $1 FOR UPDATE`, id.String())
		require.NoError(t, err)

		summary, err := reader.ReadSummary(context.Background(), id)

		require.NoError(t, err)
		assert.NotNil(t, summary)
	})
}
