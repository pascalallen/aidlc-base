//go:build integration

package main_test

import (
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMain(m *testing.M) {
	directory, err := os.MkdirTemp("", "waitlist-service-")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	serviceBinary = filepath.Join(directory, "waitlist")
	build := exec.Command("go", "build", "-o", serviceBinary, ".")
	build.Stdout, build.Stderr = os.Stdout, os.Stderr
	if err := build.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "building the service failed:", err)
		_ = os.RemoveAll(directory)
		os.Exit(1)
	}
	code := m.Run()
	_ = os.RemoveAll(directory)
	os.Exit(code)
}

func TestStartup(t *testing.T) {
	t.Run("starts against an empty database, applies its migrations and serves a create", func(t *testing.T) {
		_, databaseURL := newDatabase(t)
		service := startService(t, databaseURL)
		service.waitUntilServing(20 * time.Second)

		service.createWaitlist(3)

		service.signal(syscall.SIGTERM)
		assert.Equal(t, 0, service.waitForExit(15*time.Second), service.output.String())
	})

	t.Run("exits non-zero with a named error when DATABASE_URL is unset", func(t *testing.T) {
		service := startService(t, "")

		code := service.waitForExit(10 * time.Second)

		assert.NotEqual(t, 0, code)
		assert.Contains(t, service.output.String(), "DATABASE_URL")
	})

	t.Run("exits non-zero after retrying for 30 seconds when the database stays unreachable", func(t *testing.T) {
		_, databaseURL := newDatabase(t)
		closed := newProxy(t, hostPortOf(t, databaseURL))
		closed.Close()
		started := time.Now()
		service := startService(t, withHost(t, databaseURL, closed.address))

		code := service.waitForExit(45 * time.Second)

		assert.NotEqual(t, 0, code)
		assert.GreaterOrEqual(t, time.Since(started), 29*time.Second)
		assert.Contains(t, service.output.String(), "not reachable")
		assertNothingListening(t, service.address)
	})

	t.Run("starts and serves when the database becomes reachable after 5 seconds", func(t *testing.T) {
		_, databaseURL := newDatabase(t)
		gate := newProxy(t, hostPortOf(t, databaseURL))
		gate.Close()
		service := startService(t, withHost(t, databaseURL, gate.address))

		time.Sleep(5 * time.Second)
		gate.Open()
		service.waitUntilServing(25 * time.Second)

		service.createWaitlist(2)
		service.signal(syscall.SIGTERM)
		assert.Equal(t, 0, service.waitForExit(15*time.Second), service.output.String())
	})

	t.Run("exits non-zero naming the migration and opens no listener when a migration fails", func(t *testing.T) {
		db, databaseURL := newDatabase(t)
		_, err := db.Exec(`CREATE TABLE waitlists (id TEXT)`)
		require.NoError(t, err)
		service := startService(t, databaseURL)

		code := service.waitForExit(30 * time.Second)

		assert.NotEqual(t, 0, code)
		assert.Contains(t, strings.ToLower(service.output.String()), "migration")
		assertNothingListening(t, service.address)
	})

	t.Run("exits non-zero naming a dirty schema and opens no listener", func(t *testing.T) {
		db, databaseURL := newDatabase(t)
		_, err := db.Exec(`CREATE TABLE schema_migrations (version BIGINT NOT NULL PRIMARY KEY, dirty BOOLEAN NOT NULL)`)
		require.NoError(t, err)
		_, err = db.Exec(`INSERT INTO schema_migrations (version, dirty) VALUES (1, true)`)
		require.NoError(t, err)
		service := startService(t, databaseURL)

		code := service.waitForExit(30 * time.Second)

		assert.NotEqual(t, 0, code)
		assert.Contains(t, strings.ToLower(service.output.String()), "dirty")
		assertNothingListening(t, service.address)
	})

	t.Run("serves on a second start against an already migrated database and exits 0 on stop", func(t *testing.T) {
		_, databaseURL := newDatabase(t)
		first := startService(t, databaseURL)
		first.waitUntilServing(20 * time.Second)
		first.signal(syscall.SIGTERM)
		require.Equal(t, 0, first.waitForExit(15*time.Second))

		second := startService(t, databaseURL)
		second.waitUntilServing(20 * time.Second)
		second.createWaitlist(1)

		second.signal(syscall.SIGINT)
		assert.Equal(t, 0, second.waitForExit(15*time.Second), second.output.String())
	})

	t.Run("reads a waitlist and a join back after the service restarts against the same database", func(t *testing.T) {
		_, databaseURL := newDatabase(t)
		first := startService(t, databaseURL)
		first.waitUntilServing(20 * time.Second)
		waitlistID := first.createWaitlist(2)
		status, body := first.do("POST", "/waitlists/"+waitlistID+"/entries", `{"email":"ada@example.com"}`)
		require.Equal(t, 201, status, body)
		first.signal(syscall.SIGTERM)
		require.Equal(t, 0, first.waitForExit(15*time.Second))

		second := startService(t, databaseURL)
		second.waitUntilServing(20 * time.Second)

		status, body = second.do("GET", "/waitlists/"+waitlistID, "")
		assert.Equal(t, 200, status, body)
		assert.Contains(t, body, `"capacity":2`)
		assert.Contains(t, body, `"waitingCount":1`)
		status, body = second.do("GET", "/waitlists/"+waitlistID+"/position?email=ada@example.com", "")
		assert.Equal(t, 200, status, body)
		assert.Contains(t, body, `"position":1`)

		second.signal(syscall.SIGTERM)
		assert.Equal(t, 0, second.waitForExit(15*time.Second), second.output.String())
	})

	t.Run("leaves one schema when two instances start together against an empty database", func(t *testing.T) {
		db, databaseURL := newDatabase(t)
		first := startService(t, databaseURL)
		second := startService(t, databaseURL)

		first.waitUntilServing(30 * time.Second)
		second.waitUntilServing(30 * time.Second)

		var rows, version int
		var dirty bool
		require.NoError(t, db.QueryRow(`SELECT count(*), max(version), bool_or(dirty) FROM schema_migrations`).Scan(&rows, &version, &dirty))
		assert.Equal(t, 1, rows)
		assert.Equal(t, 2, version)
		assert.False(t, dirty)
		first.createWaitlist(1)
		second.createWaitlist(1)
	})
}

func TestAvailability(t *testing.T) {
	t.Run("answers 503 while the database is unreachable and recovers when it returns", func(t *testing.T) {
		_, databaseURL := newDatabase(t)
		gate := newProxy(t, hostPortOf(t, databaseURL))
		service := startService(t, withHost(t, databaseURL, gate.address))
		service.waitUntilServing(20 * time.Second)
		waitlistID := service.createWaitlist(2)

		gate.Close()
		status, body := service.do("GET", "/waitlists/"+waitlistID, "")
		assert.Equal(t, 503, status, body)
		assert.Contains(t, body, `"status":"error"`)
		createStatus, createBody := service.do("POST", "/waitlists", `{"name":"n","capacity":1}`)
		assert.Equal(t, 503, createStatus, createBody)

		gate.Open()
		recovered, recoveredBody := service.do("GET", "/waitlists/"+waitlistID, "")
		assert.Equal(t, 200, recovered, recoveredBody)
	})

	t.Run("answers a request that finds every pooled connection held with 503 after about 5 seconds", func(t *testing.T) {
		db, databaseURL := newDatabase(t)
		service := startService(t, databaseURL)
		service.waitUntilServing(20 * time.Second)
		waitlistID := service.createWaitlist(100)

		lock, err := db.Begin()
		require.NoError(t, err)
		defer lock.Rollback()
		_, err = lock.Exec(`SELECT id FROM waitlists WHERE id = $1 FOR UPDATE`, waitlistID)
		require.NoError(t, err)

		results := make(chan int, 22)
		for i := 0; i < 22; i++ {
			go func(i int) {
				status, _ := service.do("POST", "/waitlists/"+waitlistID+"/entries", fmt.Sprintf(`{"email":"p%d@example.com"}`, i))
				results <- status
			}(i)
		}
		started := time.Now()
		for i := 0; i < 22; i++ {
			assert.Equal(t, 503, <-results)
		}

		assert.GreaterOrEqual(t, time.Since(started), 4*time.Second)
		assert.Less(t, time.Since(started), 9*time.Second)
	})
}

func TestShutdown(t *testing.T) {
	t.Run("answers a join held at the commit with 201 when SIGTERM arrives and then exits 0", func(t *testing.T) {
		_, databaseURL := newDatabase(t)
		gate := newProxy(t, hostPortOf(t, databaseURL))
		service := startService(t, withHost(t, databaseURL, gate.address))
		service.waitUntilServing(20 * time.Second)
		waitlistID := service.createWaitlist(2)

		held, release := gate.HoldNextCommit()
		reply := make(chan int, 1)
		go func() {
			status, _ := service.do("POST", "/waitlists/"+waitlistID+"/entries", `{"email":"a@example.com"}`)
			reply <- status
		}()
		select {
		case <-held:
		case <-time.After(10 * time.Second):
			t.Fatal("the join never reached its commit")
		}

		service.signal(syscall.SIGTERM)
		assertEventuallyNotListening(t, service.address)
		release()

		select {
		case status := <-reply:
			assert.Equal(t, 201, status)
		case <-time.After(15 * time.Second):
			t.Fatal("the held join was never answered")
		}
		assert.Equal(t, 0, service.waitForExit(15*time.Second), service.output.String())
	})
}

func assertNothingListening(t *testing.T, address string) {
	t.Helper()
	connection, err := net.DialTimeout("tcp", address, 500*time.Millisecond)
	if err == nil {
		_ = connection.Close()
	}
	assert.Error(t, err, "something listens on %s", address)
}

func assertEventuallyNotListening(t *testing.T, address string) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		connection, err := net.DialTimeout("tcp", address, 200*time.Millisecond)
		if err != nil {
			return
		}
		_ = connection.Close()
		time.Sleep(50 * time.Millisecond)
	}
	t.Fatalf("%s still accepts connections after SIGTERM", address)
}
