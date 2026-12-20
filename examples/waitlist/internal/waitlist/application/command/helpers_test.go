package command_test

import (
	"context"
	"testing"
	"time"

	"github.com/oklog/ulid/v2"
	"github.com/stretchr/testify/require"

	"github.com/pascalallen/aidlc-base/examples/waitlist/internal/waitlist/application/command"
	"github.com/pascalallen/aidlc-base/examples/waitlist/internal/waitlist/application/inmemory"
	"github.com/pascalallen/aidlc-base/examples/waitlist/internal/waitlist/domain"
)

var instant = time.Date(2026, 12, 19, 10, 0, 0, 0, time.UTC)

type harness struct {
	journal   *inmemory.Journal
	waitlists *inmemory.WaitlistRepository
	events    *inmemory.EventDispatcher
	clock     *inmemory.FixedClock
	create    command.CreateWaitlistHandler
	join      command.JoinWaitlistHandler
	promote   command.PromoteNextEntryHandler
}

func newHarness() *harness {
	journal := inmemory.NewJournal()
	waitlists := inmemory.NewWaitlistRepository(journal)
	events := inmemory.NewEventDispatcher(journal)
	clock := &inmemory.FixedClock{Journal: journal, Instant: instant}
	return &harness{
		journal:   journal,
		waitlists: waitlists,
		events:    events,
		clock:     clock,
		create:    command.CreateWaitlistHandler{Waitlists: waitlists, Events: events, Clock: clock},
		join:      command.JoinWaitlistHandler{Waitlists: waitlists, Events: events, Clock: clock},
		promote:   command.PromoteNextEntryHandler{Waitlists: waitlists, Events: events, Clock: clock},
	}
}

func (h *harness) seedWaitlist(t *testing.T, capacity int64) ulid.ULID {
	t.Helper()
	id := ulid.Make()
	require.NoError(t, h.create.Handle(context.Background(), command.CreateWaitlist{ID: id, Name: "Launch", Capacity: capacity}))
	return id
}

func (h *harness) seedEntry(t *testing.T, waitlistID ulid.ULID, email string) ulid.ULID {
	t.Helper()
	id := ulid.Make()
	require.NoError(t, h.join.Handle(context.Background(), command.JoinWaitlist{ID: id, WaitlistID: waitlistID.String(), Email: email}))
	return id
}

func (h *harness) load(t *testing.T, id ulid.ULID) *domain.Waitlist {
	t.Helper()
	waitlist, err := h.waitlists.GetByID(context.Background(), id)
	require.NoError(t, err)
	return waitlist
}

func (h *harness) resetObservations() {
	h.journal.Reset()
	h.events.Reset()
}
