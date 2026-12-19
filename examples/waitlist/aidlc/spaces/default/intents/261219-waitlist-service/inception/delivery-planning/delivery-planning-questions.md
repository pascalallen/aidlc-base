# Delivery Planning Questions

A Bolt is one build pass over a piece of the work, ending in something that runs. Units Generation produced one Unit, `u1-waitlist-service`, with no dependency edge, so the plan has one Bolt that bundles that Unit. It is also the walking skeleton (the smallest working end-to-end slice), because it runs against an empty database and serves every route. The strategic questions that would otherwise be asked are settled by that:

- What to build first, scoring with WSJF, how big a Bolt is, and whether Bolts run at the same time: one Bolt, so there is nothing to order, score or run in parallel.
- Outside holdups: the only external thing is PostgreSQL, run by Docker Compose on host port 15432 (decided at Units Generation). No other team, API or approval is involved.
- Mob: the work is built by the developer agent (AI) alone, because Team Formation did not run in this scope.

The two questions below are the ones with more than one viable answer.

## Q1. [Risk] Which risk should the Bolt tackle first, inside its own build order?

The Bolt builds the domain layer first, then the application layer, then infrastructure. Inside the infrastructure step there is a choice of what to prove before the rest. R-03 (the load cost of every Entry ever joined) and R-15 (connection pool exhaustion under a lock burst) are already accepted as open risks.

A. The concurrency rules first: the row lock, the unique index on Waitlist and normalised email, and the concurrent tests of NFR1 and NFR2, before the buses, HTTP actions and packaging. The hardest requirement is proven before the rest is built on it.
B. Startup first: migrations applied to an empty database and the service serving, before the concurrency tests. The thin end-to-end path is proven early and the concurrency tests come last.
C. No preference: follow the natural order of the Unit's implementation notes (domain, application, infrastructure, HTTP, packaging).
X. Other (please specify)

[Answer]: C, with a note: follow the Unit's order, domain and application first with in-memory adapters, as the base rules say; the row lock, unique index and concurrency tests come first among the adapters.

**Mode:** chat

## Q2. [Quality] What must be true for the Bolt to count as done?

The project rules put each test that needs PostgreSQL behind an integration build tag, so `go test ./...` passes with no database running. The Gate of the project rules lists gofmt, vet, build, `go test -race -cover`, govulncheck and the Wire diff, and none of them runs the tagged tests.

A. Done includes the tagged integration tests passing against the Compose PostgreSQL, besides the Gate and the walking skeleton check (start with `bin/up` on an empty database, create a Waitlist, join, read the Position, promote). The concurrency tests of NFR1 and NFR2 are among the tagged tests, so they are proven before the Bolt closes. Needs Docker on this machine.
B. Done is the Gate plus the walking skeleton check; the tagged integration tests are written but run in a later check. A machine without Docker can close the Bolt, but NFR1 and NFR2 are not proven when it closes.
X. Other (please specify)

[Answer]: A

**Mode:** chat

## Consolidated Summary Confirmation

- Looks correct
- Request changes

[Answer]: Looks correct
