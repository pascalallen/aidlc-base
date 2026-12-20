# Domain Model

## Bounded Context

Context `waitlist`, owned whole by `u1-waitlist-service`. The component is `WaitlistManagement`. Terms follow the context map: Waitlist, Entry, Position, Promotion, Capacity, Normalised email, Waiting count.

## Aggregates

Aggregate `Waitlist`, root `Waitlist`, holding its `Entry` entities; other aggregates (none exist) would be referenced by identity.

| Invariant | Sentence a test can check | Rule |
|---|---|---|
| INV1 | The number of waiting Entries of a Waitlist never exceeds its capacity. | BR2.2 |
| INV2 | A Waitlist holds at most one Entry per normalised email, whether waiting or promoted. | BR2.3, BR2.4 |
| INV3 | A Waitlist's name is non-empty after trimming, its capacity is a whole number from 1 to 2147483647, and neither changes after creation. | BR1.1, BR1.2, BR1.3 |
| INV4 | A promotion changes exactly one Entry, the waiting Entry with the earliest join time (ties by Entry identity), and refuses when no Entry waits. | BR4.1, BR4.4 |
| INV5 | A refused join or promotion leaves every Entry and the Waitlist unchanged. | BR2.7, BR4.6 |
| INV6 | The Position of a waiting Entry equals one plus the number of waiting Entries with an earlier join time, ties by Entry identity, and a promoted Entry has no Position. | BR3.2, BR3.4, BR3.5 |
| INV7 | A new Entry's join time is later than every join time the Waitlist already holds. | BR2.8 |

## Value Objects

All are immutable, validated when created and compared by value.

- `WaitlistName`: text, stored trimmed, non-empty after trimming, at most 200 Unicode characters after trimming (BR1.1).
- `Capacity`: a whole number of at least 1 and at most 2147483647 (BR1.2).
- `Email`: normalised (trimmed, lower-cased), exactly one @ with a non-empty part on each side, at most 254 Unicode characters after trimming; equal when the normalised forms are equal (BR2.4, BR2.5).
- `Position`: a whole number of at least 1, produced by a query and never stored (BR3.2, BR3.3).

## Commands

| Command | Inputs | Aggregate changed | Invariants checked | Event raised | Typed failures |
|---|---|---|---|---|---|
| CreateWaitlist | Waitlist identity, name, capacity | Waitlist (new) | INV3 | WaitlistCreated | invalid input |
| JoinWaitlist | Waitlist identity as raw text, Entry identity, email as raw text | Waitlist | INV1, INV2, INV5, INV7 | EntryJoined | invalid input, unknown Waitlist, repeated email, full Waitlist |
| PromoteNextEntry | Waitlist identity as raw text | Waitlist | INV4, INV5 | EntryPromoted | unknown Waitlist, empty Waitlist |

Each command has one handler that loads, calls the domain, persists and hands the event to the dispatcher; the time comes from the `Clock` port after the Waitlist is locked, and the command returns only success or a typed failure.

## Queries

| Query | Inputs | Returns | Port |
|---|---|---|---|
| ReadPosition | Waitlist identity as raw text, email as raw text | the Position of the waiting Entry | `WaitlistReader` |
| ReadWaitlistSummary | Waitlist identity as raw text | identity, name, capacity, waiting count | `WaitlistReader` |

A query changes nothing. `ReadPosition` validates the email before it looks the Waitlist up (BR3.7).

## Domain Events

| Event | Raised by | Payload | Reacts |
|---|---|---|---|
| WaitlistCreated | Waitlist (Create) | Waitlist identity, name, capacity, time | no listener in this scope |
| EntryJoined | Waitlist (Join) | Waitlist identity, Entry identity, normalised email, join time | no listener in this scope |
| EntryPromoted | Waitlist (PromoteNext) | Waitlist identity, Entry identity, normalised email, promotion time | no listener in this scope |

Each is delivered by the dispatcher adapter after the transaction commits, and dropped on rollback (BR6.1).

## Repositories

`WaitlistRepository`, one for the root, declared in the domain layer:

- find a Waitlist with its Entries by identity: it takes the Waitlist's row lock inside the command's transaction first and reads the Entries only after the lock is held, in a separate read; returns nothing when none exists;
- save a Waitlist with its new or changed Entries.

The `WaitlistReader` query port is declared in the application layer and answers Positions and summaries without loading the aggregate.
