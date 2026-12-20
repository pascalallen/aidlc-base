# Context Map

## Bounded Contexts

| Context | Purpose | Components |
|---|---|---|
| waitlist | Holds named, capacity-limited queues of people and promotes the head of a queue | WaitlistManagement |

There is one context: the request names one product with one vocabulary, and no word changes meaning inside it (requirements.md, Intent Analysis).

## Context Relationships

None. The service has no other context and calls no other service. People and the operator reach it over HTTP as plain callers; no model of theirs crosses the boundary, because there are no accounts (NFR5).

## Ubiquitous Language

Context `waitlist`:

| Term | Meaning in this context |
|---|---|
| Waitlist | A named queue with a capacity for how many Entries may wait; name and capacity never change after creation |
| Entry | One person's place on a Waitlist, identified by a normalised email unique per Waitlist, with a status of waiting or promoted |
| Position | An Entry's 1-based rank among the waiting Entries of its Waitlist by join time, ties broken by Entry identity; computed on every read, never stored |
| Promotion | Moving the head Entry from waiting to promoted; a promoted Entry leaves the queue, frees a slot and keeps its email taken |
| Capacity | The most Entries that may wait on a Waitlist at once; promoted Entries do not count |
| Normalised email | An email trimmed of surrounding whitespace and compared ignoring letter case |
| Waiting count | The number of waiting Entries of a Waitlist, counted on every read |

Terms to avoid: list, queue, event (for Waitlist); signup, subscriber, user (for Entry); rank, index, number (for Position); invite, approve, release (for Promotion).

## Aggregates

Context `waitlist`:

| Aggregate | Root | Holds | Invariants it protects |
|---|---|---|---|
| Waitlist | Waitlist | its Entries | see below |

Invariants (each is a sentence a test can check):

- INV1: The number of waiting Entries of a Waitlist never exceeds its capacity. (FR2.2, NFR1)
- INV2: A Waitlist holds at most one Entry per normalised email, whether the Entry is waiting or promoted. (FR2.3, FR2.4, NFR1)
- INV3: A Waitlist's name is non-empty after trimming and its capacity is a whole number of at least 1, and neither changes after creation. (FR1.2, FR1.3, FR1.4)
- INV4: A promotion changes the status of exactly one Entry, the waiting Entry with the earliest join time (ties by Entry identity), and refuses when no Entry waits. (FR4.1, FR4.4, NFR2)
- INV5: A refused join or promotion leaves every Entry and the Waitlist unchanged. (FR2.7, FR4.6)
- INV6: The Position of a waiting Entry equals one plus the number of waiting Entries with an earlier join time, ties by Entry identity, and a promoted Entry has no Position. (FR3.2, FR3.4, FR3.5)

- INV7: A new Entry's join time is later than every join time the Waitlist already holds, so join times on one Waitlist are unique and a new Entry never sorts ahead of, or level with, an existing one. (FR3.4, FR4.3, ADR-003)

Value objects (immutable, validated when created, compared by value): WaitlistName (non-empty, at most 200 characters), Capacity (a whole number of at least 1) and Email (normalised, with a shape check, at most 254 characters). Lengths are measured after trimming.

Methods of the root, with the time and identities passed in (the domain reads no clock). A command handler reads the time from the `Clock` port only after the Waitlist is loaded under its lock, and the Entry identity comes from the command:

```
Waitlist.Create(id, name, capacity, now) -> Waitlist and WaitlistCreated | invalid input
Waitlist.Join(entryId, email, now) -> EntryJoined | repeated email | full Waitlist
Waitlist.PromoteNext(now) -> EntryPromoted | empty Waitlist
```

`Join` sets the Entry's join time to `now` when `now` is later than the latest join time the Waitlist holds, and otherwise to that latest join time plus one microsecond (INV7). All three methods return the event they raise. The handler passes it to the event dispatcher port after saving; the infrastructure adapter delivers it after the command's transaction commits and drops it on rollback (ADR-007). Times reach the domain as UTC truncated to microseconds.

Repository: `WaitlistRepository`, one per root, declared in the domain layer. It loads a Waitlist with its Entries by identity (locking the row inside the command's transaction), saves new or changed Entries and the root, and returns `nil, nil` when nothing is found.

Query port (application layer): `WaitlistReader`, answering an Entry's Position and a Waitlist's summary (identity, name, capacity, waiting count) without loading the aggregate. The Position query validates the email through the Email value object first (422), then looks the Waitlist up; a Waitlist identity that is not a valid ULID is answered as an unknown Waitlist (404) on every action, the Position read, the summary, the join and the promotion alike, and a join builds its Email before it loads the Waitlist (ADR-004).

Other application-layer ports: `Clock` (the current time, UTC to the microsecond) and the event dispatcher. The command's transaction is opened and committed in infrastructure around the handler and appears in no application signature (ADR-007).

Replies: a command returns only success or a typed failure, and each HTTP action builds one command or query. A successful promotion replies with a JSend success and no data. A successful join replies with a JSend success carrying the new Entry's identity, which the action supplied in the command, and no Position; the person reads the Position with the Position query (ADR-006).
