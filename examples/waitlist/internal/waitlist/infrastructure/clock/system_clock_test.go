package clock_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/pascalallen/aidlc-base/examples/waitlist/internal/waitlist/infrastructure/clock"
)

func TestSystemClock(t *testing.T) {
	t.Run("returns the current time in UTC", func(t *testing.T) {
		before := time.Now()

		now := clock.SystemClock{}.Now()

		assert.Equal(t, time.UTC, now.Location())
		assert.WithinDuration(t, before, now, time.Second)
	})

	t.Run("truncates the time to microseconds", func(t *testing.T) {
		for i := 0; i < 50; i++ {
			now := clock.SystemClock{}.Now()

			assert.Equal(t, now, now.Truncate(time.Microsecond))
		}
	})
}
