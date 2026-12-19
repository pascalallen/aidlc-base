package command

import (
	"context"

	"github.com/oklog/ulid/v2"

	"github.com/pascalallen/aidlc-base/examples/waitlist/internal/waitlist/application/clock"
	"github.com/pascalallen/aidlc-base/examples/waitlist/internal/waitlist/application/messaging"
	"github.com/pascalallen/aidlc-base/examples/waitlist/internal/waitlist/domain"
)

type CreateWaitlist struct {
	ID       ulid.ULID
	Name     string
	Capacity int64
}

type CreateWaitlistHandler struct {
	Waitlists domain.WaitlistRepository
	Events    messaging.EventDispatcher
	Clock     clock.Clock
}

func (h CreateWaitlistHandler) Handle(ctx context.Context, cmd CreateWaitlist) error {
	name, err := domain.NewWaitlistName(cmd.Name)
	if err != nil {
		return err
	}
	capacity, err := domain.NewCapacity(cmd.Capacity)
	if err != nil {
		return err
	}
	waitlist, event, err := domain.CreateWaitlist(cmd.ID, name, capacity, h.Clock.Now())
	if err != nil {
		return err
	}
	if err := h.Waitlists.Save(ctx, waitlist); err != nil {
		return err
	}
	return h.Events.Dispatch(ctx, event)
}
