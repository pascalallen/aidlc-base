# Build Instructions

Inputs: `code-generation-plan.md`, `unit-test-instructions.md` and `code-summary.md` of `u1-waitlist-service`. Every command runs from the module root, the workspace root `examples/waitlist/`.

## Dependency installation

- Go at the version in `go.mod` (`go 1.26.12`). The toolchain downloads that version when the installed one is older.
- Go modules download on the first build; `go.sum` is committed.
- Docker with the Compose plugin, for the integration tests and the packaged service.

## Environment setup

| Variable | Used by | Value |
|---|---|---|
| `DATABASE_URL` | the service; required, the service exits with a named error when it is unset | a PostgreSQL connection string; Compose sets it for the service |
| `LISTEN_ADDR` | the service | defaults to `:8080`; Compose publishes it on host port 18080 |
| `WAITLIST_TEST_DATABASE_URL` | the integration tests | an administrative connection to the Compose PostgreSQL on host port 15432; when unset, the helpers read the local-development credentials from `docker-compose.yml` |

The local services come from Compose: `bin/up` starts PostgreSQL and the service, `bin/down` stops them, `bin/exec` runs a command in the service container. The scripts need the executable bit once: `chmod +x bin/*`. For the tests alone, `docker compose up -d --wait db` starts only PostgreSQL.

## Build

1. `go build ./...`
2. The image: `docker compose build` (the Dockerfile is a multi-stage Go build).

## Build verification (the service's gate)

Run each as a command of its own, in this order:

1. `gofmt -l .` prints nothing.
2. `go vet ./...`
3. `go build ./...`
4. `go run -mod=mod github.com/google/wire/cmd/wire diff ./...` exits 0, so `wire_gen.go` matches what Wire generates.
5. `go test -race -cover ./...` (no database needed).
6. With `docker compose up -d --wait db` running: `go test -race -tags integration ./...`, then `docker compose down`.
7. `go run -mod=mod golang.org/x/vuln/cmd/govulncheck ./...` prints "No vulnerabilities found."

The approved verification command chains the same checks: `test -z "$(gofmt -l .)" && go vet ./... && go build ./... && go test -race -cover ./... && go test -race -tags integration ./... && go run -mod=mod golang.org/x/vuln/cmd/govulncheck ./... && go run -mod=mod github.com/google/wire/cmd/wire diff ./...`.

## Dependency direction check

`bun .claude/tools/aidlc-sensor-layering.ts --root .` prints one JSON line with `layered_files` and exits 1 on any finding, or when it finds no layer directories. The domain imports only the standard library and `github.com/oklog/ulid/v2`; the application imports the domain; the infrastructure imports both. A search for infrastructure imports under `internal/waitlist/domain` and `internal/waitlist/application` finds none.

## Troubleshooting

- `DATABASE_URL` is required: the service exits non-zero with that name when it is unset.
- Integration tests fail to connect: start PostgreSQL with `docker compose up -d --wait db` and check that host port 15432 is free.
- `govulncheck` reports a standard-library finding: the installed Go is older than `go.mod`'s version; let the toolchain download the pinned one.
- `wire diff` exits 1: run `go generate ./internal/waitlist/infrastructure/container/` and commit `wire_gen.go`; never edit it by hand.
- `bin/up` is refused with a permission error: run `chmod +x bin/*`.
