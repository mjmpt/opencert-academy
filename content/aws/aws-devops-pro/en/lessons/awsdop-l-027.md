---
id: awsdop-l-027
exam: aws-devops-pro
exam_version: DOP-C02
objective_ids:
- awsdop-4-3
lang: en
title: Route operational events across accounts
summary: Design EventBridge routing that separates event producers from operational consumers.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/aws-certification/latest/devops-engineer-professional-02/devops-engineer-professional-02-domain4.html
  title: DOP-C02 Domain 4 task statements (AWS)
  checked: '2026-12-13'
  expect:
  - Automate monitoring and event management of complex environments
  - Event-driven, asynchronous design patterns
- url: https://docs.aws.amazon.com/eventbridge/latest/userguide/eb-what-is.html
  title: What Is Amazon EventBridge? (AWS)
  checked: '2026-12-13'
  expect:
  - loosely-coupled software systems
  - zero or more targets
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
A retail platform runs order services in six AWS accounts. Each team has created its own alert Lambda, so an incident rule must be copied and updated repeatedly. The operations group needs one managed event path that can notify responders and open a work item without making the application teams depend on one another.
:::

## What you need to know

### Events, buses, and targets

An event describes something that happened, such as a deployment state change or a service health notification. A producer emits the event and a consumer reacts to it. This asynchronous boundary lets the producer continue without waiting for every consumer. EventBridge event buses route events from sources to zero or more targets according to rules. A target can be a notification service, function, queue, workflow, or another supported destination. Producers and consumers can therefore change independently, provided the event contract remains useful.

An event bus is useful when many producers need to reach many consumers. A rule contains an event pattern and one or more targets. Patterns match event fields such as source, detail type, account, or selected detail values. Treat the pattern as a filter, not as a guarantee that the payload contains every field your target expects. Test representative events, including missing optional fields and unexpected values. The target should validate input and handle malformed records without exposing sensitive data in logs.

EventBridge Pipes address a different shape. A pipe connects one source to one target and can filter, enrich, and transform records along the way. Choose a bus for broad routing and fan-out. Choose a pipe for a point-to-point flow such as reading a stream and invoking one processor. Pipes and buses can be combined when a point-to-point source must feed an organizational event bus. This distinction prevents a common design error: building a custom router when the requirement is a direct source-to-target integration.

### Account boundaries and ownership

A centralized operations account can receive selected events from workload accounts. Resource policies and target permissions determine which accounts may publish or invoke a destination. Grant only the required principals and actions. A rule that matches an event does not itself grant permission to invoke its target. When cross-account routing fails, inspect the event bus policy, rule target configuration, and target resource policy separately.

Establish ownership for the event schema, rule, destination, and response. Account teams should know which event fields are stable and who can change them. Central operators should avoid making every application publish an internal implementation detail. Prefer a concise event contract that identifies the affected service, environment, severity, and a link or identifier for further investigation. Avoid embedding credentials, customer records, or large diagnostic blobs. Send a reference to protected detail when responders need it.

### Delivery and failure handling

A successful rule match is only one part of delivery. The target can reject an invocation, lack permission, or be unavailable. Configure and monitor retry and failure handling supported by the selected target integration. For important processing, send failed deliveries to a dead-letter queue when the integration supports it, alarm on the queue, and document a safe replay procedure. A replay may repeat work, so handlers should be idempotent where possible. That means processing the same event twice does not create duplicate tickets or perform a repeated destructive change.

Event delivery should be treated as at least once unless the specific service contract establishes otherwise. Do not equate asynchronous delivery with exactly-once business effects. Include a stable event identifier in downstream records and use conditional writes or deduplication where duplicate action matters. Measure end-to-end delay, failed invocations, queue age, and unprocessed records. A green producer metric cannot prove that the operational workflow completed.

## How it works in practice

A platform team routes selected deployment failures from workload accounts to a central operations bus. The central bus fans out to an SNS topic for human notification and an SQS queue for durable ticket processing. The queue consumer validates the event, adds ticket metadata, and records the event identifier before creating the ticket. The application deployment does not wait for those consumers.

A rule pattern can narrow the stream to failed pipeline state changes:

```json
{
  "source": ["aws.codepipeline"],
  "detail-type": ["CodePipeline Pipeline Execution State Change"],
  "detail": {
    "state": ["FAILED"]
  }
}
```

This is illustrative pattern structure. Confirm the exact event source and detail fields against the event emitted in the target Region before deployment. Capture a real sample in a nonproduction account, then use the EventBridge sandbox or an equivalent test to confirm matching and nonmatching cases. Include a success event, a failure event, and a failure event for a pipeline that should not page this team.

Deploy the bus, rule, queue, topic, and policies through reviewed infrastructure code. First apply the bus policy that permits only the known workload accounts to publish the intended event classes. Then deploy target permissions and the rule. Use a staged rollout: enable one account, verify delivery and failure metrics, and add the remaining accounts. Keep a test rule or controlled event path for periodic verification. An event pattern change can silently stop matching after a producer changes its schema, so monitor event volume and alert on an unexpected drop.

The queue consumer should separate notification from durable work. SNS informs responders quickly; SQS buffers ticket creation through a short outage in the ticket integration. Set an appropriate visibility timeout and retry behavior for the consumer. Route repeatedly failing messages to a dead-letter queue and alert on its visible message count. Restrict access to the queue and logs because events may contain internal identifiers. Document how to inspect a failed message, correct the cause, and redrive it without duplicating an existing ticket.

For high-volume sources, avoid sending every low-value event to a human channel. Use event patterns to select actionable states, and route informational records to a lower-cost analysis path. A threshold notification can include the account, Region, pipeline, and execution identifier. It should not claim a recovery succeeded unless a later event confirms that outcome. Keep notification content concise and link to authenticated operational views.

## Comparison

| Requirement | Event bus rule | EventBridge Pipe |
|---|---|---|
| Many sources to many destinations | Strong fit for routing and fan-out | Not its primary shape |
| One source to one destination | Possible, but may add an unnecessary bus rule | Direct point-to-point fit |
| Filter and transform before delivery | Rule patterns and target input transformation | Filtering, enrichment, and transformation |
| Central cross-account event intake | Common event-bus design | Can feed a bus as a target |

:::predict A workload account publishes deployment events to the operations bus, and the rule matches, but the ticket target has no new work item. Where should the operator investigate?
Inspect target delivery status and permissions independently from the event pattern. Check the target role or resource policy, failed invocation records, and any configured dead-letter destination. A successful rule match establishes routing eligibility, not completion by the ticket system.
:::

```oca-lab
{
  "id": "awsdop-027-branch",
  "type": "branch",
  "title": "Event delivery",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "An EventBridge rule matches a deployment event, but the operations target reports no completed work item. What should the owner inspect?",
      "choices": [
        {
          "label": "Broaden the event pattern to match more deployment events.",
          "verdict": "avoid",
          "outcome": "More events may match without reaching the target.",
          "explain": "The observed event already matched. Expanding the rule leaves permissions and delivery failures unresolved."
        },
        {
          "label": "Check target permissions and delivery failures, then review the configured failure destination and downstream completion.",
          "verdict": "best",
          "outcome": "The operator can identify where delivery stopped.",
          "explain": "A match establishes event selection. Target permissions and failure records establish whether invocation succeeded.",
          "next": "second"
        }
      ]
    },
    "second": {
      "prompt": "Target invocation is now successful, but the ticket system still has no work item. What should the owner check next?",
      "choices": [
        {
          "label": "Check downstream acknowledgement and completion separately from target invocation.",
          "verdict": "best",
          "outcome": "The gap is localized to downstream processing.",
          "explain": "The acknowledgement and resulting ticket identify whether the receiving system completed its work."
        },
        {
          "label": "Treat successful invocation as proof the ticket was created.",
          "verdict": "avoid",
          "outcome": "Invocation does not confirm downstream completion.",
          "explain": "A target can accept a request while its ticket creation step fails."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Treating a rule match as successful processing.** Track target failures and downstream completion separately.
- **Granting broad publish permissions.** Limit bus policies to required accounts and event classes.
- **Assuming the example payload is universal.** Capture and test actual events from the service and Region.
- **Sending every event to a pager.** Filter for actionable conditions and route routine records elsewhere.
- **Ignoring duplicates.** Make consumers idempotent or deduplicate by a stable event identifier.
- **Leaving failed delivery without an owner.** Alarm on dead-letter queues and define a replay procedure.
:::

:::exam-lens Exam focus
- Select a bus for many-to-many routing and a pipe for point-to-point integration.
- Explain how event patterns select events and targets perform downstream work.
- Identify permissions required at both the event bus and destination.
- Design asynchronous handling with retries, durable buffering, and observable failures.
:::

## Summary

- EventBridge separates event producers from consumers through asynchronous routing.
- Event buses support broad routing; Pipes support a single-source, single-target flow.
- A rule match does not prove that the target completed its work.
- Cross-account policies, destination permissions, and monitoring are separate controls.
- Durable processing needs duplicate handling, failure visibility, and a replay plan.
