# Scalability Requirements: u1-waitlist-service

Inputs: the `functional-spec` and `rules` of this Unit and the `requirements` NFR1 and NFR2. The person set no load target (Q1 C), so this file states concurrency correctness and the single-instance limit, not growth numbers.

| ID | Requirement | Pass or fail check |
|---|---|---|
| NFR1.1 | When N joins with different emails arrive at the same time on a Waitlist of capacity C, exactly C are accepted and the rest are refused as a full Waitlist. | An integration test with N greater than C, tagged `integration`, against PostgreSQL. |
| NFR1.2 | When N joins with one email arrive at the same time on a Waitlist with free capacity, exactly one is accepted and the rest are refused as a repeated email, and none is answered 500. | An integration test, tagged `integration`, that counts the accepted joins and every refusal status. |
| NFR1.3 | A command takes the Waitlist's row lock first and reads the Waitlist's Entries only after the lock is held, in a separate read inside the same transaction, so a command that waited for the lock sees every Entry an earlier command committed. | The adapter is reviewed for the order, and the tests of NFR1.1 and NFR1.2 fail when the order is swapped. |
| NFR2.1 | When two promotions arrive at the same time on one Waitlist, they promote two different Entries, or the second is refused as an empty Waitlist when none is left. | An integration test, tagged `integration`, with two Entries and with one. |
| NFR2.2 | The join time of every Entry on one Waitlist is unique, also under concurrent joins (INV7, BR2.8). | The concurrent-join test of NFR1.1 reads the join times of the accepted Entries back and finds no duplicate. |

## Scaling stance

- The service runs as one instance. Multi-instance deployment is out of scope; the in-process buses and the dispatcher deliver events after commit inside that instance.
- Concurrency inside the instance is bounded by at most 20 open database connections (BR5.7) and by the row lock, which serialises commands on one Waitlist and lets commands on different Waitlists run side by side.
- No capacity, growth or autoscaling target is set (Q1 C). A Waitlist's cost grows with its history; the person accepted R-03.
