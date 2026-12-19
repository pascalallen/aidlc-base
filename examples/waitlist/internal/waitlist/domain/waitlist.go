package domain

import (
	"fmt"
	"time"

	"github.com/oklog/ulid/v2"
)

type Waitlist struct {
	id         ulid.ULID
	name       WaitlistName
	capacity   Capacity
	createdAt  time.Time
	modifiedAt *time.Time
	entries    []Entry
	changed    map[ulid.ULID]struct{}
}

func CreateWaitlist(id ulid.ULID, name WaitlistName, capacity Capacity, now time.Time) (*Waitlist, WaitlistCreated, error) {
	if name.String() == "" {
		return nil, WaitlistCreated{}, fmt.Errorf("%w: name is unset", ErrInvalidInput)
	}
	if capacity.Int() < 1 {
		return nil, WaitlistCreated{}, fmt.Errorf("%w: capacity is unset", ErrInvalidInput)
	}
	waitlist := &Waitlist{
		id:        id,
		name:      name,
		capacity:  capacity,
		createdAt: now,
		changed:   map[ulid.ULID]struct{}{},
	}
	event := WaitlistCreated{WaitlistID: id, Name: name.String(), Capacity: capacity.Int(), OccurredAt: now}
	return waitlist, event, nil
}

func RestoreWaitlist(
	id ulid.ULID,
	name WaitlistName,
	capacity Capacity,
	createdAt time.Time,
	modifiedAt *time.Time,
	entries []Entry,
) *Waitlist {
	return &Waitlist{
		id:         id,
		name:       name,
		capacity:   capacity,
		createdAt:  createdAt,
		modifiedAt: modifiedAt,
		entries:    append([]Entry(nil), entries...),
		changed:    map[ulid.ULID]struct{}{},
	}
}

func (w *Waitlist) ID() ulid.ULID          { return w.id }
func (w *Waitlist) Name() WaitlistName     { return w.name }
func (w *Waitlist) Capacity() Capacity     { return w.capacity }
func (w *Waitlist) CreatedAt() time.Time   { return w.createdAt }
func (w *Waitlist) ModifiedAt() *time.Time { return w.modifiedAt }

func (w *Waitlist) Entries() []Entry {
	return append([]Entry(nil), w.entries...)
}

func (w *Waitlist) ChangedEntries() []Entry {
	var changed []Entry
	for _, entry := range w.entries {
		if _, ok := w.changed[entry.id]; ok {
			changed = append(changed, entry)
		}
	}
	return changed
}

func (w *Waitlist) WaitingCount() int {
	count := 0
	for _, entry := range w.entries {
		if entry.isWaiting() {
			count++
		}
	}
	return count
}

func (w *Waitlist) Join(entryID ulid.ULID, email Email, now time.Time) (EntryJoined, error) {
	for _, entry := range w.entries {
		if entry.email == email {
			return EntryJoined{}, ErrRepeatedEmail
		}
	}
	if w.WaitingCount() >= w.capacity.Int() {
		return EntryJoined{}, ErrFullWaitlist
	}
	joinedAt := w.nextJoinTime(now)
	w.entries = append(w.entries, Entry{
		id:         entryID,
		waitlistID: w.id,
		email:      email,
		status:     EntryStatusWaiting,
		joinedAt:   joinedAt,
		createdAt:  now,
	})
	w.changed[entryID] = struct{}{}
	w.touch(now)
	return EntryJoined{WaitlistID: w.id, EntryID: entryID, Email: email.String(), OccurredAt: joinedAt}, nil
}

func (w *Waitlist) PromoteNext(now time.Time) (EntryPromoted, error) {
	head := -1
	for i, entry := range w.entries {
		if !entry.isWaiting() {
			continue
		}
		if head < 0 || entry.sortsBefore(w.entries[head]) {
			head = i
		}
	}
	if head < 0 {
		return EntryPromoted{}, ErrEmptyWaitlist
	}
	promotedAt := now
	modifiedAt := now
	w.entries[head].status = EntryStatusPromoted
	w.entries[head].promotedAt = &promotedAt
	w.entries[head].modifiedAt = &modifiedAt
	w.changed[w.entries[head].id] = struct{}{}
	w.touch(now)
	promoted := w.entries[head]
	return EntryPromoted{WaitlistID: w.id, EntryID: promoted.id, Email: promoted.email.String(), OccurredAt: now}, nil
}

func (w *Waitlist) PositionOf(email Email) (int, bool) {
	var target *Entry
	for i := range w.entries {
		if w.entries[i].isWaiting() && w.entries[i].email == email {
			target = &w.entries[i]
			break
		}
	}
	if target == nil {
		return 0, false
	}
	position := 1
	for _, entry := range w.entries {
		if entry.isWaiting() && entry.sortsBefore(*target) {
			position++
		}
	}
	return position, true
}

func (w *Waitlist) nextJoinTime(now time.Time) time.Time {
	var latest time.Time
	for _, entry := range w.entries {
		if entry.joinedAt.After(latest) {
			latest = entry.joinedAt
		}
	}
	if now.After(latest) {
		return now
	}
	return latest.Add(time.Microsecond)
}

func (w *Waitlist) touch(now time.Time) {
	modifiedAt := now
	w.modifiedAt = &modifiedAt
}
