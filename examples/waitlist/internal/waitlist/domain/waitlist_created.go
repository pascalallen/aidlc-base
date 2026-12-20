package domain

import (
	"time"

	"github.com/oklog/ulid/v2"
)

type Event interface {
	EventName() string
}

type WaitlistCreated struct {
	WaitlistID ulid.ULID
	Name       string
	Capacity   int
	OccurredAt time.Time
}

func (WaitlistCreated) EventName() string { return "WaitlistCreated" }
