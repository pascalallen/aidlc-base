# Component Catalogue: Waitlist Service

Built from `inception/requirements-analysis/requirements.md` (FR1 to FR7, NFR1 to NFR6) and the answers in `domain-design-questions.md`. The one bounded context is `waitlist`; see `ddd-hex-context-map.md`.

```yaml
components:
  - name: WaitlistManagement
    summary: Owns Waitlists and their Entries, and decides who may join, in what order, and who is promoted.
    behaviour: >
      Creates a Waitlist from a non-empty trimmed name and a whole capacity of at least 1, both fixed afterwards.
      Joins an email to a Waitlist after normalising it (trim, case-insensitive) and checking its shape; refuses
      a repeated email (promoted Entries count) and refuses when the waiting Entries equal the capacity.
      Promotes the earliest waiting Entry and refuses when none waits. A refused command changes nothing.
      Computes a Position and a waiting count from the waiting Entries on every read and never stores them.
      Raises WaitlistCreated, EntryJoined and EntryPromoted; the handler passes each to the event dispatcher
      after saving, and the dispatcher delivers it only after the command's transaction commits.
      A command returns only success or a typed failure; a successful promotion replies with no data, and a
      successful join replies with the identity of the new Entry that the caller supplied.
    responsibilities:
      - Creating its database schema by running its migrations at startup, on an empty database (NFR4)
      - Answering every caller without authentication (NFR5)
      - Waitlist identity, name and capacity
      - Entry identity, normalised email, status and join time
      - The capacity rule, the one-email-per-Waitlist rule and the head-promotion rule
      - The order in which refusals are decided (invalid input, unknown Waitlist, repeated email, full Waitlist)
      - Reading an Entry's Position and a Waitlist's summary
    depends_on: []
    dependents: []
    external_dependencies:
      - name: PostgreSQL
        kind: database
        purpose: Stores Waitlists and Entries; serialises commands on one Waitlist by locking its row
    entities:
      - name: Waitlist
        identifier: id
        attributes: [id, name, capacity, createdAt, modifiedAt]
      - name: Entry
        identifier: id
        attributes: [id, waitlistId, email, status, joinedAt, promotedAt, createdAt, modifiedAt]
```

## Component Diagram

```mermaid
graph TD
  Caller["HTTP caller (operator or person)"] -->|"commands and queries"| WM["WaitlistManagement"]
  WM -->|"stores and locks"| DB[("PostgreSQL")]
```

<!-- Text fallback: callers send commands and queries to WaitlistManagement, the only component, which stores its data in PostgreSQL. -->

## Component Summary

| Component | Purpose | Depends On | Dependents | Entities Owned |
|---|---|---|---|---|
| WaitlistManagement | Owns Waitlists and Entries and the rules for joining, ordering and promoting | none | none | Waitlist, Entry |

## Entity Ownership

| Entity | Owning Component | Identifier | Attributes | References |
|---|---|---|---|---|
| Waitlist | WaitlistManagement | id | id, name, capacity, createdAt, modifiedAt | none |
| Entry | WaitlistManagement | id | id, waitlistId, email, status, joinedAt, promotedAt, createdAt, modifiedAt | the Waitlist that holds it, by identity, inside the same aggregate |

## External Dependencies

| Component | Dependency | Kind | Purpose |
|---|---|---|---|
| WaitlistManagement | PostgreSQL | database | Stores Waitlists and Entries; locks a Waitlist row for the length of a command |

## Rationale

| Component | Why it is one building block |
|---|---|
| WaitlistManagement | One lifecycle (a Waitlist is created, fills, drains), one concern (the queue rules), one owner of the data, and one rate of change. Capacity, uniqueness and head order are decided together on the same Entries, so splitting them would put one transaction across two components. |

Alternatives Rejected: a separate component for Entries (every Entry rule needs the Waitlist's capacity and its other Entries, so the two would always change together); a separate read-side component for Position and summary (one query port inside the component is enough for two reads, see ADR-004).

Requirements covered: every FR and NFR of `requirements.md` is mapped in `traceability.json` to a component or entity. NFR1 and NFR2 are realised by the aggregate, the row lock and the transaction (ADR-002, ADR-003, ADR-005, ADR-007); NFR3 by PostgreSQL; NFR4 by the migrations the infrastructure layer of WaitlistManagement runs at startup; NFR5 by having no authentication in the component; NFR6 is the Gate every layer of the component must pass in Code Generation and Build and Test. Aggregate shape, locking, the read side, the promotion reply and the transaction are recorded in `decisions.md`.
