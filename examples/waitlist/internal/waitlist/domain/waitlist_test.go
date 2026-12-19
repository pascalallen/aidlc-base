package domain_test

import (
	"testing"
	"time"

	"github.com/oklog/ulid/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/pascalallen/aidlc-base/examples/waitlist/internal/waitlist/domain"
)

var epoch = time.Date(2026, 12, 19, 10, 0, 0, 0, time.UTC)

func mustEmail(t *testing.T, raw string) domain.Email {
	t.Helper()
	email, err := domain.NewEmail(raw)
	require.NoError(t, err)
	return email
}

func newWaitlist(t *testing.T, capacity int64) *domain.Waitlist {
	t.Helper()
	name, err := domain.NewWaitlistName("Launch")
	require.NoError(t, err)
	size, err := domain.NewCapacity(capacity)
	require.NoError(t, err)
	waitlist, _, err := domain.CreateWaitlist(ulid.Make(), name, size, epoch)
	require.NoError(t, err)
	return waitlist
}

func join(t *testing.T, waitlist *domain.Waitlist, email string, now time.Time) ulid.ULID {
	t.Helper()
	id := ulid.Make()
	_, err := waitlist.Join(id, mustEmail(t, email), now)
	require.NoError(t, err)
	return id
}

func TestCreateWaitlist(t *testing.T) {
	t.Run("creates a waitlist holding the given identity, name and capacity", func(t *testing.T) {
		id := ulid.Make()
		name, _ := domain.NewWaitlistName("Beta")
		capacity, _ := domain.NewCapacity(3)

		waitlist, _, err := domain.CreateWaitlist(id, name, capacity, epoch)

		require.NoError(t, err)
		assert.Equal(t, id, waitlist.ID())
		assert.Equal(t, name, waitlist.Name())
		assert.Equal(t, capacity, waitlist.Capacity())
		assert.Equal(t, epoch, waitlist.CreatedAt())
		assert.Nil(t, waitlist.ModifiedAt())
		assert.Empty(t, waitlist.Entries())
	})

	t.Run("raises a WaitlistCreated event carrying the identity, name, capacity and time", func(t *testing.T) {
		id := ulid.Make()
		name, _ := domain.NewWaitlistName("Beta")
		capacity, _ := domain.NewCapacity(3)

		_, event, err := domain.CreateWaitlist(id, name, capacity, epoch)

		require.NoError(t, err)
		assert.Equal(t, domain.WaitlistCreated{WaitlistID: id, Name: "Beta", Capacity: 3, OccurredAt: epoch}, event)
		assert.Equal(t, "WaitlistCreated", event.EventName())
	})

	t.Run("refuses an unset name", func(t *testing.T) {
		capacity, _ := domain.NewCapacity(1)

		_, _, err := domain.CreateWaitlist(ulid.Make(), domain.WaitlistName{}, capacity, epoch)

		assert.ErrorIs(t, err, domain.ErrInvalidInput)
	})

	t.Run("refuses an unset capacity", func(t *testing.T) {
		name, _ := domain.NewWaitlistName("Beta")

		_, _, err := domain.CreateWaitlist(ulid.Make(), name, domain.Capacity{}, epoch)

		assert.ErrorIs(t, err, domain.ErrInvalidInput)
	})
}

func TestWaitlistJoin(t *testing.T) {
	t.Run("adds a waiting entry with the join time and sets modifiedAt", func(t *testing.T) {
		waitlist := newWaitlist(t, 2)
		now := epoch.Add(time.Minute)
		entryID := ulid.Make()

		_, err := waitlist.Join(entryID, mustEmail(t, "ada@example.com"), now)

		require.NoError(t, err)
		require.Len(t, waitlist.Entries(), 1)
		entry := waitlist.Entries()[0]
		assert.Equal(t, entryID, entry.ID())
		assert.Equal(t, waitlist.ID(), entry.WaitlistID())
		assert.Equal(t, "ada@example.com", entry.Email().String())
		assert.Equal(t, domain.EntryStatusWaiting, entry.Status())
		assert.Equal(t, now, entry.JoinedAt())
		assert.Nil(t, entry.PromotedAt())
		assert.Equal(t, now, entry.CreatedAt())
		assert.Nil(t, entry.ModifiedAt())
		require.NotNil(t, waitlist.ModifiedAt())
		assert.Equal(t, now, *waitlist.ModifiedAt())
	})

	t.Run("raises an EntryJoined event", func(t *testing.T) {
		waitlist := newWaitlist(t, 2)
		now := epoch.Add(time.Minute)
		entryID := ulid.Make()

		event, err := waitlist.Join(entryID, mustEmail(t, "Ada@Example.com"), now)

		require.NoError(t, err)
		assert.Equal(t, domain.EntryJoined{WaitlistID: waitlist.ID(), EntryID: entryID, Email: "ada@example.com", OccurredAt: now}, event)
		assert.Equal(t, "EntryJoined", event.EventName())
	})

	t.Run("refuses a join when the waitlist is full", func(t *testing.T) {
		waitlist := newWaitlist(t, 1)
		join(t, waitlist, "a@example.com", epoch.Add(time.Minute))

		_, err := waitlist.Join(ulid.Make(), mustEmail(t, "b@example.com"), epoch.Add(2*time.Minute))

		assert.ErrorIs(t, err, domain.ErrFullWaitlist)
		assert.Len(t, waitlist.Entries(), 1)
	})

	t.Run("refuses a repeated email whatever its case or spacing", func(t *testing.T) {
		waitlist := newWaitlist(t, 3)
		join(t, waitlist, "a@example.com", epoch.Add(time.Minute))

		_, err := waitlist.Join(ulid.Make(), mustEmail(t, "  A@EXAMPLE.com "), epoch.Add(2*time.Minute))

		assert.ErrorIs(t, err, domain.ErrRepeatedEmail)
		assert.Len(t, waitlist.Entries(), 1)
	})

	t.Run("refuses the email of a promoted entry as repeated", func(t *testing.T) {
		waitlist := newWaitlist(t, 3)
		join(t, waitlist, "a@example.com", epoch.Add(time.Minute))
		_, err := waitlist.PromoteNext(epoch.Add(2 * time.Minute))
		require.NoError(t, err)

		_, err = waitlist.Join(ulid.Make(), mustEmail(t, "a@example.com"), epoch.Add(3*time.Minute))

		assert.ErrorIs(t, err, domain.ErrRepeatedEmail)
	})

	t.Run("answers a repeated email before a full waitlist", func(t *testing.T) {
		waitlist := newWaitlist(t, 1)
		join(t, waitlist, "a@example.com", epoch.Add(time.Minute))

		_, err := waitlist.Join(ulid.Make(), mustEmail(t, "a@example.com"), epoch.Add(2*time.Minute))

		assert.ErrorIs(t, err, domain.ErrRepeatedEmail)
	})

	t.Run("changes nothing and raises nothing on a refusal", func(t *testing.T) {
		waitlist := newWaitlist(t, 1)
		join(t, waitlist, "a@example.com", epoch.Add(time.Minute))
		modifiedBefore := *waitlist.ModifiedAt()
		changedBefore := len(waitlist.ChangedEntries())

		event, err := waitlist.Join(ulid.Make(), mustEmail(t, "b@example.com"), epoch.Add(5*time.Minute))

		require.Error(t, err)
		assert.Equal(t, domain.EntryJoined{}, event)
		assert.Len(t, waitlist.Entries(), 1)
		assert.Equal(t, modifiedBefore, *waitlist.ModifiedAt())
		assert.Len(t, waitlist.ChangedEntries(), changedBefore)
	})

	t.Run("gives the join time one microsecond after the latest when the clock equals it", func(t *testing.T) {
		waitlist := newWaitlist(t, 3)
		now := epoch.Add(time.Minute)
		join(t, waitlist, "a@example.com", now)

		join(t, waitlist, "b@example.com", now)

		assert.Equal(t, now.Add(time.Microsecond), waitlist.Entries()[1].JoinedAt())
	})

	t.Run("gives the join time one microsecond after the latest when the clock is earlier", func(t *testing.T) {
		waitlist := newWaitlist(t, 3)
		now := epoch.Add(time.Minute)
		join(t, waitlist, "a@example.com", now)

		join(t, waitlist, "b@example.com", now.Add(-time.Hour))

		assert.Equal(t, now.Add(time.Microsecond), waitlist.Entries()[1].JoinedAt())
	})

	t.Run("keeps join times strictly increasing across many joins at one instant", func(t *testing.T) {
		waitlist := newWaitlist(t, 5)
		for _, email := range []string{"a@example.com", "b@example.com", "c@example.com", "d@example.com", "e@example.com"} {
			join(t, waitlist, email, epoch)
		}

		entries := waitlist.Entries()
		for i := 1; i < len(entries); i++ {
			assert.True(t, entries[i].JoinedAt().After(entries[i-1].JoinedAt()))
		}
	})

	t.Run("counts promoted entries as freeing a slot", func(t *testing.T) {
		waitlist := newWaitlist(t, 1)
		join(t, waitlist, "a@example.com", epoch.Add(time.Minute))
		_, err := waitlist.PromoteNext(epoch.Add(2 * time.Minute))
		require.NoError(t, err)

		_, err = waitlist.Join(ulid.Make(), mustEmail(t, "b@example.com"), epoch.Add(3*time.Minute))

		assert.NoError(t, err)
	})
}

func TestWaitlistPromoteNext(t *testing.T) {
	t.Run("promotes the entry that joined first and records the promotion time", func(t *testing.T) {
		waitlist := newWaitlist(t, 3)
		first := join(t, waitlist, "a@example.com", epoch.Add(time.Minute))
		join(t, waitlist, "b@example.com", epoch.Add(2*time.Minute))
		now := epoch.Add(time.Hour)

		event, err := waitlist.PromoteNext(now)

		require.NoError(t, err)
		promoted := waitlist.Entries()[0]
		assert.Equal(t, first, promoted.ID())
		assert.Equal(t, domain.EntryStatusPromoted, promoted.Status())
		require.NotNil(t, promoted.PromotedAt())
		assert.Equal(t, now, *promoted.PromotedAt())
		require.NotNil(t, promoted.ModifiedAt())
		assert.Equal(t, now, *promoted.ModifiedAt())
		assert.Equal(t, now, *waitlist.ModifiedAt())
		assert.Equal(t, domain.EntryPromoted{WaitlistID: waitlist.ID(), EntryID: first, Email: "a@example.com", OccurredAt: now}, event)
		assert.Equal(t, "EntryPromoted", event.EventName())
	})

	t.Run("changes exactly one entry", func(t *testing.T) {
		waitlist := newWaitlist(t, 3)
		join(t, waitlist, "a@example.com", epoch.Add(time.Minute))
		join(t, waitlist, "b@example.com", epoch.Add(2*time.Minute))

		_, err := waitlist.PromoteNext(epoch.Add(time.Hour))

		require.NoError(t, err)
		assert.Equal(t, domain.EntryStatusPromoted, waitlist.Entries()[0].Status())
		assert.Equal(t, domain.EntryStatusWaiting, waitlist.Entries()[1].Status())
	})

	t.Run("breaks equal join times by entry identity", func(t *testing.T) {
		low := ulid.MustParse("01ARZ3NDEKTSV4RRFFQ69G5FAA")
		high := ulid.MustParse("01ARZ3NDEKTSV4RRFFQ69G5FAB")
		joined := epoch.Add(time.Minute)
		waitlistID := ulid.Make()
		name, _ := domain.NewWaitlistName("Tie")
		capacity, _ := domain.NewCapacity(2)
		entries := []domain.Entry{
			domain.RestoreEntry(high, waitlistID, mustEmail(t, "high@example.com"), domain.EntryStatusWaiting, joined, nil, joined, nil),
			domain.RestoreEntry(low, waitlistID, mustEmail(t, "low@example.com"), domain.EntryStatusWaiting, joined, nil, joined, nil),
		}
		waitlist := domain.RestoreWaitlist(waitlistID, name, capacity, epoch, nil, entries)

		event, err := waitlist.PromoteNext(epoch.Add(time.Hour))

		require.NoError(t, err)
		assert.Equal(t, low, event.EntryID)
	})

	t.Run("refuses a promotion on an empty waitlist and changes nothing", func(t *testing.T) {
		waitlist := newWaitlist(t, 2)

		event, err := waitlist.PromoteNext(epoch.Add(time.Hour))

		assert.ErrorIs(t, err, domain.ErrEmptyWaitlist)
		assert.Equal(t, domain.EntryPromoted{}, event)
		assert.Nil(t, waitlist.ModifiedAt())
		assert.Empty(t, waitlist.ChangedEntries())
	})

	t.Run("refuses a promotion when every entry is already promoted", func(t *testing.T) {
		waitlist := newWaitlist(t, 2)
		join(t, waitlist, "a@example.com", epoch.Add(time.Minute))
		_, err := waitlist.PromoteNext(epoch.Add(2 * time.Minute))
		require.NoError(t, err)

		_, err = waitlist.PromoteNext(epoch.Add(3 * time.Minute))

		assert.ErrorIs(t, err, domain.ErrEmptyWaitlist)
	})
}

func TestWaitlistPosition(t *testing.T) {
	t.Run("gives the first waiting entry position 1 and counts upward", func(t *testing.T) {
		waitlist := newWaitlist(t, 3)
		join(t, waitlist, "a@example.com", epoch.Add(time.Minute))
		join(t, waitlist, "b@example.com", epoch.Add(2*time.Minute))
		join(t, waitlist, "c@example.com", epoch.Add(3*time.Minute))

		for email, want := range map[string]int{"a@example.com": 1, "b@example.com": 2, "c@example.com": 3} {
			position, found := waitlist.PositionOf(mustEmail(t, email))

			assert.True(t, found)
			assert.Equal(t, want, position, email)
		}
	})

	t.Run("lowers every remaining position by one after a promotion", func(t *testing.T) {
		waitlist := newWaitlist(t, 3)
		join(t, waitlist, "a@example.com", epoch.Add(time.Minute))
		join(t, waitlist, "b@example.com", epoch.Add(2*time.Minute))
		_, err := waitlist.PromoteNext(epoch.Add(time.Hour))
		require.NoError(t, err)

		position, found := waitlist.PositionOf(mustEmail(t, "b@example.com"))

		assert.True(t, found)
		assert.Equal(t, 1, position)
	})

	t.Run("gives a promoted entry no position", func(t *testing.T) {
		waitlist := newWaitlist(t, 3)
		join(t, waitlist, "a@example.com", epoch.Add(time.Minute))
		_, err := waitlist.PromoteNext(epoch.Add(time.Hour))
		require.NoError(t, err)

		_, found := waitlist.PositionOf(mustEmail(t, "a@example.com"))

		assert.False(t, found)
	})

	t.Run("gives an email that never joined no position", func(t *testing.T) {
		waitlist := newWaitlist(t, 3)

		_, found := waitlist.PositionOf(mustEmail(t, "ghost@example.com"))

		assert.False(t, found)
	})

	t.Run("matches the email whatever its case", func(t *testing.T) {
		waitlist := newWaitlist(t, 3)
		join(t, waitlist, "a@example.com", epoch.Add(time.Minute))

		position, found := waitlist.PositionOf(mustEmail(t, " A@Example.COM"))

		assert.True(t, found)
		assert.Equal(t, 1, position)
	})
}

func TestWaitlistWaitingCount(t *testing.T) {
	t.Run("counts waiting entries and not promoted ones", func(t *testing.T) {
		waitlist := newWaitlist(t, 3)
		assert.Equal(t, 0, waitlist.WaitingCount())
		join(t, waitlist, "a@example.com", epoch.Add(time.Minute))
		join(t, waitlist, "b@example.com", epoch.Add(2*time.Minute))
		assert.Equal(t, 2, waitlist.WaitingCount())

		_, err := waitlist.PromoteNext(epoch.Add(time.Hour))
		require.NoError(t, err)

		assert.Equal(t, 1, waitlist.WaitingCount())
	})
}

func TestWaitlistChangedEntries(t *testing.T) {
	t.Run("reports the new entry after a join and the promoted entry after a promotion", func(t *testing.T) {
		waitlist := newWaitlist(t, 3)
		first := join(t, waitlist, "a@example.com", epoch.Add(time.Minute))
		join(t, waitlist, "b@example.com", epoch.Add(2*time.Minute))
		restored := domain.RestoreWaitlist(waitlist.ID(), waitlist.Name(), waitlist.Capacity(), waitlist.CreatedAt(), waitlist.ModifiedAt(), waitlist.Entries())
		assert.Empty(t, restored.ChangedEntries())

		_, err := restored.PromoteNext(epoch.Add(time.Hour))

		require.NoError(t, err)
		require.Len(t, restored.ChangedEntries(), 1)
		assert.Equal(t, first, restored.ChangedEntries()[0].ID())
	})
}
