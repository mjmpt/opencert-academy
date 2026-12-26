---
id: lpidev-l-001
exam: lpi-devops-200
exam_version: 2.0 (objectives 2.0.0)
objective_ids:
- lpi-devops-200-701.1
lang: en
title: Service boundaries, APIs, and request flow
summary: Design service boundaries and request paths that remain understandable during growth and failure.
origin: ai-draft
sources:
- url: https://www.lpi.org/our-certifications/exam-701-objectives/
  title: Exam 701 objectives, version 2.0.0 (LPI)
  checked: '2026-12-13'
  expect:
  - Understand and design service based applications
  - Understand common API concepts and standards
- url: https://learn.microsoft.com/en-us/azure/architecture/guide/architecture-styles/microservices
  title: Microservices architecture style (Microsoft)
  checked: '2026-12-13'
  expect:
  - independently deployable
  - bounded context
- url: https://learn.microsoft.com/en-us/azure/architecture/microservices/design/api-design
  title: API design (Microsoft)
  checked: '2026-12-13'
  expect:
  - Most public APIs use REST over HTTP
  - API gateway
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
A regional meal delivery company has one application that handles menus, orders, driver dispatch, and customer notifications. A menu release now requires a full application deployment, and a slow dispatch query delays checkout. The engineering team must decide how to divide responsibilities without creating a web of fragile dependencies.
:::

## What you need to know

### Choose boundaries around business capabilities

A service is a deployable unit that owns a capability and exposes a defined interface. A service boundary should reflect a cohesive set of rules and data, such as order acceptance or driver assignment. Microservices are one way to implement a service based architecture. They are not simply small processes. If two proposed services must change together for every feature, their boundary may be artificial. A modular monolith can preserve clear internal boundaries while keeping deployment and transactions simpler.

A bounded context is a boundary within which a domain model and its terms have a consistent meaning. “Customer” can mean a billing identity in one context and a delivery recipient in another. Making those meanings explicit prevents shared tables and ambiguous APIs from coupling otherwise independent teams. Each service should own its data. Other services ask through an API or consume events rather than directly editing its tables.

The cost of a network boundary is real. Calls can time out, arrive late, fail after the caller has sent a request, or return an error while the remote service continues work. A local function call does not have those failure modes. A service split should therefore solve a concrete ownership, scaling, reliability, or delivery problem that outweighs distributed operation costs.

### Shape an API around a stable contract

An API contract defines operations, inputs, outputs, errors, authentication expectations, and compatibility rules. REST commonly uses resource-oriented paths and HTTP methods. JSON is a common representation, but JSON alone does not make an interface RESTful. Clients should rely on documented behavior rather than internal database names or implementation details.

A gateway can provide a single client entry point, route requests, and apply shared controls. It should not become the home for all business decisions. The service that owns a rule should enforce it. For example, an order service validates whether an order can be accepted. A gateway may authenticate a request and route it, but a client must not bypass order invariants by calling a different endpoint.

Design responses to distinguish success from failure. Use stable error codes and useful messages that do not disclose secrets. Set explicit timeouts. Retry only when the operation is safe to retry or has an idempotency mechanism. A payment or order submission may need an idempotency key so that a client retry after a dropped response does not create duplicate work. Versioning and additive fields can help clients evolve, but a “breaking change” still requires a migration plan for all consumers.

### Treat data, sessions, and transactions deliberately

A service should be authoritative for the data it owns. This avoids multiple components writing the same record under different assumptions. A request that crosses services cannot usually rely on a single local database transaction. If an order is accepted and a later driver assignment fails, the system needs a recovery policy, such as retrying assignment, marking the order pending, or issuing a compensating action.

Keep process memory disposable. A process may restart or a platform may route the next request to another instance. Store durable state in a database or backing service, and store session state in a shared session service or a signed client token when the security model permits it. Tokens should contain only appropriate claims, have bounded lifetimes, and be validated on each request. Do not rely on sticky routing as the only way to preserve a user's workflow.

### Design for concurrency and failure

Concurrent requests can update the same inventory or order. Use database constraints, transactions, optimistic version checks, or explicit locking where justified. A read followed by a write is not automatically atomic. Decide what happens when two requests race and test the invariant under concurrent load. Monitoring should expose latency, error rate, saturation, and business outcomes. A health endpoint can report whether a process is alive, while a readiness signal can indicate whether it should receive traffic. These signals have different operational meanings.

## How it works in practice

The team maps the checkout flow before extracting anything. It identifies menu read, order creation, payment authorization, dispatch, and notification as separate responsibilities, then marks which calls are synchronous and which can be asynchronous. It keeps menu and order data owned by their respective modules. Dispatch receives an event after an order is accepted, so a temporary dispatcher outage does not block the customer response. The order remains visibly pending until the event is processed.

A simplified contract might look like this:

```http
POST /v1/orders
Idempotency-Key: 8d74f6c1
Content-Type: application/json

{"menuId":"m-204","items":[{"sku":"soup-1","quantity":2}]}
```

The service validates quantities and menu availability, records the request under the idempotency key, and returns an order identifier and status. Repeating the request with the same key returns the existing result rather than creating another order. The service does not promise that dispatch has already assigned a driver if the response says `accepted`.

Before splitting deployment units, the team checks whether each proposed service can be built, tested, and deployed independently. It lists each API consumer, data owner, timeout, retry policy, and dashboard. It also confirms that access control is enforced at the service boundary. A diagram that shows only successful arrows is incomplete. Add failure paths: payment rejected, dispatch unavailable, duplicate event, and notification delayed.

The team can use a gateway for external routing while keeping service calls private. It sets request limits at the edge, validates identity, and records correlation identifiers. Each service logs the identifier with its own operation so operators can follow one request without logging card data or session secrets. Dashboards show both technical measures and outcomes such as accepted orders waiting for dispatch.

| Design choice | Useful when | Main cost to manage |
|---|---|---|
| Modular monolith | One team needs clear boundaries with simple deployment | Modules can erode unless dependencies are enforced |
| Independently deployed services | Teams need separate ownership or scaling | Network failures, deployment coordination, and observability |
| Synchronous API call | Caller needs an immediate decision | Latency and dependency availability affect the request |
| Asynchronous event | Work can complete later and needs buffering | Duplicates, ordering, and eventual consistency need handling |


### Worked diagnostic: duplicate orders after a timeout

A support ticket reports that one customer received two orders after the checkout page timed out. The request log shows the first `POST /v1/orders` reached the order service, but the client did not receive its response. A second request followed with a different idempotency key. The database contains two valid order identifiers, and dispatch has accepted both events. This evidence points to a retry contract failure, not a duplicated database row or a dispatch bug. The order service cannot infer that two requests represent the same intent when their keys differ.

First preserve both correlation identifiers, request timestamps, order records, and event identifiers. Confirm whether the customer intentionally submitted a second order before taking corrective action. For new requests, the client should reuse the same idempotency key for retries of one submission, and the order service should return the recorded result for that key. Do not delete one order by editing a shared table. Use the supported cancellation path so payment, dispatch, and customer notification owners can reconcile their records. Then add a test that simulates a response loss after the write and verifies a repeated request does not create another order. Track duplicate-order reports and idempotency conflicts after the fix.

The diagnostic separates a network timeout from proof that the operation failed. A timeout describes what the caller observed. It does not show whether the service committed the request. The service's durable record and event trace are the evidence for that decision.
:::predict Evidence: the first request created an order, its response was lost, and the retry used a different idempotency key. What should the operator verify before correcting the duplicate?
Confirm customer intent and trace both orders across payment and dispatch using their IDs and event records. Do not delete a row directly. Correct through the supported cancellation workflow, then test retries with a stable key.
:::

```oca-lab
{
  "id": "lpidev-l-001-idempotent-order-recovery",
  "type": "branch",
  "title": "Trace a repeated order safely",
  "prompt": "Use request and service evidence to decide how to handle a duplicate order report.",
  "start": "request",
  "nodes": {
    "request": {
      "prompt": "The first order request reached the service, but its response timed out. The retry has a new idempotency key and created a second order. What is the next step?",
      "choices": [
        {
          "label": "Delete the newer database row directly and tell dispatch to ignore it.",
          "verdict": "avoid",
          "outcome": "Downstream payment and dispatch state may remain inconsistent.",
          "explain": "A database edit bypasses the service owner and can leave other records or events active."
        },
        {
          "label": "Trace both order IDs and events, confirm customer intent, then use the supported cancellation or reconciliation path.",
          "verdict": "best",
          "outcome": "The correction accounts for downstream owners and preserves a record.",
          "explain": "A lost response does not prove the write failed. Use durable service evidence before correcting state.",
          "next": "retry"
        },
        {
          "label": "Retry again with another new key to see whether the service is responsive.",
          "verdict": "avoid",
          "outcome": "Another request could create additional work.",
          "explain": "Do not use a new key to test whether an earlier write succeeded."
        }
      ]
    },
    "retry": {
      "prompt": "The incident is reconciled. What change should prevent the same failure mode?",
      "choices": [
        {
          "label": "Have retries for one submission reuse its idempotency key and test the lost-response case.",
          "verdict": "best",
          "outcome": "The service can return the prior result for a repeated intent.",
          "explain": "Exercise the case where the write succeeds but the response is lost, and verify one durable order."
        },
        {
          "label": "Increase the client timeout and remove idempotency handling.",
          "verdict": "avoid",
          "outcome": "Longer waits do not remove ambiguous outcomes.",
          "explain": "A timeout can still occur after a successful write, so retry safety remains necessary."
        },
        {
          "label": "Make dispatch reject every order with a similar customer and time.",
          "verdict": "avoid",
          "outcome": "Legitimate separate orders may be rejected.",
          "explain": "Duplicate detection should use the operation identity and service contract, not a broad time-based guess."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Splitting by technical layer.** A database service and a business-logic service can force every feature across the same boundary. Group behavior by capability and ownership.
- **Sharing writable tables.** Multiple services then depend on schema details and can violate each other's rules. Assign one owner and publish a contract.
- **Retrying every failure.** A timed-out write may have succeeded remotely. Use bounded retries and idempotency where duplicate effects matter.
- **Storing sessions only in process memory.** Restarts and load balancing lose that state. Use an appropriate shared or client-carried mechanism.
- **Calling a gateway a security boundary.** Internal callers may bypass it. Enforce authorization and validation where the protected operation is performed.
:::

:::exam-lens Exam focus
- Decide whether a service boundary creates independent ownership or only adds network complexity.
- Recognize resource-oriented API contracts and stable error behavior.
- Explain why service-owned data reduces coupling.
- Distinguish process health from readiness to receive work.
- Identify retry and concurrency risks in distributed requests.
:::

## Summary

- Service boundaries should follow cohesive capabilities and explicit data ownership.
- APIs define behavior and compatibility, not just a JSON format.
- Network calls can fail in ways local function calls do not.
- Keep durable and session state outside disposable process memory when required.
- Model duplicate requests, concurrency, and partial failure as normal design cases.
