package query

import (
	"context"

	"github.com/oklog/ulid/v2"

	"github.com/pascalallen/aidlc-base/examples/waitlist/internal/waitlist/domain"
)

type ReadPosition struct {
	WaitlistID string
	Email      string
}

type PositionResult struct {
	Position int
}

type ReadPositionHandler struct {
	Waitlists WaitlistReader
}

func (h ReadPositionHandler) Handle(ctx context.Context, q ReadPosition) (PositionResult, error) {
	email, err := domain.NewEmail(q.Email)
	if err != nil {
		return PositionResult{}, err
	}
	waitlistID, err := ulid.ParseStrict(q.WaitlistID)
	if err != nil {
		return PositionResult{}, domain.ErrUnknownWaitlist
	}
	reading, err := h.Waitlists.ReadPosition(ctx, waitlistID, email)
	if err != nil {
		return PositionResult{}, err
	}
	if !reading.WaitlistFound {
		return PositionResult{}, domain.ErrUnknownWaitlist
	}
	if reading.Position < 1 {
		return PositionResult{}, ErrNoWaitingEntry
	}
	return PositionResult{Position: reading.Position}, nil
}
