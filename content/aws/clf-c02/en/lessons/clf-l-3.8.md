---
id: clf-l-3.8
exam: clf-c02
exam_version: "exam guide revision 1.3 (2026-10-29), latest on the revisions page"
objective_ids: [clf-3.8]
lang: en
title: "Other in-scope services: messaging, business apps, developer tools, end-user computing and IoT"
summary: "SQS, SNS and EventBridge for decoupling, Amazon Connect and Amazon SES for business needs, CodeBuild, CodePipeline and X-Ray for developers, WorkSpaces, Amplify and AWS IoT Core."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/aws-certification/latest/cloud-practitioner-02/cloud-practitioner-02-domain3.html
    title: "CLF-C02 exam guide, Domain 3: Cloud Technology and Services"
    checked: 2026-12-24
    expect: ["amazon workspaces secure browser", "aws codebuild, aws codepipeline, and aws x-ray", "Amazon Simple Queue Service", "Amazon Simple Notification Service", "Amazon EventBridge"]
  - url: https://docs.aws.amazon.com/xray/latest/devguide/xray-sdk-daemon-timeline.html
    title: "X-Ray SDK and Daemon Support timeline (AWS documentation)"
    checked: 2026-12-24
    expect: ["Maintenance mode", "security issues only", "OpenTelemetry"]
  - url: https://docs.aws.amazon.com/AWSSimpleQueueService/latest/SQSDeveloperGuide/welcome.html
    title: "What is Amazon Simple Queue Service? (AWS documentation)"
    checked: 2026-12-24
    expect: ["queue"]
  - url: https://docs.aws.amazon.com/sns/latest/dg/welcome.html
    title: "What is Amazon SNS? (AWS documentation)"
    checked: 2026-12-24
    expect: ["publish"]
  - url: https://docs.aws.amazon.com/connect/latest/adminguide/what-is-amazon-connect.html
    title: "What is Amazon Connect? (AWS documentation)"
    checked: 2026-12-24
    expect: ["contact center"]
  - url: https://docs.aws.amazon.com/ses/latest/dg/Welcome.html
    title: "What is Amazon SES? (AWS documentation)"
    checked: 2026-12-24
    expect: ["email"]
  - url: https://docs.aws.amazon.com/workspaces/latest/adminguide/amazon-workspaces.html
    title: "What is WorkSpaces? (AWS documentation)"
    checked: 2026-12-24
    expect: ["virtual"]
  - url: https://docs.aws.amazon.com/amplify/latest/userguide/welcome.html
    title: "What is AWS Amplify Hosting? (AWS documentation)"
    checked: 2026-12-24
    expect: ["builds, hosts, and scales your web app"]
  - url: https://docs.aws.amazon.com/iot/latest/developerguide/what-is-aws-iot.html
    title: "What is AWS IoT? (AWS documentation)"
    checked: 2026-12-24
    expect: ["devices"]
  - url: https://docs.aws.amazon.com/AWSSimpleQueueService/latest/SQSDeveloperGuide/sqs-resources-required-process-messages.html
    title: "Resources required to process Amazon SQS messages (AWS documentation)"
    checked: 2026-12-24
    expect: ["ApproximateNumberOfMessagesVisible", "approximate"]
  - url: https://docs.aws.amazon.com/eventbridge/latest/userguide/eb-what-is.html
    title: "What is Amazon EventBridge? (AWS documentation)"
    checked: 2026-12-24
    expect: ["event bus", "events"]
  - url: https://docs.aws.amazon.com/AWSSimpleQueueService/latest/SQSDeveloperGuide/FIFO-queues-exactly-once-processing.html
    title: "Amazon SQS FIFO send deduplication (AWS documentation)"
    checked: 2026-12-24
    expect: ["5-minute deduplication interval"]
  - url: https://docs.aws.amazon.com/AWSSimpleQueueService/latest/SQSDeveloperGuide/sqs-visibility-timeout.html
    title: "Amazon SQS visibility timeout (AWS documentation)"
    checked: 2026-12-24
    expect: ["message becomes visible again"]
  - url: https://docs.aws.amazon.com/AWSSimpleQueueService/latest/APIReference/API_GetQueueAttributes.html
    title: "Amazon SQS GetQueueAttributes (AWS documentation)"
    checked: 2026-12-24
    expect: ["at least 1 minute after the producers stop sending messages"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief E-Commerce Platform Sprint Bundle
An e-commerce company brings five practical requirements into one sprint: decouple its crashing checkout API from a slow warehouse backend, replace an aging office PBX with a cloud call center, send high-volume order confirmation emails, give overseas contractors secure virtual Windows desktops without shipping laptops, and automate CI/CD releases while tracing slow checkout calls. Every requirement maps to a specific managed AWS service.
:::

## Decoupling distributed apps with SQS, SNS, and EventBridge

Tightly coupled APIs fail together: when the warehouse backend slows down, the checkout front end times out and loses orders. Decoupling with managed messaging buffers breaks that failure chain:

```oca-walkthrough
{
  "id": "clf-l-3-8-decoupling-flow",
  "mode": "flow",
  "platform": "AWS Application Integration (SQS & SNS)",
  "title": "Decoupling checkout orders with Amazon SQS and fanning out shipping alerts via Amazon SNS",
  "caption": "Amazon SQS buffers order messages so a slow warehouse never crashes checkout, while Amazon SNS pushes one shipping event simultaneously to multiple subscribers.",
  "trademark": "Original OpenCert Academy architectural diagram based on AWS documentation. Amazon Web Services and AWS are trademarks of Amazon.com, Inc. or its affiliates. OpenCert Academy is not affiliated with or endorsed by Amazon Web Services.",
  "nodes": [
    { "id": "ord", "role": "Producer", "label": "Checkout Order API" },
    { "id": "sqs", "role": "Pull Queue", "label": "Amazon SQS" },
    { "id": "wh", "role": "Consumer", "label": "Warehouse Worker" },
    { "id": "sns", "role": "Pub/Sub Fan-Out", "label": "Amazon SNS Topic" },
    { "id": "sub", "role": "Subscribers", "label": "Customer SES + Analytics" }
  ],
  "edges": [
    { "from": "ord", "to": "sqs", "label": "send-message" },
    { "from": "sqs", "to": "wh", "label": "poll at own pace" },
    { "from": "wh", "to": "sns", "label": "publish shipped" },
    { "from": "sns", "to": "sub", "label": "push fan-out" }
  ],
  "steps": [
    {
      "label": "1. Buffer orders asynchronously (Amazon SQS)",
      "note": "Checkout puts each order in Amazon SQS and confirms receipt. FIFO orders messages within a group and deduplicates sends in the configured interval. Consumers still make order effects idempotent.",
      "activeNodes": ["ord", "sqs"],
      "activeEdge": "ord->sqs",
      "states": { "sqs": "Orders buffered safely" },
      "badge": "If the warehouse stalls, orders wait safely in SQS instead of crashing checkout"
    },
    {
      "label": "2. Pull and process at sustainable speed (Warehouse Worker)",
      "note": "Warehouse workers poll SQS, process orders at their own pace, and delete each completed message. No order is dropped even during flash-sale spikes.",
      "activeNodes": ["sqs", "wh"],
      "activeEdge": "sqs->wh",
      "states": { "wh": "Polls & deletes msg" },
      "badge": "SQS = pull-based queue; SNS = push-based pub/sub"
    },
    {
      "label": "3. Fan out shipping events to multiple consumers (Amazon SNS)",
      "note": "When shipped, the warehouse publishes once to an Amazon SNS topic, which pushes simultaneously to an Amazon SES email flow and an analytics queue without changing warehouse code.",
      "activeNodes": ["wh", "sns", "sub"],
      "activeEdge": "sns->sub",
      "states": { "sns": "1 publish -> N targets" },
      "badge": "Use Amazon EventBridge when routing structured events by rules across AWS & SaaS"
    }
  ]
}
```

## Full service-matcher reference for CLF-C02 Task 3.8

| Category | AWS Service | Core job & exam keywords |
|---|---|---|
| **Messaging & Integration** | **Amazon SQS** | Managed **queue** (pull-based decoupling; **Standard** vs **FIFO** queues) |
| **Messaging & Integration** | **Amazon SNS** | **Publish/subscribe** push fan-out to topics (SMS, email, HTTP, Lambda, SQS) |
| **Messaging & Integration** | **Amazon EventBridge** | Serverless **event bus** matching AWS, custom, and **SaaS partner events** via rules |
| **Business Applications** | **Amazon Connect** | Pay-as-you-go cloud **contact center** (voice & chat; integrates with Amazon Lex) |
| **Business Applications** | **Amazon SES** | High-volume transactional and marketing **email** sending/receiving |
| **Developer CI/CD & Tracing** | **AWS CodeBuild** | Serverless build & test runner (compiles code and runs unit tests) |
| **Developer CI/CD & Tracing** | **AWS CodePipeline** | Orchestrates end-to-end release stages (source -> build -> test -> deploy) |
| **Developer CI/CD & Tracing** | **AWS CodeDeploy** | Automates app deployments to EC2, on-premises, Lambda, and ECS |
| **Developer CI/CD & Tracing** | **AWS X-Ray** | Distributed **request tracing** to pinpoint slow/failing microservice calls |
| **End-User Computing** | **Amazon WorkSpaces** | Managed virtual Windows or Linux desktops. Data transfer depends on the configured controls and storage locations. |
| **End-User Computing** | **Amazon WorkSpaces Secure Browser** | Managed secure browser for accessing internal web/SaaS apps from unmanaged devices |
| **Web, Mobile & IoT** | **AWS Amplify** | Tools for building full-stack web applications and hosting their web front ends |
| **Web, Mobile & IoT** | **AWS AppSync** | Managed serverless **GraphQL** APIs |
| **Web, Mobile & IoT** | **AWS IoT Core** | Securely connects millions of **IoT devices** to AWS services |

For order A-1042, the checkout producer can use SQS `SendMessage` to queue a small work item. The warehouse consumer processes it separately. The read-only queue inspection below gives the operator a backlog signal without sending or receiving a message.

:::predict Predict before checking: developers need to trace **which microservice step** is causing 80% of checkout latency, AND need to route payment-failure events from an external SaaS provider into an AWS Lambda handler using pattern-matching rules. Name both exact AWS services.
**1. AWS X-Ray** (distributed tracing and service maps to diagnose slow requests). **2. Amazon EventBridge** (serverless event bus routing AWS, custom, and SaaS partner events by rules).
:::

:::warning Common integration and developer-tool mix-ups
- **Using SNS when a slow consumer needs buffered pull-based storage**: SNS pushes immediately; **SQS** stores messages safely until the consumer pulls them.
- **Confusing CodeBuild, CodePipeline, and X-Ray**: **CodeBuild** compiles/tests; **CodePipeline** orchestrates release stages; **X-Ray** traces live distributed requests.
- **Picking full WorkSpaces when contractors only need internal web apps**: **Amazon WorkSpaces Secure Browser** provides a managed browser without full desktop VMs.
:::

:::exam-lens CLF-C02 Domain 3 (clf-3.8) checkpoints
- Separate **SQS** (pull queue, Standard/FIFO), **SNS** (pub/sub push fan-out), and **EventBridge** (rule-based event bus including SaaS events).
- Match fast: **Connect** (cloud contact center), **SES** (email), **CodeBuild** (compile/test), **CodePipeline** (CI/CD orchestrator), **CodeDeploy** (deploy), **X-Ray** (distributed tracing), **WorkSpaces / WorkSpaces Secure Browser** (virtual desktops / secure browser), **Amplify** (web hosting), **AppSync** (GraphQL), **IoT Core** (connected devices).
:::


## Read queue health without taking a message

A checkout team sees delayed warehouse updates and wants to know whether the queue is building up. The operator can inspect SQS queue attributes without calling `ReceiveMessage`, so no message becomes temporarily invisible and no consumer changes the queue. The URL and values below are fictional training data.

```bash
# Inspect approximate counts only. This does not receive or delete messages.
aws sqs get-queue-attributes \
  --region us-east-1 \
  --queue-url https://sqs.us-east-1.amazonaws.com/111122223333/orders-training \
  --attribute-names ApproximateNumberOfMessages ApproximateNumberOfMessagesNotVisible ApproximateNumberOfMessagesDelayed
```

```json
{
  "Attributes": {
    "ApproximateNumberOfMessages": "42",
    "ApproximateNumberOfMessagesNotVisible": "8",
    "ApproximateNumberOfMessagesDelayed": "3"
  }
}
```

FIFO send deduplication covers eligible repeated sends in a five-minute interval. If a worker receives an order and does not delete the message before its visibility timeout expires, it can receive the order again. Use the order ID to keep the business operation idempotent. AWS also says these approximate counters may need at least one minute after producers stop before reaching consistency.

The visible count indicates messages available for retrieval; the not-visible count approximates messages currently in flight; and the delayed count indicates messages not yet available because of queue or message delay. These values are explicitly approximate because SQS is distributed. They are useful for a backlog trend, not an exact accounting ledger or proof that 42 unique orders remain. A positive acceptance check is that the operator sees the attribute values and leaves all messages available to their consumers. The negative path is to use `receive-message` merely to “check the queue.” That is a read that changes message visibility for the visibility timeout and can interfere with a production worker, even if the caller does not delete the message. Do not perform that action as an inspection step.

If the count stays high across repeated observations, inspect consumer health and processing rate, then check whether the queue’s dead-letter configuration and redrive policy match the service design. An empty dead-letter queue does not prove that every order completed; a message may still be visible, in flight, or waiting in a downstream service. Keep the queue type and delivery semantics in view. Standard queues prioritize high throughput and can deliver duplicates or out of order. FIFO queues support ordering within message groups and deduplication semantics, but application logic still needs idempotent handling. Do not promise exactly-once business outcomes from queue type alone.

## Select the integration service from the communication pattern

| Requirement | Service | Example evidence and boundary |
|---|---|---|
| Buffer work until a consumer can process it | **Amazon SQS** | A producer sends a message to a queue; a worker polls and processes it. The queue decouples producer and consumer timing. |
| Push one notification to many subscribers | **Amazon SNS** | A publisher sends to a topic and SNS fans out to subscribed endpoints. It is not a durable pull queue for a worker backlog. |
| Route events from AWS services and applications by event pattern | **Amazon EventBridge** | An event bus matches event attributes and routes matching events to targets. It is not the same as a FIFO order queue. |
| Handle inbound and outbound contact-center interactions | **Amazon Connect** | Managed contact-center flows, agents, and communication channels. It is not email delivery infrastructure. |
| Send application email | **Amazon SES** | Service for sending and receiving email. Identity and sending requirements must be met before production delivery. |
| Build, host, and deploy a web or mobile application | **AWS Amplify** | Managed front-end and application tooling. It is not a general-purpose message broker. |
| Automate build and release steps | **AWS CodeBuild / AWS CodePipeline** | CodeBuild runs build and test commands; CodePipeline orchestrates a release workflow. |
| Trace requests across a distributed application | **AWS X-Ray** | The tracing service receives and displays traces. For new instrumentation, follow AWS's OpenTelemetry recommendation rather than starting with legacy X-Ray SDKs or the daemon. |
| Provide managed virtual desktops | **Amazon WorkSpaces** | Delivers cloud-hosted desktops to users. Account, identity, network, and lifecycle requirements still apply. |
| Connect and manage IoT devices | **AWS IoT Core** | Device connectivity and messaging for IoT workloads. It is not a consumer-facing contact center or email tool. |

For the checkout path, the API can place an order message in SQS and return without synchronously waiting for a warehouse worker. The worker processes the queue at its own rate and can send a completion event to SNS if many independent subscribers need the update. EventBridge is useful when events from services or applications must be matched and routed to different targets. These patterns can coexist: a business event may be routed, fanned out, and queued for separate consumers. Selection depends on whether the requirement is buffering, fan-out, or event-pattern routing.

The acceptance test for the order path uses a fictional order ID. It confirms the producer acknowledgement, then checks the consumer’s completion record and downstream result. A negative case makes the worker unavailable and confirms the order remains in the queue rather than vanishing with the failed request. A second negative case publishes an event that should not match the EventBridge rule and confirms that the unrelated target does not run. These are design tests in a controlled environment, not commands to run against a production account.

:::predict Choose the service family
A checkout service needs to buffer orders for a worker that may be temporarily offline, publish an order-complete notice to three independent subscribers, and route AWS service events by event pattern. Which three services fit these separate needs?
Use Amazon SQS for the durable work queue and consumer polling, Amazon SNS for topic-based fan-out, and Amazon EventBridge for event-pattern matching and routing. A single queue is not the fan-out topic, and EventBridge is not the worker’s ordered transactional queue.
:::

:::warning Queue attributes do not prove exact delivery state
SQS queue counts are approximate. They are operational signals for trends, not authoritative counts of completed business transactions. Do not consume messages to inspect backlog, do not infer completion from an empty queue, and do not assume queue semantics replace idempotency in the consumer.
:::

:::exam-lens CLF-C02 objective clf-3.8: identify service families
SQS buffers work, SNS publishes to multiple subscribers, and EventBridge matches and routes events. Connect supports contact centers; SES supports email. CodeBuild and CodePipeline support build and delivery workflows; X-Ray helps trace application requests. WorkSpaces provides virtual desktops, Amplify supports application development and hosting, and AWS IoT Core connects IoT devices. Choose by the communication or application need, then verify the expected positive and negative outcome without exposing production messages or data.
:::


### Check the current X-Ray instrumentation path

AWS X-Ray remains the tracing service, but its older X-Ray SDKs and daemon entered maintenance mode on February 25, 2026. AWS's current timeline says those legacy components receive only security-related releases and do not receive new feature enhancements; it lists no end date. AWS recommends OpenTelemetry solutions for instrumenting applications and sending traces to X-Ray. Keep those facts separate: choosing X-Ray as the service that receives and displays traces does not mean a new application should begin with the legacy SDK and daemon. A change ticket for a new service should name the OpenTelemetry instrumentation path, trace destination, and owner who validates service maps. An existing legacy application should record its current package and daemon dependency and plan a supported migration, without treating an older document-history retirement notice as a current announced end date.
