---
id: awsdop-l-029
exam: aws-devops-pro
exam_version: DOP-C02
objective_ids:
- awsdop-5-1
lang: en
title: Build event processing paths for incident signals
summary: Select AWS event sources and compose queues, topics, streams, and functions into reliable workflows.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/aws-certification/latest/devops-engineer-professional-02/devops-engineer-professional-02-domain5.html
  title: DOP-C02 Domain 5 task statements (AWS)
  checked: '2026-12-13'
  expect:
  - AWS services that generate, capture, and process events
  - Building event processing workflows
- url: https://docs.aws.amazon.com/eventbridge/latest/userguide/eb-what-is.html
  title: What Is Amazon EventBridge? (AWS)
  checked: '2026-12-13'
  expect:
  - ingest, filter, transform, and deliver events
  - event buses and pipes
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
A managed hosting provider operates services for several business units. AWS Health notices, deployment failures, and application events currently arrive in separate channels, and responders cannot tell which events require immediate attention. The platform team needs a common intake path while preserving the original event for investigation and preventing routine events from overwhelming the on-call rotation.
:::

## What you need to know

### Choose the event source for the fact you need

An event source is the system that knows a change occurred. AWS Health reports service events and account-specific operational notifications. CloudTrail records AWS API activity, including who made a supported request and when. Application components can publish domain events such as a payment batch failure. These sources answer different questions. A CloudTrail record can help investigate an API call; it is not a substitute for application-level evidence that a customer transaction failed. Select the source that represents the fact being acted upon, then correlate with other sources using resource identifiers and timestamps.

EventBridge receives events from AWS services, applications, and supported partner integrations. Rules filter and route events to targets. A bus can decouple many producers and consumers. For a stream or queue that should feed one processor, a pipe can provide a direct source-to-target integration with filtering and enrichment. A schedule is suitable for a time-based invocation. It does not replace event-driven processing when the trigger is a state change.

### Match messaging pattern to delivery need

SNS provides publish and subscribe fan-out. A publisher sends one message to a topic, which can deliver to multiple subscribers. This works well when separate consumers need a notification or copy of a message. SQS provides a durable queue that lets consumers process messages at their own pace. It helps buffer work when a consumer is temporarily unavailable and separates producer throughput from consumer capacity. A queue is not automatically a broadcast mechanism; multiple consumers of one standard queue compete to receive messages.

Kinesis Data Streams is designed for ordered records within shards and multiple independent consumers that may process a stream. It is useful when event order, replay within the retention period, or several analytics consumers matter. It introduces shard capacity and consumer management decisions. A simple durable work backlog usually fits a queue better than a stream. If independent consumers need their own copy, fan-out via a topic or separate stream consumers may fit better.

Lambda can process events without managing servers, but the event source integration determines invocation and retry behavior. Step Functions coordinates multi-step workflows and makes execution state visible. A function is a suitable focused transformation or decision step; a state machine is valuable when tasks, branching, waits, retries, or human approval must be explicit. Keep work units bounded and persist durable state outside a short-lived invocation.

### Preserve context and control access

An event should carry enough context to route and correlate it: event identifier, source, type, account, Region, time, and relevant resource identifiers. Avoid including secrets or unnecessary personal data. For details that are too large or sensitive, include a protected reference. Establish a retention policy for the source queue or stream and for downstream logs. Restrict who can publish, consume, replay, and inspect payloads. Encryption at rest and in transit should follow the data classification and service configuration requirements.

An event workflow may deliver the same logical event more than once. Consumers should be safe under retries. Store a processed identifier with the resulting action or use a conditional update that prevents duplicate side effects. Preserve the original event when transformation occurs, or retain an audit reference, so investigators can distinguish source data from normalized fields. Normalize at a clear boundary rather than having every consumer interpret producer-specific formats differently.

### Reliability and visibility

Every stage creates a failure boundary. A source may not publish, a rule may not match, a target may reject the invocation, or a consumer may fail after partially completing work. Monitor arrival rate, age, errors, retries, and backlog. Configure dead-letter handling where supported, assign an owner, and rehearse recovery. For streams, monitor iterator age and consumer throughput. For queues, monitor approximate age and visible messages. For workflows, inspect failed executions and retry only after understanding whether the prior attempt made a side effect.

## How it works in practice

A hosting provider wants to route AWS Health events to an operator channel and preserve them for a compliance review. It also wants application batch failures to create work items. The platform uses an EventBridge rule to select the relevant health event types, an SNS topic to notify the service owners, and an SQS queue for durable processing by a ticket integration. Application failures enter through a separate event contract with a service name, environment, batch identifier, and failure category.

Before enabling the production path, capture sample events in a development account. Write patterns for known event sources and types, then test both expected and excluded events. Route an event to a harmless test target and confirm its content and permissions. If events cross accounts, restrict the receiving bus policy to the sender accounts and configure the sender rule to target the receiving bus. The target policy must also allow the intended EventBridge service principal and source resource where applicable. Exact policy structure depends on the target integration, so verify it against the service documentation.

The ticket consumer reads from SQS and checks the event identifier against its idempotency store. If no ticket exists, it creates one with a link to the original event and records the ticket identifier. If the ticket service is unavailable, the consumer retries according to the integration configuration. After repeated failures, the message moves to a dead-letter queue for investigation. The runbook tells an operator how to inspect a redacted message, repair access or service availability, and redrive safely. A ticket identifier in the deduplication record prevents a redrive from creating a second ticket.

A different use case needs independent analytics and alerting consumers to read the same ordered stream of application events. Kinesis Data Streams can retain records for consumers to process independently. Each consumer checkpoints its progress. The operations dashboard tracks iterator age so a stalled consumer is visible even while the producer continues to publish. The analytics consumer can fall behind without blocking the alerting consumer, subject to the selected stream and consumer design.

Keep the workflow small. Add a transform only when it creates a stable contract or removes sensitive data. Use Step Functions when a response has meaningful stages, such as validation, enrichment, approval, a reversible action, and recording the result. Add a timeout and failure branch to each remote call.

For incident routing, severity should come from a documented mapping. A service health notice affecting one Region can have different impact from a broad control-plane event. Combine event details with service ownership data rather than hard-coding the same team in many rules. Review routing changes with platform and application owners. Test duplicate, malformed, and delayed events. Give responders enough context to begin, with sensitive details behind authenticated tools.

## Comparison

| Service or pattern | Useful when | Operational concern |
|---|---|---|
| EventBridge bus | Many producers route to many targets | Rule coverage and target permissions |
| EventBridge Pipe | One source connects to one target | Source and target integration behavior |
| SNS topic | One publish fans out to subscribers | Subscriber failures and filtering |
| SQS queue | Consumers need a durable backlog | Age, retries, visibility, and dead-letter handling |
| Kinesis Data Streams | Independent consumers need a retained stream | Shard capacity, ordering scope, and lag |
| Step Functions | A response has multiple observable stages | State transitions, timeouts, and recovery |

:::predict Two incident consumers must each process every deployment event, but the current design sends both to one standard SQS queue and they alternate messages. Which messaging change fits?
Use a fan-out design that gives each consumer its own delivery path, such as an SNS topic with a separate queue subscription per consumer. A shared standard queue distributes work among consumers instead of giving each a copy. Preserve event IDs so retries can be handled idempotently.
:::

```oca-lab
{
  "id": "awsdop-029-branch",
  "type": "branch",
  "title": "Consumer delivery",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "Two teams each need every incident event, but both currently read from one standard queue and receive alternating records. What is the appropriate design?",
      "choices": [
        {
          "label": "Increase the number of readers on the same queue.",
          "verdict": "avoid",
          "outcome": "Readers still compete for each message.",
          "explain": "Adding readers to one queue distributes messages among consumers. Each team needs a separate delivery path."
        },
        {
          "label": "Give each team an independent subscription path, such as a topic with one queue per consumer, and preserve stable event IDs.",
          "verdict": "best",
          "outcome": "Each team receives an independent copy.",
          "explain": "Separate subscriptions let each team process and retry events without consuming another team’s copy.",
          "next": "second"
        }
      ]
    },
    "second": {
      "prompt": "Each queue receives a copy, but one consumer retries a failed record. What should the workflow preserve?",
      "choices": [
        {
          "label": "Use stable event identifiers and idempotent processing to make retries safe.",
          "verdict": "best",
          "outcome": "Duplicate delivery can be recognized safely.",
          "explain": "Tracking completed event identifiers lets each consumer avoid repeating a side effect."
        },
        {
          "label": "Drop the event identifier before processing.",
          "verdict": "avoid",
          "outcome": "Retries can repeat side effects.",
          "explain": "Without a stable identifier the consumer cannot reliably recognize retries of a prior event."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Using CloudTrail as application telemetry.** API audit records do not explain every business operation outcome.
- **Treating a standard queue as broadcast.** Consumers compete; use a fan-out design when each consumer needs a copy.
- **Selecting a stream for a simple backlog.** Match the service to ordering, replay, and consumer requirements.
- **Ignoring partial completion.** Record side effects and make retries idempotent.
- **Transforming away investigation context.** Preserve source identifiers and a protected audit reference.
- **Assuming the rule proves delivery.** Monitor target failures and consumer backlog independently.
:::

:::exam-lens Exam focus
- Distinguish event sources, routers, buffers, streams, and workflow orchestrators.
- Select SNS, SQS, Kinesis, Lambda, or Step Functions from delivery and processing needs.
- Explain fan-out, buffering, and independent-consumer tradeoffs.
- Include access control, retry behavior, dead-letter handling, and observability in a design.
:::

## Summary

- Choose a source that represents the operational fact being acted upon.
- EventBridge routes; SNS fans out; SQS buffers work; Kinesis serves retained streams.
- Lambda handles focused processing, while Step Functions exposes multi-stage workflows.
- Protect event context and make consumers resilient to duplicates and retries.
- Monitor each boundary from source publication through completed action.
