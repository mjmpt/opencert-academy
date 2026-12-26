---
id: pcd-l-4.1b
exam: gcp-pcd
exam_version: "English exam guide PDF, no version number or date printed"
objective_ids: [gcp-pcd-4.1]
lang: en
title: "Publish and consume Pub/Sub messages safely"
summary: "Design publisher and subscriber behavior around acknowledgment, retries, ordering, and duplicate delivery."
origin: ai-draft
sources:
  - url: https://cloud.google.com/pubsub/docs/pubsub_overview
    title: "Pub/Sub overview"
    checked: 2026-12-19
    expect: ["asynchronous and scalable messaging service", "decouples services"]
  - url: https://cloud.google.com/pubsub/docs/subscription-overview
    title: "Subscription overview"
    checked: 2026-12-19
    expect: ["at-least-once delivery", "ordering guarantees"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A food delivery platform publishes an order event after checkout. The billing service and dispatch service consume the event independently. During a subscriber deployment, some messages are delivered again, and a dispatch creates duplicate courier assignments. The team must preserve independent processing while making consumers safe under redelivery.
:::

## What you need to know

### Topics and subscriptions decouple producers from consumers

Pub/Sub is an asynchronous messaging service. A publisher sends a message to a topic, and subscriptions provide a delivery path for consumers. This allows producer and consumer services to scale and deploy independently. A publisher does not need to know every consumer implementation, but it does need to define a stable message schema and event meaning.

Use separate subscriptions when consumers need independent delivery state. A billing subscription and a dispatch subscription can process the same topic while acknowledging at different times. A single subscription shared by multiple subscribers distributes work among them rather than broadcasting every message to each instance. Choose the subscription structure based on whether consumers need copies or competing workers.

Messages should carry an event ID, event type, schema version, and business key. Include only data needed by the consumer. Large payloads can be stored in Cloud Storage with a reference in the message. Avoid publishing secrets or unnecessary personal data. Validate schema and version before processing.

### Acknowledgment and redelivery define processing behavior

Pub/Sub subscriptions commonly provide at-least-once delivery. A message may be redelivered if it is not acknowledged before the deadline or if acknowledgment is not received. Exactly-once delivery is available for supported subscription configurations and has defined regional and acknowledgment semantics. Even when using an exactly-once option, make application side effects idempotent because external systems and client retries can still create duplicate effects.

The subscriber should acknowledge only after durable processing or after safely handing work to another durable system. Acknowledging before a database commit can lose work if the service fails. Failing to acknowledge after a successful side effect can trigger redelivery and repeat that side effect. Use a deduplication table or idempotency key to record completed events.

Ordering is not universal by default. Pub/Sub can provide ordering for messages with the same ordering key when configured and published appropriately. Ordering can reduce parallelism and complicate retries. Use it only when the business operation depends on per-key sequence. Include a sequence number or version when application logic needs to detect stale updates.

### Delivery strategy affects scaling and backpressure

Push subscriptions send messages to an HTTP endpoint and can fit request-driven services such as Cloud Run. Pull subscribers control message flow and can manage acknowledgment and flow-control settings. A long-running worker or high-throughput consumer may benefit from explicit pull control. The handler should scale to the backlog while respecting downstream limits.

Use dead-letter policies or an investigation workflow for messages that repeatedly fail. Do not lose poison messages silently. Monitor oldest unacknowledged message age, delivery attempts, acknowledgment latency, and error rate. A growing backlog can indicate insufficient capacity, downstream outage, or a hot key.

| Requirement | Pub/Sub design | Tradeoff |
|---|---|---|
| Multiple independent consumers | One subscription per consumer group | Each consumer maintains its own backlog |
| Competing workers | Multiple subscribers on one subscription | A message goes to one worker path at a time |
| Per-key ordering | Ordering key and ordering enabled | Lower parallelism for the ordered key |
| HTTP autoscaled receiver | Push subscription to Cloud Run | Request handler must return correct acknowledgment status |
| Explicit flow control | Pull subscriber | Consumer owns polling and acknowledgment logic |

## How it works in practice

The checkout service publishes a versioned event with an event ID and order ID. Billing and dispatch have separate subscriptions. Each consumer stores the event ID with the result in its database transaction. If a message is redelivered, the consumer detects the existing event and returns success without repeating the side effect.

```json
{
  "event_id": "evt-8f31",
  "event_type": "order.created",
  "schema_version": 2,
  "order_id": "ord-2157",
  "occurred_at": "2026-12-19T10:15:00Z"
}
```

The dispatch consumer checks whether `evt-8f31` has already been processed. If not, it creates the assignment and records the event in one transaction where possible. If the assignment service is unavailable, the consumer leaves the message unacknowledged or retries according to its subscription pattern. After repeated failures, an operator examines the dead-letter record.

The team load-tests with production-like message sizes and consumer counts. It measures backlog age and downstream database load. It sets flow control or service maximums to avoid overwhelming the assignment store. During a schema update, publishers and consumers support an overlapping version window so deployment order does not break message processing.

Message schema compatibility should be coordinated across the publisher and all subscribers. Additive fields can be easier to roll out than a rename or type change, but consumers still need to handle unknown fields safely. Deploy consumers that understand the new schema before publishers begin emitting it, when the change requires new behavior. Keep the event contract documented with ownership and retention expectations.

Ordering can create a hot key if one entity produces a very large share of events. A single ordered key may limit parallel processing for that entity. Consider whether the business needs strict order or can instead use version checks, timestamps, or state reconciliation. If a consumer detects an older event after a newer state, it can ignore it or repair the state according to the domain rule rather than blocking all work.

A subscriber should expose enough operational state to tell whether it is keeping pace. Record successful messages, transient failures, permanent failures, and processing latency. Avoid logging full message bodies when they contain personal or financial data. Use event IDs and sanitized attributes to investigate a specific delivery. Access to dead-letter messages should follow the same data classification and retention rules as the original topic.

:::predict One publish record corresponds to three delivery attempts; the downstream write timed out before acknowledgement. What should the operator verify?
Correlate publish, delivery, acknowledgement, and write records for the message ID, then verify idempotent processing. At-least-once delivery can repeat work when acknowledgement does not complete. The timeout makes that path plausible. Correlated records establish sequence, and idempotency limits repeated side effects.
:::

```oca-lab
{
  "id": "pubsub-redelivery-review",
  "type": "branch",
  "title": "Review a redelivery incident",
  "prompt": "Choose the safest evidence-led response at each stage.",
  "start": "delivery",
  "nodes": {
    "delivery": {
      "prompt": "One publish record corresponds to three delivery attempts. The downstream write timed out before acknowledgement. What should be verified?",
      "choices": [
        {
          "label": "Delete the backlog and increase parallel consumers immediately.",
          "verdict": "avoid",
          "outcome": "Evidence is discarded and pressure may rise",
          "explain": "Deleting messages can lose work. More consumers can increase downstream pressure while acknowledgement failure remains unexplained."
        },
        {
          "label": "Correlate publish, delivery, acknowledgement, and write records, then verify idempotent processing.",
          "verdict": "best",
          "outcome": "Redelivery is separated from duplicate publish",
          "explain": "At-least-once delivery can repeat work after incomplete acknowledgement. Correlated records establish sequence, and idempotency limits repeated side effects.",
          "next": "ack"
        }
      ]
    },
    "ack": {
      "prompt": "The write succeeds, but a retry repeats the same message. What should be checked before wider rollout?",
      "choices": [
        {
          "label": "Confirm repeated delivery cannot repeat the downstream side effect, then deploy the idempotency fix gradually while monitoring acknowledgements and backlog.",
          "verdict": "best",
          "outcome": "Repeated delivery becomes safe and observable",
          "explain": "Successful writes do not prove retries are harmless. Test duplicate handling with a bounded case and monitor delivery attempts and backlog."
        },
        {
          "label": "Disable retries so no message can be delivered twice.",
          "verdict": "avoid",
          "outcome": "Transient failures may become lost work",
          "explain": "Removing retries does not repair acknowledgement behavior and can prevent recovery from transient failures."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Using one subscription for independent fan-out.** Give each independent consumer its own subscription.
- **Assuming messages arrive exactly once and in order by default.** Design for redelivery and unordered delivery.
- **Acknowledging before durable work completes.** Persist or hand off work before acknowledgment.
- **Repeating side effects on retry.** Deduplicate using stable event IDs.
- **Using ordering for all messages.** Apply it only where per-key order is required.
- **Ignoring backlog age.** Monitor delay and failure trends, not only message count.
:::

:::exam-lens Exam focus
- Explain topics and subscriptions and distinguish fan-out from worker competition.
- Select push or pull based on receiver behavior and flow-control needs.
- Design for acknowledgment, redelivery, and idempotency.
- Identify when ordering keys are required.
- Monitor backlog, failed delivery, and subscriber capacity.
:::

## Summary

- Pub/Sub decouples producers from independent consumers.
- Subscription structure determines whether consumers each receive messages or compete.
- At-least-once delivery requires idempotent processing.
- Ordering is an explicit design choice with throughput tradeoffs.
- Backlog age and delivery failures show when consumers are falling behind.
