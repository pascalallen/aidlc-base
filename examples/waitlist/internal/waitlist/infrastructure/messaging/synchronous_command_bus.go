package messaging

import (
	"context"
	"fmt"
	"reflect"
)

type SynchronousCommandBus struct {
	handlers map[reflect.Type]func(ctx context.Context, command any) error
}

func NewSynchronousCommandBus() *SynchronousCommandBus {
	return &SynchronousCommandBus{handlers: map[reflect.Type]func(context.Context, any) error{}}
}

func RegisterCommand[C any](bus *SynchronousCommandBus, handler interface {
	Handle(ctx context.Context, command C) error
}) {
	bus.handlers[reflect.TypeFor[C]()] = func(ctx context.Context, command any) error {
		return handler.Handle(ctx, command.(C))
	}
}

func (b *SynchronousCommandBus) Dispatch(ctx context.Context, command any) error {
	handle, ok := b.handlers[reflect.TypeOf(command)]
	if !ok {
		return fmt.Errorf("no handler registered for command %T", command)
	}
	return handle(ctx, command)
}
