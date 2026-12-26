---
id: sap-l-1.1b
exam: sap-c03
exam_version: "exam guide for SAP-C03 (no version number or date shown on the guide pages read)"
objective_ids: [sap-1.1]
lang: en
title: "Scalable and loosely coupled architectures: elasticity, decoupling and stateless design"
summary: "Stateless instances can be replaced and added without losing user work. Queues turn bursts into backlog that consumers clear at their own pace. At least once delivery means every consumer must handle duplicates safely. Dead letter queues keep poison messages from stopping the flow. Queue age and depth are scaling signals, not only CPU."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/autoscaling/ec2/userguide/as-what-ec2-auto-scaling.html
    title: "Amazon EC2 Auto Scaling (AWS)"
    checked: 2026-12-10
    expect: ["auto scaling"]
  - url: https://docs.aws.amazon.com/AWSSimpleQueueService/latest/SQSDeveloperGuide/welcome.html
    title: "What is Amazon Simple Queue Service (AWS)"
    checked: 2026-12-10
    expect: ["simple queue service"]
  - url: https://docs.aws.amazon.com/sns/latest/dg/welcome.html
    title: "What is Amazon Simple Notification Service (AWS)"
    checked: 2026-12-10
    expect: ["simple notification service"]
  - url: https://docs.aws.amazon.com/step-functions/latest/dg/welcome.html
    title: "What is Step Functions (AWS)"
    checked: 2026-12-10
    expect: ["step functions"]
  - url: https://docs.aws.amazon.com/wellarchitected/latest/framework/welcome.html
    title: "AWS Well-Architected Framework (AWS)"
    checked: 2026-12-10
    expect: ["well-architected framework"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
An order processing platform polls a database every minute to find new orders. At month end the poller falls behind, duplicate orders appear when two workers read the same row, and a slow payment provider blocks the whole flow because every step waits in one synchronous chain. The team wants the platform to absorb bursts, process each order once, and let a downstream failure in one step retry without stopping unrelated orders. You need a design that scales horizontally and decouples the steps.
:::

## What you need to know

### Stateless tiers scale horizontally

Horizontal scaling works when instances are interchangeable. A stateless application server holds no session on local disk, no in memory queue that only it can see, and no uploaded file that exists only on its volume. Requests carry their state, sessions live in a shared store such as ElastiCache or DynamoDB, and files live in object storage. Any healthy instance behind a load balancer can then serve any request, the Auto Scaling group adds instances when demand rises, and a failed instance can be terminated and replaced without losing user work. The load balancer health check is part of the contract: it must test the condition that matters, such as the ability to reach the application dependency, not only whether a port is open.

Elasticity also needs sensible limits. Minimum capacity covers the baseline and keeps warm instances for sudden bursts. Maximum capacity protects cost and downstream connections. Target tracking on request count per target or on CPU keeps utilisation near a chosen level, while scheduled scaling handles predictable daily or month end peaks. Scaling policies react with a delay, so a design that must absorb a sharp spike needs headroom or a queue in front of the tier. The exam likes the contrast between scaling out, which adds instances, and scaling up, which replaces an instance with a larger one. Scaling out is the default cloud answer when the application is stateless, because it also removes a single point of failure.

### Decoupling with queues, topics and workflows

Loose coupling means the producer of work does not need the consumer to be available at the same moment. Amazon SQS holds messages until a worker is ready, smoothing bursts and isolating a slow consumer from the caller. Amazon SNS fans one event out to many subscribers, such as a queue, a Lambda function and an email endpoint, without the publisher knowing the list. Amazon EventBridge routes events from AWS services and applications by pattern to chosen targets. AWS Step Functions coordinates a sequence of steps with retries, timeouts and a visible execution history, which suits multi step order flows far better than a hand written polling loop.

Decoupling by itself does not guarantee correctness. A standard queue delivers at least once, so consumers must handle duplicates idempotently, for example by recording a processed order identifier before doing side effects. A FIFO queue preserves order for a defined scope and deduplicates within its window, at lower throughput. Visibility timeout must cover the processing time, and a dead letter queue captures messages that repeatedly fail so the main flow keeps moving and an operator can inspect the poison message. Step Functions adds its own retry and catch settings per state. The design point for the scenario is that each order becomes a message with an identifier, each step retries independently, and a payment outage delays only the orders waiting on payment.

### APIs and integration patterns that stay loosely coupled

Integration style should match the interaction. Synchronous request and response over an API suits a user waiting for an answer, provided timeouts, retries with backoff and circuit breaking behaviour are designed. Asynchronous messaging suits work that can complete after the caller has been acknowledged, such as invoice generation or image processing. Event driven integration suits reactions to facts that already happened, such as an order placed event stored in EventBridge or an S3 event notification that starts processing. Polling a database for new rows is the weakest pattern in this list: it couples the consumer to a schema, wastes queries, and creates the duplicate read problem in the scenario.

Contracts protect loose coupling over time. Version events and messages, keep identifiers stable, and make consumers tolerant of added optional fields. Schema registries and consumer contracts help when many teams produce and consume the same streams. Back pressure needs a deliberate answer: queue depth alarms trigger scaling of consumers, and if depth still grows, the design sheds or delays lower priority work rather than failing every request. Observability closes the loop. Queue age, consumer lag, retry counts and dead letter arrivals are the metrics that tell you whether decoupling is working or merely hiding an overload until the queue fills.

## How it works in practice

Rework the order flow as an asynchronous pipeline. The command block creates the scaling primitives first, then the queue that absorbs the burst.

```bash
aws autoscaling create-auto-scaling-group \
  --auto-scaling-group-name orders-web \
  --min-size 2 --max-size 20 --desired-capacity 4 \
  --vpc-zone-identifier subnet-111aaa,subnet-222bbb \
  --target-group-arns arn:aws:elasticloadbalancing:us-east-1:111122223333:targetgroup/orders/abc123
aws sqs create-queue --queue-name orders.fifo --attributes FifoQueue=true,ContentBasedDeduplication=false
```

Step 1: make the web tier stateless. Move sessions to a shared store, uploads to S3, and give the load balancer a health check that verifies the application can read its configuration. The Auto Scaling group now spans two subnets in different Availability Zones with a minimum of two instances.

Step 2: replace database polling with a queue. The intake service writes the order once, publishes a message with a stable order identifier, and returns an acceptance response immediately. Workers claim messages, process idempotently by checking the identifier, and delete the message only after the side effect succeeds.

Step 3: coordinate the multi step flow, or keep the steps as independent queue consumers with retries per step. Configure a dead letter queue for each processing queue, alarm on age of oldest message, and scale consumers from queue depth rather than from CPU alone.

Step 4: test the failure cases that motivated the redesign. Stop the payment step and confirm new orders still enter the queue. Send the same order message twice and confirm the second processing is a no-op. Terminate an instance mid burst and confirm the group replaces it while the queue absorbs the gap.

### Comparison

| Pattern | Use it when | Watch out for |
| --- | --- | --- |
| Synchronous API call | A caller needs the result now to continue | Timeouts, retries without backoff, cascading failure |
| Queue based work | Work can finish after acknowledgement, bursts occur | Duplicate delivery, so consumers must be idempotent |
| Publish and subscribe | One fact must reach many independent consumers | Subscriber lag and slow endpoints |
| Orchestrated workflow | Many steps with retries and a visible history | State size limits and long running step design |
| Database polling | Legacy constraint leaves no alternative | Wasted queries and duplicate reads |

### Worked review: verify the order boundary at every handoff

The reported duplicate is evidence that the present database poll does not define a safe ownership boundary. A queue can absorb a burst and let payment work retry independently, but message delivery alone does not guarantee that a business effect occurs once. Give each order a stable identifier, make the consumer record or check that identifier before applying the effect, and make a repeated delivery return the already known result. In a staging rehearsal, pause the payment dependency while continuing to accept new orders; queue depth and oldest-message age should rise visibly, while unrelated orders remain accepted. Restore the dependency and verify workers drain the backlog without creating duplicate charges. Also inspect the dead-letter path for a deliberately invalid message and confirm an operator can identify, correct, and replay it under the documented procedure. These checks connect horizontal scaling and decoupling to observable behavior. They avoid treating a queue, retry setting, or workflow diagram as proof of exactly-once business processing.

:::predict At month end the order queue grows while payment calls time out, and replaying one message creates a second order record; what should the team change and measure before rollout?
Give every order a stable idempotency key and make the consumer detect an already completed effect before writing or charging again. Keep payment retries isolated from intake, monitor oldest-message age and queue depth, and rehearse a dependency outage followed by backlog recovery to confirm unrelated orders continue and duplicates do not recur.
:::

```oca-lab
{
  "id": "sap-c03-order-decoupling-recovery",
  "type": "branch",
  "title": "Keep order intake available during a payment outage",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "The monthly import raises order volume, payment requests time out, and database polling has begun to lag. What is the first design action?",
      "choices": [
        {
          "label": "Put accepted orders on a queue with stable order IDs, then let payment workers retry independently.",
          "verdict": "best",
          "outcome": "Intake can acknowledge durable work while a payment slowdown is isolated to its consumer backlog.",
          "explain": "A queue absorbs bursts and separates the caller from a downstream dependency. Stable IDs are needed because retries or duplicate delivery can still occur.",
          "next": "second"
        },
        {
          "label": "Increase the polling rate and extend the synchronous request timeout so each order waits for payment.",
          "verdict": "avoid",
          "outcome": "More database reads add pressure while callers remain coupled to the provider that is already timing out.",
          "explain": "Faster polling does not fix contention between workers and longer waits do not isolate payment failure. Decoupled work and controlled retries address the evidence."
        }
      ]
    },
    "second": {
      "prompt": "After queueing, the same order message is delivered again during recovery. Which verification belongs in the consumer?",
      "choices": [
        {
          "label": "Assume the queue guarantees one delivery and close the incident if the message is acknowledged.",
          "verdict": "avoid",
          "outcome": "A duplicate can still reach the consumer, and an acknowledgement does not prove that the order was processed once.",
          "explain": "The application must tolerate duplicate delivery rather than infer an exactly-once business result from queue acknowledgement. Verify the effect and its idempotency record."
        },
        {
          "label": "Check a stable idempotency record before applying the order or payment effect, and inspect backlog age during replay.",
          "verdict": "best",
          "outcome": "The repeat delivery does not repeat the business effect, and operators can see whether recovery is draining the queue.",
          "explain": "Queue delivery and retries can repeat a message. The consumer must make repeated processing safe, while age and depth show the state of recovery."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- Keeping session or uploaded files on local disk, which blocks horizontal scaling and loses data when an instance is replaced.
- Assuming a standard queue delivers exactly once. It does not, so non idempotent consumers create duplicate orders.
- Setting a visibility timeout shorter than processing time, which redelivers a message while it is still being worked on.
- Scaling only on CPU and missing the real signal, which is queue depth and age.
- Letting a slow downstream step block intake, instead of isolating it behind its own queue with retries.
:::

:::exam-lens Exam focus
- Make application tiers stateless so instances can be added, removed and replaced freely.
- Use queues to absorb bursts and topics or event buses to fan out without coupling publishers to consumers.
- Design idempotent consumers, dead letter queues and visibility timeouts for message systems.
- Scale consumers from queue signals and web tiers from request load, with cost protecting maximums.
- Reserve synchronous calls for interactions where the caller truly needs the answer.
:::

## Summary

- Stateless instances can be replaced and added without losing user work.
- Queues turn bursts into backlog that consumers clear at their own pace.
- At least once delivery means every consumer must handle duplicates safely.
- Dead letter queues keep poison messages from stopping the flow.
- Queue age and depth are scaling signals, not only CPU.
