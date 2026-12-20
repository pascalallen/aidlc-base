package http_test

import (
	"net/url"
	"strings"
	"testing"

	"github.com/oklog/ulid/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCreateWaitlistAction(t *testing.T) {
	t.Run("answers 201 with the identity, trimmed name and capacity in a success envelope", func(t *testing.T) {
		a := newApp(t)

		recorder := do(a.router, "POST", "/waitlists", jsonBody(t, map[string]any{"name": "  Launch ", "capacity": 3}))

		require.Equal(t, 201, recorder.Code)
		envelope := decode(t, recorder)
		assert.Equal(t, "success", envelope["status"])
		data := envelope["data"].(map[string]any)
		_, parseErr := ulid.ParseStrict(data["id"].(string))
		assert.NoError(t, parseErr)
		assert.Equal(t, "Launch", data["name"])
		assert.EqualValues(t, 3, data["capacity"])
		assert.Equal(t, 1, a.repository.Count())
	})

	t.Run("accepts a name of 200 multi-byte characters and refuses 201", func(t *testing.T) {
		a := newApp(t)

		accepted := do(a.router, "POST", "/waitlists", jsonBody(t, map[string]any{"name": strings.Repeat("世", 200), "capacity": 1}))
		refused := do(a.router, "POST", "/waitlists", jsonBody(t, map[string]any{"name": strings.Repeat("世", 201), "capacity": 1}))

		assert.Equal(t, 201, accepted.Code)
		assert.Equal(t, 422, refused.Code)
		assert.Equal(t, "fail", decode(t, refused)["status"])
		assert.Equal(t, 1, a.repository.Count())
	})

	t.Run("accepts a capacity of 2147483647 and answers 422 and not 500 for 2147483648", func(t *testing.T) {
		a := newApp(t)

		accepted := do(a.router, "POST", "/waitlists", jsonBody(t, map[string]any{"name": "n", "capacity": 2147483647}))
		refused := do(a.router, "POST", "/waitlists", jsonBody(t, map[string]any{"name": "n", "capacity": 2147483648}))

		assert.Equal(t, 201, accepted.Code)
		assert.Equal(t, 422, refused.Code)
	})

	t.Run("answers 422 for a capacity of zero, a fraction, a string and a missing capacity", func(t *testing.T) {
		a := newApp(t)

		for _, body := range []string{
			`{"name":"n","capacity":0}`,
			`{"name":"n","capacity":1.5}`,
			`{"name":"n","capacity":"3"}`,
			`{"name":"n"}`,
			`{"name":"n","capacity":99999999999999999999999}`,
		} {
			recorder := do(a.router, "POST", "/waitlists", body)

			assert.Equal(t, 422, recorder.Code, body)
			assert.Equal(t, "fail", decode(t, recorder)["status"], body)
		}
		assert.Zero(t, a.repository.Count())
	})

	t.Run("answers 422 for a blank or missing name", func(t *testing.T) {
		a := newApp(t)

		for _, body := range []string{`{"name":"   ","capacity":2}`, `{"capacity":2}`} {
			assert.Equal(t, 422, do(a.router, "POST", "/waitlists", body).Code, body)
		}
	})

	t.Run("answers 422 for a body that cannot be read", func(t *testing.T) {
		a := newApp(t)

		for _, body := range []string{`{`, `not json`, ``, `[]`} {
			recorder := do(a.router, "POST", "/waitlists", body)

			assert.Equal(t, 422, recorder.Code, body)
		}
		assert.Zero(t, a.repository.Count())
	})

	t.Run("answers 422 for a valid body followed by 2 MiB of spaces and stores nothing", func(t *testing.T) {
		a := newApp(t)
		body := `{"name":"a","capacity":1}` + strings.Repeat(" ", 2<<20)

		recorder := do(a.router, "POST", "/waitlists", body)

		assert.Equal(t, 422, recorder.Code)
		assert.Equal(t, "fail", decode(t, recorder)["status"])
		assert.Zero(t, a.repository.Count())
	})

	t.Run("answers 422 for a valid body followed by data that is not whitespace and stores nothing", func(t *testing.T) {
		a := newApp(t)

		for _, trailing := range []string{`xyz`, `{}`, ` 2`} {
			recorder := do(a.router, "POST", "/waitlists", `{"name":"a","capacity":1}`+trailing)

			assert.Equal(t, 422, recorder.Code, trailing)
		}
		assert.Zero(t, a.repository.Count())
	})

	t.Run("accepts a valid body followed by whitespace", func(t *testing.T) {
		a := newApp(t)

		recorder := do(a.router, "POST", "/waitlists", `{"name":"a","capacity":1}`+" \n\t\r\n")

		assert.Equal(t, 201, recorder.Code)
	})
}

func TestJoinWaitlistAction(t *testing.T) {
	t.Run("answers 201 with the new entry identity and no position", func(t *testing.T) {
		a := newApp(t)
		waitlistID := a.createWaitlist(t, 2)

		recorder := a.join(t, waitlistID, "Ada@Example.com")

		require.Equal(t, 201, recorder.Code)
		envelope := decode(t, recorder)
		assert.Equal(t, "success", envelope["status"])
		data := envelope["data"].(map[string]any)
		_, parseErr := ulid.ParseStrict(data["id"].(string))
		assert.NoError(t, parseErr)
		assert.NotContains(t, data, "position")
	})

	t.Run("answers 404 for an unknown waitlist and for a malformed waitlist identity", func(t *testing.T) {
		a := newApp(t)

		for _, id := range []string{ulid.Make().String(), "not-a-ulid"} {
			recorder := a.join(t, id, "a@example.com")

			assert.Equal(t, 404, recorder.Code, id)
			assert.Equal(t, "fail", decode(t, recorder)["status"], id)
		}
	})

	t.Run("answers 422 for an invalid email even when the waitlist identity is malformed", func(t *testing.T) {
		a := newApp(t)
		waitlistID := a.createWaitlist(t, 2)

		assert.Equal(t, 422, a.join(t, waitlistID, "no-at-sign").Code)
		assert.Equal(t, 422, a.join(t, "not-a-ulid", "no-at-sign").Code)
		assert.Equal(t, 422, a.join(t, ulid.Make().String(), "no-at-sign").Code)
	})

	t.Run("answers 409 for a repeated email and for a full waitlist, repeated first", func(t *testing.T) {
		a := newApp(t)
		waitlistID := a.createWaitlist(t, 1)
		require.Equal(t, 201, a.join(t, waitlistID, "a@example.com").Code)

		repeated := a.join(t, waitlistID, " A@example.com")
		full := a.join(t, waitlistID, "b@example.com")

		assert.Equal(t, 409, repeated.Code)
		assert.Equal(t, 409, full.Code)
		assert.Equal(t, "fail", decode(t, full)["status"])
		assert.NotEqual(t, decode(t, repeated)["data"], decode(t, full)["data"])
	})

	t.Run("accepts an email of 254 multi-byte characters and refuses 255", func(t *testing.T) {
		a := newApp(t)
		waitlistID := a.createWaitlist(t, 3)
		build := func(length int) string { return strings.Repeat("é", length-len("@example.com")) + "@example.com" }

		assert.Equal(t, 201, a.join(t, waitlistID, build(254)).Code)
		assert.Equal(t, 422, a.join(t, waitlistID, build(255)).Code)
	})

	t.Run("answers 422 for an unreadable body and for a missing email", func(t *testing.T) {
		a := newApp(t)
		waitlistID := a.createWaitlist(t, 2)

		for _, body := range []string{`{`, ``, `{}`, `{"email":42}`} {
			recorder := do(a.router, "POST", "/waitlists/"+waitlistID+"/entries", body)

			assert.Equal(t, 422, recorder.Code, body)
		}
	})

	t.Run("answers 422 for a valid body followed by 2 MiB of spaces and stores nothing", func(t *testing.T) {
		a := newApp(t)
		waitlistID := a.createWaitlist(t, 2)
		body := `{"email":"a@example.com"}` + strings.Repeat(" ", 2<<20)

		recorder := do(a.router, "POST", "/waitlists/"+waitlistID+"/entries", body)

		assert.Equal(t, 422, recorder.Code)
		assert.Equal(t, 0, a.entryCount(t, waitlistID))
	})

	t.Run("answers 422 for a valid body followed by data that is not whitespace and stores nothing", func(t *testing.T) {
		a := newApp(t)
		waitlistID := a.createWaitlist(t, 2)

		for _, trailing := range []string{`xyz`, `{}`, ` 2`} {
			recorder := do(a.router, "POST", "/waitlists/"+waitlistID+"/entries", `{"email":"a@example.com"}`+trailing)

			assert.Equal(t, 422, recorder.Code, trailing)
		}
		assert.Equal(t, 0, a.entryCount(t, waitlistID))
	})
}

func TestReadPositionAction(t *testing.T) {
	position := func(a *app, waitlistID, email string) (int, map[string]any) {
		recorder := do(a.router, "GET", "/waitlists/"+waitlistID+"/position?email="+url.QueryEscape(email), "")
		return recorder.Code, decode(t, recorder)
	}

	t.Run("answers 200 with a 1-based position", func(t *testing.T) {
		a := newApp(t)
		waitlistID := a.createWaitlist(t, 3)
		a.join(t, waitlistID, "a@example.com")
		a.join(t, waitlistID, "b@example.com")

		status, envelope := position(a, waitlistID, "B@example.com")

		assert.Equal(t, 200, status)
		assert.Equal(t, "success", envelope["status"])
		assert.EqualValues(t, 2, envelope["data"].(map[string]any)["position"])
	})

	t.Run("answers 422 for a missing, empty or malformed email before it looks the waitlist up", func(t *testing.T) {
		a := newApp(t)

		for _, path := range []string{
			"/waitlists/" + ulid.Make().String() + "/position",
			"/waitlists/" + ulid.Make().String() + "/position?email=",
			"/waitlists/not-a-ulid/position?email=bad",
		} {
			assert.Equal(t, 422, do(a.router, "GET", path, "").Code, path)
		}
	})

	t.Run("answers 404 for a malformed identity with a valid email and for an unknown waitlist", func(t *testing.T) {
		a := newApp(t)

		status, _ := position(a, "not-a-ulid", "a@example.com")
		unknown, _ := position(a, ulid.Make().String(), "a@example.com")

		assert.Equal(t, 404, status)
		assert.Equal(t, 404, unknown)
	})

	t.Run("answers 404 for an email that never joined and for a promoted entry", func(t *testing.T) {
		a := newApp(t)
		waitlistID := a.createWaitlist(t, 3)
		a.join(t, waitlistID, "a@example.com")
		require.Equal(t, 200, do(a.router, "POST", "/waitlists/"+waitlistID+"/promotions", "").Code)

		ghost, _ := position(a, waitlistID, "ghost@example.com")
		promoted, envelope := position(a, waitlistID, "a@example.com")

		assert.Equal(t, 404, ghost)
		assert.Equal(t, 404, promoted)
		assert.Equal(t, "fail", envelope["status"])
	})
}

func TestPromoteNextEntryAction(t *testing.T) {
	t.Run("answers 200 with a success envelope that carries no data", func(t *testing.T) {
		a := newApp(t)
		waitlistID := a.createWaitlist(t, 3)
		a.join(t, waitlistID, "a@example.com")

		recorder := do(a.router, "POST", "/waitlists/"+waitlistID+"/promotions", "")

		require.Equal(t, 200, recorder.Code)
		envelope := decode(t, recorder)
		assert.Equal(t, "success", envelope["status"])
		assert.Nil(t, envelope["data"])
	})

	t.Run("answers 409 for an empty waitlist", func(t *testing.T) {
		a := newApp(t)
		waitlistID := a.createWaitlist(t, 3)

		recorder := do(a.router, "POST", "/waitlists/"+waitlistID+"/promotions", "")

		assert.Equal(t, 409, recorder.Code)
		assert.Equal(t, "fail", decode(t, recorder)["status"])
	})

	t.Run("answers 404 for an unknown waitlist and for a malformed identity", func(t *testing.T) {
		a := newApp(t)

		assert.Equal(t, 404, do(a.router, "POST", "/waitlists/"+ulid.Make().String()+"/promotions", "").Code)
		assert.Equal(t, 404, do(a.router, "POST", "/waitlists/nope/promotions", "").Code)
	})
}

func TestReadWaitlistSummaryAction(t *testing.T) {
	t.Run("answers 200 with identity, name, capacity and waiting count", func(t *testing.T) {
		a := newApp(t)
		waitlistID := a.createWaitlist(t, 4)
		a.join(t, waitlistID, "a@example.com")
		a.join(t, waitlistID, "b@example.com")

		recorder := do(a.router, "GET", "/waitlists/"+waitlistID, "")

		require.Equal(t, 200, recorder.Code)
		data := decode(t, recorder)["data"].(map[string]any)
		assert.Equal(t, waitlistID, data["id"])
		assert.Equal(t, "Launch", data["name"])
		assert.EqualValues(t, 4, data["capacity"])
		assert.EqualValues(t, 2, data["waitingCount"])
		assert.NotContains(t, data, "freeSlots")
	})

	t.Run("answers 404 for an unknown waitlist and for a malformed identity", func(t *testing.T) {
		a := newApp(t)

		unknown := do(a.router, "GET", "/waitlists/"+ulid.Make().String(), "")
		malformed := do(a.router, "GET", "/waitlists/nope", "")

		assert.Equal(t, 404, unknown.Code)
		assert.Equal(t, "fail", decode(t, unknown)["status"])
		assert.Equal(t, 404, malformed.Code)
	})
}
