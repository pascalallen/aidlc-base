package inmemory

import (
	"context"
	"sync"

	"github.com/pascalallen/aidlc-base/examples/waitlist/internal/waitlist/domain"
)

type EventDispatcher struct {
	Journal *Journal

	mu     sync.Mutex
	events []domain.Event
}

func NewEventDispatcher(journal *Journal) *EventDispatcher {
	return &EventDispatcher{Journal: journal}
}

func (d *EventDispatcher) Dispatch(_ context.Context, event domain.Event) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.Journal.Record("dispatch:" + event.EventName())
	d.events = append(d.events, event)
	return nil
}

func (d *EventDispatcher) Reset() {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.events = nil
}

func (d *EventDispatcher) Events() []domain.Event {
	d.mu.Lock()
	defer d.mu.Unlock()
	return append([]domain.Event(nil), d.events...)
}
