package query

import (
	"context"
	"errors"

	"github.com/oklog/ulid/v2"

	"github.com/pascalallen/aidlc-base/examples/waitlist/internal/waitlist/domain"
)

var ErrNoWaitingEntry = errors.New("no waiting entry holds this email")

type PositionReading struct {
	WaitlistFound bool
	Position      int
}

type WaitlistSummary struct {
	ID           string
	Name         string
	Capacity     int
	WaitingCount int
}

type WaitlistReader interface {
	ReadPosition(ctx context.Context, waitlistID ulid.ULID, email domain.Email) (PositionReading, error)
	ReadSummary(ctx context.Context, waitlistID ulid.ULID) (*WaitlistSummary, error)
}
