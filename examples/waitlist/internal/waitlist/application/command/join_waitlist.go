package command

import (
	"context"

	"github.com/oklog/ulid/v2"

	"github.com/pascalallen/aidlc-base/examples/waitlist/internal/waitlist/application/clock"
	"github.com/pascalallen/aidlc-base/examples/waitlist/internal/waitlist/application/messaging"
	"github.com/pascalallen/aidlc-base/examples/waitlist/internal/waitlist/domain"
)

type JoinWaitlist struct {
	ID         ulid.ULID
	WaitlistID string
	Email      string
}

type JoinWaitlistHandler struct {
	Waitlists domain.WaitlistRepository
	Events    messaging.EventDispatcher
	Clock     clock.Clock
}

func (h JoinWaitlistHandler) Handle(ctx context.Context, cmd JoinWaitlist) error {
	email, err := domain.NewEmail(cmd.Email)
	if err != nil {
		return err
	}
	waitlistID, err := ulid.ParseStrict(cmd.WaitlistID)
	if err != nil {
		return domain.ErrUnknownWaitlist
	}
	waitlist, err := h.Waitlists.GetByID(ctx, waitlistID)
	if err != nil {
		return err
	}
	if waitlist == nil {
		return domain.ErrUnknownWaitlist
	}
	event, err := waitlist.Join(cmd.ID, email, h.Clock.Now())
	if err != nil {
		return err
	}
	if err := h.Waitlists.Save(ctx, waitlist); err != nil {
		return err
	}
	return h.Events.Dispatch(ctx, event)
}
