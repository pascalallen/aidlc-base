# Functional Spec: u1-waitlist-service

This is the behaviour of the one Unit, `u1-waitlist-service`. It draws on the `unit-of-work` definition, the `unit-of-work-story-map` (no `stories.md` was produced, so rows are keyed by requirement), the `requirements` (FR1 to FR7) and the `components` catalogue (`WaitlistManagement`). `entities.md` is the source of truth for data and `rules.md` for decisions; this file is the source of truth for the ordered workflows and the Entry state machine.

## Actions

Each action builds one command or one query and maps the result to a JSend reply. A Waitlist identity that is not a valid ULID is an unknown Waitlist (404) on every action except create. The join command, the promote command and both queries carry the identity as the raw text of the request, and the handler or query judges it, so that a malformed identity never outranks invalid input: the action checks nothing about the identity.

| Action | Route | Builds | Success reply |
|---|---|---|---|
| Create a Waitlist | `POST /waitlists` with a JSON body of name and capacity | create command | 201 success with identity, name, capacity |
| Join a Waitlist | `POST /waitlists/{waitlistId}/entries` with a JSON body of email | join command, with a new Entry identity supplied by the action | 201 success with the new Entry's identity, no Position |
| Read a Position | `GET /waitlists/{waitlistId}/position?email=<email>` | Position query | 200 success with the Position |
| Promote the next Entry | `POST /waitlists/{waitlistId}/promotions` with no body | promote command | 200 success with no data |
| Read a Waitlist summary | `GET /waitlists/{waitlistId}` | summary query | 200 success with identity, name, capacity, waiting count |

The Waitlist identity of a create is supplied by the action in the command, so the reply names it. A refusal replies with a JSend fail and the status of BR5.2 to BR5.4; a lock timeout replies with a JSend error and 503 (BR5.6).

## Workflows

### W1. Create a Waitlist

1. The action reads name and capacity from the body; a body that cannot be read is invalid input (422).
2. The action generates the Waitlist identity and sends the create command.
3. The handler builds the name and capacity value objects; a failure is invalid input (422, BR1.1, BR1.2) and nothing is saved.
4. The handler asks the clock for now and calls `Waitlist.Create`.
5. The handler saves the Waitlist; the transaction commits.
6. The dispatcher delivers `WaitlistCreated` after the commit.
7. The action replies 201 with identity, name and capacity.

### W2. Join a Waitlist

1. The action reads the email from the body, generates the new Entry identity and sends the join command with the Waitlist identity.
2. The handler builds the Email value object first; a failure is invalid input (422, BR2.5) and the Waitlist is not loaded (BR5.5), even when the Waitlist identity is also malformed.
3. The handler reads the Waitlist identity from the raw text; text that is not a valid ULID is not found (404, BR5.3). It then takes the row lock on the Waitlist and, only after the lock is held, reads the Waitlist's Entries in a separate read inside the same transaction, so a join that waited for the lock sees every Entry the earlier command committed. No Waitlist found is not found (404, BR2.6).
4. The handler asks the clock for now, only after the lock is held and the Entries are read.
5. The handler calls `Waitlist.Join`: a repeated email is refused first (409, BR2.3), then a full Waitlist (409, BR2.2); a refusal changes nothing (BR2.7).
6. On acceptance the Entry is added with its join time per BR2.8; the handler saves the Waitlist.
7. The transaction commits on a context without the request deadline; the dispatcher delivers `EntryJoined`.
8. The action replies 201 with the Entry identity and no Position.

### W3. Read a Position

1. The action reads the Waitlist identity and the email query parameter.
2. The query validates the email first (422, BR3.7, BR2.5), even when the Waitlist identity is also malformed; then it reads the identity from the raw text (not a valid ULID is 404) and looks the Waitlist up (404, BR3.6).
3. The query reads through the `WaitlistReader` port and counts the waiting Entries that sort before the Entry with that normalised email (BR3.2, BR3.4).
4. No waiting Entry with that email, because it never joined or has been promoted, is not found (404, BR3.5).
5. The action replies 200 with the Position.

### W4. Promote the next Entry

1. The action sends the promote command with the Waitlist identity.
2. The handler reads the Waitlist identity from the raw text (not a valid ULID is 404), takes the row lock, and only after the lock is held reads the Waitlist's Entries in a separate read inside the same transaction; none found is not found (404, BR4.5).
3. The handler asks the clock for now and calls `Waitlist.PromoteNext`; no waiting Entry is refused as an empty Waitlist (409, BR4.4), changing nothing (BR4.6).
4. On success the first waiting Entry by BR3.4 becomes promoted (BR4.1), freeing a slot and shifting every remaining Position down by one (BR4.3).
5. The handler saves the Waitlist; the transaction commits on a context without the request deadline; the dispatcher delivers `EntryPromoted`.
6. The action replies 200 with no data (BR4.2).

### W5. Read a Waitlist summary

1. The action reads the Waitlist identity.
2. The query looks the Waitlist up through the `WaitlistReader` port; none found is not found (404, BR7.3).
3. The query counts the waiting Entries (BR7.2).
4. The action replies 200 with identity, name, capacity and waiting count (BR7.1).

## Entry State Machine

```mermaid
stateDiagram-v2
    [*] --> waiting: join accepted
    waiting --> promoted: promotion takes it as head
    promoted --> [*]
```

An Entry starts waiting and moves to promoted only by a Promotion. It never returns to waiting and is never removed, so a promoted Entry keeps its email taken (BR2.3).

## Entity Relationships (derived from `entities.md`)

```mermaid
erDiagram
    WAITLIST ||--o{ ENTRY : holds
    WAITLIST {
        ulid id
        text name
        int capacity
        instant createdAt
        instant modifiedAt
    }
    ENTRY {
        ulid id
        ulid waitlistId
        text email
        text status
        instant joinedAt
        instant promotedAt
        instant createdAt
        instant modifiedAt
    }
```

## Rules Summary (derived from `rules.md`)

| Group | Rules | Subject |
|---|---|---|
| BR1 | BR1.1 to BR1.5 | creation: name, capacity, immutability, reply, refusal |
| BR2 | BR2.1 to BR2.8 | join: reply, full, repeated email, email normalisation and shape, unknown Waitlist, no change, join time |
| BR3 | BR3.1 to BR3.7 | Position: read, 1-based, computed, ordering, not found, email validity |
| BR4 | BR4.1 to BR4.6 | promotion: head, reply, slot freed, empty, unknown Waitlist, no change |
| BR5 | BR5.1 to BR5.8 | refusal reporting: envelopes, statuses, check order, deadline and 503, connection cap, 500 for unnamed failures |
| BR6 | BR6.1 | events after persistence |
| BR7 | BR7.1 to BR7.3 | summary: fields, counted, unknown Waitlist |

## Corner Sweep

- A repeated join with the same email while the first is in flight: the row lock serialises the two commands; the second is refused as a repeated email (NFR1).
- Two promotions at once: the lock serialises them; the second promotes the next Entry or is refused when none is left (NFR2).
- A Position read racing a promotion: the read sees either the state before the commit or after it, never a mix, because a read runs on committed rows.
- An email that differs only in case or surrounding whitespace is the same email (BR2.4).
- An empty or missing `email` parameter on a Position read is invalid input (422, BR3.7).
- A Waitlist at capacity reopens one slot per promotion (BR4.3); a promoted email stays taken (BR2.3).
- A restart loses nothing accepted: writes are stored in PostgreSQL (NFR3), and the service applies its migrations at startup against an empty database (NFR4).
- No caller is authenticated (NFR5); the open exposure of A6 is accepted.
- A burst of commands on one Waitlist: the pool holds at most 20 connections, a request waits for one inside its 5 second deadline and is answered 503 when the deadline passes first (BR5.7), so the database's own limit is never reached. R-15 stays an accepted risk.
- A query that passes the deadline is answered 503 and a failed commit or a storage constraint violation is answered 500 with no storage detail (BR5.6, BR5.8).
- A capacity above 2147483647 is invalid input (422, BR1.2); lengths of names and emails are counted in Unicode characters (BR1.1, BR2.5).
- NFR6 is the project Gate, checked at Build and Test; it states no behaviour to design here.
