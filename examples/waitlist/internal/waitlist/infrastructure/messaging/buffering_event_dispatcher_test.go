package messaging_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	infra "github.com/pascalallen/aidlc-base/examples/waitlist/internal/waitlist/infrastructure/messaging"
)

func TestBufferingEventDispatcher(t *testing.T) {
	t.Run("holds events in the order they were dispatched", func(t *testing.T) {
		ctx, buffer := infra.ContextWithEventBuffer(context.Background())
		first, second := sampleEvent(), sampleEvent()
		dispatcher := infra.BufferingEventDispatcher{}

		require.NoError(t, dispatcher.Dispatch(ctx, first))
		require.NoError(t, dispatcher.Dispatch(ctx, second))

		assert.Equal(t, 2, len(buffer.Events()))
		assert.Equal(t, first, buffer.Events()[0])
		assert.Equal(t, second, buffer.Events()[1])
	})

	t.Run("fails loudly when the context carries no buffer", func(t *testing.T) {
		dispatcher := infra.BufferingEventDispatcher{}

		err := dispatcher.Dispatch(context.Background(), sampleEvent())

		assert.Error(t, err)
	})

	t.Run("keeps two contexts' buffers apart", func(t *testing.T) {
		firstCtx, firstBuffer := infra.ContextWithEventBuffer(context.Background())
		secondCtx, secondBuffer := infra.ContextWithEventBuffer(context.Background())
		dispatcher := infra.BufferingEventDispatcher{}

		require.NoError(t, dispatcher.Dispatch(firstCtx, sampleEvent()))
		require.NoError(t, dispatcher.Dispatch(secondCtx, sampleEvent()))
		require.NoError(t, dispatcher.Dispatch(secondCtx, sampleEvent()))

		assert.Len(t, firstBuffer.Events(), 1)
		assert.Len(t, secondBuffer.Events(), 2)
	})
}
