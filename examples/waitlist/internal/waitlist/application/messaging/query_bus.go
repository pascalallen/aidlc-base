package messaging

import "context"

type QueryBus interface {
	Ask(ctx context.Context, query any) (any, error)
}
