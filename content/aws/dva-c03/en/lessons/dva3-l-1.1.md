---
id: dva3-l-1.1
exam: dva-c03
exam_version: "DVA-C03, in use beginning 2026-12-01"
objective_ids: [dva3-1.1]
lang: en
title: "Application patterns on AWS: coupling, state, and sync versus async"
summary: How to choose between monolith, microservices, event-driven, choreography and orchestration, and why stateless, loosely coupled and asynchronous designs survive failure better.
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/aws-certification/latest/developer-associate-03/developer-associate-03-domain1.html
    title: "DVA-C03 exam guide, Domain 1 (AWS)"
    checked: 2026-12-13
    expect: ["tightly coupled", "loosely coupled", "AI-assisted development tools"]
  - url: https://docs.aws.amazon.com/lambda/latest/dg/lambda-invocation.html
    title: "Invoking Lambda functions (AWS Lambda)"
    checked: 2026-12-13
    expect: ["synchronous", "asynchronous"]
  - url: https://docs.aws.amazon.com/eventbridge/latest/userguide/eb-what-is.html
    title: "What is Amazon EventBridge?"
    checked: 2026-12-13
    expect: ["event bus"]
  - url: https://docs.aws.amazon.com/step-functions/latest/dg/welcome.html
    title: "What is Step Functions?"
    checked: 2026-12-13
    expect: ["state machine"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Order checkout stalls under synchronous downstream coupling
A small shop runs its web store as one large application on a single server. The order code, the invoice PDF generator and the email sender all live in the same process. On Black Friday the PDF generator slows down, the web threads wait for it, and customers see timeouts at checkout even though the payment already went through. Your lead asks you to propose a design where a slow invoice step cannot block an order. To do that you need the vocabulary of the first task in the developer exam: architectural patterns, state, coupling, and synchronous versus asynchronous calls.
:::

## Choose coupling, state, and sync versus async boundaries

### Monolith and microservices

A **monolithic** application ships as one unit. One deployment contains everything. That is simple to build and test at first, but a change to one feature means redeploying all of it, and one slow component can starve the rest.

A **microservices** design splits the application into small services, each owning one job and its own data, talking to each other over APIs or messages. Teams deploy services on their own schedule. The price is more moving parts: network calls fail, versions must stay compatible, and you need tracing to follow one request across services. On AWS, services are often built from AWS Lambda functions, containers on Amazon ECS or Amazon EKS, or a mix.

### Stateful and stateless

A **stateful** component keeps information about a client between requests inside its own memory or disk, for example a login session stored in the web server's RAM. If that server dies or the load balancer sends the next request to a different server, the state is gone.

A **stateless** component keeps nothing between requests. Any instance can serve any request, because everything it needs arrives with the request or sits in a shared store. Stateless components scale out by adding copies and recover by replacing a copy. AWS Lambda is built on this idea: each invocation may run in a different execution environment, so you must not rely on local memory or on the `/tmp` directory surviving. Put shared state in a service built for it: Amazon DynamoDB for records, Amazon ElastiCache for fast session data, Amazon S3 for files.

### Tight and loose coupling

Two components are **tightly coupled** when one needs the other to be up, at a known address, speaking an exact format, and answering quickly. If the invoice generator is called directly from the order code, the order code is tightly coupled to it.

Two components are **loosely coupled** when something sits between them, such as a queue, a topic or an event bus. The sender hands over a message and carries on. The receiver can be slow, offline for a few minutes, replaced or scaled without the sender knowing. Loose coupling is the main tool for fault tolerance on AWS.

### Synchronous and asynchronous

In a **synchronous** call the caller waits for the answer. A browser calling an API and waiting for the JSON response is synchronous. It is simple to reason about, but the caller inherits the callee's latency and failures.

In an **asynchronous** call the caller sends the request and does not wait for the result. The work is queued or handed to a service that processes it later. AWS Lambda supports both: with the `RequestResponse` invocation type the caller waits, with `Event` the service accepts the request, returns quickly and runs the function in the background, retrying on failure.

### Event-driven design, choreography and orchestration

In an **event-driven** architecture components react to events, which are records that something happened ("order created", "file uploaded"). Producers do not know who consumes them. Amazon EventBridge routes events from an **event bus** to targets by rules, Amazon S3 can emit events when objects change, and Amazon DynamoDB Streams emits changes to items.

When several services take part in one business process there are two coordination styles:

- **Choreography**: no central controller. Each service reacts to events and emits new ones. It is highly decoupled, but the overall flow is only visible by reading all the rules, which makes it hard to debug.
- **Orchestration**: a central coordinator calls each step in order, handles errors and keeps the state of the process. AWS Step Functions is the orchestrator: you define a **state machine** and it runs, retries and branches. The flow is visible in one place, but the coordinator is one more thing to design.

**Fanout** means one message goes to many consumers. Amazon SNS publishes one message to every subscribed queue, function or endpoint. Amazon EventBridge can send one event to up to several targets through matching rules.

### Comparison

| Choice | Prefer it when | Watch out for |
|---|---|---|
| Monolith | Small team, early product, simple deploys | One slow part hurts everything |
| Microservices | Independent teams, different scaling needs | Network failures, versioning, tracing |
| Synchronous call | The caller needs the answer now (login, price check) | Latency and failures propagate to the caller |
| Asynchronous call | Work can finish later (email, PDF, thumbnails) | You must handle retries, duplicates and status |
| Choreography | Few services, simple reactions | Hidden flow, hard to follow |
| Orchestration | Multi-step process with errors and compensation | Central definition to maintain |

## Decouple slow work without losing request visibility

Back to the shop. The goal: the order must be saved and confirmed fast, and the invoice must follow without blocking.

1. The order service writes the order to DynamoDB and publishes an `OrderCreated` event. It returns `201` to the customer immediately.
2. An EventBridge rule matches that event and sends it to an Amazon SQS queue named `invoice-jobs`.
3. A Lambda function reads from the queue, builds the PDF and stores it in S3.
4. If the function fails, the message returns to the queue and is retried. After a set number of failures it moves to a dead-letter queue for a human to inspect.

An EventBridge rule that does step 2 can be created with the AWS CLI v2:

```bash
aws events put-rule \
  --name order-created-to-invoice \
  --event-pattern '{"source":["shop.orders"],"detail-type":["OrderCreated"]}'

aws events put-targets \
  --rule order-created-to-invoice \
  --targets 'Id=invoice-queue,Arn=arn:aws:sqs:eu-west-1:111122223333:invoice-jobs'
```

The producer code publishes the event with the SDK. This Python (boto3) example shows the asynchronous hand-off:

```python
import json
import boto3

events = boto3.client("events")

def publish_order_created(order_id: str, total: str) -> None:
    events.put_events(
        Entries=[{
            "Source": "shop.orders",
            "DetailType": "OrderCreated",
            "Detail": json.dumps({"orderId": order_id, "total": total}),
            "EventBusName": "default",
        }]
    )
```

Now the Black Friday peak is harmless: the queue grows, the invoice consumers scale up or catch up later, and checkout latency no longer depends on the PDF step. The design also became stateless: any copy of the order service can handle any request because the order lives in DynamoDB, not in memory.

If the process grows more steps (reserve stock, charge card, send invoice, and undo the earlier steps when one fails), an orchestrator such as Step Functions fits better than a chain of events, because the failure path ("refund and release stock") is written down in one state machine.

:::predict A checkout API waits for invoice PDF generation before replying to the browser. What improves responsiveness without discarding invoice jobs?
Enqueue the invoice request asynchronously (for example with SQS) and return an accepted order reference immediately.
:::

:::warning Avoid chaining synchronous calls across flaky services
- **Storing session state in the instance.** A user logs in on one server, the next request lands on another, and the session is lost. Keep sessions in ElastiCache or DynamoDB, or use signed tokens that the client carries.
- **Calling every dependency synchronously.** One slow downstream service ties up all your threads or Lambda concurrency. Use a queue or event for anything the user does not need immediately.
- **Assuming exactly-once delivery.** Queues and event buses can deliver a message more than once. Consumers must be idempotent, which means processing the same message twice has the same effect as once.
- **Choreography without observability.** With many services reacting to each other's events nobody can see the full flow. Add tracing and correlation ids, or move the process to an orchestrator.
- **Treating Lambda `/tmp` or global variables as durable.** They may survive between invocations on a warm environment but are not guaranteed. Never rely on them for correctness.
- **Mixing the two terms.** Loose coupling is about dependencies between components. Asynchronous is about waiting. A synchronous call through an API can still be loosely coupled, and an asynchronous call to a hard-coded endpoint can still be tightly coupled.
:::

:::exam-lens Pick synchronous or asynchronous integration from requirements
- Pick the pattern that removes the failure or scaling problem in a short scenario: queue between producer and consumer, orchestration for multi-step flows with compensation.
- Recognize stateless design and say where shared state must live when you scale out.
- Tell fanout (SNS, EventBridge rules) apart from point-to-point queues (SQS).
- Decide between synchronous and asynchronous invocation from whether the caller needs the result.
- Know that Step Functions orchestrates and EventBridge routes events, and that asynchronous designs need idempotent consumers.

Key takeaways:

- Monoliths are simple, microservices scale and deploy independently but add network failure modes.
- Stateless components keep nothing between requests, so any copy can serve any request.
- Loose coupling through queues, topics and event buses isolates failures and absorbs spikes.
- Synchronous calls wait for the answer, asynchronous calls hand work off and continue.
- Choreography reacts to events, orchestration (Step Functions) controls a visible workflow.
- Assume at-least-once delivery and write idempotent consumers.
:::
