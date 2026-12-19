package command_test

import (
	"context"
	"errors"
	"testing"

	"github.com/oklog/ulid/v2"
	"github.com/stretchr/testify/assert"

	"github.com/pascalallen/aidlc-base/examples/waitlist/internal/waitlist/application/command"
	"github.com/pascalallen/aidlc-base/examples/waitlist/internal/waitlist/domain"
)

var errStorage = errors.New("storage down")

type failingRepository struct {
	inner   domain.WaitlistRepository
	failGet bool
	failPut bool
}

func (r failingRepository) GetByID(ctx context.Context, id ulid.ULID) (*domain.Waitlist, error) {
	if r.failGet {
		return nil, errStorage
	}
	return r.inner.GetByID(ctx, id)
}

func (r failingRepository) Save(ctx context.Context, waitlist *domain.Waitlist) error {
	if r.failPut {
		return errStorage
	}
	return r.inner.Save(ctx, waitlist)
}

type failingDispatcher struct{}

func (failingDispatcher) Dispatch(context.Context, domain.Event) error { return errStorage }

func TestHandlersSurfaceInfrastructureFailures(t *testing.T) {
	t.Run("a create returns the repository's save failure", func(t *testing.T) {
		h := newHarness()
		h.create.Waitlists = failingRepository{inner: h.waitlists, failPut: true}

		err := h.create.Handle(context.Background(), command.CreateWaitlist{ID: ulid.Make(), Name: "n", Capacity: 1})

		assert.ErrorIs(t, err, errStorage)
		assert.Empty(t, h.events.Events())
	})

	t.Run("a create returns the dispatcher's failure", func(t *testing.T) {
		h := newHarness()
		h.create.Events = failingDispatcher{}

		err := h.create.Handle(context.Background(), command.CreateWaitlist{ID: ulid.Make(), Name: "n", Capacity: 1})

		assert.ErrorIs(t, err, errStorage)
	})

	t.Run("a join returns the repository's load failure and dispatches nothing", func(t *testing.T) {
		h := newHarness()
		id := h.seedWaitlist(t, 1)
		h.join.Waitlists = failingRepository{inner: h.waitlists, failGet: true}
		h.resetObservations()

		err := h.join.Handle(context.Background(), command.JoinWaitlist{ID: ulid.Make(), WaitlistID: id.String(), Email: "a@example.com"})

		assert.ErrorIs(t, err, errStorage)
		assert.Empty(t, h.events.Events())
	})

	t.Run("a join returns the repository's save failure and dispatches nothing", func(t *testing.T) {
		h := newHarness()
		id := h.seedWaitlist(t, 1)
		h.join.Waitlists = failingRepository{inner: h.waitlists, failPut: true}
		h.resetObservations()

		err := h.join.Handle(context.Background(), command.JoinWaitlist{ID: ulid.Make(), WaitlistID: id.String(), Email: "a@example.com"})

		assert.ErrorIs(t, err, errStorage)
		assert.Empty(t, h.events.Events())
	})

	t.Run("a join returns the dispatcher's failure", func(t *testing.T) {
		h := newHarness()
		id := h.seedWaitlist(t, 1)
		h.join.Events = failingDispatcher{}

		err := h.join.Handle(context.Background(), command.JoinWaitlist{ID: ulid.Make(), WaitlistID: id.String(), Email: "a@example.com"})

		assert.ErrorIs(t, err, errStorage)
	})

	t.Run("a promotion returns the repository's load failure", func(t *testing.T) {
		h := newHarness()
		id := h.seedWaitlist(t, 1)
		h.promote.Waitlists = failingRepository{inner: h.waitlists, failGet: true}

		err := h.promote.Handle(context.Background(), command.PromoteNextEntry{WaitlistID: id.String()})

		assert.ErrorIs(t, err, errStorage)
	})

	t.Run("a promotion returns the repository's save failure and dispatches nothing", func(t *testing.T) {
		h := newHarness()
		id := h.seedWaitlist(t, 1)
		h.seedEntry(t, id, "a@example.com")
		h.promote.Waitlists = failingRepository{inner: h.waitlists, failPut: true}
		h.resetObservations()

		err := h.promote.Handle(context.Background(), command.PromoteNextEntry{WaitlistID: id.String()})

		assert.ErrorIs(t, err, errStorage)
		assert.Empty(t, h.events.Events())
	})

	t.Run("a promotion returns the dispatcher's failure", func(t *testing.T) {
		h := newHarness()
		id := h.seedWaitlist(t, 1)
		h.seedEntry(t, id, "a@example.com")
		h.promote.Events = failingDispatcher{}

		err := h.promote.Handle(context.Background(), command.PromoteNextEntry{WaitlistID: id.String()})

		assert.ErrorIs(t, err, errStorage)
	})
}
