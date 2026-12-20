# Observability Requirements: u1-waitlist-service

Inputs: the `functional-spec` and `rules` of this Unit and the `requirements` NFR5. The person asked for one log line per request and no other observability (Q2 A).

| ID | Requirement | Pass or fail check |
|---|---|---|
| NFR5.7 | The service writes one structured log line per request, as one JSON object per line on standard output, holding the method, the route template, the status code and the duration in milliseconds. | A test sends a request and finds one such line, with the route template and not the Waitlist identity or the email. |
| NFR5.8 | A failure the design does not name (BR5.8) is logged once with its detail on standard output, without an email, and never replied. | A test that forces a storage error finds one error line holding the detail and none in the reply. |

## Not required

No metrics, tracing, dashboards, alert thresholds, SLIs or SLOs, and no health endpoint. A request log line is the only signal the service emits, beside the startup and error messages of NFR4.2.
