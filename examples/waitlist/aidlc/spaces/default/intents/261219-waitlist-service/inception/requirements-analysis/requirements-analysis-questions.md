# Requirements Analysis Questions

The request, the glossary and the project rules already settle: Go service, HTTP with JSend, PostgreSQL, no UI, no authentication, a position computed on every read, and the three refusals (full waitlist, same email twice, empty waitlist). The questions below cover only what they leave open.

## Q1. [Product] Can an email join again after its Entry was promoted?

An Entry's email is unique per Waitlist. After the operator promotes an Entry, the person has left the queue. The answer decides whether a promoted email still counts as "joined twice".

A. No: a promoted email stays taken on that Waitlist, so joining again is refused
B. Yes: once promoted, the email may join the same Waitlist again as a new Entry
X. Other (please specify)

[Answer]: A

**Mode:** chat

## Q2. [Product] Does a promotion free a slot for a new person?

Capacity is how many Entries may wait. A promoted Entry leaves the queue. The answer decides whether a full Waitlist accepts a new join right after a promotion.

A. Yes: capacity counts only waiting Entries, so a promotion frees one slot
B. No: capacity counts every Entry ever accepted, so promotions never free a slot
X. Other (please specify)

[Answer]: A

**Mode:** chat

## Q3. [Product] What does reading the position of a promoted Entry return?

A person reads their 1-based position by email. A promoted Entry has no position, because it is no longer waiting.

A. A "not found" answer, the same as an email that never joined
B. An answer that says the Entry was promoted, with no position
X. Other (please specify)

[Answer]: A

**Mode:** chat

## Q4. [Product] Which values does a Waitlist accept when it is created?

The operator gives a name and a capacity. The answer sets the validation and the refusals.

A. Name must be non-empty and unique across Waitlists; capacity must be a whole number of at least 1
B. Name must be non-empty but need not be unique (Waitlists are told apart by identity only); capacity at least 1
C. Name must be non-empty and unique; capacity may be 0 (a Waitlist that never accepts anyone)
X. Other (please specify)

[Answer]: B, with capacity at least 1; set at creation and never changed

**Mode:** chat

## Q5. [Product] How are two spellings of one email treated?

`Ana@Example.com` and ` ana@example.com ` name one mailbox. The answer sets the rule for "joining twice".

A. Trim surrounding whitespace and compare case-insensitively; the email must have a basic valid shape (one `@`, non-empty parts)
B. Compare exactly as sent, with only the basic shape check
X. Other (please specify)

[Answer]: A

**Mode:** chat

## Q6. [Operations] What does the operator see after a promotion, and how are refusals reported?

The service has no UI, so both are visible only in the HTTP replies.

A. A promotion replies with the promoted Entry (its email and its promotion time); a refusal replies with HTTP 409 for a full Waitlist or a repeated email, 404 for an unknown Waitlist, and 409 for promoting an empty Waitlist, each in a JSend fail envelope with a reason
B. The same, but refusals use HTTP 422 instead of 409
X. Other (please specify)

[Answer]: A, with 409 for a full Waitlist, a repeated email or an empty Waitlist, 404 for an unknown Waitlist, and 422 for invalid input, all in JSend fail envelopes

**Mode:** chat

## Consolidated Summary Confirmation

- Looks correct
- Request changes

[Answer]: Looks correct
