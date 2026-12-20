package command_test

import (
	"context"
	"strings"
	"testing"

	"github.com/oklog/ulid/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/pascalallen/aidlc-base/examples/waitlist/internal/waitlist/application/command"
	"github.com/pascalallen/aidlc-base/examples/waitlist/internal/waitlist/domain"
)

func TestCreateWaitlistHandler(t *testing.T) {
	t.Run("saves a waitlist with the supplied identity, trimmed name and capacity", func(t *testing.T) {
		h := newHarness()
		id := ulid.Make()

		err := h.create.Handle(context.Background(), command.CreateWaitlist{ID: id, Name: "  Launch  ", Capacity: 5})

		require.NoError(t, err)
		saved := h.load(t, id)
		require.NotNil(t, saved)
		assert.Equal(t, "Launch", saved.Name().String())
		assert.Equal(t, 5, saved.Capacity().Int())
		assert.Equal(t, instant, saved.CreatedAt())
	})

	t.Run("dispatches WaitlistCreated only after the save", func(t *testing.T) {
		h := newHarness()
		id := ulid.Make()

		require.NoError(t, h.create.Handle(context.Background(), command.CreateWaitlist{ID: id, Name: "Launch", Capacity: 5}))

		assert.Equal(t, []string{"now", "save", "dispatch:WaitlistCreated"}, h.journal.Entries())
		assert.Equal(t, []domain.Event{domain.WaitlistCreated{WaitlistID: id, Name: "Launch", Capacity: 5, OccurredAt: instant}}, h.events.Events())
	})

	t.Run("refuses an invalid name and saves and dispatches nothing", func(t *testing.T) {
		h := newHarness()

		err := h.create.Handle(context.Background(), command.CreateWaitlist{ID: ulid.Make(), Name: strings.Repeat("n", 201), Capacity: 5})

		assert.ErrorIs(t, err, domain.ErrInvalidInput)
		assert.Zero(t, h.waitlists.Count())
		assert.Empty(t, h.events.Events())
		assert.Empty(t, h.journal.Entries())
	})

	t.Run("refuses a blank name", func(t *testing.T) {
		h := newHarness()

		err := h.create.Handle(context.Background(), command.CreateWaitlist{ID: ulid.Make(), Name: "   ", Capacity: 5})

		assert.ErrorIs(t, err, domain.ErrInvalidInput)
		assert.Zero(t, h.waitlists.Count())
	})

	t.Run("refuses a capacity of zero and one above the maximum", func(t *testing.T) {
		for _, capacity := range []int64{0, 2147483648} {
			h := newHarness()

			err := h.create.Handle(context.Background(), command.CreateWaitlist{ID: ulid.Make(), Name: "Launch", Capacity: capacity})

			assert.ErrorIs(t, err, domain.ErrInvalidInput)
			assert.Zero(t, h.waitlists.Count())
			assert.Empty(t, h.events.Events())
		}
	})
}
