# Performance Requirements: u1-waitlist-service

Inputs: the `functional-spec` and `rules` of this Unit and the `requirements` NFR1 to NFR6.

## Decision

This is a small demo service, and the person set no load target and no response time target (question Q1, answer C). No inception NFR states a performance number, so this file carries no detailed requirement row, and no performance test is written or run.

## What bounds the cost anyway

These come from the design and are not performance targets:

- Every request has a deadline of 5 seconds (FR5.6, BR5.6). A request that cannot finish inside it changes nothing and is answered 503.
- The service holds at most 20 open database connections (BR5.7), so a burst waits for a connection instead of overloading PostgreSQL.
- A Position and a summary are computed on every read from the waiting Entries and never stored (FR3.3, FR7.2).
- Each command loads the Waitlist with every Entry it ever held. The cost of that load grows with the Waitlist's history; the person accepted it as open risk R-03.

## Not specified

Throughput, latency percentiles, memory and CPU limits, and a benchmark are not specified. If a target is wanted later, it is a new requirement and reopens R-03.
