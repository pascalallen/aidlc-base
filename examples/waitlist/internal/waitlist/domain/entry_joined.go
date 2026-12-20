package domain

import (
	"time"

	"github.com/oklog/ulid/v2"
)

type EntryJoined struct {
	WaitlistID ulid.ULID
	EntryID    ulid.ULID
	Email      string
	OccurredAt time.Time
}

func (EntryJoined) EventName() string { return "EntryJoined" }
