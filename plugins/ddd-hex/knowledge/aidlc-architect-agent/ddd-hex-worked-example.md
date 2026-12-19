# Worked Example: a Lending Library (ddd-hex)

A neutral domain carried from contexts to code layout, in pseudocode. Use it as a shape to copy, not as content.

## Context map

| Context | Purpose | Aggregates |
|---|---|---|
| Catalogue | What the library holds | Title (root), with Copy entities |
| Lending | Who has what, until when | Member (root), with Loan entities |
| Notifications | Telling members about their loans | none |

- Catalogue is upstream of Lending (customer-supplier): Lending refers to a copy by `CopyId` and asks Catalogue whether it is lendable through a query.
- Lending publishes `CopyLent` and `CopyReturned`; Notifications conforms to them.
- "Copy" means a physical item in Catalogue and a lendable thing with a due date in Lending; each context lists its own meaning.

## Aggregate and invariants (Lending)

Member, root of its loans:

- INV1: a member holds at most five active loans. (BR1.1)
- INV2: a member with an overdue loan cannot borrow. (BR1.2)
- INV3: a copy is on at most one active loan. Not an invariant of Member: two members could race for one copy, so it is enforced by a uniqueness rule in the Loan store and reported as a typed failure. Recorded as an ADR.

```
Member.lend(copyId: CopyId, loanId: LoanId, now: Instant) -> CopyLent | LendingRefused
Member.return(loanId: LoanId, now: Instant) -> CopyReturned | ReturnRefused
```

## Use cases

| Kind | Name | Changes | Raises |
|---|---|---|---|
| Command | LendCopy(memberId, copyId, loanId) | Member | CopyLent |
| Command | ReturnCopy(memberId, loanId) | Member | CopyReturned |
| Query | LoansOfMember(memberId) | nothing | none |
| Query | OverdueLoans(asOf) | nothing | none |

## Ports and adapters

| Port | Kind | Declared in | Adapter |
|---|---|---|---|
| MemberRepository | driven | domain | relational store adapter; in-memory for tests |
| LoanReader | driven | application | read-side adapter over the same store |
| CopyAvailability | driven | application | client for Catalogue, behind an anti-corruption layer |
| EventPublisher | driven | application | message adapter; in-memory for tests |
| Clock | driven | application | system clock; fixed clock for tests |
| LendCopy, ReturnCopy, LoansOfMember | driving | application | an endpoint per use case |

NFR placement: the Catalogue client gets a timeout and a circuit breaker (adapter); LendCopy is idempotent on `loanId` (handler).

## Layout

```
lending/domain/          Member, Loan, MemberId, LoanId, CopyId, CopyLent, MemberRepository
lending/application/     LendCopyHandler, ReturnCopyHandler, LoansOfMemberHandler, ports
lending/infrastructure/  store adapters, Catalogue client, endpoints, wiring
```

## LendCopy handler

```
handle(cmd: LendCopy):
  member = members.byId(cmd.memberId) or fail MemberNotFound
  copyAvailability.isLendable(cmd.copyId) or fail CopyNotLendable
  event = member.lend(cmd.copyId, cmd.loanId, clock.now()) or fail with the refusal
  members.save(member)
  events.publish(event)
```

The handler holds no rule: INV1 and INV2 live in `Member.lend`.
