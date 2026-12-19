# Functional Design Questions: u1-waitlist-service

The requirements, the domain design and your earlier decisions already settle the business logic: the `Waitlist` aggregate with its `Entry` entities and invariants INV1 to INV7, the three commands and two queries, the refusal order of FR5.5, the email and name rules, the reply contents (a join replies with the new Entry's identity, a promotion with no data, the summary with identity, name, capacity and waiting count), the 5 second deadline with 503, and the persisted rules under Decided. Where the design needs a detail they leave open and a principle decides it, it is decided in the artifacts and recorded there (for example, 201 for a create and a join, 200 for a promotion and the reads). The one choice with more than one viable answer is the shape of the Position read, because it puts a person's email in a request.

## Q1. [Interface] How does a Position read carry the email?

FR3.1 reads a Position by Waitlist and email. The email is personal data, and the service has no authentication (NFR5), so how it travels decides what appears in access logs and proxies.

A. A query parameter: `GET /waitlists/{waitlistId}/position?email=<email>`. The path names the Waitlist only; the email is URL-encoded in the query string. Simple to call by hand; the email can appear in access logs of a proxy that logs query strings.
B. A path segment: `GET /waitlists/{waitlistId}/entries/{email}/position`. The email is part of the resource path, which reads as a resource but is URL-encoded and appears in every path log.
C. A request header, `X-Waitlist-Email`, on `GET /waitlists/{waitlistId}/position`. The email stays out of the URL and the usual logs; it is unusual for a caller and cannot be pasted into a browser.
X. Other (please specify)

[Answer]: A

**Mode:** chat

## Consolidated Summary Confirmation

- Looks correct
- Request changes

[Answer]: Looks correct
