---
id: saa-l-2.1
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-2.1]
lang: en
title: "Loose coupling: SQS, SNS, EventBridge and event-driven design"
summary: "Decouple application components with queues, topics and event buses so each part can scale, fail and change on its own."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/AWSSimpleQueueService/latest/SQSDeveloperGuide/welcome.html
    title: "What is Amazon SQS?"
    checked: 2026-11-23
    expect: ["amazon sqs", "queue"]
  - url: https://docs.aws.amazon.com/AWSSimpleQueueService/latest/SQSDeveloperGuide/sqs-dead-letter-queues.html
    title: "Using dead-letter queues in Amazon SQS"
    checked: 2026-11-23
    expect: ["dead-letter queue"]
  - url: https://docs.aws.amazon.com/AWSSimpleQueueService/latest/SQSDeveloperGuide/sqs-fifo-queues.html
    title: "Amazon SQS FIFO queues"
    checked: 2026-11-23
    expect: ["first-in-first-out", "exactly-once"]
  - url: https://docs.aws.amazon.com/sns/latest/dg/welcome.html
    title: "What is Amazon SNS?"
    checked: 2026-11-23
    expect: ["amazon sns", "publish"]
  - url: https://docs.aws.amazon.com/eventbridge/latest/userguide/eb-what-is.html
    title: "What is Amazon EventBridge?"
    checked: 2026-11-23
    expect: ["eventbridge", "event bus"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

An online shop processes orders in a single monolithic web application. When the payment provider is slow, checkout hangs. When the marketing team runs a sale, the same servers that render pages also generate invoices and send emails, and they fall over. A change to the invoice code needs a full deployment of the whole application. You are asked to restructure the order flow so that a slow or failed component does not stop the others and so that each part scales alone.

## What you need to know

### Tight coupling and why it hurts

Two components are **tightly coupled** when one calls the other directly and waits for the answer. If the callee is slow, the caller is slow. If the callee is down, the caller fails. Both must scale together. **Loose coupling** places an intermediary between them. The sender hands off a message and moves on. The receiver processes it when it can. Each side can fail, scale, deploy and be replaced independently. Loose coupling is a core reliability and performance principle of the Well-Architected Framework.

### Queues: Amazon SQS

Amazon SQS is a fully managed message queue. A producer sends messages, consumers poll for them, process them and delete them. The queue stores messages durably across multiple Availability Zones. Key ideas:

- **Standard queues** offer nearly unlimited throughput, at-least-once delivery and best-effort ordering. Consumers must be idempotent, because a message can arrive twice.
- **FIFO queues** preserve order within a message group and support exactly-once processing (with deduplication), with lower throughput than standard queues. Names end in `.fifo`.
- **Visibility timeout** hides a message from other consumers while one works on it. If the consumer does not delete it in time, it reappears. Set it longer than the processing time.
- **Long polling** (`ReceiveMessageWaitTimeSeconds` up to 20 seconds) reduces empty responses and cost.
- **Dead-letter queue (DLQ)** receives messages that failed processing after a set number of attempts (`maxReceiveCount`). Use it to isolate poison messages and to alarm on failures.
- **Delay queues** and message timers postpone delivery. Retention is configurable from one minute to 14 days.

A queue is also a buffer. When the producer is faster than the consumers, messages accumulate and the **queue depth** metric rises. An Auto Scaling group can scale consumers on the number of messages per instance.

### Topics: Amazon SNS

Amazon SNS is a publish/subscribe service. A publisher sends one message to a **topic** and SNS pushes a copy to every subscriber: SQS queues, Lambda functions, HTTP endpoints, email, SMS and mobile push. This is **fan-out**. The common pattern is SNS to several SQS queues, so each downstream system has its own durable buffer and its own retry behavior. **Message filtering** lets a subscriber receive only messages whose attributes match its filter policy. SNS FIFO topics keep order and deduplicate for FIFO queues.

### Events: Amazon EventBridge

EventBridge is a serverless event bus. Events come from AWS services (for example an EC2 state change or a GuardDuty finding), from your applications and from SaaS partners. **Rules** match events with patterns and route them to targets (Lambda, SQS, Step Functions, API destinations and many more). EventBridge also provides **Scheduler** for cron-style or one-time jobs and **Pipes** for point-to-point integrations with filtering and enrichment. Choose EventBridge when you need rich routing on event content, many AWS service events, SaaS integration or schemas, and SNS when you need high-volume fan-out of the same message to many endpoints.

### Comparing the services

| Need | Service | Why |
|---|---|---|
| Buffer work so consumers can scale and retry | SQS | Pull model, durable, backlog metric |
| Broadcast one message to many subscribers | SNS | Push model, fan-out, filtering |
| Route events by content, react to AWS or SaaS events | EventBridge | Rules, targets, schema registry |
| Strict ordering and deduplication | SQS FIFO or SNS FIFO | Message group IDs |
| Stream with replay and multiple readers | Kinesis Data Streams | Covered in the data ingestion lessons |

### Event-driven architecture

In an event-driven design, components emit events that describe something that happened ("OrderPlaced") and others react. Producers do not know who consumes the event. New consumers can be added without changing the producer. The trade-offs are eventual consistency, harder tracing (use X-Ray and correlation IDs) and the need for idempotent handlers.

## How it works in practice

Restructure the shop:

1. The web tier validates the order, writes it to DynamoDB and publishes an `OrderPlaced` event to an SNS topic, then returns a confirmation page.
2. The topic fans out to three SQS queues: `payments`, `invoices` and `emails`. Each has a DLQ with `maxReceiveCount` of 5.
3. A consumer group of EC2 instances (or Lambda functions) reads each queue. The invoice workers scale on the backlog per instance. Slow invoices no longer slow checkout.
4. A CloudWatch alarm watches `ApproximateAgeOfOldestMessage` for each queue and the DLQ depth.
5. EventBridge routes the `OrderShipped` event from the warehouse system to the email queue and to an analytics Lambda.

Create a queue with a DLQ from the CLI:

```bash
aws sqs create-queue --queue-name invoices-dlq
aws sqs create-queue --queue-name invoices \
  --attributes '{"VisibilityTimeout":"120","ReceiveMessageWaitTimeSeconds":"20","RedrivePolicy":"{\"deadLetterTargetArn\":\"arn:aws:sqs:eu-west-1:111122223333:invoices-dlq\",\"maxReceiveCount\":\"5\"}"}'
```

Subscribing a queue to a topic with a filter on order value:

```bash
aws sns subscribe --topic-arn arn:aws:sns:eu-west-1:111122223333:orders \
  --protocol sqs --notification-endpoint arn:aws:sqs:eu-west-1:111122223333:invoices \
  --attributes '{"FilterPolicy":"{\"total\":[{\"numeric\":[\">=\",100]}]}"}'
```

The queue also needs a queue policy that lets the topic send messages to it.

## Common pitfalls

- **Visibility timeout shorter than processing time.** The message reappears and is processed twice. Make handlers idempotent anyway.
- **Using SQS standard when order matters.** Use FIFO with a message group ID, and accept lower throughput.
- **No dead-letter queue.** One poison message loops forever and hides real problems.
- **Short polling everywhere.** It returns empty responses and costs more. Use long polling.
- **Calling downstream services synchronously "just this once".** One synchronous call brings the coupling back.
- **Forgetting the queue policy for SNS.** The subscription exists but delivery silently fails.

## Exam focus

- Identify the decoupling service from the requirement: buffer (SQS), fan-out (SNS), event routing (EventBridge).
- Choose standard or FIFO queues, and set visibility timeout, DLQ and long polling correctly.
- Combine SNS and SQS for fan-out with independent retries.
- Scale consumers using queue depth, not CPU alone.
- Explain event-driven benefits and the need for idempotency.

## Summary

- Loose coupling lets components fail, scale and deploy independently.
- SQS buffers work (pull). SNS fans out messages (push). EventBridge routes events by content.
- Standard queues are at-least-once and unordered. FIFO queues are ordered and deduplicated.
- Dead-letter queues and alarms make failures visible.
- Queue depth drives consumer scaling.
- Event-driven systems need idempotent handlers and good tracing.
