package messaging

import (
	"context"
	"fmt"
	"reflect"
)

type SynchronousQueryBus struct {
	handlers map[reflect.Type]func(ctx context.Context, query any) (any, error)
}

func NewSynchronousQueryBus() *SynchronousQueryBus {
	return &SynchronousQueryBus{handlers: map[reflect.Type]func(context.Context, any) (any, error){}}
}

func RegisterQuery[Q any, R any](bus *SynchronousQueryBus, handler interface {
	Handle(ctx context.Context, query Q) (R, error)
}) {
	bus.handlers[reflect.TypeFor[Q]()] = func(ctx context.Context, query any) (any, error) {
		return handler.Handle(ctx, query.(Q))
	}
}

func (b *SynchronousQueryBus) Ask(ctx context.Context, query any) (any, error) {
	handle, ok := b.handlers[reflect.TypeOf(query)]
	if !ok {
		return nil, fmt.Errorf("no handler registered for query %T", query)
	}
	return handle(ctx, query)
}
