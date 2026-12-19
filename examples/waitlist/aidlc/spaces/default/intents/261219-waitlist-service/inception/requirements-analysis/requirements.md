# Requirements: Waitlist Service

## Intent Analysis

An operator runs named waitlists with a fixed capacity. People join a waitlist with an email and read their place in the queue. The operator promotes the person at the head. The service refuses a join to a full waitlist, a second join with the same email, and a promotion of an empty waitlist. It is a small HTTP service with no UI and no authentication. [desc] [scope]

Terms follow `waitlist-factory-glossary.md`: Waitlist, Entry, Position, Promotion.

## Functional Requirements

### FR1. Create a Waitlist

- FR1.1 The operator creates a Waitlist by giving a name and a capacity. The service replies with the new Waitlist's identity, name and capacity. [desc]
- FR1.2 The name must be non-empty after trimming surrounding whitespace. Two Waitlists may share a name; they are told apart by identity. [Q4]
- FR1.3 The capacity must be a whole number of at least 1. [Q4]
- FR1.4 The name and the capacity are set at creation and never change. [Q4]
- FR1.5 A creation with an invalid name or capacity is refused as invalid input and creates nothing. [Q6]

### FR2. Join a Waitlist

- FR2.1 A person joins a Waitlist by giving an email. The service creates an Entry with status waiting and replies with a JSend `success` envelope carrying the new Entry's identity, which the action supplies in the command, and no Position. The person reads the Position with the Position read of FR3. [confirmed]
- FR2.2 A join is refused when the number of waiting Entries equals the Waitlist's capacity. [desc] [Q2]
- FR2.3 A join is refused when the Waitlist already holds an Entry, waiting or promoted, with the same email. [desc] [Q1]
- FR2.4 Emails are compared after trimming surrounding whitespace and ignoring letter case. [Q5]
- FR2.5 A join with an email that lacks a basic valid shape (exactly one `@`, a non-empty part on each side) is refused as invalid input. [Q5]
- FR2.6 A join to an unknown Waitlist is refused as not found. [Q6]
- FR2.7 A refused join changes nothing. [confirmed]

### FR3. Read a Position

- FR3.1 A person reads the Position of their Entry by Waitlist and email. [desc]
- FR3.2 The Position is 1-based: the waiting Entry that joined first has Position 1. [desc]
- FR3.3 The Position is computed from the waiting Entries on every read and is never stored. [desc]
- FR3.4 Entries that joined at the same instant are ordered by Entry identity, so the Position is deterministic. [confirmed]
- FR3.5 A read for a promoted Entry, or for an email that never joined, is answered as not found. [Q3]
- FR3.6 A read on an unknown Waitlist is answered as not found. [Q6]
- FR3.7 The email in a read is compared by the rule in FR2.4. [Q5]

### FR4. Promote the Head Entry

- FR4.1 The operator promotes the next Entry of a Waitlist. The waiting Entry with Position 1 becomes promoted. [desc]
- FR4.2 A successful promotion replies with a JSend `success` envelope that carries no data. The reply does not name the promoted Entry. [confirmed]
- FR4.3 A promoted Entry leaves the queue: every remaining waiting Entry's Position drops by one, and one slot of capacity becomes free. [Q2]
- FR4.4 A promotion is refused when the Waitlist has no waiting Entry. [desc]
- FR4.5 A promotion on an unknown Waitlist is refused as not found. [Q6]
- FR4.6 A refused promotion changes nothing. [confirmed]

### FR5. Refusal Reporting

- FR5.1 Every refusal is an HTTP reply carrying a JSend `fail` envelope with a reason a caller can read. [Q6]
- FR5.2 A full Waitlist, a repeated email and an empty Waitlist are answered with HTTP 409. [Q6]
- FR5.3 An unknown Waitlist, and a Position read that finds no waiting Entry, are answered with HTTP 404. A Waitlist identity that is not a valid ULID is an unknown Waitlist, on every action: create excepted, join, promote, Position read and summary read all answer 404. [Q6] [confirmed]
- FR5.4 Invalid input (FR1.5, FR2.5, a malformed request body) is answered with HTTP 422. [Q6]
- FR5.5 When a request breaks more than one rule, the service checks in this order and answers the first that applies: invalid input (422), then an unknown Waitlist (404), then a repeated email (409), then a full Waitlist (409). A join checks its email before it loads the Waitlist, so invalid input is answered before any lookup. [confirmed]
- FR5.6 Every request carries a deadline of 5 seconds. A command that cannot obtain the lock on its Waitlist within the deadline changes nothing and is answered with HTTP 503 in a JSend `error` envelope. [confirmed]

### FR7. Read a Waitlist Summary

- FR7.1 A caller reads a Waitlist by its identity. The service replies with the Waitlist's name, its capacity and its number of waiting Entries. [confirmed]
- FR7.2 The number of waiting Entries is counted on every read and never stored, and a promoted Entry is not counted. [confirmed]
- FR7.3 A read of an unknown Waitlist is answered with HTTP 404 in a JSend `fail` envelope. [confirmed]

### FR6. Domain Events

- FR6.1 The service raises `WaitlistCreated` when a Waitlist is created, `EntryJoined` when an Entry joins and `EntryPromoted` when an Entry is promoted, each only after the change is persisted. [scope]

## Non-Functional Requirements

- NFR1 Capacity is never exceeded and an email is never held twice on one Waitlist, even when joins arrive at the same time. A concurrent test of N joins on a Waitlist of capacity C accepts exactly C and refuses the rest. A concurrent test of N joins with one email on a Waitlist with free capacity accepts exactly one and refuses the rest. [confirmed]
- NFR2 Two concurrent promotions of one Waitlist promote two different Entries, or the second is refused when none is left. [confirmed]
- NFR3 A write the service accepted survives a restart of the service, because it is stored in PostgreSQL. [scope]
- NFR4 The service starts against an empty, unseeded database: it applies its migrations at startup and then serves requests. [scope]
- NFR5 The service has no authentication, authorisation or user accounts. Any caller may create, join, read and promote. [desc] [scope]
- NFR6 The service is done only when the project Gate passes: `gofmt -l .` prints nothing, and `go vet`, `go build`, `go test -race -cover` and govulncheck succeed, and the Wire diff exits 0. [scope]

## Constraints

- Go, Gin with JSend envelopes, PostgreSQL through `database/sql` and `lib/pq`, golang-migrate, Google Wire, in-process command, query and event buses. [scope]
- One bounded context, `waitlist`, laid out in domain, application and infrastructure layers. [scope]
- Entity identities are ULIDs stored as `CHAR(26)`; a Position is never stored. [scope]
- Tests are written test-first (TDD) with testify. [scope]

## Assumptions

- A1. An email is at most 254 characters and a Waitlist name at most 200 characters; longer values are invalid input (422). [confirmed] Reason: common mailbox and display limits keep the stored columns bounded.
- A2. The operator and the callers reach the service over plain HTTP on a trusted network; transport security is outside this service. [confirmed] Reason: the request names no authentication.
- A3. A Waitlist cannot be deleted or listed in this scope. [confirmed] Reason: the request names neither.
- A4. Emails are stored in their normalized form, so the uniqueness rule is enforced by the store as well as by the domain. [confirmed] Reason: it makes NFR1 hold under concurrency.
- A5. Capacity has no upper bound beyond the range of its stored integer type. Accepted by the person. [confirmed]
- A6. Because there is no authentication, anyone who can reach the service can test whether an email is on a Waitlist. Accepted by the person for a trusted-network deployment. [confirmed]

## Out of Scope

- A UI, authentication, authorisation, user accounts. [desc]
- Sending any message to the people on a Waitlist.
- Deleting, renaming or resizing a Waitlist, and removing an Entry other than by promotion.
- Listing Waitlists or Entries.
- Naming the promoted Entry in the promotion reply.
- Rate limiting and multi-instance deployment.

## Sources

- [desc] Initial description: "Build a small HTTP waitlist service in Go: an operator creates a named waitlist with a capacity, people join it with their email and can read their 1-based position, and the operator promotes the entry at the head. Joining a full waitlist, joining twice with the same email, and promoting an empty waitlist are refused. No UI and no authentication."
- [scope] Workflow-selected scope: waitlist-factory-service, with its glossary and project rules.
- [Q1] A promoted email stays taken on that Waitlist.
- [Q2] Capacity counts only waiting Entries, so a promotion frees a slot.
- [Q3] A promoted Entry reads as not found.
- [Q4] Name non-empty and not unique; capacity at least 1; set at creation and never changed.
- [Q5] Trim and compare case-insensitively, with a basic shape check.
- [confirmed] Confirmed by the person at the approval gate, in their own words: the claims so tagged, the check order (invalid input 422, unknown Waitlist 404, repeated email 409, full Waitlist 409), the Waitlist summary read (name, capacity, number of waiting Entries; 404 when unknown), and the concurrent same-email test; and, at the Domain Design gate, the data-free promotion reply of FR4.2, the join reply of FR2.1 (the new Entry's identity, no Position), the 404 for a malformed Waitlist identity in FR5.3, the email-first check in FR5.5, and the 5 second deadline with its 503 reply in FR5.6.
- [Q6] 409 for a full Waitlist, a repeated email or an empty Waitlist; 404 for an unknown Waitlist; 422 for invalid input; all in JSend fail envelopes.

## Assumptions & Open Questions

- No assumption is open: the person confirmed FR2.7, FR3.4, FR4.6, NFR1, NFR2, A1 to A4, the check order in FR5.5 and the summary read in FR7 at the approval gate, and accepted A5 and A6 as stated.
- Open question for Domain Design: whether the store enforces the email rule with a unique index on the Waitlist and the normalized email.
