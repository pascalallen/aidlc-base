package domain

import (
	"time"

	"github.com/oklog/ulid/v2"
)

type EntryPromoted struct {
	WaitlistID ulid.ULID
	EntryID    ulid.ULID
	Email      string
	OccurredAt time.Time
}

func (EntryPromoted) EventName() string { return "EntryPromoted" }
