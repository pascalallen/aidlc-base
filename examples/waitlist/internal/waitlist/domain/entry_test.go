package domain_test

import (
	"testing"
	"time"

	"github.com/oklog/ulid/v2"
	"github.com/stretchr/testify/assert"

	"github.com/pascalallen/aidlc-base/examples/waitlist/internal/waitlist/domain"
)

func TestEntry(t *testing.T) {
	t.Run("restores every attribute it was given", func(t *testing.T) {
		id, waitlistID := ulid.Make(), ulid.Make()
		joined := epoch.Add(time.Minute)
		promoted := epoch.Add(time.Hour)

		entry := domain.RestoreEntry(id, waitlistID, mustEmail(t, "a@example.com"), domain.EntryStatusPromoted, joined, &promoted, joined, &promoted)

		assert.Equal(t, id, entry.ID())
		assert.Equal(t, waitlistID, entry.WaitlistID())
		assert.Equal(t, "a@example.com", entry.Email().String())
		assert.Equal(t, domain.EntryStatusPromoted, entry.Status())
		assert.Equal(t, joined, entry.JoinedAt())
		assert.Equal(t, &promoted, entry.PromotedAt())
		assert.Equal(t, joined, entry.CreatedAt())
		assert.Equal(t, &promoted, entry.ModifiedAt())
	})

	t.Run("names its two statuses waiting and promoted", func(t *testing.T) {
		assert.Equal(t, "waiting", string(domain.EntryStatusWaiting))
		assert.Equal(t, "promoted", string(domain.EntryStatusPromoted))
	})
}
