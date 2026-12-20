package domain_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/pascalallen/aidlc-base/examples/waitlist/internal/waitlist/domain"
)

func TestCapacity(t *testing.T) {
	t.Run("accepts a capacity of 1", func(t *testing.T) {
		capacity, err := domain.NewCapacity(1)

		require.NoError(t, err)
		assert.Equal(t, 1, capacity.Int())
	})

	t.Run("accepts the largest 4-byte signed capacity", func(t *testing.T) {
		capacity, err := domain.NewCapacity(2147483647)

		require.NoError(t, err)
		assert.Equal(t, 2147483647, capacity.Int())
	})

	t.Run("refuses a capacity of 0", func(t *testing.T) {
		_, err := domain.NewCapacity(0)

		assert.ErrorIs(t, err, domain.ErrInvalidInput)
	})

	t.Run("refuses a negative capacity", func(t *testing.T) {
		_, err := domain.NewCapacity(-5)

		assert.ErrorIs(t, err, domain.ErrInvalidInput)
	})

	t.Run("refuses a capacity one above the 4-byte signed maximum", func(t *testing.T) {
		_, err := domain.NewCapacity(2147483648)

		assert.ErrorIs(t, err, domain.ErrInvalidInput)
	})

	t.Run("compares two capacities by value", func(t *testing.T) {
		first, err := domain.NewCapacity(7)
		require.NoError(t, err)
		second, err := domain.NewCapacity(7)
		require.NoError(t, err)

		assert.Equal(t, first, second)
	})
}
