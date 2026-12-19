# Units Generation Questions

The design already settles: one bounded context (`waitlist`), one component (`WaitlistManagement`), one aggregate (the Waitlist with its Entries), a single deployable Go service on PostgreSQL, and in-process messaging. By the rule that each aggregate has exactly one owning Unit, no split may put two Units on the Waitlist aggregate, so a split by use case (join in one Unit, promote in another) is not a candidate. The questions below cover only the two choices with more than one viable answer.

## Q1. [Architecture] How is the one component cut into Units?

All of FR1 to FR7 change or read the same aggregate. The answer decides how many Units Construction builds and which Unit owns the aggregate.

A. One Unit, `u1-waitlist-service` (kind `service`): the domain, application and infrastructure layers, the HTTP actions, the migrations, Wire wiring and the tests. Smallest plan; every requirement lands on one Unit, and the first Bolt is the whole walking skeleton.
B. Two Units cut along the layer boundary: `u1-waitlist-core` (kind `library`: domain and application, owns the Waitlist aggregate, tested with in-memory adapters) and `u2-waitlist-service` (kind `service`: PostgreSQL adapters, migrations, HTTP, Wire, `cmd/waitlist`; depends on `u1-waitlist-core`). The domain is built and approved before any adapter, at the cost of a first Unit that cannot run on its own.
X. Other (please specify)

[Answer]: A

**Mode:** chat

## Q2. [Packaging] Where do the Docker Compose files, `bin/up`, `bin/down`, `bin/exec` and the done-gate scripts belong?

The project rules require Docker Compose with `bin/up`, `bin/down` and `bin/exec`, and a gate of gofmt, vet, build, race tests, govulncheck and the Wire diff.

A. Inside the service Unit: the Unit that builds the service also builds its Compose file and scripts. One fewer Unit; packaging cannot be reviewed apart from the code.
B. A separate Unit, `u{n}-waitlist-packaging` (kind `packaging`), that depends on the service Unit: the Dockerfile, Compose file, `bin/` scripts and the gate script. Packaging is reviewed on its own and the service Unit stays pure Go; one more Unit and one more edge.
X. Other (please specify)

[Answer]: A

**Mode:** chat

## Consolidated Summary Confirmation

- Looks correct
- Request changes

[Answer]: Looks correct
