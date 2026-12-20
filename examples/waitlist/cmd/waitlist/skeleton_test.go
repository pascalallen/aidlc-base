//go:build skeleton

package main_test

import (
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const composeService = "http://localhost:18080"

func call(t *testing.T, method, path, body string) (int, string) {
	t.Helper()
	request, err := http.NewRequest(method, composeService+path, strings.NewReader(body))
	require.NoError(t, err)
	client := &http.Client{Timeout: 15 * time.Second}
	response, err := client.Do(request)
	require.NoError(t, err)
	defer response.Body.Close()
	payload, err := io.ReadAll(response.Body)
	require.NoError(t, err)
	t.Logf("%s %s %s -> %d %s", method, path, body, response.StatusCode, strings.TrimSpace(string(payload)))
	return response.StatusCode, string(payload)
}

func TestSkeleton(t *testing.T) {
	t.Run("walks a waitlist of capacity 2 through its whole life against the Compose service", func(t *testing.T) {
		status, body := call(t, "POST", "/waitlists", `{"name":"Skeleton","capacity":2}`)
		require.Equal(t, 201, status)
		match := regexp.MustCompile(`"id":"([0-9A-Z]{26})"`).FindStringSubmatch(body)
		require.Len(t, match, 2)
		id := match[1]

		status, _ = call(t, "POST", "/waitlists/"+id+"/entries", `{"email":"ada@example.com"}`)
		assert.Equal(t, 201, status)
		status, _ = call(t, "POST", "/waitlists/"+id+"/entries", `{"email":"bob@example.com"}`)
		assert.Equal(t, 201, status)
		status, _ = call(t, "POST", "/waitlists/"+id+"/entries", `{"email":"cy@example.com"}`)
		assert.Equal(t, 409, status)
		status, body = call(t, "GET", "/waitlists/"+id+"/position?email=bob%40example.com", "")
		assert.Equal(t, 200, status)
		assert.Contains(t, body, `"position":2`)

		status, body = call(t, "POST", "/waitlists/"+id+"/promotions", "")
		assert.Equal(t, 200, status)
		assert.Contains(t, body, `"data":null`)
		status, body = call(t, "GET", "/waitlists/"+id+"/position?email=bob%40example.com", "")
		assert.Equal(t, 200, status)
		assert.Contains(t, body, `"position":1`)
		status, _ = call(t, "GET", "/waitlists/"+id+"/position?email=ada%40example.com", "")
		assert.Equal(t, 404, status)

		status, _ = call(t, "POST", "/waitlists/"+id+"/entries", `{"email":"cy@example.com"}`)
		assert.Equal(t, 201, status)
		status, body = call(t, "GET", "/waitlists/"+id, "")
		assert.Equal(t, 200, status)
		assert.Contains(t, body, `"waitingCount":2`)

		status, _ = call(t, "POST", "/waitlists/"+id+"/promotions", "")
		assert.Equal(t, 200, status)
		status, _ = call(t, "POST", "/waitlists/"+id+"/promotions", "")
		assert.Equal(t, 200, status)
		status, body = call(t, "POST", "/waitlists/"+id+"/promotions", "")
		assert.Equal(t, 409, status)
		assert.Contains(t, body, `"status":"fail"`)
		fmt.Println("skeleton walk complete")
	})
}
