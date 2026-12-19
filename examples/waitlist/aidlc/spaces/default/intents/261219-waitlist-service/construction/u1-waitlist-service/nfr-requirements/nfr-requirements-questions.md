# NFR Requirements Questions: u1-waitlist-service

The requirements, the Functional Design and your earlier decisions already fix these: the service runs as one instance (no multi-instance, no rate limiting); there is no authentication, authorisation or user accounts (NFR5, A2, A6); accepted writes survive a restart because they are stored in PostgreSQL (NFR3); the service starts on an empty database and applies its migrations (NFR4); capacity and the one-email rule hold under concurrent joins and promotions (NFR1, NFR2); every request has a 5 second deadline and a lock timeout is 503 (FR5.6); the connection pool holds at most 20 connections (BR5.7); the Gate of NFR6 decides done. The security requirements follow from those: validate every input at the boundary, keep storage detail out of replies, keep secrets in the environment, and keep emails out of logs because there is no authentication. Observability follows the same way: one structured log line per request, a health endpoint, and no extra tooling. Two numeric targets are still open.

## Q1. [Performance] What load and response time must the service meet?

A target is needed to size the pool, to write the performance test and to say when the Bolt is done. The load and the numbers are your call.

A. Small and internal: up to 50 requests per second in total and Waitlists of up to 1,000 Entries, with a 95th percentile response time under 200 ms for every action on a developer machine against the Compose PostgreSQL. Matches R-03 (the load cost of every Entry joined) staying an accepted risk.
B. Larger: up to 500 requests per second and Waitlists of up to 100,000 Entries, with a 95th percentile under 100 ms. This forces a design that does not load every Entry on each command, which reopens R-03 and the one-aggregate choice of ADR-002.
C. No target: the service only has to work, with no measured response time. A performance test is not written.
X. Other (please specify)

[Answer]: C. No load target and no performance test; this is a small demo service.

**Mode:** chat

## Q2. [Reliability] What availability does the service promise, and what must it do when PostgreSQL is not there?

The service is one instance, so it is as available as that instance and its database.

A. Best effort: no availability target; if PostgreSQL is unreachable at startup the service retries the connection for 30 seconds and then exits with an error; while it runs, a request that cannot reach the database is answered 503; the health endpoint reports unhealthy until the database answers.
B. A stated target of 99.5% over a 30 day window for a single instance, with the same startup, 503 and health behaviour as A, and an alert threshold below it. Needs a monitor outside this project to measure it.
C. Fail fast: if PostgreSQL is unreachable at startup the service exits at once with an error, and Compose restarts it. A request that cannot reach the database is answered 503.
X. Other (please specify)

[Answer]: A, without a health endpoint: retry the database for 30 seconds at startup, then exit; a request that cannot reach the database is 503. Keep the one log line per request and add no other observability.

**Mode:** chat

## Consolidated Summary Confirmation

- Looks correct
- Request changes

[Answer]: Looks correct
