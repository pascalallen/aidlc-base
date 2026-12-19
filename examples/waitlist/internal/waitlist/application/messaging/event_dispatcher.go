package messaging

import (
	"context"

	"github.com/pascalallen/aidlc-base/examples/waitlist/internal/waitlist/domain"
)

type EventDispatcher interface {
	Dispatch(ctx context.Context, event domain.Event) error
}
