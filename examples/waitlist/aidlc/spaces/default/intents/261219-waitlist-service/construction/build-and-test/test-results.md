# Test Results

Inputs: the commands of `build-instructions.md`, `integration-test-instructions.md` and `unit-test-instructions.md` for `u1-waitlist-service`. Run on 2026-12-19 from the workspace root, after the code review's fix and after the one test this stage added. PostgreSQL 17 came from `docker compose up -d --wait db`, and `docker compose down` stopped it after each integration run.

## Build status

| Command | Result |
|---|---|
| `gofmt -l .` | prints nothing |
| `go vet ./...` | clean |
| `go build ./...` | clean |
| `go run -mod=mod github.com/google/wire/cmd/wire diff ./...` | exit 0, no output |
| `go run -mod=mod golang.org/x/vuln/cmd/govulncheck ./...` | "No vulnerabilities found." |

## Test results

| Run | Command | Result |
|---|---|---|
| Unit | `go test -race -count=1 -cover ./...` | every package ok |
| Integration | `go test -race -count=1 -tags integration -cover ./...` | every package ok; `cmd/waitlist` 43 s, `infrastructure/database` 5.9 s |
| Added in this stage | `go test -race -count=1 -tags integration -run "TestStartup/reads_a_waitlist" -v ./cmd/waitlist/` | PASS (0.45 s) |
| Integration, `cmd/waitlist` again after the added test | `go test -race -count=1 -tags integration ./cmd/waitlist/` | ok, 43.4 s |
| Checkpoint | `aidlc engine bolt checkpoint --action verify`: the approved verification command | exit 0 on the tree before the added test |

Totals: 46 test functions and 239 named cases in 32 test files. No failure, no skipped test and no error. Failure details: none.

Coverage, from the unit run and, for the database package, the integration run:

| Package | Statements covered |
|---|---|
| `internal/waitlist/domain` | 100.0% |
| `internal/waitlist/application/command` | 97.7% |
| `internal/waitlist/application/query` | 100.0% |
| `internal/waitlist/infrastructure/clock` | 100.0% |
| `internal/waitlist/infrastructure/config` | 100.0% |
| `internal/waitlist/infrastructure/http` | 92.4% |
| `internal/waitlist/infrastructure/messaging` | 96.7% |
| `internal/waitlist/infrastructure/database` | 12.7% unit, 73.9% with the `integration` tag |
| `cmd/waitlist`, `application/inmemory`, `infrastructure/container` | 0.0% of their own statements |

No coverage threshold is set, so none is checked.

## Failure ladder

The first full run found no failing command and no `Not Met` target. One target, NFR3.1's first check, had no test that created and joined, restarted the service, and read both back; the repository test only used a new connection pool. That was an in-stage gap in the executable check (rung 1): the test "reads a waitlist and a join back after the service restarts against the same database" was added to `cmd/waitlist/main_integration_test.go`, passed on its first run, and the target is `Met`. No loop-back was needed.

## Not run

- The layering sensor's command, `bun .claude/tools/aidlc-sensor-layering.ts --root .`, needs an approval this session cannot give. A search of the imports under `domain` and `application` finds no infrastructure import, and the person reported a clean run with 81 layered files.
- The `skeleton`-tagged test (`go test -tags skeleton ./cmd/waitlist/...`) was not rerun here; the developer ran it for Step 31.
- No browser or UI exists, so no browser check applies.

## Loop-Back Log

No loop-back was recorded.
