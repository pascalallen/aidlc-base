package query_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/oklog/ulid/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/pascalallen/aidlc-base/examples/waitlist/internal/waitlist/application/query"
	"github.com/pascalallen/aidlc-base/examples/waitlist/internal/waitlist/domain"
)

func TestReadWaitlistSummaryHandler(t *testing.T) {
	t.Run("answers the identity, name, capacity and waiting count", func(t *testing.T) {
		f := newFixture()
		waitlist := f.seedWaitlist(t, 5, "a@example.com", "b@example.com")

		summary, err := f.summary.Handle(context.Background(), query.ReadWaitlistSummary{WaitlistID: waitlist.ID().String()})

		require.NoError(t, err)
		assert.Equal(t, query.WaitlistSummary{ID: waitlist.ID().String(), Name: "Launch", Capacity: 5, WaitingCount: 2}, summary)
	})

	t.Run("does not count a promoted entry", func(t *testing.T) {
		f := newFixture()
		waitlist := f.seedWaitlist(t, 5, "a@example.com", "b@example.com")
		stored, err := f.repository.GetByID(context.Background(), waitlist.ID())
		require.NoError(t, err)
		_, err = stored.PromoteNext(instant.Add(time.Hour))
		require.NoError(t, err)
		require.NoError(t, f.repository.Save(context.Background(), stored))

		summary, err := f.summary.Handle(context.Background(), query.ReadWaitlistSummary{WaitlistID: waitlist.ID().String()})

		require.NoError(t, err)
		assert.Equal(t, 1, summary.WaitingCount)
	})

	t.Run("answers a waiting count of zero for a new waitlist", func(t *testing.T) {
		f := newFixture()
		waitlist := f.seedWaitlist(t, 5)

		summary, err := f.summary.Handle(context.Background(), query.ReadWaitlistSummary{WaitlistID: waitlist.ID().String()})

		require.NoError(t, err)
		assert.Zero(t, summary.WaitingCount)
	})

	t.Run("answers an unknown waitlist when none holds the identity", func(t *testing.T) {
		f := newFixture()

		_, err := f.summary.Handle(context.Background(), query.ReadWaitlistSummary{WaitlistID: ulid.Make().String()})

		assert.ErrorIs(t, err, domain.ErrUnknownWaitlist)
	})

	t.Run("answers an unknown waitlist for a malformed identity", func(t *testing.T) {
		f := newFixture()

		_, err := f.summary.Handle(context.Background(), query.ReadWaitlistSummary{WaitlistID: "nope"})

		assert.ErrorIs(t, err, domain.ErrUnknownWaitlist)
	})

	t.Run("returns the reader's failure", func(t *testing.T) {
		boom := errors.New("storage down")
		handler := query.ReadWaitlistSummaryHandler{Waitlists: failingReader{err: boom}}

		_, err := handler.Handle(context.Background(), query.ReadWaitlistSummary{WaitlistID: ulid.Make().String()})

		assert.ErrorIs(t, err, boom)
	})
}
