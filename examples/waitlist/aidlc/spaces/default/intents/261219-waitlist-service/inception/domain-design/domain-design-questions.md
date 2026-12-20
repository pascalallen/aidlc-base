# Domain Design Questions

The requirements and the project rules already settle: one bounded context (`waitlist`), the vocabulary of the glossary (Waitlist, Entry, Position, Promotion), the three commands (create a waitlist, join a waitlist, promote the next entry), the queries (an entry's position, a waitlist's summary), the three events, ULID identities supplied by the caller of a command, and the position computed on every read. The questions below cover only the two design choices that have more than one viable answer.

## Q1. [Architecture] Which entity is the aggregate root: the Waitlist alone, or the Waitlist and each Entry separately?

Three rules must hold after every change: waiting Entries never exceed the capacity (FR2.2), an email is held once per Waitlist (FR2.3), and a promotion takes the head Entry (FR4.1). The answer decides where those rules live and what one command may change.

A. One aggregate: the Waitlist is the root and holds its Entries. Joining and promoting are methods of the Waitlist, so the domain checks capacity, the repeated email and the head itself. A command loads the Waitlist with its Entries, calls the method and saves it. Simple and every rule is testable without a store; the cost is loading every Entry of a Waitlist for each join, which grows with capacity.
B. Two aggregates: Waitlist (name, capacity) and Entry (email, status, join time), each with its own repository. The repeated-email rule and the capacity rule are enforced by the store (a unique index and a counted insert) and reported as typed failures. Scales with the number of Entries; the cost is that two core rules sit in the store, outside the domain's tests.
X. Other (please specify)

[Answer]: A

**Mode:** chat

## Q2. [Architecture] How are two simultaneous requests on one Waitlist kept from breaking the rules (NFR1, NFR2)?

Many joins can arrive at once for the last free slot, and two promotions can arrive at once for the same head Entry. The answer decides how the store serialises them.

A. Lock the Waitlist row for the duration of the command's transaction, so commands on one Waitlist run one after the other. Needs no retry; a command waits for the one in front of it.
B. Keep a version number on the Waitlist; a save fails when the version moved, and the command reports a conflict. Needs no lock; the caller must retry, and the conflict needs an HTTP reply that the requirements do not define.
X. Other (please specify)

[Answer]: A

**Mode:** chat

## Consolidated Summary Confirmation

- Looks correct
- Request changes

[Answer]: Looks correct
