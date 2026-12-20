package messaging

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	appmessaging "github.com/pascalallen/aidlc-base/examples/waitlist/internal/waitlist/application/messaging"
	"github.com/pascalallen/aidlc-base/examples/waitlist/internal/waitlist/infrastructure/database"
)

type CommitFailure struct {
	Err error
}

func (f CommitFailure) Error() string {
	return fmt.Sprintf("commit failed: %v", f.Err)
}

func (f CommitFailure) Unwrap() error {
	return f.Err
}

type TransactionalCommandBus struct {
	Inner        appmessaging.CommandBus
	Transactions database.TxBeginner
	Flush        appmessaging.EventDispatcher
	Logger       *slog.Logger
}

func (b TransactionalCommandBus) Dispatch(ctx context.Context, command any) error {
	conn, err := b.Transactions.Conn(ctx)
	if err != nil {
		return err
	}
	defer conn.Close()

	tx, err := conn.BeginTx(context.WithoutCancel(ctx), nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	handlerCtx, buffer := ContextWithEventBuffer(database.ContextWithExecutor(ctx, tx))
	handlerErr := b.Inner.Dispatch(handlerCtx, command)
	if deadlineFailure := deadlinePassed(ctx); deadlineFailure != nil {
		return deadlineFailure
	}
	if handlerErr != nil {
		return handlerErr
	}

	if err := tx.Commit(); err != nil {
		return CommitFailure{Err: err}
	}

	b.flush(context.WithoutCancel(ctx), buffer)
	return nil
}

func (b TransactionalCommandBus) flush(ctx context.Context, buffer *EventBuffer) {
	for _, event := range buffer.Events() {
		if err := b.Flush.Dispatch(ctx, event); err != nil {
			b.Logger.Error("event listener failed", "event", event.EventName(), "error", err.Error())
		}
	}
}

func deadlinePassed(ctx context.Context) error {
	if errors.Is(ctx.Err(), context.DeadlineExceeded) {
		return fmt.Errorf("request deadline exceeded: %w", context.DeadlineExceeded)
	}
	return nil
}
