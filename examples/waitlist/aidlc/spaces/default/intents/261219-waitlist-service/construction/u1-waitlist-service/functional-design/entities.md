# Entities: u1-waitlist-service

Sources: `unit-of-work.md`, `requirements.md` (FR1 to FR7), `components.md` and `ddd-hex-context-map.md`. Terms follow the glossary: Waitlist, Entry, Position, Promotion.

```yaml
entities:
  - name: Waitlist
    description: A named queue with a fixed capacity for how many Entries may wait at once. It is the root of the one aggregate and holds its Entries.
    attributes:
      - name: id
        type: ULID
        required: true
        unique: true
        constraints: [set at creation by the caller, never changes]
      - name: name
        type: text
        required: true
        constraints: [stored trimmed, non-empty after trimming, at most 200 Unicode characters after trimming, never changes]
      - name: capacity
        type: whole number
        required: true
        min: 1
        max: 2147483647
        constraints: [never changes, stored as a 4-byte signed integer so a larger value is invalid input]
      - name: createdAt
        type: instant (UTC, microseconds)
        required: true
      - name: modifiedAt
        type: instant (UTC, microseconds)
        required: false
        defaults: absent until a join or a promotion changes the Waitlist's Entries; set to the time of that command
    constraints:
      - The number of Entries with status waiting never exceeds capacity.
      - Two Waitlists may share a name; identity tells them apart.
    relationships:
      - target: Entry
        cardinality: one Waitlist to zero or more Entries
        direction: Waitlist holds Entry
  - name: Entry
    description: One person's place on a Waitlist, identified within the Waitlist by a normalised email. It is waiting until a Promotion makes it promoted.
    attributes:
      - name: id
        type: ULID
        required: true
        unique: true
        constraints: [supplied by the command, never changes, breaks ties between equal join times]
      - name: waitlistId
        type: ULID
        required: true
        references: Waitlist.id
      - name: email
        type: text
        required: true
        constraints: [stored normalised: trimmed and lower-cased, exactly one @ with a non-empty part on each side, at most 254 characters after trimming, unique within one Waitlist whether waiting or promoted]
      - name: status
        type: enumeration
        required: true
        allowed: [waiting, promoted]
        defaults: waiting
      - name: joinedAt
        type: instant (UTC, microseconds)
        required: true
        constraints: [unique within one Waitlist, later than every join time the Waitlist already holds when set, never changes]
      - name: promotedAt
        type: instant (UTC, microseconds)
        required: false
        constraints: [present exactly when status is promoted]
      - name: createdAt
        type: instant (UTC, microseconds)
        required: true
      - name: modifiedAt
        type: instant (UTC, microseconds)
        required: false
        defaults: absent until the Entry is promoted
    constraints:
      - A promoted Entry stays on the Waitlist, keeps its email taken, and has no Position.
      - An Entry moves only from waiting to promoted; it never returns to waiting and is never removed.
    relationships:
      - target: Waitlist
        cardinality: each Entry belongs to exactly one Waitlist
        direction: Entry belongs to Waitlist, referenced by identity from outside the aggregate
```

## Summary

The model has two entities in one aggregate. `Waitlist` carries a name and a capacity that never change. `Entry` carries a normalised email, a status of waiting or promoted, and a join time that is unique within its Waitlist. There is no Position attribute: a Position is computed from the waiting Entries on every read (FR3.3). A Waitlist is neither deleted nor listed (A3), and an Entry is never removed except by Promotion, which keeps it as promoted.
