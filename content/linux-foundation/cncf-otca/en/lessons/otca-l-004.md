---
id: otca-l-004
exam: cncf-otca
exam_version: Current public CNCF OTCA curriculum, checked 2026-12-13
objective_ids:
- cncf-otca-1.2
lang: en
title: Applying HTTP conventions across services
summary: Use HTTP semantic conventions to make spans comparable while controlling sensitive and unstable values.
origin: ai-draft
sources:
- url: https://opentelemetry.io/docs/specs/semconv/http/http-spans/
  title: Semantic conventions for HTTP spans (OpenTelemetry)
  checked: '2026-12-13'
  expect:
  - HTTP request method
- url: https://opentelemetry.io/docs/specs/semconv/
  title: Semantic conventions (OpenTelemetry)
  checked: '2026-12-17'
  expect:
  - semantic conventions define a common set
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief Scenario
A healthcare scheduling platform sees a rise in failed API requests after a gateway migration. The mobile, web, and appointment services emit HTTP spans, but each uses different names for method, route, and status. The on-call team needs a common view while ensuring that patient identifiers in URLs do not enter telemetry.
:::

## What you need to know

### A convention is a contract

HTTP semantic conventions define standard attribute names and meanings for HTTP client and server spans. This makes telemetry from separate services easier to query with one dashboard. The convention also documents when fields are required, conditionally required, recommended, or opt-in. The current specification is authoritative because names and stability levels can change over time.

For example, `http.request.method` represents the HTTP method. The method is a string and known method values use their specified case. If the instrumentation does not recognize a method, the convention defines how it represents that case. `http.response.status_code` holds the response status when available. `url.path` describes the path component, while `http.route` can provide the low-cardinality route template used for grouping.

Do not treat all URL fields as interchangeable. A full URL can include scheme, host, path, and query data. A path can include sensitive or unique values. A route template represents the application route pattern, such as `/appointments/{appointment_id}`, rather than the concrete value in one request. The specification advises scrubbing sensitive path content when instrumentation can identify it. Teams should still review their own data collection because framework behavior and application routes differ.

Client and server spans represent different sides of a request. A client span records an outgoing request from the caller. A server span records an inbound request handled by the service. When a request passes through a proxy, network peer details and logical server identity may differ. Use attributes according to their defined role instead of assuming that “address” always means the same endpoint.

### Requirement levels, cardinality, and privacy

The specification’s requirement level is tied to a span kind or operation. A field that is required for one span may not be required for every related record. Recommended fields help common analysis but may be absent because the relevant value is unavailable. Opt-in fields need an explicit decision because they can increase data volume or capture sensitive content. Review the table and notes for the exact span type being instrumented.

Cardinality describes how many distinct values a field may take. A method has a small set of values. A raw URL path with a unique appointment number can have a new value for every request. High-cardinality fields can make storage and aggregation expensive and can expose personal information. A route template usually groups requests more effectively. Query strings and headers may contain tokens or personal data, so enable them only for a clear diagnostic need and apply redaction.

Error fields also need disciplined interpretation. The convention describes an error classification and its requirements. A successful completed request should not be marked with an error type merely because the application returned a business response such as “no appointments available.” Separate transport or protocol failures from domain outcomes. This preserves alert quality and lets operators distinguish service health from expected business states.

The convention’s stability metadata matters during upgrades. A stable attribute is a safer long-term dependency than one marked development. A schema migration may rename fields or change requirements. Before upgrading instrumentation, identify affected dashboards, alert rules, sampling policies, and downstream transforms. A staged change that accepts both forms for a limited time is easier to diagnose than a simultaneous rename across every producer and consumer.

### Mapping is a review decision

Many libraries have historical field names. A collector can normalize records, but a transform should preserve meaning and avoid overwriting a valid field. Map an old key only after confirming that its value has the same semantics, type, and scope as the target key. For example, an internal field called `status` could refer to an HTTP response code, a scheduling outcome, or a worker state. Only the first is a candidate for the HTTP response convention.

If an unknown HTTP method reaches instrumentation, the specification defines a representation and allows instrumentation to configure the set of known methods. That behavior protects method values from being silently misrepresented. Review the current specification notes when supporting an extension method. Do not normalize case casually because method names are case-sensitive at the protocol level, and the convention specifies how canonicalization and original values relate.

## How it works in practice

The platform team begins with a sample from each service and records the existing keys. The gateway emits `method`, the mobile API uses `http.method`, and the appointment service emits `verb`. They compare the code paths and payloads, then confirm that all three values represent the actual request method. They map them to `http.request.method` at instrumentation or in a temporary collector transform.

For routes, the team does not map a concrete path such as `/appointments/849203` directly to a label used for aggregation. The application instrumentation supplies a route template. If that is not available, the team changes instrumentation to capture the matched route rather than guessing by replacing digit patterns in a string. A generic rewrite can damage legitimate path segments or miss identifiers in another format.

A representative server span might contain:

```text
Span kind: SERVER
Span name: POST /appointments/{appointment_id}
http.request.method = "POST"
http.route = "/appointments/{appointment_id}"
url.path = "/appointments/849203"
http.response.status_code = 503
```

The raw `url.path` in this example is shown to explain the distinction. The platform must determine whether it is safe to retain. If the identifier is sensitive, configure instrumentation or a collector processor to redact it before export to general-purpose storage. Keep the route template for useful grouping. Limit access to any diagnostic stream that temporarily needs more detail, and apply retention rules appropriate to its sensitivity.

Next, the team validates behavior with a low-risk canary. They issue a successful request, a handled business rejection, and a simulated upstream timeout in a test environment. They inspect the emitted spans and verify that attributes have the expected names, types, and values. The test should confirm that a successful request has a status but no spurious error classification, and that failures carry the appropriate error information when available.

They then update one dashboard query to use `http.request.method`, `http.route`, and the response status attribute. During rollout, the query accepts the old key as a fallback. The team compares request counts and error rates against gateway access logs. A sudden change in counts can indicate that the route template is missing or that one service is still emitting the legacy key. After the rollout and retention period, the fallback is removed.

If a client request traverses a proxy, the team preserves the distinction between the requested server and the immediate network peer. This avoids attributing every proxy-mediated request to the proxy as the application destination. They check the semantic convention descriptions for each address field before building network dashboards. If a method is nonstandard, they consult the specification and configure supported instrumentation behavior rather than rewriting the value downstream without evidence.

### Comparison table

| Attribute or value | What it describes | Operational use |
|---|---|---|
| `http.request.method` | Request method | Filter or compare requests by operation type |
| `http.route` | Matched route template | Aggregate requests without unique path identifiers |
| `url.path` | Concrete path component | Diagnose path behavior after privacy review |
| `http.response.status_code` | HTTP response status | Calculate response classes and failure rates |
| `error.type` | Error classification when applicable | Group failures by cause without marking success as error |

:::predict The edge records an accepted response while a downstream inventory operation records a server error. Does the edge record prove the user’s inventory operation succeeded?
No. The records describe different boundaries. Check the asynchronous completion outcome and align each dashboard with the operation it measures.
:::

### Worked case: interpret an HTTP failure consistently

Two services disagree about an increase in failed requests. The edge service records a successful response for some calls, while the inventory service records server errors. A dashboard groups both services under a generic status field and reports a lower error rate than the inventory team expects. Plausible explanations include a real difference in what each service observes, incorrect status mapping, or a dashboard query that combines unlike records.

The integration owner samples one request from each service and checks the emitted HTTP attributes against the documented convention used by the instrumentation version. The edge span ends after returning an accepted response because its work is asynchronous. The inventory span represents a later attempt to reserve stock and records a server-side failure. These are different operations and response points. The edge record is not evidence that the final inventory operation succeeded. The team also finds that one custom attribute uses an older name, causing the dashboard query to omit part of the inventory population.

The team updates the query to use the convention-aligned attributes and labels the edge measure as request acceptance, not completed fulfillment. They keep separate views for edge acceptance and inventory reservation outcome. A controlled test with a known inventory failure confirms that the inventory span and metric now appear in the expected group. The result resolves the dashboard disagreement without forcing the two services to claim the same outcome. The evidence does not establish a general user-impact rate until the asynchronous completion measure is also checked.

When applying a convention, identify the operation boundary, the source of each value, and whether the attribute is required or optional for the relevant instrumentation. Do not copy a field merely because a similarly named one exists in another protocol or version. Review cardinality and privacy as well as spelling. A semantically correct attribute with an unbounded identifier can still create an operational problem. Document any translation from application state to telemetry, then test success, failure, and asynchronous completion paths separately.

```oca-lab
{
  "id": "otca-branch-004",
  "type": "branch",
  "title": "Interpret the inventory response",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "An edge service shows accepted responses while inventory records failures. What evidence should be checked first?",
      "choices": [
        {
          "label": "Compare operation boundaries and inspect correlated evidence for one affected request.",
          "next": "second",
          "outcome": "The evidence is narrowed to the relevant operation and configuration boundary.",
          "verdict": "best",
          "explain": "This check tests the leading distinction without assigning an unsupported cause."
        },
        {
          "label": "Treat the edge accepted response as proof that inventory completed.",
          "outcome": "The original evidence remains ambiguous and the investigation gains risk or noise.",
          "verdict": "avoid",
          "explain": "This action either changes several variables or mistakes a signal boundary for end-to-end proof."
        }
      ]
    },
    "second": {
      "prompt": "The trace shows a short edge operation and a downstream inventory failure. What is the best next interpretation?",
      "choices": [
        {
          "label": "Combine accepted requests and completed inventory into one success measure.",
          "outcome": "The conclusion is not supported by the available evidence.",
          "verdict": "avoid",
          "explain": "Duration location, mismatched operation outcomes, and span naming each have limits that this choice ignores."
        },
        {
          "label": "Measure asynchronous completion separately and test a known inventory failure against the corrected query.",
          "outcome": "The finding stays bounded to tested behavior and a verified telemetry path.",
          "verdict": "best",
          "explain": "A controlled comparison distinguishes competing explanations and validates what the signal can establish."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Grouping by raw paths.** Use route templates where possible and assess whether concrete values contain identifiers.
- **Confusing client and server telemetry.** Select conventions for the span side and operation being described.
- **Renaming based on a key name alone.** Confirm value meaning, type, and scope before mapping legacy fields.
- **Capturing opt-in headers by default.** Headers can contain credentials or personal data; collect only what has a reviewed purpose.
- **Treating a business rejection as transport failure.** Classify errors according to the actual protocol and operation outcome.
- **Changing dashboards and emitters at once.** Use a canary, compatibility query, and planned removal for the old field.
:::

:::exam-lens Exam focus
- Identify common HTTP semantic attributes and their distinct purposes.
- Distinguish a concrete path from a route template and consider cardinality.
- Read requirement levels for the relevant span type before deciding what to emit.
- Recognize privacy risks in URL, header, and request-body data.
- Plan a schema migration that protects dashboards during an instrumentation rollout.
:::

## Summary

- HTTP semantic conventions make spans from different services understandable to common consumers.
- Method, route, path, status, and error fields have separate meanings.
- Use route templates for aggregation and protect unique or sensitive values.
- Verify requirements and stability in the current specification.
- Test mappings and dashboard changes with a canary before removing compatibility handling.
