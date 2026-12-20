package messaging

import (
	"context"
	"errors"

	"github.com/pascalallen/aidlc-base/examples/waitlist/internal/waitlist/domain"
)

type Listener func(ctx context.Context, event domain.Event) error

type SynchronousEventDispatcher struct {
	listeners map[string][]Listener
}

func NewSynchronousEventDispatcher() *SynchronousEventDispatcher {
	return &SynchronousEventDispatcher{listeners: map[string][]Listener{}}
}

func (d *SynchronousEventDispatcher) Listen(eventName string, listener Listener) {
	d.listeners[eventName] = append(d.listeners[eventName], listener)
}

func (d *SynchronousEventDispatcher) Dispatch(ctx context.Context, event domain.Event) error {
	var failures []error
	for _, listener := range d.listeners[event.EventName()] {
		if err := listener(ctx, event); err != nil {
			failures = append(failures, err)
		}
	}
	return errors.Join(failures...)
}
