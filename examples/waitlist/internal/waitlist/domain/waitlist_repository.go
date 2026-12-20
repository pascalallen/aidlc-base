package domain

import (
	"context"

	"github.com/oklog/ulid/v2"
)

type WaitlistRepository interface {
	GetByID(ctx context.Context, id ulid.ULID) (*Waitlist, error)
	Save(ctx context.Context, waitlist *Waitlist) error
}
