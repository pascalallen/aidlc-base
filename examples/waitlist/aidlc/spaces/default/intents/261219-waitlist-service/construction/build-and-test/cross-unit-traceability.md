# Cross-Unit Traceability

Inputs: the output of `aidlc engine sensor-traceability --stage build-and-test`, the `traceability.json` of `u1-waitlist-service` Code Generation, and the `code-summary.md` of that Unit.

## Verdict

**PASS.** The check reports `pass: true` and an empty `uncovered` list. This scope has one Unit, `u1-waitlist-service`, so every row below is built in that Unit; no ID was handed from one Unit to another, and the `handed_off` list is empty.

## Coverage

| ID | Owning Unit | Target file |
|---|---|---|
| FR1.1 | u1-waitlist-service | `internal/waitlist/application/command/create_waitlist.go` |
| FR1.2 | u1-waitlist-service | `internal/waitlist/domain/waitlist_name.go` |
| FR1.3 | u1-waitlist-service | `internal/waitlist/domain/capacity.go` |
| FR1.4 | u1-waitlist-service | `internal/waitlist/domain/waitlist.go` |
| FR1.5 | u1-waitlist-service | `internal/waitlist/application/command/create_waitlist_test.go` |
| FR2.1 | u1-waitlist-service | `internal/waitlist/application/command/join_waitlist.go` |
| FR2.2 | u1-waitlist-service | `internal/waitlist/domain/waitlist.go` |
| FR2.3 | u1-waitlist-service | `internal/waitlist/domain/waitlist.go` |
| FR2.4 | u1-waitlist-service | `internal/waitlist/domain/email.go` |
| FR2.5 | u1-waitlist-service | `internal/waitlist/domain/email.go` |
| FR2.6 | u1-waitlist-service | `internal/waitlist/application/command/join_waitlist.go` |
| FR2.7 | u1-waitlist-service | `internal/waitlist/application/command/join_waitlist_test.go` |
| FR3.1 | u1-waitlist-service | `internal/waitlist/infrastructure/http/read_position_action.go` |
| FR3.2 | u1-waitlist-service | `internal/waitlist/domain/waitlist.go` |
| FR3.3 | u1-waitlist-service | `internal/waitlist/infrastructure/database/postgres_waitlist_reader.go` |
| FR3.4 | u1-waitlist-service | `internal/waitlist/domain/waitlist.go` |
| FR3.5 | u1-waitlist-service | `internal/waitlist/application/query/read_position.go` |
| FR3.6 | u1-waitlist-service | `internal/waitlist/application/query/read_position.go` |
| FR3.7 | u1-waitlist-service | `internal/waitlist/application/query/read_position.go` |
| FR4.1 | u1-waitlist-service | `internal/waitlist/domain/waitlist.go` |
| FR4.2 | u1-waitlist-service | `internal/waitlist/infrastructure/http/promote_next_entry_action.go` |
| FR4.3 | u1-waitlist-service | `internal/waitlist/domain/waitlist.go` |
| FR4.4 | u1-waitlist-service | `internal/waitlist/application/command/promote_next_entry.go` |
| FR4.5 | u1-waitlist-service | `internal/waitlist/application/command/promote_next_entry.go` |
| FR4.6 | u1-waitlist-service | `internal/waitlist/application/command/promote_next_entry_test.go` |
| FR5.1 | u1-waitlist-service | `internal/waitlist/infrastructure/http/error_mapper.go` |
| FR5.2 | u1-waitlist-service | `internal/waitlist/infrastructure/http/error_mapper.go` |
| FR5.3 | u1-waitlist-service | `internal/waitlist/infrastructure/http/error_mapper.go` |
| FR5.4 | u1-waitlist-service | `internal/waitlist/infrastructure/http/error_mapper.go` |
| FR5.5 | u1-waitlist-service | `internal/waitlist/application/command/join_waitlist.go` |
| FR5.6 | u1-waitlist-service | `internal/waitlist/infrastructure/http/deadline.go` |
| FR6.1 | u1-waitlist-service | `internal/waitlist/application/command/join_waitlist.go` |
| FR7.1 | u1-waitlist-service | `internal/waitlist/application/query/read_waitlist_summary.go` |
| FR7.2 | u1-waitlist-service | `internal/waitlist/infrastructure/database/postgres_waitlist_reader.go` |
| FR7.3 | u1-waitlist-service | `internal/waitlist/application/query/read_waitlist_summary.go` |
| NFR1 | u1-waitlist-service | through NFR1.1, NFR1.2, NFR1.3 |
| NFR2 | u1-waitlist-service | through NFR2.1, NFR2.2 |
| NFR3 | u1-waitlist-service | through NFR3.1, NFR3.2 |
| NFR4 | u1-waitlist-service | through NFR4.1 to NFR4.5 |
| NFR5 | u1-waitlist-service | through NFR5.1 to NFR5.6 and NFR5.9 |
| NFR6 | u1-waitlist-service | `go.mod` |

## Uncovered elements

None.

## Notes

- FR6.1 is traced to the join handler, which dispatches `EntryJoined`; the other two events (`WaitlistCreated`, `EntryPromoted`) are dispatched by the create and promote handlers and tested in `create_waitlist_test.go` and `promote_next_entry_test.go`.
- The detailed rule rows (BR1.1 to BR7.3) and the NFR rows (NFR1.1 to NFR4.5, NFR5.1 to NFR5.9) are in the Unit's own `traceability.json`; the Target Verification Matrix in `build-and-test-summary.md` gives each NFR's test evidence.
