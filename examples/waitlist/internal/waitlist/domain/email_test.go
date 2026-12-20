package domain_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/pascalallen/aidlc-base/examples/waitlist/internal/waitlist/domain"
)

func TestEmail(t *testing.T) {
	t.Run("trims surrounding whitespace and lower-cases the address", func(t *testing.T) {
		email, err := domain.NewEmail("  Ada.Lovelace@Example.COM \t")

		require.NoError(t, err)
		assert.Equal(t, "ada.lovelace@example.com", email.String())
	})

	t.Run("compares two emails equal when their normalised forms are equal", func(t *testing.T) {
		first, err := domain.NewEmail("A@example.com")
		require.NoError(t, err)
		second, err := domain.NewEmail("  a@EXAMPLE.com")
		require.NoError(t, err)

		assert.Equal(t, first, second)
	})

	t.Run("refuses an empty email", func(t *testing.T) {
		_, err := domain.NewEmail("   ")

		assert.ErrorIs(t, err, domain.ErrInvalidInput)
	})

	t.Run("refuses an email with no at sign", func(t *testing.T) {
		_, err := domain.NewEmail("ada.example.com")

		assert.ErrorIs(t, err, domain.ErrInvalidInput)
	})

	t.Run("refuses an email with two at signs", func(t *testing.T) {
		_, err := domain.NewEmail("a@b@example.com")

		assert.ErrorIs(t, err, domain.ErrInvalidInput)
	})

	t.Run("refuses an email with an empty local part", func(t *testing.T) {
		_, err := domain.NewEmail("@example.com")

		assert.ErrorIs(t, err, domain.ErrInvalidInput)
	})

	t.Run("refuses an email with an empty domain part", func(t *testing.T) {
		_, err := domain.NewEmail("ada@")

		assert.ErrorIs(t, err, domain.ErrInvalidInput)
	})

	t.Run("accepts an email of exactly 254 characters", func(t *testing.T) {
		raw := strings.Repeat("a", 254-len("@example.com")) + "@example.com"
		require.Len(t, raw, 254)

		email, err := domain.NewEmail(raw)

		require.NoError(t, err)
		assert.Equal(t, raw, email.String())
	})

	t.Run("refuses an email of 255 characters", func(t *testing.T) {
		raw := strings.Repeat("a", 255-len("@example.com")) + "@example.com"
		require.Len(t, raw, 255)

		_, err := domain.NewEmail(raw)

		assert.ErrorIs(t, err, domain.ErrInvalidInput)
	})

	t.Run("counts multi-byte characters as one character each at 254", func(t *testing.T) {
		raw := strings.Repeat("é", 254-len("@example.com")) + "@example.com"
		require.Greater(t, len(raw), 254)

		_, err := domain.NewEmail(raw)

		assert.NoError(t, err)
	})

	t.Run("counts multi-byte characters as one character each at 255", func(t *testing.T) {
		raw := strings.Repeat("é", 255-len("@example.com")) + "@example.com"

		_, err := domain.NewEmail(raw)

		assert.ErrorIs(t, err, domain.ErrInvalidInput)
	})

	t.Run("measures the length after trimming", func(t *testing.T) {
		raw := "   " + strings.Repeat("a", 254-len("@example.com")) + "@example.com" + "   "

		_, err := domain.NewEmail(raw)

		assert.NoError(t, err)
	})

	t.Run("keeps SQL punctuation in the local part unchanged", func(t *testing.T) {
		email, err := domain.NewEmail("o'brien\";--@example.com")

		require.NoError(t, err)
		assert.Equal(t, "o'brien\";--@example.com", email.String())
	})
}
