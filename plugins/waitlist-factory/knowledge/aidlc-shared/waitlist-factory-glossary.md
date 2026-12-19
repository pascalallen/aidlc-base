# Waitlist vocabulary (waitlist-factory)

The ubiquitous language of the waitlist context. Use these terms in requirements, stories and the domain model.

| Term | Meaning | Avoid |
|---|---|---|
| Waitlist | A named queue with a capacity for how many Entries may wait | list, queue, event |
| Entry | One person's place on a Waitlist, identified by an email unique per Waitlist, with a status of waiting or promoted | signup, subscriber, user |
| Position | An Entry's 1-based rank among the waiting Entries of its Waitlist, by join time; computed on every read, never stored | rank, index, number |
| Promotion | Moving the head Entry from waiting to promoted; a promoted Entry leaves the queue | invite, approve, release |

## Commands, queries, events

- Commands: create a waitlist, join a waitlist, promote the next entry.
- Queries: an entry's position, a waitlist's summary.
- Events: `WaitlistCreated`, `EntryJoined`, `EntryPromoted`.

## Rules

- Joining a full Waitlist is refused.
- Joining twice with the same email is refused.
- Promoting an empty Waitlist is refused.
- Positions are recomputed, never stored.
