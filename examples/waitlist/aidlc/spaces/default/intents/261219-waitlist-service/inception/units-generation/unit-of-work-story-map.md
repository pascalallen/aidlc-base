# Unit Story Map: Waitlist Service

No `stories.md` was produced, so each row is keyed by requirement.

| ID | Unit ID | Directory |
|---|---|---|
| FR1.1 | U1 | u1-waitlist-service |
| FR1.2 | U1 | u1-waitlist-service |
| FR1.3 | U1 | u1-waitlist-service |
| FR1.4 | U1 | u1-waitlist-service |
| FR1.5 | U1 | u1-waitlist-service |
| FR2.1 | U1 | u1-waitlist-service |
| FR2.2 | U1 | u1-waitlist-service |
| FR2.3 | U1 | u1-waitlist-service |
| FR2.4 | U1 | u1-waitlist-service |
| FR2.5 | U1 | u1-waitlist-service |
| FR2.6 | U1 | u1-waitlist-service |
| FR2.7 | U1 | u1-waitlist-service |
| FR3.1 | U1 | u1-waitlist-service |
| FR3.2 | U1 | u1-waitlist-service |
| FR3.3 | U1 | u1-waitlist-service |
| FR3.4 | U1 | u1-waitlist-service |
| FR3.5 | U1 | u1-waitlist-service |
| FR3.6 | U1 | u1-waitlist-service |
| FR3.7 | U1 | u1-waitlist-service |
| FR4.1 | U1 | u1-waitlist-service |
| FR4.2 | U1 | u1-waitlist-service |
| FR4.3 | U1 | u1-waitlist-service |
| FR4.4 | U1 | u1-waitlist-service |
| FR4.5 | U1 | u1-waitlist-service |
| FR4.6 | U1 | u1-waitlist-service |
| FR5.1 | U1 | u1-waitlist-service |
| FR5.2 | U1 | u1-waitlist-service |
| FR5.3 | U1 | u1-waitlist-service |
| FR5.4 | U1 | u1-waitlist-service |
| FR5.5 | U1 | u1-waitlist-service |
| FR5.6 | U1 | u1-waitlist-service |
| FR6.1 | U1 | u1-waitlist-service |
| FR7.1 | U1 | u1-waitlist-service |
| FR7.2 | U1 | u1-waitlist-service |
| FR7.3 | U1 | u1-waitlist-service |
| NFR1 | U1 | u1-waitlist-service |
| NFR2 | U1 | u1-waitlist-service |
| NFR3 | U1 | u1-waitlist-service |
| NFR4 | U1 | u1-waitlist-service |
| NFR5 | U1 | u1-waitlist-service |
| NFR6 | U1 | u1-waitlist-service |

## Cross-Cutting Rows

None span several Units: there is one Unit.

## Implementation Order Within U1

Test-first, domain layer before any port or adapter:

1. Domain: value objects, the `Entry` entity, the `Waitlist` aggregate and its events (FR1, FR2, FR4, FR6, INV1 to INV7).
2. Application: commands, queries, handlers and ports, on in-memory adapters (FR3, FR5.5, FR7).
3. Infrastructure: migrations, the PostgreSQL adapters with the row lock, the unique index and the transaction decorator (NFR1 to NFR4).
4. Infrastructure: the buses, the Gin actions with JSend replies, the 5 second deadline and 503, and Wire wiring (FR5).
5. Packaging and the done-gate (NFR6).

## Coverage Verification

Every FR sub-id and NFR1 to NFR6 is assigned to U1, and U1 has a row for each.
