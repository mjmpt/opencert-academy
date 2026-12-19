---
id: pcd-l-1.1b
exam: gcp-pcd
exam_version: "English exam guide PDF, no version number or date printed"
objective_ids: [gcp-pcd-1.1]
lang: en
title: "Design APIs and asynchronous service flows"
summary: "Choose API front doors, request controls, messaging, event routing, and orchestration from the interaction contract."
origin: ai-draft
sources:
  - url: https://cloud.google.com/api-gateway/docs/about-api-gateway
    title: "About API Gateway (Google Cloud)"
    checked: 2026-12-19
    expect: ["well-defined REST API", "traffic management, authorization, and monitoring"]
  - url: https://cloud.google.com/pubsub/docs/pubsub_overview
    title: "What is Pub/Sub (Google Cloud)"
    checked: 2026-12-19
    expect: ["asynchronous and scalable messaging service", "decouples services"]
  - url: https://cloud.google.com/workflows/docs/overview
    title: "Workflows overview (Google Cloud)"
    checked: 2026-12-19
    expect: ["fully managed orchestration platform", "a series of steps"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A regional utility exposes outage estimates to its mobile application and several partner systems. A spike in mobile requests should not prevent partners from accessing the API. When a new outage report arrives, the system must notify subscribers, update a search index, and send a customer message. The teams need clear request controls and independent background processing.

## What you need to know

### Keep the public API contract stable

An API is a contract between a caller and a service. Define the resources, methods, authentication, error behavior, and response fields that callers rely on. A stable public contract lets the implementation change while client applications continue to work. REST APIs commonly expose resources through HTTP methods. gRPC is useful for service communication that benefits from generated clients and protocol buffers. The right choice depends on caller support, compatibility requirements, payloads, and operational needs.

An API gateway provides a managed front door for APIs. API Gateway presents a consistent REST API and can handle traffic management, authorization, logging, and monitoring for supported configurations. Apigee provides a broader API management platform for API products, developer access, policies, and lifecycle needs. Do not select a gateway by product name alone. Confirm which control is required and whether the backend interface and authentication model are supported.

Authentication answers who or what is making a call. Authorization determines what that identity may do. Validate credentials at a suitable boundary, then apply access checks to the requested operation. Do not treat a rate limit as an identity check or an authenticated caller as automatically authorized for every resource.

### Bound request load and isolate failures

Rate limits and quotas protect an API from accidental or abusive request volume and give downstream systems a predictable workload. Set limits from observed capacity, customer commitments, and the cost of processing. A limit that is too low blocks legitimate bursts. A limit that is too high fails to protect the service. Return a clear retry response when a caller exceeds a limit, and document whether clients may retry and when.

The gateway can apply some request policies, but application-level controls still matter. Validate input, set deadlines, bound concurrent work, and return errors that distinguish invalid requests from temporary service failures. Use metrics and logs to identify which client, route, or dependency causes pressure. Avoid logging credentials or sensitive request bodies.

Synchronous calls couple availability and latency. If service A waits for service B, a slow B delays A and may tie up A's request capacity. Asynchronous messaging separates the producer from the consumer. Pub/Sub lets publishers send messages without waiting for each subscriber to process them. A topic can distribute events to multiple subscriptions. Consumers should handle duplicate delivery safely, use acknowledgments correctly, and make processing idempotent where a repeated event could otherwise create duplicate effects.

Cloud Tasks is designed for asynchronous task dispatch where a service needs controlled delivery to an endpoint. Pub/Sub is suitable for event distribution to one or more interested subscribers. Eventarc routes events from supported Google Cloud and other sources to configured destinations through triggers. A source event describes something that happened. The trigger filters which event types should reach a receiver. Choose by delivery contract and fan-out needs rather than assuming all asynchronous products are interchangeable.

### Orchestrate sequences separately from event transport

Workflows coordinates a sequence of service calls and state transitions. It can call Google Cloud services through connectors or invoke HTTP endpoints. Use it when the process has explicit ordered steps, conditions, waits, retries, or a need to inspect a durable execution. Keep business logic and complex transformations in application code. A workflow definition should describe control flow and service calls, not become a substitute for an application runtime.

Cloud Scheduler starts work on a time schedule. Eventarc reacts to an event. Cloud Tasks dispatches controlled tasks. Pub/Sub distributes messages to subscribers. Workflows coordinates a multi-step process. These tools can be combined. For example, Scheduler can start a workflow that calls an export service and then a notification service. Eventarc can start a workflow after a storage event. Pub/Sub can distribute the same outage update to search and notification consumers.

| Need | Suitable building block | Design question |
|---|---|---|
| Stable REST facade and managed API policies | API Gateway or Apigee | Which API management and policy features are required? |
| Event fan-out to independent consumers | Pub/Sub | Can each consumer process events idempotently and at its own pace? |
| Route supported source events to a receiver | Eventarc | Which event type, filters, and destination are needed? |
| Controlled asynchronous task delivery | Cloud Tasks | What retry, scheduling, and dispatch control does the endpoint need? |
| Ordered service calls with conditions and waits | Workflows | Which steps, inputs, and failure paths must be observable? |

## How it works in practice

For the outage platform, keep the mobile and partner REST contract in a gateway-backed API. Authenticate each caller and apply a quota appropriate to its account. The request service stores the outage report, then publishes an event containing a report identifier and event version. Do not put an entire customer record in a broadly distributed message when consumers can fetch only the fields they need.

Create separate subscriptions for search indexing and customer notifications. Each consumer acknowledges a message only after its work reaches the required durable point. Make the side effects safe to repeat. If notification delivery is retried after a timeout, use an idempotency key derived from the event identifier so a second attempt does not send an unintended duplicate.

Use Eventarc when an event originates in a supported Google Cloud service, such as a new storage object, and should invoke an event receiver. Use Workflows when a response requires explicit coordination. The team can model a process such as: load report, check service status, call a notification endpoint, record completion. A failed step should have a defined retry or compensation path. Messaging transports work; the workflow encodes the sequence.

Before enabling production traffic, test the contract and failure behavior:

```text
1. Send a valid API request with a test identity.
2. Verify an unauthorized identity is rejected before application work begins.
3. Generate a burst and confirm the configured quota response.
4. Publish one outage event and observe each intended subscription.
5. Replay the same event and confirm idempotent processing.
6. Make one downstream dependency unavailable and inspect retry and error telemetry.
```

The test checks the system boundary rather than a single happy-path request. It also distinguishes a caller limit from a dependency outage. Both can cause errors, but the remediation differs.

## Common pitfalls

- Using synchronous fan-out for work that can be processed independently. A slow notification provider should not hold the outage API open.
- Assuming Pub/Sub and Cloud Tasks have the same delivery contract. Select based on event distribution or controlled task dispatch.
- Treating Eventarc as an arbitrary message bus. Verify that the source event and destination are supported.
- Using Workflows for complex computation that is easier to implement and test in a service.
- Setting quotas without considering legitimate bursts, customer tiers, or backend capacity.
- Assuming authentication provides authorization. Check the caller's permitted action on the requested resource.

## Exam focus

- Distinguish API gateway duties from application logic and identity authorization.
- Choose synchronous calls, Pub/Sub, Eventarc, or Cloud Tasks from the required delivery and coupling model.
- Use Workflows to make a multi-step service process explicit and observable.
- Account for retries, duplicate messages, idempotency, and the capacity limits of downstream systems.
- Select rate limits and error behavior that protect a service while allowing legitimate callers to recover.

## Summary

- A stable API contract separates callers from backend implementation changes.
- Gateways manage an API boundary, while application code retains domain behavior and authorization decisions.
- Pub/Sub distributes events asynchronously; consumers must account for repeat processing.
- Eventarc routes selected source events, and Cloud Tasks dispatches controlled tasks.
- Workflows coordinates ordered service calls and failure paths.
