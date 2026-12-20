package main_test

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func moduleRoot(t *testing.T) string {
	t.Helper()
	dir, err := os.Getwd()
	require.NoError(t, err)
	for {
		if _, statErr := os.Stat(filepath.Join(dir, "go.mod")); statErr == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		require.NotEqual(t, dir, parent, "go.mod not found")
		dir = parent
	}
}

func readFile(t *testing.T, name string) string {
	t.Helper()
	content, err := os.ReadFile(filepath.Join(moduleRoot(t), name))
	require.NoError(t, err)
	return string(content)
}

func TestPackaging(t *testing.T) {
	t.Run("sets a stop grace period of at least 15 seconds in the compose file", func(t *testing.T) {
		compose := readFile(t, "docker-compose.yml")

		match := regexp.MustCompile(`stop_grace_period:\s*(\d+)s`).FindStringSubmatch(compose)

		require.Len(t, match, 2)
		seconds, err := strconv.Atoi(match[1])
		require.NoError(t, err)
		assert.GreaterOrEqual(t, seconds, 15)
	})

	t.Run("publishes the service on host port 18080 and PostgreSQL on host port 15432", func(t *testing.T) {
		compose := readFile(t, "docker-compose.yml")

		assert.Contains(t, compose, `"127.0.0.1:18080:8080"`)
		assert.Contains(t, compose, `"127.0.0.1:15432:5432"`)
	})

	t.Run("takes the service's database address and listen address from the environment", func(t *testing.T) {
		compose := readFile(t, "docker-compose.yml")

		assert.Regexp(t, `DATABASE_URL:\s*postgres://`, compose)
		assert.Regexp(t, `LISTEN_ADDR:`, compose)
	})

	t.Run("ships the three scripts and no Makefile", func(t *testing.T) {
		root := moduleRoot(t)

		for _, script := range []string{"bin/up", "bin/down", "bin/exec"} {
			info, err := os.Stat(filepath.Join(root, script))
			require.NoError(t, err, script)
			assert.False(t, info.IsDir(), script)
		}
		for _, name := range []string{"Makefile", "makefile", "GNUmakefile"} {
			_, err := os.Stat(filepath.Join(root, name))
			assert.True(t, os.IsNotExist(err), name)
		}
	})

	t.Run("writes the local-development password in no Go file and no Dockerfile", func(t *testing.T) {
		root := moduleRoot(t)
		compose := readFile(t, "docker-compose.yml")
		password := regexp.MustCompile(`POSTGRES_PASSWORD:\s*(\S+)`).FindStringSubmatch(compose)
		require.Len(t, password, 2)

		var offenders []string
		walkErr := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if entry.IsDir() && (entry.Name() == ".git" || entry.Name() == "aidlc" || entry.Name() == ".claude") {
				return filepath.SkipDir
			}
			isCandidate := strings.HasSuffix(path, ".go") || entry.Name() == "Dockerfile"
			if entry.IsDir() || !isCandidate {
				return nil
			}
			content, readErr := os.ReadFile(path)
			if readErr != nil {
				return readErr
			}
			if strings.Contains(string(content), password[1]) {
				offenders = append(offenders, path)
			}
			return nil
		})
		require.NoError(t, walkErr)
		assert.Empty(t, offenders)
	})
}
