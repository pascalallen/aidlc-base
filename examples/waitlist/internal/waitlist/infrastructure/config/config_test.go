package config_test

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/pascalallen/aidlc-base/examples/waitlist/internal/waitlist/infrastructure/config"
)

func unsetenv(t *testing.T, key string) {
	t.Helper()
	t.Setenv(key, "placeholder")
	require.NoError(t, os.Unsetenv(key))
}

func TestLoad(t *testing.T) {
	t.Run("returns a named error when DATABASE_URL is unset", func(t *testing.T) {
		unsetenv(t, "DATABASE_URL")
		unsetenv(t, "LISTEN_ADDR")

		_, err := config.Load()

		require.ErrorIs(t, err, config.ErrDatabaseURLUnset)
		assert.Contains(t, err.Error(), "DATABASE_URL")
	})

	t.Run("returns the same named error when DATABASE_URL is empty", func(t *testing.T) {
		t.Setenv("DATABASE_URL", "")

		_, err := config.Load()

		assert.ErrorIs(t, err, config.ErrDatabaseURLUnset)
	})

	t.Run("defaults the listen address to :8080", func(t *testing.T) {
		t.Setenv("DATABASE_URL", "postgres://example/db")
		unsetenv(t, "LISTEN_ADDR")

		loaded, err := config.Load()

		require.NoError(t, err)
		assert.Equal(t, ":8080", loaded.ListenAddr)
		assert.Equal(t, "postgres://example/db", loaded.DatabaseURL)
	})

	t.Run("reads the listen address from LISTEN_ADDR", func(t *testing.T) {
		t.Setenv("DATABASE_URL", "postgres://example/db")
		t.Setenv("LISTEN_ADDR", "127.0.0.1:9999")

		loaded, err := config.Load()

		require.NoError(t, err)
		assert.Equal(t, "127.0.0.1:9999", loaded.ListenAddr)
	})
}
