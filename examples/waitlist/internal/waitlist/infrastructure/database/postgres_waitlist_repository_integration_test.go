//go:build integration

package database_test

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"log/slog"
	"sync"
	"testing"
	"time"

	"github.com/oklog/ulid/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/pascalallen/aidlc-base/examples/waitlist/internal/waitlist/application/command"
	"github.com/pascalallen/aidlc-base/examples/waitlist/internal/waitlist/application/inmemory"
	"github.com/pascalallen/aidlc-base/examples/waitlist/internal/waitlist/domain"
	"github.com/pascalallen/aidlc-base/examples/waitlist/internal/waitlist/infrastructure/database"
)

var instant = time.Date(2026, 12, 19, 10, 0, 0, 0, time.UTC)

type repositoryFixture struct {
	db          *sql.DB
	databaseURL string
	logs        *bytes.Buffer
	repository  *database.PostgresWaitlistRepository
}

func newRepositoryFixture(t *testing.T) *repositoryFixture {
	t.Helper()
	db, databaseURL := newDatabase(t)
	require.NoError(t, database.Migrate(databaseURL))
	logs := &bytes.Buffer{}
	logger := slog.New(slog.NewJSONHandler(logs, nil))
	return &repositoryFixture{db: db, databaseURL: databaseURL, logs: logs, repository: database.NewPostgresWaitlistRepository(logger)}
}

func (f *repositoryFixture) inTx(ctx context.Context, work func(ctx context.Context) error) error {
	tx, err := f.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	if err := work(database.ContextWithExecutor(ctx, tx)); err != nil {
		_ = tx.Rollback()
		return err
	}
	return tx.Commit()
}

func (f *repositoryFixture) handlers(clockInstant time.Time) (command.CreateWaitlistHandler, command.JoinWaitlistHandler, command.PromoteNextEntryHandler) {
	events := inmemory.NewEventDispatcher(nil)
	clock := &inmemory.FixedClock{Instant: clockInstant}
	return command.CreateWaitlistHandler{Waitlists: f.repository, Events: events, Clock: clock},
		command.JoinWaitlistHandler{Waitlists: f.repository, Events: events, Clock: clock},
		command.PromoteNextEntryHandler{Waitlists: f.repository, Events: events, Clock: clock}
}

func (f *repositoryFixture) createWaitlist(t *testing.T, capacity int64) ulid.ULID {
	t.Helper()
	create, _, _ := f.handlers(instant)
	id := ulid.Make()
	require.NoError(t, f.inTx(context.Background(), func(ctx context.Context) error {
		return create.Handle(ctx, command.CreateWaitlist{ID: id, Name: "Launch", Capacity: capacity})
	}))
	return id
}

func (f *repositoryFixture) join(ctx context.Context, waitlistID ulid.ULID, email string) error {
	_, join, _ := f.handlers(instant.Add(time.Minute))
	return f.inTx(ctx, func(ctx context.Context) error {
		return join.Handle(ctx, command.JoinWaitlist{ID: ulid.Make(), WaitlistID: waitlistID.String(), Email: email})
	})
}

func (f *repositoryFixture) promote(ctx context.Context, waitlistID ulid.ULID) error {
	_, _, promote := f.handlers(instant.Add(time.Hour))
	return f.inTx(ctx, func(ctx context.Context) error {
		return promote.Handle(ctx, command.PromoteNextEntry{WaitlistID: waitlistID.String()})
	})
}

func (f *repositoryFixture) load(t *testing.T, id ulid.ULID) *domain.Waitlist {
	t.Helper()
	var loaded *domain.Waitlist
	require.NoError(t, f.inTx(context.Background(), func(ctx context.Context) error {
		var err error
		loaded, err = f.repository.GetByID(ctx, id)
		return err
	}))
	return loaded
}

type outcome struct {
	err error
}

func runConcurrently(n int, work func(i int) error) []outcome {
	outcomes := make([]outcome, n)
	var wg sync.WaitGroup
	start := make(chan struct{})
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			<-start
			outcomes[i] = outcome{err: work(i)}
		}(i)
	}
	close(start)
	wg.Wait()
	return outcomes
}

func tally(outcomes []outcome) (accepted int, byError map[error]int, other []error) {
	byError = map[error]int{}
	known := []error{domain.ErrFullWaitlist, domain.ErrRepeatedEmail, domain.ErrEmptyWaitlist}
	for _, o := range outcomes {
		if o.err == nil {
			accepted++
			continue
		}
		matched := false
		for _, k := range known {
			if errors.Is(o.err, k) {
				byError[k]++
				matched = true
			}
		}
		if !matched {
			other = append(other, o.err)
		}
	}
	return accepted, byError, other
}

func TestPostgresWaitlistRepository(t *testing.T) {
	t.Run("returns nil and no error for an identity that does not exist", func(t *testing.T) {
		f := newRepositoryFixture(t)

		loaded := f.load(t, ulid.Make())

		assert.Nil(t, loaded)
	})

	t.Run("fails loudly when the context carries no transaction", func(t *testing.T) {
		f := newRepositoryFixture(t)

		_, err := f.repository.GetByID(context.Background(), ulid.Make())

		assert.Error(t, err)
	})

	t.Run("reads back a saved waitlist with its attributes", func(t *testing.T) {
		f := newRepositoryFixture(t)
		id := f.createWaitlist(t, 4)

		loaded := f.load(t, id)

		require.NotNil(t, loaded)
		assert.Equal(t, id, loaded.ID())
		assert.Equal(t, "Launch", loaded.Name().String())
		assert.Equal(t, 4, loaded.Capacity().Int())
		assert.True(t, instant.Equal(loaded.CreatedAt()))
		assert.Nil(t, loaded.ModifiedAt())
		assert.Empty(t, loaded.Entries())
	})

	t.Run("reads back a join and a promotion with every entry attribute", func(t *testing.T) {
		f := newRepositoryFixture(t)
		id := f.createWaitlist(t, 4)
		require.NoError(t, f.join(context.Background(), id, "Ada@Example.com"))
		require.NoError(t, f.join(context.Background(), id, "bob@example.com"))
		require.NoError(t, f.promote(context.Background(), id))

		loaded := f.load(t, id)

		require.NotNil(t, loaded)
		entries := loaded.Entries()
		require.Len(t, entries, 2)
		assert.Equal(t, "ada@example.com", entries[0].Email().String())
		assert.Equal(t, domain.EntryStatusPromoted, entries[0].Status())
		require.NotNil(t, entries[0].PromotedAt())
		assert.True(t, instant.Add(time.Hour).Equal(*entries[0].PromotedAt()))
		assert.Equal(t, domain.EntryStatusWaiting, entries[1].Status())
		assert.Nil(t, entries[1].PromotedAt())
		assert.True(t, entries[1].JoinedAt().After(entries[0].JoinedAt()))
		require.NotNil(t, loaded.ModifiedAt())
		assert.True(t, instant.Add(time.Hour).Equal(*loaded.ModifiedAt()))
	})

	t.Run("reads the data back through a new repository and a new connection pool", func(t *testing.T) {
		f := newRepositoryFixture(t)
		id := f.createWaitlist(t, 4)
		require.NoError(t, f.join(context.Background(), id, "ada@example.com"))

		restarted, err := sql.Open("postgres", f.databaseURL)
		require.NoError(t, err)
		defer restarted.Close()
		fresh := &repositoryFixture{db: restarted, repository: database.NewPostgresWaitlistRepository(slog.New(slog.NewJSONHandler(&bytes.Buffer{}, nil)))}

		loaded := fresh.load(t, id)

		require.NotNil(t, loaded)
		require.Len(t, loaded.Entries(), 1)
		assert.Equal(t, "ada@example.com", loaded.Entries()[0].Email().String())
	})

	t.Run("stores and reads back an email holding SQL punctuation unchanged", func(t *testing.T) {
		f := newRepositoryFixture(t)
		id := f.createWaitlist(t, 4)
		hostile := "o'brien\"; drop table entries;--@example.com"
		require.NoError(t, f.join(context.Background(), id, hostile))

		loaded := f.load(t, id)

		require.Len(t, loaded.Entries(), 1)
		assert.Equal(t, hostile, loaded.Entries()[0].Email().String())
	})

	t.Run("saves nothing when the transaction rolls back", func(t *testing.T) {
		f := newRepositoryFixture(t)
		id := f.createWaitlist(t, 4)
		_, join, _ := f.handlers(instant)
		err := f.inTx(context.Background(), func(ctx context.Context) error {
			if err := join.Handle(ctx, command.JoinWaitlist{ID: ulid.Make(), WaitlistID: id.String(), Email: "a@example.com"}); err != nil {
				return err
			}
			return errors.New("force rollback")
		})
		require.Error(t, err)

		assert.Empty(t, f.load(t, id).Entries())
	})

	t.Run("accepts exactly the capacity of concurrent joins with different emails and refuses the rest as full", func(t *testing.T) {
		f := newRepositoryFixture(t)
		const capacity, attempts = 5, 16
		id := f.createWaitlist(t, capacity)

		outcomes := runConcurrently(attempts, func(i int) error {
			return f.join(context.Background(), id, "person"+string(rune('a'+i))+"@example.com")
		})

		accepted, byError, other := tally(outcomes)
		assert.Empty(t, other)
		assert.Equal(t, capacity, accepted)
		assert.Equal(t, attempts-capacity, byError[domain.ErrFullWaitlist])
		entries := f.load(t, id).Entries()
		require.Len(t, entries, capacity)
		seen := map[time.Time]bool{}
		for _, entry := range entries {
			assert.False(t, seen[entry.JoinedAt()], "duplicate join time")
			seen[entry.JoinedAt()] = true
		}
	})

	t.Run("accepts exactly one of many concurrent joins with the same email and refuses the rest as repeated", func(t *testing.T) {
		f := newRepositoryFixture(t)
		const attempts = 12
		id := f.createWaitlist(t, 50)

		outcomes := runConcurrently(attempts, func(int) error {
			return f.join(context.Background(), id, "same@example.com")
		})

		accepted, byError, other := tally(outcomes)
		assert.Empty(t, other)
		assert.Equal(t, 1, accepted)
		assert.Equal(t, attempts-1, byError[domain.ErrRepeatedEmail])
		assert.Len(t, f.load(t, id).Entries(), 1)
	})

	t.Run("promotes two different entries when two promotions arrive together", func(t *testing.T) {
		f := newRepositoryFixture(t)
		id := f.createWaitlist(t, 5)
		require.NoError(t, f.join(context.Background(), id, "a@example.com"))
		require.NoError(t, f.join(context.Background(), id, "b@example.com"))

		outcomes := runConcurrently(2, func(int) error { return f.promote(context.Background(), id) })

		accepted, _, other := tally(outcomes)
		assert.Empty(t, other)
		assert.Equal(t, 2, accepted)
		for _, entry := range f.load(t, id).Entries() {
			assert.Equal(t, domain.EntryStatusPromoted, entry.Status())
		}
	})

	t.Run("refuses the second of two concurrent promotions on one entry as empty", func(t *testing.T) {
		f := newRepositoryFixture(t)
		id := f.createWaitlist(t, 5)
		require.NoError(t, f.join(context.Background(), id, "a@example.com"))

		outcomes := runConcurrently(2, func(int) error { return f.promote(context.Background(), id) })

		accepted, byError, other := tally(outcomes)
		assert.Empty(t, other)
		assert.Equal(t, 1, accepted)
		assert.Equal(t, 1, byError[domain.ErrEmptyWaitlist])
	})

	t.Run("maps a unique violation on the email index to a repeated email and logs only the class and constraint", func(t *testing.T) {
		f := newRepositoryFixture(t)
		id := f.createWaitlist(t, 5)
		stale := f.load(t, id)
		require.NoError(t, f.join(context.Background(), id, "secret.person@example.com"))
		email, err := domain.NewEmail("secret.person@example.com")
		require.NoError(t, err)
		_, err = stale.Join(ulid.Make(), email, instant.Add(2*time.Minute))
		require.NoError(t, err)

		err = f.inTx(context.Background(), func(ctx context.Context) error {
			if _, lockErr := f.repository.GetByID(ctx, id); lockErr != nil {
				return lockErr
			}
			return f.repository.Save(ctx, stale)
		})

		assert.ErrorIs(t, err, domain.ErrRepeatedEmail)
		logged := f.logs.String()
		assert.Contains(t, logged, "23505")
		assert.Contains(t, logged, "entries_waitlist_email_key")
		assert.NotContains(t, logged, "secret.person")
		assert.NotContains(t, err.Error(), "secret.person")
	})

	t.Run("answers a unique violation on the join time index as an internal failure and not as a refusal", func(t *testing.T) {
		f := newRepositoryFixture(t)
		id := f.createWaitlist(t, 5)
		stale := f.load(t, id)
		require.NoError(t, f.join(context.Background(), id, "a@example.com"))
		email, err := domain.NewEmail("b@example.com")
		require.NoError(t, err)
		_, err = stale.Join(ulid.Make(), email, instant.Add(time.Minute))
		require.NoError(t, err)

		err = f.inTx(context.Background(), func(ctx context.Context) error {
			return f.repository.Save(ctx, stale)
		})

		require.Error(t, err)
		assert.NotErrorIs(t, err, domain.ErrRepeatedEmail)
		assert.NotErrorIs(t, err, domain.ErrFullWaitlist)
		assert.Contains(t, f.logs.String(), "entries_waitlist_joined_at_key")
	})
}
