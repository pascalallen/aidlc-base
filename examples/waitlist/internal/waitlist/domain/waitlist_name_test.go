package domain_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/pascalallen/aidlc-base/examples/waitlist/internal/waitlist/domain"
)

func TestWaitlistName(t *testing.T) {
	t.Run("stores the name trimmed", func(t *testing.T) {
		name, err := domain.NewWaitlistName("  Launch day \n")

		require.NoError(t, err)
		assert.Equal(t, "Launch day", name.String())
	})

	t.Run("refuses a name that is empty after trimming", func(t *testing.T) {
		_, err := domain.NewWaitlistName("  \t ")

		assert.ErrorIs(t, err, domain.ErrInvalidInput)
	})

	t.Run("accepts a name of exactly 200 characters", func(t *testing.T) {
		_, err := domain.NewWaitlistName(strings.Repeat("n", 200))

		assert.NoError(t, err)
	})

	t.Run("refuses a name of 201 characters", func(t *testing.T) {
		_, err := domain.NewWaitlistName(strings.Repeat("n", 201))

		assert.ErrorIs(t, err, domain.ErrInvalidInput)
	})

	t.Run("accepts 200 multi-byte characters", func(t *testing.T) {
		raw := strings.Repeat("世", 200)
		require.Greater(t, len(raw), 200)

		_, err := domain.NewWaitlistName(raw)

		assert.NoError(t, err)
	})

	t.Run("refuses 201 multi-byte characters", func(t *testing.T) {
		_, err := domain.NewWaitlistName(strings.Repeat("世", 201))

		assert.ErrorIs(t, err, domain.ErrInvalidInput)
	})

	t.Run("measures the length after trimming", func(t *testing.T) {
		_, err := domain.NewWaitlistName("  " + strings.Repeat("n", 200) + "  ")

		assert.NoError(t, err)
	})

	t.Run("compares two names by value", func(t *testing.T) {
		first, err := domain.NewWaitlistName(" Same ")
		require.NoError(t, err)
		second, err := domain.NewWaitlistName("Same")
		require.NoError(t, err)

		assert.Equal(t, first, second)
	})
}
