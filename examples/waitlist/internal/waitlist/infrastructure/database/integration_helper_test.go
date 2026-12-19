//go:build integration

package database_test

import (
	"database/sql"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/oklog/ulid/v2"
	"github.com/stretchr/testify/require"

	_ "github.com/lib/pq"
)

func adminURL(t *testing.T) string {
	t.Helper()
	if configured := os.Getenv("WAITLIST_TEST_DATABASE_URL"); configured != "" {
		return configured
	}
	dir, err := os.Getwd()
	require.NoError(t, err)
	for {
		if _, statErr := os.Stat(filepath.Join(dir, "go.mod")); statErr == nil {
			break
		}
		parent := filepath.Dir(dir)
		require.NotEqual(t, dir, parent, "go.mod not found above the test directory")
		dir = parent
	}
	compose, err := os.ReadFile(filepath.Join(dir, "docker-compose.yml"))
	require.NoError(t, err, "set WAITLIST_TEST_DATABASE_URL or run bin/up")
	text := string(compose)
	user := firstMatch(t, text, `POSTGRES_USER:\s*(\S+)`)
	password := firstMatch(t, text, `POSTGRES_PASSWORD:\s*(\S+)`)
	port := firstMatch(t, text, `"(\d+):5432"`)
	return fmt.Sprintf("postgres://%s:%s@localhost:%s/postgres?sslmode=disable", user, password, port)
}

func firstMatch(t *testing.T, text, pattern string) string {
	t.Helper()
	match := regexp.MustCompile(pattern).FindStringSubmatch(text)
	require.Len(t, match, 2, "docker-compose.yml lacks %s", pattern)
	return match[1]
}

func newDatabase(t *testing.T) (*sql.DB, string) {
	t.Helper()
	admin, err := sql.Open("postgres", adminURL(t))
	require.NoError(t, err)
	t.Cleanup(func() { _ = admin.Close() })
	require.NoError(t, admin.Ping(), "PostgreSQL is not reachable: run bin/up")

	name := "waitlist_test_" + strings.ToLower(ulid.Make().String())
	_, err = admin.Exec("CREATE DATABASE " + name)
	require.NoError(t, err)

	parsed, err := url.Parse(adminURL(t))
	require.NoError(t, err)
	parsed.Path = "/" + name
	databaseURL := parsed.String()

	db, err := sql.Open("postgres", databaseURL)
	require.NoError(t, err)
	t.Cleanup(func() {
		_ = db.Close()
		_, _ = admin.Exec("DROP DATABASE IF EXISTS " + name + " WITH (FORCE)")
	})
	return db, databaseURL
}
