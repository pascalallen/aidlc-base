## Review

**Verdict:** READY
**Reviewer:** aidlc-architecture-reviewer-agent
**Date:** 2026-12-19
**Iteration:** 1
**Verdict Dictated:** no

### Findings

| ID | Severity | Location | Finding | Required action | Status |
|---|---|---|---|---|---|
| R-01 | Minor | internal/waitlist/infrastructure/http/create_waitlist_action.go > readJSON | `readJSON` decodes only the first JSON value with `json.NewDecoder(...).Decode`, which reads just enough bytes to finish that value. `http.MaxBytesReader` fails only when more than 1 MiB is actually read, so a body larger than 1 MiB whose first value is small is accepted. Example: `POST /waitlists` with `{"name":"a","capacity":1}` followed by 2 MiB of spaces (or by any trailing garbage such as `xyz`) is answered 201 and the Waitlist is stored, while NFR5.9 says a body larger than 1 MiB is invalid input (422) and is not stored. The same applies to the join action. The two action tests "answers 422 for a body of 2 MiB" pass even with the body limit removed, because their 2 MiB name or email is refused by the 200 and 254 character rules anyway; only the middleware test with a fake bus exercises the limit. | After decoding, require the body to be at its end (for example a second `Decode` that must return `io.EOF`, or read the rest through the limited reader) and answer 422 otherwise. Add a test that sends a small valid value padded past 1 MiB and expects 422 with nothing stored. | New |
| R-02 | Minor | internal/waitlist/infrastructure/http/server.go > NewServer | The `http.Server` sets only `ReadHeaderTimeout`. The 5 second request deadline is a context, and reading the request body does not observe it, so a client that sends its headers and then trickles the body keeps the action blocked in `Decode` with no 503 at 5 seconds. On SIGTERM, `Shutdown` waits for that connection, hits the 10 second limit and `run` returns 1, while NFR4.5 says the service exits with status 0 after the drain. | Set a `ReadTimeout` (or a body read deadline) on the server no longer than the request deadline, so a stalled body ends the request inside the 5 seconds, and decide whether a drain that times out should still exit 0. | New |
| R-03 | Minor | internal/waitlist/infrastructure/http/error_mapper.go > Respond | A client that disconnects while its request waits on the row lock, the pool or a query cancels the request context with `context.Canceled`, not `DeadlineExceeded`. lib/pq then returns 57014 (or `Conn` returns `context.Canceled`), which no rule names, so the request is logged as an `unnamed failure` at error level and counted as a 500 in the request log. Nothing is committed, so data stays correct, but every client abort shows up as a server error in the error-rate signal. | Map a cancelled request context to a non-error outcome (for example log it at info level and skip the 500 classification), and add a test with a cancelled context. | New |
| R-04 | Minor | Gate > govulncheck | govulncheck, one of the project's gate checks, was not run in this review (it needs a network download that was not approved here). gofmt, vet, build, unit tests with -race, integration tests with -race and the Wire diff were run and pass. | Run `govulncheck ./...` (as `bin/verify` does) and record the result before the Unit is marked done. | New |

### Validation Tool Results

| Tool | Result | Interpretation |
|---|---|---|
| `gofmt -l .` | PASS (no files listed) | Formatting clean |
| `go vet ./...` | PASS | No vet findings |
| `go build ./...` | PASS | Builds with go1.26.12 |
| `go test -race -cover ./...` | PASS: domain 100%, query 100%, command 97.7%, messaging 96.7%, http 90.4% | Unit suites green without a database |
| `go test -race -count=1 -tags integration ./...` (PostgreSQL 17 via `docker compose up -d --wait db`, then `docker compose down`) | PASS: cmd/waitlist 43.4s, database 6.0s | Startup retry, migrations, 503 on held pool, SIGTERM drain and concurrency tests green |
| `go run -mod=mod github.com/google/wire/cmd/wire diff ./...` | PASS (exit 0, no diff) | `wire_gen.go` matches `wire.go` |
| govulncheck | NOT RUN | See the Minor finding |
| Layering (`go list` imports) | PASS | domain imports only stdlib and `oklog/ulid/v2`; application imports only domain, its own ports and ulid; no framework or driver in either |
| Comment scan | PASS | Only `//go:build`, `//go:generate`, `//go:embed` and the generated Wire header |

Checked by reading the code and found correct: the repository takes `SELECT ... FOR UPDATE` on the Waitlist row before it reads the Entries in the same transaction; the transaction decorator takes the connection on the request context, begins and commits on a detached context, defers Rollback before Close of the `*sql.Conn` (run in that order), checks the deadline after the handler even when it failed, wraps every commit error as `CommitFailure` (mapped to 500 ahead of the 503 rules), and delivers buffered events only after commit; the join and Position handlers build the Email before parsing the Waitlist id, and a malformed id is 404; INV7 uses the latest join time of all Entries, waiting and promoted, plus 1 µs on a microsecond-truncated clock, backed by a unique index on (waitlist_id, joined_at); Position and summary count only waiting Entries; capacity is bounded at 2147483647 and lengths are counted in runes after trimming; no log line carries the email, the path or the query string; migrations run after the 30 s connect retry and before the listener; shutdown drains for 10 s; Compose publishes 18080 and 15432 with `stop_grace_period: 15s`. The capacity and two-promotion concurrency tests would fail if the row lock or the lock-then-read order were removed (duplicate join times hit the join-time index, or both promotions pick the same head); the same-email test would still pass through the unique-index backstop, which is the designed behaviour.

### Summary

The Unit is implementable and behaves as designed on the paths that matter: locking, transaction handling, refusal order, INV7 and the gate checks all hold and the full test suite, including the PostgreSQL integration tests, passes under the race detector. The remaining findings are edge cases at the HTTP boundary (a padded body getting past the 1 MiB rule, a stalled body escaping the 5 s deadline, a client disconnect counted as 500) plus govulncheck not run here; none blocks.
