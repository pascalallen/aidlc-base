package messaging

import "context"

type CommandBus interface {
	Dispatch(ctx context.Context, command any) error
}
