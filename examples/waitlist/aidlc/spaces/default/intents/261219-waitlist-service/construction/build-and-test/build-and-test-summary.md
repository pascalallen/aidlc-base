# Build and Test Summary

Inputs: `code-generation-plan.md`, `unit-test-instructions.md` and `code-summary.md` of `u1-waitlist-service`, and every artifact under its `nfr-requirements/` and `nfr-design/`. The build and every test ran in this stage; the evidence is in `test-results.md`.

## Build status and prerequisites

The build, vet, format, Wire drift, unit, integration and vulnerability checks all passed on the tree as it stands. Prerequisites: Go at `go.mod`'s version (1.26.12), Docker with Compose for the integration tests, host ports 15432 and 18080 free. `chmod +x bin/*` is still to be run once by the person; the scripts were written without the executable bit.

## Test type inventory

| Type | Generated | Where |
|---|---|---|
| Unit | yes, written by Code Generation (TDD) | `unit-test-instructions.md` |
| Integration | yes | `integration-test-instructions.md` |
| Performance | no: the person set no load target and no performance test (NFR Requirements Q1 C) | none |
| Security | no separate file (Standard strategy): the security checks of NFR5 run inside the unit and integration suites | none |

## Coverage expectations

No coverage floor is set for this scope or this Unit. `go test -race -cover` reports: domain 100.0%, application/command 97.7%, application/query 100.0%, infrastructure/clock 100.0%, infrastructure/config 100.0%, infrastructure/http 92.4%, infrastructure/messaging 96.7%, infrastructure/database 12.7% (73.9% with the `integration` tag). `cmd/waitlist`, `application/inmemory` and `infrastructure/container` show 0.0% of their own statements: the service process is exercised by the integration tests as a separate binary, which the coverage counter does not see, the in-memory adapters are test doubles, and the container holds generated wiring.

## Target Verification Matrix

| Target ID | Source | Expected | Actual | Evidence | Owning Stage | Verdict |
|---|---|---|---|---|---|---|
| NFR1.1 | `nfr-requirements/scalability-requirements.md` | N concurrent joins on capacity C accept exactly C, refuse the rest as full | exactly C accepted, no duplicate join time | `go test -race -tags integration ./...`, test "accepts exactly the capacity of concurrent joins with different emails and refuses the rest as full" | build-and-test | Met |
| NFR1.2 | same | N concurrent joins with one email accept one, refuse the rest as repeated, none 500 | one accepted, the rest 409, no 500 | test "accepts exactly one of many concurrent joins with the same email and refuses the rest as repeated" | build-and-test | Met |
| NFR1.3 | same | lock first, Entries read after, in a separate read | one repository method runs `FOR UPDATE`, then the Entry read; the capacity test fails if the order is swapped | `postgres_waitlist_repository.go` (`lockWaitlistSQL`); the NFR1.1 test; reviewer's reading of the same | build-and-test | Met |
| NFR2.1 | same | two concurrent promotions promote two Entries, or the second is refused as empty | both cases pass | tests "promotes two different entries when two promotions arrive together" and "refuses the second of two concurrent promotions on one entry as empty" | build-and-test | Met |
| NFR2.2 | same | join times unique on a Waitlist, also under concurrency | no duplicate; unique index on (waitlist, join time) refuses one | the NFR1.1 test; schema test "refuses a second entry with the same waitlist and join time"; domain test "keeps join times strictly increasing across many joins at one instant" | build-and-test | Met |
| NFR3.1 | `nfr-requirements/reliability-requirements.md` | write survives a restart; commit on a context the deadline cannot cancel; a held pool answers 503 after about 5 s | all three checks pass | tests "reads a waitlist and a join back after the service restarts against the same database" (added in this stage), "completes the commit when the request context is cancelled just before it", "answers a request that finds every pooled connection held with 503 after about 5 seconds" | build-and-test | Met |
| NFR3.2 | same | a failed commit changes nothing, answers 500, delivers no event | passes | test "answers a failed commit as a commit failure with no event delivered and nothing saved" | build-and-test | Met |
| NFR4.1 | same | starts on an empty database, migrates, serves | passes | test "starts against an empty database, applies its migrations and serves a create" | build-and-test | Met |
| NFR4.2 | same | retries 30 s then exits non-zero; starts when the database appears after 5 s | both pass | tests "exits non-zero after retrying for 30 seconds when the database stays unreachable" and "starts and serves when the database becomes reachable after 5 seconds" | build-and-test | Met |
| NFR4.3 | same | 503 when the database cannot be reached, recovery on its own; a commit failure stays 500 | passes | tests "answers 503 while the database is unreachable and recovers when it returns", "answers 503 for each class of failure to reach the database", "answers a failed commit as 500 before any 503 rule, even when the driver reported a connection failure" | build-and-test | Met |
| NFR4.4 | same | connect, migrate once, then listen; failed or dirty migration exits non-zero before any listener; a repeat start serves; two instances leave one schema | all pass | the four `TestStartup` tests of those names | build-and-test | Met |
| NFR4.5 | same | SIGTERM drains up to 10 s and exits 0; a committed command is answered; stop grace period at least 15 s | passes | tests "answers a join held at the commit with 201 when SIGTERM arrives and then exits 0" and "sets a stop grace period of at least 15 seconds in the compose file" | build-and-test | Met |
| NFR5.1 | `nfr-requirements/security-requirements.md` | no authentication middleware, no route checks an identity | five routes, none authenticated | tests "exposes exactly the five routes and no authentication middleware", "serves a request that carries no credential" | build-and-test | Met |
| NFR5.2 | same | every input judged at the boundary by the rules of `rules.md` | passes | `actions_test.go` (invalid names, capacities, emails, unreadable bodies, malformed identities) and the domain value-object tests | build-and-test | Met |
| NFR5.3 | same | SQL values are parameters, SQL punctuation stored unchanged | passes | test "stores and reads back an email holding SQL punctuation unchanged"; no string concatenation of request values in the repository or reader (reviewed) | build-and-test | Met |
| NFR5.4 | same | no storage detail in a reply | passes | tests "answers 500 with the fixed message and no storage detail for a failure the design does not name" and "answers 500 with the fixed message for an unnamed read failure" | build-and-test | Met |
| NFR5.5 | same | no credential in tracked files but Compose; `DATABASE_URL` named error | passes | tests "writes the local-development password in no Go file and no Dockerfile", "returns a named error when DATABASE_URL is unset", "exits non-zero with a named error when DATABASE_URL is unset" | build-and-test | Met |
| NFR5.6 | same | no email in any log; own logger and recovery; panic answered in JSend; violation logged by class | passes | tests "holds no query string, waitlist identity or email", "answers a panic with a JSend 500 and logs its type and the route without request data", "maps a unique violation on the email index to a repeated email and logs only the class and constraint" | build-and-test | Met |
| NFR5.7 | `nfr-requirements/observability-requirements.md` | one JSON line per request: method, route template, status, duration | passes | test "writes one JSON line per request with the method, route template, status and duration" | build-and-test | Met |
| NFR5.8 | same | an unnamed failure logged once with its detail, never replied | passes | test "logs an unnamed failure once with its detail and without request data" | build-and-test | Met |
| NFR5.9 | `security-requirements.md` | 1 MiB body, 200 and 201 character names counted in characters, 254 and 255 character emails, capacity 2147483647 accepted and 2147483648 refused | passes, including trailing data after the first JSON value (fixed after the code review) | tests "answers 422 for a valid body followed by 2 MiB of spaces and stores nothing", "accepts a name of 200 multi-byte characters and refuses 201", "accepts an email of 254 multi-byte characters and refuses 255", "accepts a capacity of 2147483647 and answers 422 and not 500 for 2147483648" | build-and-test | Met |
| NFR6.1 to NFR6.9 | `nfr-requirements/tech-stack-decisions.md` | the fixed stack: Go, Gin with JSend, PostgreSQL with `database/sql` and `lib/pq`, golang-migrate, Wire, in-process buses, ULID, testify with the `integration` tag, Compose on ports 18080 and 15432 | as built | `go.mod`, the packages of `code-summary.md`, `packaging_test.go` ("publishes the service on host port 18080 and PostgreSQL on host port 15432") | build-and-test | Met |
| NFR6.10 | same, and the approved verification command | gofmt empty, vet, build, `go test -race -cover`, govulncheck, Wire drift exit 0, tagged tests | every command exited 0 | `test-results.md` | build-and-test | Met |
| Performance | `performance-requirements.md` | none: no load target and no performance test | no row exists | the person's NFR Requirements Q1 C | build-and-test | N/A |
| Testing Contract, TDD | `code-generation-plan.md` | Red then Green then Refactor per layer, failing output recorded | Red and Green entries for every layer | `code-generation/red-green-log.md` | build-and-test | Met |
| Testing Contract, Standard strategy | same | 5 to 8 tests per component, unit tests plus integration tests for key boundaries | 239 named cases across 46 test functions; the domain aggregate has 27, each handler 5 to 9 | the test files counted in `test-results.md` | build-and-test | Met |
| Coverage floor | Testing Contract, scope `waitlist-factory-service` | no floor beyond the Standard strategy | none set, none lowered | `code-generation-plan.md` | build-and-test | N/A |
| CI before merge | Testing Contract | run the selected tests in CI before merge | the plan runs no CI Pipeline | `aidlc-state.md` lists no `ci-pipeline` stage | build-and-test | N/A |
| Dependency direction | ddd-hex rules | domain imports only itself, the standard library and `oklog/ulid/v2`; application imports no infrastructure | no infrastructure import under domain or application | search of both directories; the person's run of the layering sensor, 81 layered files, clean | build-and-test | Met |

## Readiness assessment

- **Build-ready:** yes. Every build and format command exits 0.
- **Test-ready:** yes. Unit tests run with no database; integration tests run against the Compose PostgreSQL.
- **Deployment-ready:** the service runs under Compose on host ports 18080 and 15432. There is no CI Pipeline, deployment pipeline or production environment in this plan.

## Known limitations and outstanding items

- `bin/up`, `bin/down` and `bin/exec` need `chmod +x bin/*` once.
- `go.mod` is on `go 1.26.12`, set to clear 14 findings in Go 1.26.5, `golang.org/x/net` and `quic-go`; any CI pinned to 1.26.5 needs the same version.
- A client that disconnects during a lock wait is answered and logged as a 500; the design names no reply for it. Accepted by the reviewer as a Minor finding and left alone.
- The conductor could not run the layering sensor's command in this session (it needs approval); the layering row above rests on a search of the imports and on the person's own run.
- The coverage counter does not see the service process the integration tests start, so `cmd/waitlist` shows 0.0%; its behaviour is covered by the twelve startup, shutdown and recovery tests.
- Accepted risks R-03 (the load cost of every Entry ever joined) and R-15 (pool exhaustion under a lock burst) stay open; no test measures them, since there is no performance target.
- Nothing browser-facing exists: there is no UI.
