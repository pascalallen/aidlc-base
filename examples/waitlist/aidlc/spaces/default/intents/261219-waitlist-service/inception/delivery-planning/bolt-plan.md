# Bolt Plan: Waitlist Service

A Bolt is one build pass over a piece of the work, ending in something that runs. This plan has one Bolt, because Units Generation produced one Unit (`unit-of-work.md`, `unit-of-work-dependency.md`) and the `components` catalogue holds one component. The `requirements` it must satisfy are FR1 to FR7 and NFR1 to NFR6 in `requirements.md`, each mapped to that Unit in `unit-of-work-story-map.md`.

## Bolt 1: waitlist-service (walking skeleton)

- **Units bundled:** `u1-waitlist-service` (U1).
- **Walking skeleton:** yes. A walking skeleton is the smallest working end-to-end slice through every integration point. This Bolt is that slice and the whole product: it starts against an empty database, applies its migrations and serves every route.
- **Build order inside the Bolt** (test-first, as `Methodology: tdd` and the base rules require):
  1. Domain layer: value objects, the `Entry` entity, the `Waitlist` aggregate and its events.
  2. Application layer: commands, queries, handlers and ports, tested on in-memory adapters.
  3. Infrastructure, concurrency adapters first: the PostgreSQL repository with the row lock on the Waitlist, the unique index on Waitlist and normalised email, the per-command transaction decorator, and the concurrency tests of NFR1 and NFR2.
  4. Infrastructure, the rest: the reader adapter, migrations at startup, the buses and dispatcher, the Gin actions with JSend replies, the 5 second deadline and 503, Wire wiring and `cmd/waitlist`.
  5. Packaging: Dockerfile, Compose file publishing the service on host port 18080 and PostgreSQL on host port 15432, `bin/up`, `bin/down`, `bin/exec`.

### Definition of Done

- The project Gate passes: `gofmt -l .` prints nothing; `go vet ./...`, `go build ./...`, `go test -race -cover ./...` and govulncheck succeed; `go run -mod=mod github.com/google/wire/cmd/wire diff ./...` exits 0.
- The tests that need PostgreSQL sit behind the integration build tag and pass against the Compose PostgreSQL, including the NFR1 and NFR2 concurrency tests. `go test ./...` without the tag passes with no database running.
- The skeleton check works: `bin/up` on an empty database, then create a Waitlist, join, read the Position, summary read, and promote, all over HTTP on port 18080, with the refusals of FR2.2, FR2.3 and FR4.4 answered as FR5 says.
- Every FR sub-id and NFR traced in `unit-of-work-story-map.md` has a passing test or a named check.

### Confidence hypothesis

Shipping this Bolt proves that capacity and the one-email rule hold under concurrent joins on PostgreSQL with a row lock and a unique index, that a saved change is never answered as 503, and that the service starts on an empty, unseeded database. It leaves open the accepted risks R-03 (load cost of every Entry ever joined) and R-15 (connection pool exhaustion under a lock burst).

### Expected demo

`bin/up`; create a Waitlist of capacity 2; join twice with different emails and read both Positions; a third join is refused 409; a repeated email is refused 409; promote and see the next Position become 1; promote until the Waitlist is empty and see the refusal.
