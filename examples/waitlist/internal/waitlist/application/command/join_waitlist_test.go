package command_test

import (
	"context"
	"testing"

	"github.com/oklog/ulid/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/pascalallen/aidlc-base/examples/waitlist/internal/waitlist/application/command"
	"github.com/pascalallen/aidlc-base/examples/waitlist/internal/waitlist/domain"
)

func TestJoinWaitlistHandler(t *testing.T) {
	t.Run("saves a waiting entry carrying the supplied identity and the normalised email", func(t *testing.T) {
		h := newHarness()
		waitlistID := h.seedWaitlist(t, 2)
		entryID := ulid.Make()

		err := h.join.Handle(context.Background(), command.JoinWaitlist{ID: entryID, WaitlistID: waitlistID.String(), Email: " Ada@Example.com "})

		require.NoError(t, err)
		entries := h.load(t, waitlistID).Entries()
		require.Len(t, entries, 1)
		assert.Equal(t, entryID, entries[0].ID())
		assert.Equal(t, "ada@example.com", entries[0].Email().String())
		assert.Equal(t, domain.EntryStatusWaiting, entries[0].Status())
	})

	t.Run("reads the clock after the load and dispatches EntryJoined only after the save", func(t *testing.T) {
		h := newHarness()
		waitlistID := h.seedWaitlist(t, 2)
		h.resetObservations()

		require.NoError(t, h.join.Handle(context.Background(), command.JoinWaitlist{ID: ulid.Make(), WaitlistID: waitlistID.String(), Email: "a@example.com"}))

		assert.Equal(t, []string{"load", "now", "save", "dispatch:EntryJoined"}, h.journal.Entries())
	})

	t.Run("refuses an invalid email as invalid input without loading the waitlist", func(t *testing.T) {
		h := newHarness()
		waitlistID := h.seedWaitlist(t, 2)
		h.resetObservations()

		err := h.join.Handle(context.Background(), command.JoinWaitlist{ID: ulid.Make(), WaitlistID: waitlistID.String(), Email: "not-an-email"})

		assert.ErrorIs(t, err, domain.ErrInvalidInput)
		assert.Empty(t, h.journal.Entries())
	})

	t.Run("answers invalid input when both the waitlist identity and the email are malformed", func(t *testing.T) {
		h := newHarness()

		err := h.join.Handle(context.Background(), command.JoinWaitlist{ID: ulid.Make(), WaitlistID: "not-a-ulid", Email: "nope"})

		assert.ErrorIs(t, err, domain.ErrInvalidInput)
		assert.NotErrorIs(t, err, domain.ErrUnknownWaitlist)
	})

	t.Run("answers an unknown waitlist when the identity is malformed and the email is valid", func(t *testing.T) {
		h := newHarness()

		err := h.join.Handle(context.Background(), command.JoinWaitlist{ID: ulid.Make(), WaitlistID: "not-a-ulid", Email: "a@example.com"})

		assert.ErrorIs(t, err, domain.ErrUnknownWaitlist)
		assert.Empty(t, h.journal.Entries())
	})

	t.Run("answers an unknown waitlist when no waitlist holds the identity", func(t *testing.T) {
		h := newHarness()

		err := h.join.Handle(context.Background(), command.JoinWaitlist{ID: ulid.Make(), WaitlistID: ulid.Make().String(), Email: "a@example.com"})

		assert.ErrorIs(t, err, domain.ErrUnknownWaitlist)
		assert.Empty(t, h.events.Events())
	})

	t.Run("refuses a repeated email before a full waitlist", func(t *testing.T) {
		h := newHarness()
		waitlistID := h.seedWaitlist(t, 1)
		h.seedEntry(t, waitlistID, "a@example.com")

		err := h.join.Handle(context.Background(), command.JoinWaitlist{ID: ulid.Make(), WaitlistID: waitlistID.String(), Email: "A@example.com"})

		assert.ErrorIs(t, err, domain.ErrRepeatedEmail)
	})

	t.Run("refuses a join to a full waitlist and saves and dispatches nothing", func(t *testing.T) {
		h := newHarness()
		waitlistID := h.seedWaitlist(t, 1)
		h.seedEntry(t, waitlistID, "a@example.com")
		h.resetObservations()

		err := h.join.Handle(context.Background(), command.JoinWaitlist{ID: ulid.Make(), WaitlistID: waitlistID.String(), Email: "b@example.com"})

		assert.ErrorIs(t, err, domain.ErrFullWaitlist)
		assert.Equal(t, []string{"load", "now"}, h.journal.Entries())
		assert.Empty(t, h.events.Events())
		assert.Len(t, h.load(t, waitlistID).Entries(), 1)
	})

	t.Run("gives later joins later join times even when the clock does not move", func(t *testing.T) {
		h := newHarness()
		waitlistID := h.seedWaitlist(t, 3)
		h.seedEntry(t, waitlistID, "a@example.com")
		h.seedEntry(t, waitlistID, "b@example.com")

		entries := h.load(t, waitlistID).Entries()

		assert.True(t, entries[1].JoinedAt().After(entries[0].JoinedAt()))
	})
}
