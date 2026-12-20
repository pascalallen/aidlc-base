package inmemory

import (
	"context"
	"sync"

	"github.com/oklog/ulid/v2"

	"github.com/pascalallen/aidlc-base/examples/waitlist/internal/waitlist/domain"
)

type WaitlistRepository struct {
	Journal *Journal

	mu    sync.Mutex
	store map[ulid.ULID]*domain.Waitlist
}

func NewWaitlistRepository(journal *Journal) *WaitlistRepository {
	return &WaitlistRepository{Journal: journal, store: map[ulid.ULID]*domain.Waitlist{}}
}

func (r *WaitlistRepository) GetByID(_ context.Context, id ulid.ULID) (*domain.Waitlist, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.Journal.Record("load")
	stored, ok := r.store[id]
	if !ok {
		return nil, nil
	}
	return snapshot(stored), nil
}

func (r *WaitlistRepository) Save(_ context.Context, waitlist *domain.Waitlist) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.Journal.Record("save")
	r.store[waitlist.ID()] = snapshot(waitlist)
	return nil
}

func (r *WaitlistRepository) Count() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return len(r.store)
}

func snapshot(waitlist *domain.Waitlist) *domain.Waitlist {
	return domain.RestoreWaitlist(
		waitlist.ID(),
		waitlist.Name(),
		waitlist.Capacity(),
		waitlist.CreatedAt(),
		waitlist.ModifiedAt(),
		waitlist.Entries(),
	)
}
