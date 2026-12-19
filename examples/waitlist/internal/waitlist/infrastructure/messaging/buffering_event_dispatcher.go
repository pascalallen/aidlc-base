package messaging

import (
	"context"
	"errors"
	"sync"

	"github.com/pascalallen/aidlc-base/examples/waitlist/internal/waitlist/domain"
)

type bufferKey struct{}

type EventBuffer struct {
	mu     sync.Mutex
	events []domain.Event
}

func (b *EventBuffer) add(event domain.Event) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.events = append(b.events, event)
}

func (b *EventBuffer) Events() []domain.Event {
	b.mu.Lock()
	defer b.mu.Unlock()
	return append([]domain.Event(nil), b.events...)
}

func ContextWithEventBuffer(ctx context.Context) (context.Context, *EventBuffer) {
	buffer := &EventBuffer{}
	return context.WithValue(ctx, bufferKey{}, buffer), buffer
}

type BufferingEventDispatcher struct{}

func (BufferingEventDispatcher) Dispatch(ctx context.Context, event domain.Event) error {
	buffer, ok := ctx.Value(bufferKey{}).(*EventBuffer)
	if !ok {
		return errors.New("no event buffer in the context: the command is not running inside a transaction")
	}
	buffer.add(event)
	return nil
}
