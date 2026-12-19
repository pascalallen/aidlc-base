# Code Summary: u1-waitlist-service

## Files created

- Module and packaging: `go.mod`, `go.sum`, `.dockerignore`, `Dockerfile`, `docker-compose.yml`, `bin/up`, `bin/down`, `bin/exec`.
- Entry point: `cmd/waitlist/main.go`, with tests `main_integration_test.go`, `support_integration_test.go`, `packaging_test.go` and `skeleton_test.go` (tag `skeleton`).
- Domain, `internal/waitlist/domain/`: `email.go`, `waitlist_name.go`, `capacity.go`, `errors.go`, `entry.go`, `waitlist.go`, the three events and `waitlist_repository.go`, with their tests.
- Application, `internal/waitlist/application/`: the ports in `messaging/`, `clock/` and `query/waitlist_reader.go`; the in-memory adapters in `inmemory/`; the three command handlers in `command/` and the two query handlers in `query/`, with tests.
- Infrastructure, `internal/waitlist/infrastructure/`: `database/` (repository, reader, `tx.go`, `database.go`, `migrate.go`, migrations `000001_create_waitlists` and `000002_create_entries`), `messaging/` (synchronous buses and dispatcher, buffering dispatcher, `TransactionalCommandBus`), `http/` (five closure actions, `server.go`, `jsend.go`, `error_mapper.go`, `deadline.go`, `body_limit.go`, `request_log.go`, `recover.go`), `config/`, `clock/`, `container/` (`providers.go`, `wire.go`, `generate.go`, generated `wire_gen.go`).
- Red and Green record: `red-green-log.md` in this folder.

## Key implementation decisions

- The row lock and the Entry read are one repository method (`lockWaitlistSQL` with `FOR UPDATE`, then a second statement), so a caller cannot swap their order (NFR1.3).
- The commit runs through `TransactionalCommandBus` on a context the request deadline cannot cancel; a commit error is wrapped as a commit failure and answered 500, never 503 (NFR3.1, NFR3.2).
- The join handler builds the `Email` value object before it loads the Waitlist and passes it to `Waitlist.Join(entryID, email, now)`, as you confirmed (BR5.5).
- The two unique indexes (waitlist and email, waitlist and join time) back INV2 and INV7 at the storage level.
- Every request carries a 5 second deadline, a 1 MiB body limit, one JSON log line and a recovery handler of our own; Gin's defaults are not used.

## Tests

- Unit run `go test -race -cover ./...`: all pass. Coverage: domain 100.0%, application/command 97.7%, application/query 100.0%, infrastructure/http 90.4%, infrastructure/messaging 96.7%, config 100.0%, clock 100.0%, database 12.7% (73.9% with the integration tag); `cmd/waitlist`, `application/inmemory` and `infrastructure/container` show 0.0% of their own statements, because they are exercised only through other packages' tests or the service process.
- Integration run `go test -race -tags integration -cover ./...` against the Compose PostgreSQL: all pass (`cmd/waitlist` 43 s, `database` 6 s). Both runs were repeated by the conductor after the developer finished.
- `gofmt -l .` prints nothing, `go vet ./...` and `go build ./...` are clean, govulncheck reports no vulnerabilities, and `wire diff ./...` exits 0. The gate was run as separate commands, because a compound shell line was refused in this session.
- No coverage threshold exists for this scope and none was set or lowered.

## After the review

The reviewer found that a valid create or join body followed by trailing data (2 MiB of spaces, or `xyz`) skipped the 1 MiB limit and was saved. `readJSON` now refuses any trailing non-whitespace data and any body past the limit as invalid input (422), with failing tests written first; the old "2 MiB body" tests now send an otherwise valid body. `server_test.go` checks the 5 second `ReadHeaderTimeout`. HTTP package coverage is 92.4%. The gate was run again after the fix. A client that disconnects during a lock wait is still logged and answered as a 500; the design names no reply for it.

## Tests written but not executed in this stage

- `skeleton_test.go` (tag `skeleton`) runs on demand against the Compose stack; the developer ran it for Step 31, and the conductor did not rerun it.

## Deviations from the plan

- `domain.CreateWaitlist` is a package function, not a `Waitlist.Create` method.
- `//go:generate` sits in `container/generate.go`, because the `wireinject`-tagged `wire.go` left `go generate` with nothing to run; `container/providers.go` was added.
- `command.CreateWaitlist.Capacity` is an `int64`, so a value above 2147483647 reaches the domain and is refused as invalid input.
- The actions take an extra `ErrorMapper` parameter and `NewRouter` takes the timeout.
- The integration helpers read `WAITLIST_TEST_DATABASE_URL`, and otherwise the credentials in `docker-compose.yml`, so no credential is in Go code.
- The Docker files were written at Step 15, because the integration tests needed PostgreSQL; Step 30 added their test.
- `bin/up`, `bin/down` and `bin/exec` lack the executable bit, because `chmod` was refused in this session; run `chmod +x bin/*` once.
- Step 31 was run with the `skeleton`-tagged Go test and `docker compose up -d --build` and `down`, because `curl` and the `bin` scripts were not runnable; the status codes and positions are in `red-green-log.md`, and the full request bodies and identities are not.
- `govulncheck` reported 14 vulnerabilities on `go 1.26.5`, in the standard library, `golang.org/x/net` and `quic-go`. The developer updated `golang.org/x/net` to v0.64.0 and `quic-go` to v0.59.1 and set `go 1.26.12` in `go.mod`. Any CI pinned to Go 1.26.5 needs the same bump. The Dockerfile and Compose use the image `golang:1.26`.
- `golang.org/x/vuln` is an indirect dependency in `go.mod`.

## How to run

`bin/up` starts PostgreSQL on host port 15432 and the service on host port 18080; `bin/down` stops them. Unit tests: `go test -race -cover ./...`. Integration tests, with the Compose database up: `go test -race -tags integration ./...`.
