# Integration Test Instructions

Inputs: `code-generation-plan.md`, `unit-test-instructions.md` and `code-summary.md` of `u1-waitlist-service`. This scope has one Unit, so the boundaries under test are the service's own: the repository and reader against PostgreSQL, and the running service process against PostgreSQL through a TCP proxy.

## Setup

- Docker with the Compose plugin; `docker compose up -d --wait db` starts PostgreSQL on host port 15432; `docker compose down` stops it.
- Tests carry `//go:build integration`. `go test ./...` without the tag needs no database.
- `WAITLIST_TEST_DATABASE_URL` is an administrative connection to that server; when unset, the helpers read the local-development credentials from `docker-compose.yml`.
- Each test creates its own database, migrates it, and drops it when it ends, so tests run in parallel under `-race`.
- The startup tests build the service binary once and start it as a process; they reach PostgreSQL through a TCP proxy the test owns, and never stop the shared server.

## Run

- All integration tests: `go test -race -tags integration ./...`
- The database boundary: `go test -race -tags integration ./internal/waitlist/infrastructure/database/...`
- The service process: `go test -race -tags integration ./cmd/waitlist/...` (about 45 seconds, because it waits out the 30 second startup retry)
- The packaged service, on demand: `go test -tags skeleton ./cmd/waitlist/...` against `docker compose up -d --build`

## Boundaries and what each test shows

| Boundary | Tests | Requirements |
|---|---|---|
| Schema and migrations | `schema_integration_test.go`: tables, CHAR(26), capacity and status checks, both unique indexes, foreign key, down migration, repeat migration | NFR4.1, NFR4.4, INV2, INV7 |
| Repository and the row lock | `postgres_waitlist_repository_integration_test.go`: concurrent joins fill exactly the capacity, concurrent joins with one email accept one, two promotions promote two entries, a promotion on one entry refuses the second, unique violations mapped and logged by class and constraint only, SQL punctuation stored unchanged, rollback saves nothing | NFR1.1 to NFR1.3, NFR2.1, NFR2.2, NFR3.2, NFR5.3, NFR5.6 |
| Reader | `postgres_waitlist_reader_integration_test.go`: positions agree with the domain, a promotion lowers every position, the summary does not count a promoted entry, a read does not wait for a lock | FR3, FR7, NFR1.3 |
| Connection pool and retry | `connect_integration_test.go`, `connect_test.go`: pool capped at 20, the 21st request waits, retry window | BR5.7, NFR4.2 |
| Service process | `main_integration_test.go`: starts on an empty database, exits on a missing `DATABASE_URL`, 30 second retry, start after 5 seconds, failed and dirty migrations, second start, two instances together, 503 while the database is unreachable and recovery, 503 with every connection held, SIGTERM during a held commit, restart read-back | NFR3.1, NFR4.1 to NFR4.5, NFR5.5 |
| Packaging | `packaging_test.go`: stop grace period of at least 15 seconds, ports 18080 and 15432, environment-only configuration, scripts and no Makefile, no password in a Go file | NFR4.5, NFR5.5, NFR6.9 |

## Coverage expectations

No coverage threshold is set for this scope. The integration run reports `infrastructure/database` at 73.9% of statements (12.7% without the tag); the other packages are measured by the unit run.

## Test data

Emails use the reserved domain `example.com`; one test uses an email holding SQL punctuation. Identities are ULIDs the test generates. Integration tests remove the rows they create by dropping their own database.
