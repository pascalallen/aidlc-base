# Business Rules: u1-waitlist-service

Each rule traces to a requirement of `requirements.md`. Refusals are answered in the order of BR5.5.

```yaml
rules:
  - id: BR1.1
    statement: A Waitlist's name is non-empty after trimming surrounding whitespace and at most 200 characters after trimming, and it is stored trimmed.
    category: validation
    applies_to: Waitlist.name
    trigger: create a Waitlist
    logic: IF the trimmed name is empty or longer than 200 characters, counted as Unicode characters and not bytes, THEN the creation is invalid input; otherwise the trimmed name is what is stored and replied.
    violation: invalid input (422), nothing created
    source: FR1.2
  - id: BR1.2
    statement: A Waitlist's capacity is a whole number of at least 1 and at most 2147483647, the range of a 4-byte signed integer, the type that stores it.
    category: validation
    applies_to: Waitlist.capacity
    trigger: create a Waitlist
    logic: IF the capacity is not a whole number, is less than 1 or is greater than 2147483647 THEN the creation is invalid input.
    violation: invalid input (422), nothing created
    source: FR1.3
  - id: BR1.3
    statement: A Waitlist's name and capacity never change after creation.
    category: constraint
    applies_to: Waitlist
    trigger: any command after creation
    logic: No command sets the name or the capacity of an existing Waitlist.
    violation: not offered; no such command exists
    source: FR1.4
  - id: BR1.4
    statement: A successful creation replies with the new Waitlist's identity, name and capacity, and the identity is the one the action supplied in the command.
    category: policy
    applies_to: create a Waitlist
    trigger: successful creation
    logic: IF the Waitlist is saved THEN reply with a JSend success carrying identity, name and capacity.
    violation: not applicable
    source: FR1.1
  - id: BR1.5
    statement: A creation with an invalid name or capacity creates nothing.
    category: constraint
    applies_to: create a Waitlist
    trigger: refused creation
    logic: IF BR1.1 or BR1.2 fails THEN no Waitlist is saved and no event is raised.
    violation: invalid input (422)
    source: FR1.5
  - id: BR2.1
    statement: A join creates an Entry with status waiting and replies with a success carrying the new Entry's identity and no Position; the identity is the one the action supplied in the command.
    category: policy
    applies_to: join a Waitlist
    trigger: accepted join
    logic: IF no refusal applies THEN add a waiting Entry with join time per BR2.8, set the Waitlist's modifiedAt to now, and reply with the Entry identity only.
    violation: not applicable
    source: FR2.1
  - id: BR2.2
    statement: A join is refused when the number of waiting Entries equals the capacity.
    category: constraint
    applies_to: join a Waitlist
    trigger: join
    logic: IF waiting Entries equal capacity THEN refuse the join as a full Waitlist.
    violation: conflict (409)
    source: FR2.2
  - id: BR2.3
    statement: A join is refused when the Waitlist already holds an Entry, waiting or promoted, with the same normalised email.
    category: constraint
    applies_to: join a Waitlist
    trigger: join
    logic: IF any Entry of the Waitlist has the same normalised email THEN refuse the join as a repeated email.
    violation: conflict (409)
    source: FR2.3
  - id: BR2.4
    statement: Emails are compared after trimming surrounding whitespace and ignoring letter case.
    category: calculation
    applies_to: Email
    trigger: join and Position read
    logic: The normalised email is the trimmed email in lower case; two emails are equal when their normalised forms are equal.
    violation: not applicable
    source: FR2.4
  - id: BR2.5
    statement: An email has a valid shape when it has exactly one @ with a non-empty part on each side and is at most 254 characters after trimming, counted as Unicode characters and not bytes.
    category: validation
    applies_to: Email
    trigger: join and Position read
    logic: IF the trimmed email fails the shape or length check THEN the request is invalid input.
    violation: invalid input (422)
    source: FR2.5
  - id: BR2.6
    statement: A join to an unknown Waitlist is refused as not found.
    category: constraint
    applies_to: join a Waitlist
    trigger: join
    logic: IF no Waitlist has the identity THEN refuse the join as not found.
    violation: not found (404)
    source: FR2.6
  - id: BR2.7
    statement: A refused join changes nothing.
    category: constraint
    applies_to: join a Waitlist
    trigger: refused join
    logic: IF the join is refused for any reason THEN no Entry is saved, the Waitlist is unchanged, and no event is raised.
    violation: not applicable
    source: FR2.7
  - id: BR2.8
    statement: A new Entry's join time is later than every join time the Waitlist holds, so join times on one Waitlist are unique.
    category: calculation
    applies_to: Entry.joinedAt
    trigger: accepted join
    logic: IF now is later than the latest join time on the Waitlist THEN the join time is now ELSE the join time is the latest join time plus one microsecond; times are UTC truncated to microseconds and read from the clock after the Waitlist is locked.
    violation: not applicable
    source: ADR-003 and INV7, supporting FR3.4
  - id: BR3.1
    statement: A person reads the Position of their Entry by Waitlist identity and email, the email carried as the query parameter email.
    category: policy
    applies_to: read a Position
    trigger: Position read
    logic: GET on the Waitlist's position with the email query parameter returns the Position of the waiting Entry with that normalised email.
    violation: not applicable
    source: FR3.1
  - id: BR3.2
    statement: The Position is 1-based: the waiting Entry that joined first has Position 1.
    category: calculation
    applies_to: Position
    trigger: Position read
    logic: Position equals one plus the number of waiting Entries on the Waitlist that sort before this Entry.
    violation: not applicable
    source: FR3.2
  - id: BR3.3
    statement: The Position is computed from the waiting Entries on every read and is never stored.
    category: constraint
    applies_to: Position
    trigger: Position read
    logic: No column or attribute holds a Position.
    violation: not applicable
    source: FR3.3
  - id: BR3.4
    statement: Waiting Entries sort by join time and, for equal join times, by Entry identity.
    category: calculation
    applies_to: Position
    trigger: Position read and Promotion
    logic: Order waiting Entries by joinedAt ascending, then by Entry identity ascending, compared bytewise.
    violation: not applicable
    source: FR3.4
  - id: BR3.5
    statement: A Position read for a promoted Entry, or for an email that never joined, is answered as not found.
    category: constraint
    applies_to: read a Position
    trigger: Position read
    logic: IF no waiting Entry has the normalised email THEN answer not found.
    violation: not found (404)
    source: FR3.5
  - id: BR3.6
    statement: A Position read on an unknown Waitlist is answered as not found.
    category: constraint
    applies_to: read a Position
    trigger: Position read
    logic: IF no Waitlist has the identity THEN answer not found.
    violation: not found (404)
    source: FR3.6
  - id: BR3.7
    statement: The email in a Position read is validated and compared by the rules of BR2.4 and BR2.5.
    category: validation
    applies_to: read a Position
    trigger: Position read
    logic: IF the email is missing or malformed THEN the request is invalid input, answered before the Waitlist is looked up.
    violation: invalid input (422)
    source: FR3.7
  - id: BR4.1
    statement: A promotion changes the waiting Entry with Position 1 to promoted and records the promotion time.
    category: policy
    applies_to: promote the next Entry
    trigger: promotion
    logic: IF a waiting Entry exists THEN take the first by BR3.4, set status promoted and promotedAt to now, and set the Entry's and the Waitlist's modifiedAt to now.
    violation: not applicable
    source: FR4.1
  - id: BR4.2
    statement: A successful promotion replies with a success carrying no data and does not name the promoted Entry.
    category: policy
    applies_to: promote the next Entry
    trigger: successful promotion
    logic: Reply with a JSend success and no data.
    violation: not applicable
    source: FR4.2
  - id: BR4.3
    statement: A promoted Entry leaves the queue: every remaining waiting Entry's Position drops by one and one slot of capacity becomes free.
    category: policy
    applies_to: promote the next Entry
    trigger: successful promotion
    logic: Capacity counts only waiting Entries, so a promoted Entry no longer counts and no longer has a Position.
    violation: not applicable
    source: FR4.3
  - id: BR4.4
    statement: A promotion is refused when the Waitlist has no waiting Entry.
    category: constraint
    applies_to: promote the next Entry
    trigger: promotion
    logic: IF no Entry of the Waitlist is waiting THEN refuse the promotion as an empty Waitlist.
    violation: conflict (409)
    source: FR4.4
  - id: BR4.5
    statement: A promotion on an unknown Waitlist is refused as not found.
    category: constraint
    applies_to: promote the next Entry
    trigger: promotion
    logic: IF no Waitlist has the identity THEN refuse as not found.
    violation: not found (404)
    source: FR4.5
  - id: BR4.6
    statement: A refused promotion changes nothing.
    category: constraint
    applies_to: promote the next Entry
    trigger: refused promotion
    logic: IF the promotion is refused THEN no Entry changes and no event is raised.
    violation: not applicable
    source: FR4.6
  - id: BR5.1
    statement: Every refusal is an HTTP reply carrying a JSend fail envelope with a reason a caller can read.
    category: policy
    applies_to: every action
    trigger: any refusal
    logic: Map the typed failure to a JSend fail whose message names the reason.
    violation: not applicable
    source: FR5.1
  - id: BR5.2
    statement: A full Waitlist, a repeated email and an empty Waitlist are answered with HTTP 409.
    category: policy
    applies_to: every action
    trigger: those refusals
    logic: Map the three typed failures to status 409.
    violation: not applicable
    source: FR5.2
  - id: BR5.3
    statement: An unknown Waitlist, a Position read that finds no waiting Entry, and a Waitlist identity that is not a valid ULID are answered with HTTP 404 on every action except create.
    category: policy
    applies_to: every action except create
    trigger: those refusals
    logic: Map not found and a malformed Waitlist identity to status 404.
    violation: not applicable
    source: FR5.3
  - id: BR5.4
    statement: Invalid input, including a malformed request body, is answered with HTTP 422.
    category: policy
    applies_to: every action
    trigger: invalid input
    logic: Map the invalid-input failure and a body that cannot be read to status 422.
    violation: not applicable
    source: FR5.4
  - id: BR5.5
    statement: When a request breaks more than one rule, the first that applies is answered, in this order: invalid input (422), unknown Waitlist (404), repeated email (409), full Waitlist (409). A join checks its email before it loads the Waitlist.
    category: policy
    applies_to: join a Waitlist
    trigger: a request that breaks several rules
    logic: The join command and the Position query carry the Waitlist identity as the raw text of the request, so the action never judges it. The handler builds the Email first (422); then reads the Waitlist identity, and text that is not a valid ULID is an unknown Waitlist (404); then loads the Waitlist; then checks the repeated email (409); then checks capacity (409). A request with a malformed Waitlist identity and an invalid email is therefore answered 422.
    violation: not applicable
    source: FR5.5
  - id: BR5.6
    statement: Every request carries a deadline of 5 seconds; a command that cannot obtain the lock on its Waitlist within it changes nothing and is answered with HTTP 503 in a JSend error envelope. The commit runs on a context without the request deadline.
    category: constraint
    applies_to: every command and every query
    trigger: connection wait, lock wait or handler exceeds the deadline
    logic: The deadline bounds the wait for a connection, the lock wait and the handler only; a change that reached commit is saved and answered as success. A command or a query that passes the deadline before it commits or answers changes nothing and is answered 503.
    violation: service unavailable (503)
    source: FR5.6
  - id: BR5.7
    statement: The service holds at most 20 open database connections, and a request that cannot obtain one before its deadline is answered 503.
    category: constraint
    applies_to: every action
    trigger: a burst of requests that holds every connection
    logic: The pool is capped at 20 open connections; a request waits for one inside its 5 second deadline and is answered 503 when the deadline passes first, so a lock burst cannot exhaust the database's own connection limit. The cap is a design value Construction may tune but never remove.
    violation: service unavailable (503)
    source: none; named for R-15 and ADR-007, supporting FR5.6
  - id: BR5.8
    statement: A failure the design does not name, including a failed commit and a storage constraint violation, is answered 500 with a JSend error envelope that carries no storage detail, and changes nothing.
    category: policy
    applies_to: every action
    trigger: an unexpected failure
    logic: Map any failure that is not a typed refusal to status 500 with a generic message; the detail is logged, never replied. The exception is a failure to reach the database before the commit is issued (connection refused, a broken pooled connection, a DNS failure, a connection timeout, or a PostgreSQL error of class 08, or 57P01 to 57P03), which is answered 503 as BR5.6 and the reliability requirement NFR4.3 say; a failure during the commit itself stays 500.
    violation: internal error (500)
    source: none; names the reply for a failure the requirements do not list
  - id: BR6.1
    statement: The service raises WaitlistCreated, EntryJoined and EntryPromoted, each only after the change is persisted.
    category: policy
    applies_to: every command
    trigger: persisted change
    logic: The handler hands the event to the dispatcher; the adapter delivers it after the transaction commits and drops it on rollback.
    violation: not applicable
    source: FR6.1
  - id: BR7.1
    statement: A caller reads a Waitlist by identity and receives its identity, name, capacity and number of waiting Entries.
    category: policy
    applies_to: read a Waitlist summary
    trigger: summary read
    logic: Return identity, name, capacity and waiting count; no free-slot count.
    violation: not applicable
    source: FR7.1
  - id: BR7.2
    statement: The number of waiting Entries is counted on every read and never stored, and a promoted Entry is not counted.
    category: calculation
    applies_to: read a Waitlist summary
    trigger: summary read
    logic: Count the Entries with status waiting.
    violation: not applicable
    source: FR7.2
  - id: BR7.3
    statement: A read of an unknown Waitlist is answered with HTTP 404 in a JSend fail envelope.
    category: constraint
    applies_to: read a Waitlist summary
    trigger: summary read
    logic: IF no Waitlist has the identity THEN answer not found.
    violation: not found (404)
    source: FR7.3
```

## Summary

Rules BR1 cover creation, BR2 joining, BR3 the Position read, BR4 promotion, BR5 refusal reporting and the deadline, BR6 events and BR7 the summary. BR2.8, BR5.7 and BR5.8 have no requirement of their own: BR2.8 supports FR3.4 through ADR-003 and INV7, BR5.7 bounds the connection wait that FR5.6 depends on, and BR5.8 names the reply for a failure the requirements do not list. The traceability file explains each as a reverse row. NFR6 is the project Gate, checked at Build and Test, and states no behaviour to design.
