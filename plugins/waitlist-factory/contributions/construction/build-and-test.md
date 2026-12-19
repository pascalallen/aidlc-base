---
target: build-and-test
plugin: waitlist-factory
adds:
  scopes:
    - waitlist-factory-service
fragments:
  - anchor: after-step:2
    order: 200
---

## fragment: after-step:2

### Step 2c (waitlist-factory): Build the waitlist service

Put these commands in `build-instructions.md` as the service's gate, run them from the service's module root, and report each result with the build results:

- `gofmt -l .` prints nothing.
- `go vet ./...`
- `go build ./...`
- `go run -mod=mod github.com/google/wire/cmd/wire diff ./...` exits 0, so `wire_gen.go` matches what Wire generates; exit 1 means it is stale or missing.
- `go test -race -cover ./...`
- `go run golang.org/x/vuln/cmd/govulncheck@latest ./...`
