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

func TestPromoteNextEntryHandler(t *testing.T) {
	t.Run("promotes the first waiting entry and saves it", func(t *testing.T) {
		h := newHarness()
		waitlistID := h.seedWaitlist(t, 3)
		first := h.seedEntry(t, waitlistID, "a@example.com")
		h.seedEntry(t, waitlistID, "b@example.com")

		err := h.promote.Handle(context.Background(), command.PromoteNextEntry{WaitlistID: waitlistID.String()})

		require.NoError(t, err)
		entries := h.load(t, waitlistID).Entries()
		assert.Equal(t, first, entries[0].ID())
		assert.Equal(t, domain.EntryStatusPromoted, entries[0].Status())
		assert.Equal(t, domain.EntryStatusWaiting, entries[1].Status())
	})

	t.Run("reads the clock after the load and dispatches EntryPromoted only after the save", func(t *testing.T) {
		h := newHarness()
		waitlistID := h.seedWaitlist(t, 3)
		h.seedEntry(t, waitlistID, "a@example.com")
		h.resetObservations()

		require.NoError(t, h.promote.Handle(context.Background(), command.PromoteNextEntry{WaitlistID: waitlistID.String()}))

		assert.Equal(t, []string{"load", "now", "save", "dispatch:EntryPromoted"}, h.journal.Entries())
	})

	t.Run("refuses an empty waitlist and saves and dispatches nothing", func(t *testing.T) {
		h := newHarness()
		waitlistID := h.seedWaitlist(t, 3)
		h.resetObservations()

		err := h.promote.Handle(context.Background(), command.PromoteNextEntry{WaitlistID: waitlistID.String()})

		assert.ErrorIs(t, err, domain.ErrEmptyWaitlist)
		assert.Equal(t, []string{"load", "now"}, h.journal.Entries())
		assert.Empty(t, h.events.Events())
	})

	t.Run("answers an unknown waitlist for a malformed identity", func(t *testing.T) {
		h := newHarness()

		err := h.promote.Handle(context.Background(), command.PromoteNextEntry{WaitlistID: "nope"})

		assert.ErrorIs(t, err, domain.ErrUnknownWaitlist)
		assert.Empty(t, h.journal.Entries())
	})

	t.Run("answers an unknown waitlist when none holds the identity", func(t *testing.T) {
		h := newHarness()

		err := h.promote.Handle(context.Background(), command.PromoteNextEntry{WaitlistID: ulid.Make().String()})

		assert.ErrorIs(t, err, domain.ErrUnknownWaitlist)
		assert.Empty(t, h.events.Events())
	})

	t.Run("reopens one slot of a full waitlist", func(t *testing.T) {
		h := newHarness()
		waitlistID := h.seedWaitlist(t, 1)
		h.seedEntry(t, waitlistID, "a@example.com")
		require.NoError(t, h.promote.Handle(context.Background(), command.PromoteNextEntry{WaitlistID: waitlistID.String()}))

		err := h.join.Handle(context.Background(), command.JoinWaitlist{ID: ulid.Make(), WaitlistID: waitlistID.String(), Email: "b@example.com"})

		assert.NoError(t, err)
	})
}
