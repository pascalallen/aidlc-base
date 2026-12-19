# Risk and Sequencing Rationale: Waitlist Service

A Bolt is one build pass over a piece of the work, ending in something that runs. A walking skeleton is the smallest working end-to-end slice through every integration point.

## Sequence

There is one Bolt, so the order of Bolts needs no heuristic: no scoring model (WSJF, which ranks work by value and urgency over size) was applied, and the topological order of `unit-of-work-dependency.md` (one Unit, no edge) is the only order. The Bolt is also the walking skeleton, because it is the whole product and runs end to end. No deviation from topological order exists to justify.

The one choice was the order inside the Bolt (Q1). The person chose to follow the Unit's order: domain and application first, on in-memory adapters, as the base rules require; then the adapters, with the row lock, the unique index and the concurrency tests first among them. That puts the hardest requirement (NFR1 and NFR2) ahead of the buses, HTTP and packaging, without breaking the base rule that the domain is built before any port or adapter.

## Risks

| ID | Risk | Likelihood | Impact | Mitigation |
|---|---|---|---|---|
| R-03 | Every Entry ever joined is loaded for each command, so cost grows with the Waitlist's history | Medium | Low | Accepted by the person; the capacity bound keeps waiting Entries small, and a different aggregate shape is a later ADR |
| R-15 | A burst of commands on one Waitlist holds connections while they wait for the row lock, and the pool runs out | Medium | Medium | Accepted by the person; the pool size is set in Functional Design, and the 5 second deadline bounds the lock wait |
| R-A | Concurrency tests that need PostgreSQL cannot run on a machine without Docker | Low | High | The Bolt's Definition of Done requires them against the Compose database (Q2 A); the verification command states what it does not run |
| R-B | The unique index and the domain check disagree, so a repeated email is answered 500 instead of 409 | Low | Medium | The domain check runs first and the index is a backstop (ADR-005); a concurrent same-email test (NFR1) covers it |

## Validation against the DAG

The plan puts the one Unit in the one Bolt, which respects the empty edge set. The architect's check: no Bolt depends on an unbuilt Unit, and the Unit's aggregate has one owner.
