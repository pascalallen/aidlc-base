package query

import (
	"context"

	"github.com/oklog/ulid/v2"

	"github.com/pascalallen/aidlc-base/examples/waitlist/internal/waitlist/domain"
)

type ReadWaitlistSummary struct {
	WaitlistID string
}

type ReadWaitlistSummaryHandler struct {
	Waitlists WaitlistReader
}

func (h ReadWaitlistSummaryHandler) Handle(ctx context.Context, q ReadWaitlistSummary) (WaitlistSummary, error) {
	waitlistID, err := ulid.ParseStrict(q.WaitlistID)
	if err != nil {
		return WaitlistSummary{}, domain.ErrUnknownWaitlist
	}
	summary, err := h.Waitlists.ReadSummary(ctx, waitlistID)
	if err != nil {
		return WaitlistSummary{}, err
	}
	if summary == nil {
		return WaitlistSummary{}, domain.ErrUnknownWaitlist
	}
	return *summary, nil
}
