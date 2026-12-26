---
id: pcd-l-3.1b
exam: gcp-pcd
exam_version: "English exam guide PDF, no version number or date printed"
objective_ids: [gcp-pcd-3.1]
lang: en
title: "Connect Cloud Run services to events and receivers"
summary: "Select event delivery or direct invocation, secure the receiver identity, and make handlers safe to retry."
origin: ai-draft
sources:
  - url: https://cloud.google.com/eventarc/docs/overview
    title: "Eventarc overview"
    checked: 2026-12-19
    expect: ["event-driven architectures", "destinations"]
  - url: https://cloud.google.com/run/docs/tutorials/pubsub
    title: "Receive Pub/Sub push messages on Cloud Run"
    checked: 2026-12-19
    expect: ["push subscription", "Cloud Run service"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A media company processes uploaded video metadata after each file arrives in Cloud Storage. The upload API should return immediately, while a worker validates metadata, updates a catalog, and sends a notification. A direct synchronous call made the upload request slow and failed when the catalog service was unavailable. The platform team moves the work to an event-driven flow and secures the receiver.
:::

## What you need to know

### Use events when the producer should not wait for the consumer

An event describes something that occurred, such as an object being finalized or an order being submitted. The producer emits an event and continues its request. A receiver processes the work separately. This reduces coupling between the user's request and background processing, but introduces delivery, ordering, retry, and duplicate-handling requirements.

Eventarc routes events from supported Google Cloud sources to destinations such as Cloud Run. It provides event routing and delivery based on configured triggers. Use it when the source event and target are supported and the application needs a managed event connection. Pub/Sub can also decouple producers and consumers through topics and subscriptions. Choose based on event source, routing needs, delivery pattern, and desired control over the message pipeline.

A Pub/Sub push subscription sends messages to an HTTP endpoint. Cloud Run can receive those messages as HTTP requests. Push delivery can trigger service autoscaling as requests arrive. A pull subscriber instead controls how it retrieves messages and is more appropriate for worker patterns requiring explicit flow control or a long-running consumer. The receiver must respond according to the delivery protocol so messages are acknowledged or retried as intended.

### Secure the receiver separately from the runtime

The caller needs permission to invoke a private Cloud Run service. The service also uses a runtime service account to access downstream resources. These identities have different roles. Granting the runtime account access to Cloud Storage does not automatically let Eventarc or Pub/Sub invoke the service.

For authenticated delivery, configure the trigger or push subscription with an appropriate caller identity and grant it the Cloud Run Invoker permission on the receiver. Confirm the event source and receiver project configuration. Do not make a sensitive receiver public just to avoid setting up an authenticated trigger. If public ingress is required, validate the event signature or use an authenticated gateway pattern suitable for the source.

### Assume delivery can repeat

Event handlers should be idempotent. A message may be redelivered if the handler fails, times out, or does not acknowledge the request as expected. Use an event ID or object generation as a deduplication key. Persist the processing result before acknowledging completion according to the delivery pattern. Acknowledging before durable work completes can lose events; repeatedly processing without idempotency can duplicate side effects.

Keep handler work bounded. If a task may exceed an HTTP request deadline, hand it to a durable queue or job system. Validate event type and payload schema before processing. Send malformed or permanently failing events to an investigation path rather than retrying indefinitely. Monitor delivery attempts, errors, and processing latency.

| Pattern | Interaction | Best fit |
|---|---|---|
| Direct HTTP invocation | Caller waits for response | User-facing request with immediate result |
| Pub/Sub push | Subscription posts messages to HTTP receiver | Event processing with request-driven scaling |
| Pub/Sub pull | Consumer fetches and acknowledges messages | Explicit flow control or long-running consumer |
| Eventarc trigger | Managed source event routed to destination | Supported Google Cloud event integration |

## How it works in practice

The video uploader stores an object and returns its storage location to the client. A Cloud Storage event trigger routes an object-finalized event to a private Cloud Run receiver. The receiver checks the event type, bucket, object name, and generation. It writes a processing record keyed by the event identifier, validates metadata, and publishes a catalog-ready event after the database transaction commits.

```text
Cloud Storage object finalized
  -> Eventarc trigger
  -> authenticated invocation of Cloud Run receiver
  -> validate event and deduplicate by object generation
  -> write processing result
  -> publish downstream event
```

The trigger identity can invoke the receiver. The receiver's runtime identity can read the relevant object and write to the processing table. The two sets of permissions are reviewed separately. The receiver returns a successful response only when the delivery contract says the event is processed or safely persisted for later processing.

The team tests duplicate delivery by sending the same event twice. It confirms one catalog record and one notification. It tests a transient database failure and verifies that the delivery is retried or retained by a durable queue. It tests a malformed event and confirms it does not loop forever without an operator signal.

Choose the receiver's request deadline and task duration together. A long-running processor should not keep an HTTP delivery open beyond the target's supported request window. It can persist the event in a durable work table and return after the handoff, or use a job for finite processing. The event record should distinguish accepted work from completed business processing. An HTTP success may mean the event was durably queued, not that every downstream action finished.

Schema changes need a compatibility plan. The producer may add an optional field while old consumers are still deployed, but removing or changing a required field can break them. Include a schema version and test old and new consumers against the transition. If events can be replayed, preserve enough version context to process historical messages correctly. A consumer should reject unsupported versions with an operational signal, not silently ignore required business data.

### Resolve the competing evidence

A push endpoint records the same event identifier twice after a timeout. Duplicate publication and retry after a lost acknowledgment are competing explanations. Compare publisher records, delivery attempts, and endpoint response timing. Delivery can repeat, so make the durable business action idempotent with a stable event key and acknowledge only after success. If a write commits before the response times out, retry is expected. Track delivery age and failure responses. Keep receiver authentication distinct from the service identity used for Google Cloud API calls; they protect different trust relationships.

The event key must represent the business operation, not merely a transient delivery attempt. Store completion state atomically where possible, and define how a later retry observes that state. Monitor repeated failures without logging sensitive payload contents.

:::warning Common pitfalls
- **Using synchronous HTTP for long background tasks.** Return promptly and process through events or jobs.
- **Making the receiver public to simplify delivery.** Configure an authenticated invoker identity.
- **Confusing caller identity with runtime identity.** Grant invocation and resource access separately.
- **Assuming an event is delivered once.** Deduplicate using a stable event identifier.
- **Acknowledging before durable processing.** Persist work before acknowledging according to the delivery contract.
- **Retrying malformed messages forever.** Define bounded failure handling and an investigation path.
:::

:::predict The same event arrives twice and the first may have committed before timing out. What is safe?
Make the durable action idempotent by stable identifier and acknowledge after success.
:::

:::exam-lens Exam focus
- Select Eventarc, Pub/Sub push, or pull based on source and consumer behavior.
- Explain how event-driven work reduces synchronous coupling.
- Distinguish event invoker identity from the Cloud Run runtime identity.
- Design idempotent handlers that tolerate redelivery.
- Monitor receiver latency, failures, retries, and message processing.
:::

## Summary

- Events let producers finish without waiting for downstream processing.
- Eventarc and Pub/Sub support different event routing and subscription patterns.
- Private receivers need an authorized invoker identity.
- Runtime service accounts separately access downstream resources.
- Assume repeat delivery and make side effects idempotent.
