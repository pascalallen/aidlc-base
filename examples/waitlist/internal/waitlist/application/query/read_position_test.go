package query_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/oklog/ulid/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/pascalallen/aidlc-base/examples/waitlist/internal/waitlist/application/inmemory"
	"github.com/pascalallen/aidlc-base/examples/waitlist/internal/waitlist/application/query"
	"github.com/pascalallen/aidlc-base/examples/waitlist/internal/waitlist/domain"
)

var instant = time.Date(2026, 12, 19, 10, 0, 0, 0, time.UTC)

type fixture struct {
	repository *inmemory.WaitlistRepository
	position   query.ReadPositionHandler
	summary    query.ReadWaitlistSummaryHandler
}

func newFixture() *fixture {
	repository := inmemory.NewWaitlistRepository(inmemory.NewJournal())
	reader := inmemory.WaitlistReader{Waitlists: repository}
	return &fixture{
		repository: repository,
		position:   query.ReadPositionHandler{Waitlists: reader},
		summary:    query.ReadWaitlistSummaryHandler{Waitlists: reader},
	}
}

func (f *fixture) seedWaitlist(t *testing.T, capacity int64, emails ...string) *domain.Waitlist {
	t.Helper()
	name, err := domain.NewWaitlistName("Launch")
	require.NoError(t, err)
	size, err := domain.NewCapacity(capacity)
	require.NoError(t, err)
	waitlist, _, err := domain.CreateWaitlist(ulid.Make(), name, size, instant)
	require.NoError(t, err)
	for i, raw := range emails {
		email, err := domain.NewEmail(raw)
		require.NoError(t, err)
		_, err = waitlist.Join(ulid.Make(), email, instant.Add(time.Duration(i+1)*time.Minute))
		require.NoError(t, err)
	}
	require.NoError(t, f.repository.Save(context.Background(), waitlist))
	return waitlist
}

func TestReadPositionHandler(t *testing.T) {
	t.Run("answers a 1-based position for each waiting entry", func(t *testing.T) {
		f := newFixture()
		waitlist := f.seedWaitlist(t, 3, "a@example.com", "b@example.com", "c@example.com")

		for email, want := range map[string]int{"a@example.com": 1, "b@example.com": 2, "c@example.com": 3} {
			result, err := f.position.Handle(context.Background(), query.ReadPosition{WaitlistID: waitlist.ID().String(), Email: email})

			require.NoError(t, err)
			assert.Equal(t, want, result.Position, email)
		}
	})

	t.Run("normalises the email before it matches", func(t *testing.T) {
		f := newFixture()
		waitlist := f.seedWaitlist(t, 3, "a@example.com")

		result, err := f.position.Handle(context.Background(), query.ReadPosition{WaitlistID: waitlist.ID().String(), Email: "  A@EXAMPLE.com "})

		require.NoError(t, err)
		assert.Equal(t, 1, result.Position)
	})

	t.Run("judges the email before it looks the waitlist up", func(t *testing.T) {
		f := newFixture()

		_, err := f.position.Handle(context.Background(), query.ReadPosition{WaitlistID: "not-a-ulid", Email: "bad"})

		assert.ErrorIs(t, err, domain.ErrInvalidInput)
		assert.NotErrorIs(t, err, domain.ErrUnknownWaitlist)
	})

	t.Run("refuses a missing email as invalid input", func(t *testing.T) {
		f := newFixture()
		waitlist := f.seedWaitlist(t, 3, "a@example.com")

		_, err := f.position.Handle(context.Background(), query.ReadPosition{WaitlistID: waitlist.ID().String(), Email: ""})

		assert.ErrorIs(t, err, domain.ErrInvalidInput)
	})

	t.Run("answers an unknown waitlist for a malformed identity with a valid email", func(t *testing.T) {
		f := newFixture()

		_, err := f.position.Handle(context.Background(), query.ReadPosition{WaitlistID: "nope", Email: "a@example.com"})

		assert.ErrorIs(t, err, domain.ErrUnknownWaitlist)
	})

	t.Run("answers an unknown waitlist when none holds the identity", func(t *testing.T) {
		f := newFixture()

		_, err := f.position.Handle(context.Background(), query.ReadPosition{WaitlistID: ulid.Make().String(), Email: "a@example.com"})

		assert.ErrorIs(t, err, domain.ErrUnknownWaitlist)
	})

	t.Run("answers no waiting entry for an email that never joined", func(t *testing.T) {
		f := newFixture()
		waitlist := f.seedWaitlist(t, 3, "a@example.com")

		_, err := f.position.Handle(context.Background(), query.ReadPosition{WaitlistID: waitlist.ID().String(), Email: "ghost@example.com"})

		assert.ErrorIs(t, err, query.ErrNoWaitingEntry)
	})

	t.Run("answers no waiting entry for a promoted entry", func(t *testing.T) {
		f := newFixture()
		waitlist := f.seedWaitlist(t, 3, "a@example.com", "b@example.com")
		stored, err := f.repository.GetByID(context.Background(), waitlist.ID())
		require.NoError(t, err)
		_, err = stored.PromoteNext(instant.Add(time.Hour))
		require.NoError(t, err)
		require.NoError(t, f.repository.Save(context.Background(), stored))

		_, promotedErr := f.position.Handle(context.Background(), query.ReadPosition{WaitlistID: waitlist.ID().String(), Email: "a@example.com"})
		remaining, remainingErr := f.position.Handle(context.Background(), query.ReadPosition{WaitlistID: waitlist.ID().String(), Email: "b@example.com"})

		assert.ErrorIs(t, promotedErr, query.ErrNoWaitingEntry)
		require.NoError(t, remainingErr)
		assert.Equal(t, 1, remaining.Position)
	})

	t.Run("returns the reader's failure", func(t *testing.T) {
		boom := errors.New("storage down")
		handler := query.ReadPositionHandler{Waitlists: failingReader{err: boom}}

		_, err := handler.Handle(context.Background(), query.ReadPosition{WaitlistID: ulid.Make().String(), Email: "a@example.com"})

		assert.ErrorIs(t, err, boom)
	})
}

type failingReader struct{ err error }

func (r failingReader) ReadPosition(context.Context, ulid.ULID, domain.Email) (query.PositionReading, error) {
	return query.PositionReading{}, r.err
}

func (r failingReader) ReadSummary(context.Context, ulid.ULID) (*query.WaitlistSummary, error) {
	return nil, r.err
}
