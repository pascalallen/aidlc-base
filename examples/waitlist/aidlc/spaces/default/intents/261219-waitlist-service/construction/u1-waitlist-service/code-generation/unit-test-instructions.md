# Unit Test Instructions: u1-waitlist-service

Methodology TDD; test strategy Standard (5 to 8 tests per component, unit tests plus integration tests for key boundaries). This Unit is the whole project, so its commands run from the workspace root over every package.

## Framework and setup

- Go's `testing` package with `github.com/stretchr/testify` (`assert`, `require`); each `t.Run` case is named as a sentence stating the behaviour, for example `t.Run("refuses a join when the waitlist is full", ...)`.
- Domain tests use no fake at all. Application tests use the in-memory adapters of `internal/waitlist/application/inmemory/`. HTTP tests use `httptest` with fake buses. The transaction decorator tests use a test double of `TxBeginner`.
- Integration tests carry `//go:build integration` and read `WAITLIST_TEST_DATABASE_URL` (an administrative connection to the Compose PostgreSQL on host port 15432). Each test creates its own database, migrates it, and drops it when it ends; each removes the rows it created.
- Startup and shutdown tests start the built service as a process and reach PostgreSQL through a TCP proxy the test owns; they never stop the shared server.

## Commands

Runnable before the first test-first cycle (Step 2):

- Unit tests, no database needed: `go test -race -cover ./...`
- Integration tests, needs the Compose PostgreSQL (`bin/up`) and `WAITLIST_TEST_DATABASE_URL`: `go test -race -tags integration ./...`

Per layer, during Red and Green:

- `go test -race -cover ./internal/waitlist/domain/...`
- `go test -race -cover ./internal/waitlist/application/...`
- `go test -race -tags integration ./internal/waitlist/infrastructure/database/...`
- `go test -race -cover ./internal/waitlist/infrastructure/messaging/... ./internal/waitlist/infrastructure/http/... ./internal/waitlist/infrastructure/config/...`

The full Gate (the approved verification command) is in the plan's Step 33.

## Expected coverage

`go test -race -cover` reports the statement coverage of every package. This scope sets no coverage floor beyond the Standard strategy and this Unit sets none of its own, so no threshold is configured and none is lowered. Build and Test checks any floor on the full suite of the assembled project.

## Expected counts

About 110 tests: value objects 20, aggregate 18, command handlers 15, query handlers 8, repository and reader integration 20, transaction decorator and dispatchers 14, HTTP actions, mapper and middleware 30, config, startup, shutdown and packaging 12 (the startup and shutdown ones are integration tests).

## Mocking and test data

- No mock library: in-memory adapters and small hand-written doubles.
- Time is passed in: the fixed `Clock` of the in-memory package returns a set instant; a test of INV7 gives a clock value equal to and earlier than the latest join time.
- Identities are ULIDs generated in the test and supplied in the command.
- Emails used in tests are on the reserved domain `example.com`, and one test uses an email holding SQL punctuation.
- Integration tests never share a database, so they run in parallel with `-race`.
