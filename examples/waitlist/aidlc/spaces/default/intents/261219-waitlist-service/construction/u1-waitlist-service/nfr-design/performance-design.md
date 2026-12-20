# Performance Design: u1-waitlist-service

Inputs: the `nfr-requirements` of this Unit (`performance-requirements.md`, `scalability-requirements.md`) and the `functional-spec`. The person set no load target and no performance test (NFR Requirements Q1 C), so this design names no performance pattern and adds no cache, index tuning or read replica.

## Decisions that bound cost

| Concern | Design | Requirement |
|---|---|---|
| Entries read per command | A command loads the Waitlist row and all of its Entries in two reads inside one transaction. No pagination and no cache; the cost grows with the Waitlist's history, which the person accepted as R-03. | NFR1.3 |
| Position and summary reads | Computed from the waiting Entries on every read, never stored (project rule). The read uses the query port, one `SELECT` per read, with no lock. | NFR1.3 |
| Connection use | One `*sql.DB` pool capped at 20 open connections (`SetMaxOpenConns(20)`); a request holds one connection for its transaction only. | NFR1.1, NFR3.1 |
| Index | One unique index on (waitlist_id, normalised email) as the repeated-email backstop; it also serves the Position lookup by email. No other index is added. | NFR1.2 |

## Not designed

No latency budget, throughput target, benchmark, cache, batching or read-side projection. A later change adds them with a new requirement, not by editing this file.
