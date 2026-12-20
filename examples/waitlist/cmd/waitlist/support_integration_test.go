//go:build integration

package main_test

import (
	"bytes"
	"database/sql"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"

	"github.com/oklog/ulid/v2"
	"github.com/stretchr/testify/require"

	_ "github.com/lib/pq"
)

var serviceBinary string

func adminURL(t testing.TB) string {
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

func firstMatch(t testing.TB, text, pattern string) string {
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
	db, err := sql.Open("postgres", parsed.String())
	require.NoError(t, err)
	t.Cleanup(func() {
		_ = db.Close()
		_, _ = admin.Exec("DROP DATABASE IF EXISTS " + name + " WITH (FORCE)")
	})
	return db, parsed.String()
}

func withHost(t *testing.T, databaseURL, hostPort string) string {
	t.Helper()
	parsed, err := url.Parse(databaseURL)
	require.NoError(t, err)
	parsed.Host = hostPort
	return parsed.String()
}

func hostPortOf(t *testing.T, databaseURL string) string {
	t.Helper()
	parsed, err := url.Parse(databaseURL)
	require.NoError(t, err)
	return parsed.Host
}

func freeAddress(t *testing.T) string {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	address := listener.Addr().String()
	require.NoError(t, listener.Close())
	return address
}

type syncBuffer struct {
	mu     sync.Mutex
	buffer bytes.Buffer
}

func (b *syncBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buffer.Write(p)
}

func (b *syncBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buffer.String()
}

type service struct {
	t       *testing.T
	cmd     *exec.Cmd
	address string
	output  *syncBuffer
	done    chan struct{}
	exit    int
}

func startService(t *testing.T, databaseURL string) *service {
	t.Helper()
	address := freeAddress(t)
	env := []string{"LISTEN_ADDR=" + address}
	if databaseURL != "" {
		env = append(env, "DATABASE_URL="+databaseURL)
	}
	return startServiceAt(t, address, env)
}

func startServiceAt(t *testing.T, address string, env []string) *service {
	t.Helper()
	cmd := exec.Command(serviceBinary)
	for _, entry := range os.Environ() {
		if strings.HasPrefix(entry, "DATABASE_URL=") || strings.HasPrefix(entry, "LISTEN_ADDR=") {
			continue
		}
		cmd.Env = append(cmd.Env, entry)
	}
	cmd.Env = append(cmd.Env, env...)
	output := &syncBuffer{}
	cmd.Stdout = output
	cmd.Stderr = output
	require.NoError(t, cmd.Start())
	s := &service{t: t, cmd: cmd, address: address, output: output, done: make(chan struct{})}
	go func() {
		err := cmd.Wait()
		s.exit = 0
		if err != nil {
			if exitErr, ok := err.(*exec.ExitError); ok {
				s.exit = exitErr.ExitCode()
			} else {
				s.exit = -1
			}
		}
		close(s.done)
	}()
	t.Cleanup(func() {
		select {
		case <-s.done:
		default:
			_ = cmd.Process.Kill()
			<-s.done
		}
	})
	return s
}

func (s *service) waitForExit(timeout time.Duration) int {
	s.t.Helper()
	select {
	case <-s.done:
		return s.exit
	case <-time.After(timeout):
		s.t.Fatalf("the service did not exit within %s; output:\n%s", timeout, s.output.String())
		return -1
	}
}

func (s *service) signal(sig syscall.Signal) {
	s.t.Helper()
	require.NoError(s.t, s.cmd.Process.Signal(sig))
}

func (s *service) waitUntilServing(timeout time.Duration) {
	s.t.Helper()
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		select {
		case <-s.done:
			s.t.Fatalf("the service exited with %d before it served; output:\n%s", s.exit, s.output.String())
		default:
		}
		connection, err := net.DialTimeout("tcp", s.address, 200*time.Millisecond)
		if err == nil {
			_ = connection.Close()
			return
		}
		time.Sleep(50 * time.Millisecond)
	}
	s.t.Fatalf("the service did not serve within %s; output:\n%s", timeout, s.output.String())
}

func (s *service) do(method, path, body string) (int, string) {
	s.t.Helper()
	request, err := http.NewRequest(method, "http://"+s.address+path, strings.NewReader(body))
	require.NoError(s.t, err)
	client := &http.Client{Timeout: 15 * time.Second}
	response, err := client.Do(request)
	require.NoError(s.t, err)
	defer response.Body.Close()
	payload, err := io.ReadAll(response.Body)
	require.NoError(s.t, err)
	return response.StatusCode, string(payload)
}

func (s *service) createWaitlist(capacity int) string {
	s.t.Helper()
	status, body := s.do("POST", "/waitlists", fmt.Sprintf(`{"name":"Launch","capacity":%d}`, capacity))
	require.Equal(s.t, 201, status, body)
	match := regexp.MustCompile(`"id":"([0-9A-Z]{26})"`).FindStringSubmatch(body)
	require.Len(s.t, match, 2, body)
	return match[1]
}

type proxy struct {
	t        *testing.T
	target   string
	address  string
	mu       sync.Mutex
	listener net.Listener
	conns    map[net.Conn]struct{}
	armed    bool
	held     chan struct{}
	release  chan struct{}
}

func newProxy(t *testing.T, target string) *proxy {
	t.Helper()
	p := &proxy{t: t, target: target, conns: map[net.Conn]struct{}{}}
	p.address = freeAddress(t)
	p.Open()
	t.Cleanup(p.Close)
	return p
}

func (p *proxy) Open() {
	p.t.Helper()
	listener, err := net.Listen("tcp", p.address)
	require.NoError(p.t, err)
	p.mu.Lock()
	p.listener = listener
	p.mu.Unlock()
	go func() {
		for {
			client, err := listener.Accept()
			if err != nil {
				return
			}
			go p.forward(client)
		}
	}()
}

func (p *proxy) Close() {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.listener != nil {
		_ = p.listener.Close()
		p.listener = nil
	}
	for conn := range p.conns {
		_ = conn.Close()
	}
	p.conns = map[net.Conn]struct{}{}
}

func (p *proxy) track(conn net.Conn) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.conns[conn] = struct{}{}
}

func (p *proxy) HoldNextCommit() (held <-chan struct{}, release func()) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.armed = true
	p.held = make(chan struct{})
	p.release = make(chan struct{})
	releaseChannel := p.release
	return p.held, func() { close(releaseChannel) }
}

func (p *proxy) forward(client net.Conn) {
	server, err := net.Dial("tcp", p.target)
	if err != nil {
		_ = client.Close()
		return
	}
	p.track(client)
	p.track(server)
	go func() {
		_, _ = io.Copy(client, server)
		_ = client.Close()
	}()
	buffer := make([]byte, 32*1024)
	for {
		n, readErr := client.Read(buffer)
		if n > 0 {
			p.maybeHold(buffer[:n])
			if _, writeErr := server.Write(buffer[:n]); writeErr != nil {
				break
			}
		}
		if readErr != nil {
			break
		}
	}
	_ = server.Close()
}

func (p *proxy) maybeHold(chunk []byte) {
	if !bytes.Contains(chunk, []byte("COMMIT")) {
		return
	}
	p.mu.Lock()
	if !p.armed {
		p.mu.Unlock()
		return
	}
	p.armed = false
	held, release := p.held, p.release
	p.mu.Unlock()
	close(held)
	<-release
}
