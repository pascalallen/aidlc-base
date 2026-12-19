# External Dependency Map: Waitlist Service

A Bolt is one build pass over a piece of the work, ending in something that runs. The one Bolt is `Bolt 1: waitlist-service`.

| Dependency | Owner | Lead time | Bolt it blocks | If it slips |
|---|---|---|---|---|
| PostgreSQL, run by Docker Compose on host port 15432 | This project (a container the Compose file starts) | None; started by `bin/up` | Bolt 1, from the infrastructure step on | The domain and application layers and their in-memory tests still build and pass; the tagged integration tests wait for a machine with Docker |
| Docker and Docker Compose on the build machine | The person's machine | None, once installed | Bolt 1, for the tagged tests and the skeleton check | Report the gap in the verification command question; do not close the Bolt on the untagged tests alone |

No other API, data window, approval or team hand-off exists. The service has no authentication and calls no other service.
