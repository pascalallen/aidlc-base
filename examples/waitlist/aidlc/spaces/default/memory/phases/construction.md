# Construction Phase Guardrails

These rules apply to every stage whose `phase: construction` declaration
imports them as the matching phase rule.

## Code Completeness

- Generate complete, runnable files — no partial implementations, no placeholder stubs unless explicitly marked TODO with a rationale
- Every generated module must be independently executable or clearly document its dependencies
- Do not leave unresolved import errors, missing type definitions, or broken references

## Error Handling

- Always include error handling at integration boundaries (API calls, database operations, file I/O, external services)
- Errors must be surfaced to the caller or logged — silent failures are not acceptable
- Distinguish between recoverable errors (retry/fallback) and fatal errors (fail fast)

## Testing Standards

- Test files must cover the happy path and at least two error/edge cases
- Tests must be runnable without manual setup beyond documented prerequisites
- Do not generate tests that always pass regardless of implementation (e.g., `assert True`)

## Security

- Never hardcode credentials, API keys, or secrets — use environment variables or a secrets manager
- Validate and sanitize all inputs at system boundaries
- Flag any code that bypasses authentication or authorization checks

## Corrections

## Rules from the ddd-hex plugin
<!-- plugin:ddd-hex:rules:0:1c089f79 -->
<!-- The ddd-hex plugin owns this section and plugin sync rewrites it; put the team's own rules in team.md, outside this section. -->
- Follow the project's Testing Contract for when tests are written; whatever it says, build and test the domain layer before any port or adapter.
- Test the domain and application layers without infrastructure, using in-memory adapters for their ports.
- Keep each Unit's three layers separate; a change that crosses a layer boundary goes through a port.
<!-- /plugin:ddd-hex:rules:0:1c089f79 -->
