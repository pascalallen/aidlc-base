package command

import (
	"context"

	"github.com/oklog/ulid/v2"

	"github.com/pascalallen/aidlc-base/examples/waitlist/internal/waitlist/application/clock"
	"github.com/pascalallen/aidlc-base/examples/waitlist/internal/waitlist/application/messaging"
	"github.com/pascalallen/aidlc-base/examples/waitlist/internal/waitlist/domain"
)

type PromoteNextEntry struct {
	WaitlistID string
}

type PromoteNextEntryHandler struct {
	Waitlists domain.WaitlistRepository
	Events    messaging.EventDispatcher
	Clock     clock.Clock
}

func (h PromoteNextEntryHandler) Handle(ctx context.Context, cmd PromoteNextEntry) error {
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
	event, err := waitlist.PromoteNext(h.Clock.Now())
	if err != nil {
		return err
	}
	if err := h.Waitlists.Save(ctx, waitlist); err != nil {
		return err
	}
	return h.Events.Dispatch(ctx, event)
}
