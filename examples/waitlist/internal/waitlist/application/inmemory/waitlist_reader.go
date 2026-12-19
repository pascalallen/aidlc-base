package inmemory

import (
	"context"

	"github.com/oklog/ulid/v2"

	"github.com/pascalallen/aidlc-base/examples/waitlist/internal/waitlist/application/query"
	"github.com/pascalallen/aidlc-base/examples/waitlist/internal/waitlist/domain"
)

type WaitlistReader struct {
	Waitlists *WaitlistRepository
}

func (r WaitlistReader) ReadPosition(_ context.Context, waitlistID ulid.ULID, email domain.Email) (query.PositionReading, error) {
	waitlist := r.lookup(waitlistID)
	if waitlist == nil {
		return query.PositionReading{}, nil
	}
	position, _ := waitlist.PositionOf(email)
	return query.PositionReading{WaitlistFound: true, Position: position}, nil
}

func (r WaitlistReader) ReadSummary(_ context.Context, waitlistID ulid.ULID) (*query.WaitlistSummary, error) {
	waitlist := r.lookup(waitlistID)
	if waitlist == nil {
		return nil, nil
	}
	return &query.WaitlistSummary{
		ID:           waitlist.ID().String(),
		Name:         waitlist.Name().String(),
		Capacity:     waitlist.Capacity().Int(),
		WaitingCount: waitlist.WaitingCount(),
	}, nil
}

func (r WaitlistReader) lookup(id ulid.ULID) *domain.Waitlist {
	r.Waitlists.mu.Lock()
	defer r.Waitlists.mu.Unlock()
	stored, ok := r.Waitlists.store[id]
	if !ok {
		return nil
	}
	return snapshot(stored)
}
