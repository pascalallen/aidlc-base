# NFR Design Questions: u1-waitlist-service

No design question is open. The requirements, the Functional Design and your earlier decisions fix every choice this stage makes:

- One instance, no cache, no circuit breaker, no rate limiting and no health endpoint (NFR Requirements Q1 C, Q2 A).
- The Waitlist row lock with the Entries read after it, the unique index as a backstop, and the `Clock` read after the lock (NFR1, NFR2; ADR-006, ADR-007).
- One transaction per command, begun and committed by an infrastructure decorator on a context the request deadline cannot cancel, with events delivered after the commit (NFR3; the Decided rule of Domain Design).
- A pool of 20 connections, a 30 second startup retry, migrations before the listener, and a 10 second drain on shutdown (NFR4, BR5.7).
- Boundary validation in the value objects, a 1 MiB body, parameterised SQL, our own request log and recovery in place of Gin's, and no email in any log (NFR5).

The design records seven decisions as ADR-008 to ADR-014 in the design files. Please check them in the summary below.

## Consolidated Summary Confirmation

- Looks correct
- Request changes

[Answer]: Looks correct
