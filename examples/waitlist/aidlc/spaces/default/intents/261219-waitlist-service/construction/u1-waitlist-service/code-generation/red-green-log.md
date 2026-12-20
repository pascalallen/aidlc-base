# Red/Green Log: u1-waitlist-service

Toolchain: go1.26.5 darwin/arm64. Each Red entry is the failing output of the command named, captured before the implementation existed.

## Step 3 Red: domain value objects

Command: `go test ./internal/waitlist/domain/...`

```
github.com/pascalallen/aidlc-base/examples/waitlist/internal/waitlist/domain: no non-test Go files in .../internal/waitlist/domain
FAIL	github.com/pascalallen/aidlc-base/examples/waitlist/internal/waitlist/domain [build failed]
FAIL
```

## Step 4 Green: domain value objects

Command: `go test -race -cover ./internal/waitlist/domain/...`

```
ok  	github.com/pascalallen/aidlc-base/examples/waitlist/internal/waitlist/domain	1.165s	coverage: 100.0% of statements
```

## Step 6 Red: Waitlist aggregate

Command: `go test ./internal/waitlist/domain/...`

```
internal/waitlist/domain/waitlist_test.go:23:56: undefined: domain.Waitlist
internal/waitlist/domain/waitlist_test.go:29:29: undefined: domain.CreateWaitlist
internal/waitlist/domain/entry_test.go:19:19: undefined: domain.RestoreEntry
internal/waitlist/domain/entry_test.go:19:86: undefined: domain.EntryStatusPromoted
internal/waitlist/domain/waitlist_test.go:64:27: too many errors
FAIL	github.com/pascalallen/aidlc-base/examples/waitlist/internal/waitlist/domain [build failed]
```

## Step 7 Green and Step 8 Refactor: Waitlist aggregate

Command: `go test -race -cover ./internal/waitlist/domain/...`

```
ok  	github.com/pascalallen/aidlc-base/examples/waitlist/internal/waitlist/domain	1.246s	coverage: 100.0% of statements
```

Refactor: split the unset-name and unset-capacity refusals into two tests so both branches of `CreateWaitlist` are covered (99.1 percent before, 100.0 percent after).

## Step 10 Red: command handlers

Command: `go test ./internal/waitlist/application/...`

```
github.com/pascalallen/aidlc-base/examples/waitlist/internal/waitlist/application/command: no non-test Go files in .../application/command
FAIL	github.com/pascalallen/aidlc-base/examples/waitlist/internal/waitlist/application/command [build failed]
FAIL
```

## Step 11 Green: command handlers

Command: `go test -race -cover ./internal/waitlist/application/command/`

```
ok  	github.com/pascalallen/aidlc-base/examples/waitlist/internal/waitlist/application/command	1.152s	coverage: 97.7% of statements
```

## Step 12 Red: query handlers

Command: `go test ./internal/waitlist/application/query/`

```
internal/waitlist/application/query/read_position_test.go:22:19: undefined: query.ReadPositionHandler
internal/waitlist/application/query/read_position_test.go:23:19: undefined: query.ReadWaitlistSummaryHandler
internal/waitlist/application/query/read_position_test.go:60:65: undefined: query.ReadPosition
internal/waitlist/application/query/read_position_test.go:106:59: too many errors
FAIL	github.com/pascalallen/aidlc-base/examples/waitlist/internal/waitlist/application/query [build failed]
```

## Step 13 Green: query handlers

Command: `go test -race -cover ./internal/waitlist/application/...`

```
ok  	.../application/command	1.154s	coverage: 97.7% of statements
	.../application/inmemory		coverage: 0.0% of statements
ok  	.../application/query	1.152s	coverage: 100.0% of statements
```

PostgreSQL for the integration steps: `docker compose up -d --wait db` (service `db`, host port 15432). The integration helper reads `WAITLIST_TEST_DATABASE_URL`; when it is unset it builds the administrative URL from the user, password and host port in `docker-compose.yml`, so no credential is written in Go code.

## Step 15 Red: database behaviour (schema)

Command: `go test -race -tags integration ./internal/waitlist/infrastructure/database/...`

```
github.com/pascalallen/aidlc-base/examples/waitlist/internal/waitlist/infrastructure/database: no non-test Go files in .../infrastructure/database
FAIL	github.com/pascalallen/aidlc-base/examples/waitlist/internal/waitlist/infrastructure/database [build failed]
FAIL
```

## Step 16 Green: migrations

Command: `go test -race -tags integration -cover ./internal/waitlist/infrastructure/database/...`

```
ok  	github.com/pascalallen/aidlc-base/examples/waitlist/internal/waitlist/infrastructure/database	2.243s	coverage: 78.9% of statements
```

## Step 17 Red: repository

Command: `go test -race -tags integration ./internal/waitlist/infrastructure/database/...`

```
internal/waitlist/infrastructure/database/postgres_waitlist_repository_integration_test.go:31:24: undefined: database.PostgresWaitlistRepository
internal/waitlist/infrastructure/database/postgres_waitlist_repository_integration_test.go:40:95: undefined: database.NewPostgresWaitlistRepository
internal/waitlist/infrastructure/database/postgres_waitlist_repository_integration_test.go:48:26: undefined: database.ContextWithExecutor
FAIL	github.com/pascalallen/aidlc-base/examples/waitlist/internal/waitlist/infrastructure/database [build failed]
```

## Step 18 Green: repository

Command: `go test -race -tags integration -cover ./internal/waitlist/infrastructure/database/...`

```
ok  	github.com/pascalallen/aidlc-base/examples/waitlist/internal/waitlist/infrastructure/database	3.310s	coverage: 72.3% of statements
```

NFR1.3 check, run once and reverted: with `GetByID` reading the Entries before the `SELECT ... FOR UPDATE`, `go test -race -tags integration -run 'TestPostgresWaitlistRepository/(accepts|promotes|refuses_the_second)'` failed:

```
--- FAIL: TestPostgresWaitlistRepository/accepts_exactly_the_capacity_of_concurrent_joins_with_different_emails_and_refuses_the_rest_as_full
    Error: Should be empty, but was [unique violation on entries_waitlist_joined_at_key ... (13 times)]
    Error: Not equal: expected: 5, actual: 3
    Error: Not equal: expected: 11, actual: 0
```

The order was restored (lock first, Entries second) and the suite returned to green.

## Step 19 Red: reader

Command: `go test -race -tags integration ./internal/waitlist/infrastructure/database/...`

```
internal/waitlist/infrastructure/database/postgres_waitlist_reader_integration_test.go:28:22: undefined: database.NewPostgresWaitlistReader
FAIL	github.com/pascalallen/aidlc-base/examples/waitlist/internal/waitlist/infrastructure/database [build failed]
```

## Step 21 Red: transaction decorator and buffering dispatcher

Command: `go test -race ./internal/waitlist/infrastructure/messaging/...`

```
github.com/pascalallen/aidlc-base/examples/waitlist/internal/waitlist/infrastructure/messaging: no non-test Go files in .../infrastructure/messaging
FAIL	github.com/pascalallen/aidlc-base/examples/waitlist/internal/waitlist/infrastructure/messaging [build failed]
FAIL
```

## Step 22 Green: messaging adapters

Command: `go test -race -cover ./internal/waitlist/infrastructure/messaging/...`

```
ok  	github.com/pascalallen/aidlc-base/examples/waitlist/internal/waitlist/infrastructure/messaging	1.367s	coverage: 96.7% of statements
```

## Step 24 Red: HTTP actions and middleware

Command: `go vet ./internal/waitlist/infrastructure/http/`

```
github.com/pascalallen/aidlc-base/examples/waitlist/internal/waitlist/infrastructure/http: no non-test Go files in .../infrastructure/http
```

## Step 25 Green: HTTP actions and middleware

Command: `go test -race -cover ./internal/waitlist/infrastructure/http/...`

```
ok  	github.com/pascalallen/aidlc-base/examples/waitlist/internal/waitlist/infrastructure/http	1.610s	coverage: 90.4% of statements
```

## Step 27 Red: startup behaviour

Command: `go test -race ./internal/waitlist/infrastructure/config/... ./internal/waitlist/infrastructure/clock/... ./internal/waitlist/infrastructure/database/...`

```
github.com/pascalallen/aidlc-base/examples/waitlist/internal/waitlist/infrastructure/config: no non-test Go files in .../infrastructure/config
github.com/pascalallen/aidlc-base/examples/waitlist/internal/waitlist/infrastructure/clock: no non-test Go files in .../infrastructure/clock
FAIL	.../infrastructure/config [build failed]
FAIL	.../infrastructure/clock [build failed]
internal/waitlist/infrastructure/database/connect_test.go:32:23: undefined: database.Connect
FAIL	.../infrastructure/database [build failed]
```

Command: `go test -race -tags integration -count=1 ./cmd/waitlist/` (main was an empty function)

```
--- FAIL: TestStartup (5.62s)
    --- FAIL: TestStartup/starts_against_an_empty_database,_applies_its_migrations_and_serves_a_create (0.14s)
        main_integration_test.go:43: the service exited with 0 before it served; output:
    --- FAIL: TestStartup/exits_non-zero_with_a_named_error_when_DATABASE_URL_is_unset (0.01s)
        Error: Should not be: 0
        Error: "" does not contain "DATABASE_URL"
    --- FAIL: TestStartup/exits_non-zero_after_retrying_for_30_seconds_when_the_database_stays_unreachable (0.05s)
        Error: "5.575333ms" is not greater than or equal to "29s"
    --- FAIL: TestStartup/exits_non-zero_naming_a_dirty_schema_and_opens_no_listener (0.07s)
        Error: "" does not contain "dirty"
--- FAIL: TestAvailability (0.23s)
--- FAIL: TestShutdown (0.11s)
FAIL	github.com/pascalallen/aidlc-base/examples/waitlist/cmd/waitlist	6.378s
```

## Step 28 Green: startup, configuration and wiring

Command: `go test -race -cover ./...` (unit tests, no database)

```
ok  	.../application/command	coverage: 97.7% of statements
ok  	.../application/query	coverage: 100.0% of statements
ok  	.../domain	coverage: 100.0% of statements
ok  	.../infrastructure/clock	coverage: 100.0% of statements
ok  	.../infrastructure/config	coverage: 100.0% of statements
ok  	.../infrastructure/database	coverage: 12.7% of statements
ok  	.../infrastructure/http	coverage: 90.4% of statements
ok  	.../infrastructure/messaging	coverage: 96.7% of statements
```

Command: `go test -race -tags integration -count=1 ./cmd/waitlist/`

```
ok  	github.com/pascalallen/aidlc-base/examples/waitlist/cmd/waitlist	43.371s
```

`go generate ./internal/waitlist/infrastructure/container/` wrote `wire_gen.go`. The `//go:generate` directive sits in `generate.go`, not in `wire.go`: `go generate` skips files excluded by the `wireinject` build constraint, so a directive in `wire.go` never runs (first attempt printed nothing and wrote nothing).

## Step 29: wire diff

Command: `go run -mod=mod github.com/google/wire/cmd/wire diff ./...`

```
(no output, exit 0)
```

## Step 19 Green: reader

Command: `go test -race -tags integration -count=1 -cover ./internal/waitlist/infrastructure/database/...`

```
ok  	github.com/pascalallen/aidlc-base/examples/waitlist/internal/waitlist/infrastructure/database	3.978s	coverage: 74.3% of statements
```

## Step 30: Packaging

Dockerfile, docker-compose.yml, bin/up, bin/down, bin/exec were written at Step 15 because the integration tests needed PostgreSQL. `cmd/waitlist/packaging_test.go` (untagged) passes: grace period at least 15s, host ports 18080 and 15432, three bin scripts, no Makefile, password absent from Go files and the Dockerfile. bin/* lack the exec bit because chmod was denied.

## Step 31: Skeleton check

Run through `cmd/waitlist/skeleton_test.go` (tag `skeleton`) against `docker compose up -d --build` on host port 18080, because curl and bin/up were not permitted; stack taken down with `docker compose down`. Outcomes observed:

- create Waitlist, capacity 2: 201
- join alice, join bob: 201, 201
- third join: 409 (full)
- bob position: 2; after promotion of alice: 1
- promoted email position: 404
- rejoin of promoted email: 201
- summary before the promotions: waitingCount 2
- three promotions: 200, 200, then 409 (empty Waitlist)

The per-request bodies were printed by the test run and are not copied here.

## Step 33: Gate

Run as separate commands (the compound command was denied). First govulncheck run on go1.26.5 reported 14 vulnerabilities: 1 in golang.org/x/net, 1 in quic-go, the rest in the standard library. Fixed by `go get golang.org/x/net@v0.64.0 github.com/quic-go/quic-go@v0.59.1` and `go get go@1.26.12` (go.mod now `go 1.26.12`; the Go toolchain switched to go1.26.12).

```
gofmt -l .                      (no output)
go vet ./...                    (no output)
go build ./...                  (no output)
go test -race -cover ./...      all ok; coverage: domain 100.0%, application/command 97.7%, application/query 100.0%, infrastructure/clock 100.0%, config 100.0%, database 12.7%, http 90.4%, messaging 96.7%, cmd/waitlist 0.0%, inmemory 0.0%, container 0.0%
go test -race -tags integration ./...   all ok (cmd/waitlist 44.698s, database 5.835s)
govulncheck ./...               No vulnerabilities found.
wire diff ./...                 (no output, exit 0)
```

## Review fix 1 (NFR5.9): trailing data after the first JSON value

Red, `go test -race -count=1 ./internal/waitlist/infrastructure/http/` before the fix (excerpt):

```
--- FAIL: TestCreateWaitlistAction/answers_422_for_a_valid_body_followed_by_2_MiB_of_spaces_and_stores_nothing
    expected: 422  actual  : 201
    Should be zero, but was 1
--- FAIL: TestCreateWaitlistAction/answers_422_for_a_valid_body_followed_by_data_that_is_not_whitespace_and_stores_nothing
    expected: 422  actual  : 201   (xyz, {}, " 2")
    Should be zero, but was 3
--- FAIL: TestJoinWaitlistAction/answers_422_for_a_valid_body_followed_by_2_MiB_of_spaces_and_stores_nothing
    expected: 422  actual  : 201
    expected: 0    actual  : 1
--- FAIL: TestJoinWaitlistAction/answers_422_for_a_valid_body_followed_by_data_that_is_not_whitespace_and_stores_nothing
    expected: 422  actual  : 409 / 201
```

The former "2 MiB" tests used an over-long name or email, which failed on field length and never reached the body limit; they now send a valid body followed by spaces. The middleware limit test does the same.

Green: `readJSON` reads one more token after the first value and refuses anything but `io.EOF` (so non-whitespace data, and a body past 1 MiB that the limit reader cuts off, are 422). `go test -race -count=1 -cover ./internal/waitlist/infrastructure/http/` -> ok, 92.4%.

## Review fix 2: ReadHeaderTimeout

`server.go` already set `ReadHeaderTimeout` to 5 seconds (and no ReadTimeout). A test, `server_test.go`, now covers it: a connection that sends a partial header is closed after between 4 and 7 seconds. It passed on first run (no Red: the behaviour already existed; the test only pins it).

## Gate after the fixes

```
gofmt -l .                       (no output)
go vet ./...                     (no output)
go build ./...                   (no output)
go test -race -cover ./...       all ok; http 92.4%, others as before
docker compose up -d --wait db; go test -race -count=1 -tags integration ./...   all ok; docker compose down
govulncheck ./...                No vulnerabilities found.
wire diff ./...                  (no output, exit 0)
```
