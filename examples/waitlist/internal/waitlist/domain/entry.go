package domain

import (
	"time"

	"github.com/oklog/ulid/v2"
)

type EntryStatus string

const (
	EntryStatusWaiting  EntryStatus = "waiting"
	EntryStatusPromoted EntryStatus = "promoted"
)

type Entry struct {
	id         ulid.ULID
	waitlistID ulid.ULID
	email      Email
	status     EntryStatus
	joinedAt   time.Time
	promotedAt *time.Time
	createdAt  time.Time
	modifiedAt *time.Time
}

func RestoreEntry(
	id, waitlistID ulid.ULID,
	email Email,
	status EntryStatus,
	joinedAt time.Time,
	promotedAt *time.Time,
	createdAt time.Time,
	modifiedAt *time.Time,
) Entry {
	return Entry{
		id:         id,
		waitlistID: waitlistID,
		email:      email,
		status:     status,
		joinedAt:   joinedAt,
		promotedAt: promotedAt,
		createdAt:  createdAt,
		modifiedAt: modifiedAt,
	}
}

func (e Entry) ID() ulid.ULID          { return e.id }
func (e Entry) WaitlistID() ulid.ULID  { return e.waitlistID }
func (e Entry) Email() Email           { return e.email }
func (e Entry) Status() EntryStatus    { return e.status }
func (e Entry) JoinedAt() time.Time    { return e.joinedAt }
func (e Entry) PromotedAt() *time.Time { return e.promotedAt }
func (e Entry) CreatedAt() time.Time   { return e.createdAt }
func (e Entry) ModifiedAt() *time.Time { return e.modifiedAt }

func (e Entry) isWaiting() bool {
	return e.status == EntryStatusWaiting
}

func (e Entry) sortsBefore(other Entry) bool {
	if !e.joinedAt.Equal(other.joinedAt) {
		return e.joinedAt.Before(other.joinedAt)
	}
	return e.id.Compare(other.id) < 0
}
