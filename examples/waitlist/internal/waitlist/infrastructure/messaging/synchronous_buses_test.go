package messaging_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/pascalallen/aidlc-base/examples/waitlist/internal/waitlist/domain"
	infra "github.com/pascalallen/aidlc-base/examples/waitlist/internal/waitlist/infrastructure/messaging"
)

type ping struct{ Value string }

type pingHandler struct {
	seen      []string
	ctxValues []any
	failWith  error
}

type ctxKey struct{}

func (h *pingHandler) Handle(ctx context.Context, command ping) error {
	h.seen = append(h.seen, command.Value)
	h.ctxValues = append(h.ctxValues, ctx.Value(ctxKey{}))
	return h.failWith
}

type pong struct{ Value string }

type pongHandler struct{ failWith error }

func (h pongHandler) Handle(_ context.Context, q ping) (pong, error) {
	if h.failWith != nil {
		return pong{}, h.failWith
	}
	return pong{Value: "re:" + q.Value}, nil
}

func TestSynchronousCommandBus(t *testing.T) {
	t.Run("routes a command to the handler registered for its type with the caller's context", func(t *testing.T) {
		bus := infra.NewSynchronousCommandBus()
		handler := &pingHandler{}
		infra.RegisterCommand[ping](bus, handler)
		ctx := context.WithValue(context.Background(), ctxKey{}, "marker")

		err := bus.Dispatch(ctx, ping{Value: "one"})

		require.NoError(t, err)
		assert.Equal(t, []string{"one"}, handler.seen)
		assert.Equal(t, []any{"marker"}, handler.ctxValues)
	})

	t.Run("returns the handler's error unchanged", func(t *testing.T) {
		bus := infra.NewSynchronousCommandBus()
		infra.RegisterCommand[ping](bus, &pingHandler{failWith: domain.ErrFullWaitlist})

		err := bus.Dispatch(context.Background(), ping{})

		assert.ErrorIs(t, err, domain.ErrFullWaitlist)
	})

	t.Run("refuses a command nobody handles", func(t *testing.T) {
		bus := infra.NewSynchronousCommandBus()

		err := bus.Dispatch(context.Background(), ping{})

		assert.Error(t, err)
	})
}

func TestSynchronousQueryBus(t *testing.T) {
	t.Run("routes a query to its handler and returns the result", func(t *testing.T) {
		bus := infra.NewSynchronousQueryBus()
		infra.RegisterQuery[ping, pong](bus, pongHandler{})

		result, err := bus.Ask(context.Background(), ping{Value: "x"})

		require.NoError(t, err)
		assert.Equal(t, pong{Value: "re:x"}, result)
	})

	t.Run("returns the handler's error", func(t *testing.T) {
		bus := infra.NewSynchronousQueryBus()
		boom := errors.New("boom")
		infra.RegisterQuery[ping, pong](bus, pongHandler{failWith: boom})

		_, err := bus.Ask(context.Background(), ping{})

		assert.ErrorIs(t, err, boom)
	})

	t.Run("refuses a query nobody handles", func(t *testing.T) {
		bus := infra.NewSynchronousQueryBus()

		_, err := bus.Ask(context.Background(), ping{})

		assert.Error(t, err)
	})
}

func TestSynchronousEventDispatcher(t *testing.T) {
	t.Run("delivers an event to every listener registered for its name in order", func(t *testing.T) {
		dispatcher := infra.NewSynchronousEventDispatcher()
		var order []string
		dispatcher.Listen("EntryJoined", func(context.Context, domain.Event) error { order = append(order, "first"); return nil })
		dispatcher.Listen("EntryJoined", func(context.Context, domain.Event) error { order = append(order, "second"); return nil })
		dispatcher.Listen("EntryPromoted", func(context.Context, domain.Event) error { order = append(order, "other"); return nil })

		err := dispatcher.Dispatch(context.Background(), sampleEvent())

		require.NoError(t, err)
		assert.Equal(t, []string{"first", "second"}, order)
	})

	t.Run("accepts an event nobody listens for", func(t *testing.T) {
		dispatcher := infra.NewSynchronousEventDispatcher()

		assert.NoError(t, dispatcher.Dispatch(context.Background(), sampleEvent()))
	})

	t.Run("runs every listener and returns their failures together", func(t *testing.T) {
		dispatcher := infra.NewSynchronousEventDispatcher()
		first, second := errors.New("first failed"), errors.New("second failed")
		ran := 0
		dispatcher.Listen("EntryJoined", func(context.Context, domain.Event) error { ran++; return first })
		dispatcher.Listen("EntryJoined", func(context.Context, domain.Event) error { ran++; return second })

		err := dispatcher.Dispatch(context.Background(), sampleEvent())

		assert.Equal(t, 2, ran)
		assert.ErrorIs(t, err, first)
		assert.ErrorIs(t, err, second)
	})
}
