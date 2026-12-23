---
id: dva3-l-1.1c
exam: dva-c03
exam_version: "DVA-C03, in use beginning 2026-12-01"
objective_ids: [dva3-1.1]
lang: en
title: "Messaging with Amazon SQS and Amazon SNS"
summary: "Queues, topics and fanout: standard versus FIFO queues, visibility timeout, long polling, dead-letter queues, and SNS message filtering."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/AWSSimpleQueueService/latest/SQSDeveloperGuide/sqs-visibility-timeout.html
    title: "Amazon SQS visibility timeout"
    checked: 2026-12-13
    expect: ["visibility timeout"]
  - url: https://docs.aws.amazon.com/AWSSimpleQueueService/latest/SQSDeveloperGuide/sqs-dead-letter-queues.html
    title: "Amazon SQS dead-letter queues"
    checked: 2026-12-13
    expect: ["dead-letter queue"]
  - url: https://docs.aws.amazon.com/AWSSimpleQueueService/latest/SQSDeveloperGuide/sqs-short-and-long-polling.html
    title: "Amazon SQS short and long polling"
    checked: 2026-12-13
    expect: ["long polling"]
  - url: https://docs.aws.amazon.com/sns/latest/dg/sns-message-filtering.html
    title: "Amazon SNS message filtering"
    checked: 2026-12-13
    expect: ["filter policy"]
  - url: https://docs.aws.amazon.com/AWSSimpleQueueService/latest/SQSDeveloperGuide/quotas-messages.html
    title: "Amazon SQS message quotas"
    checked: 2026-12-13
    expect: ["message retention", "visibility timeout"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief One order event must feed fulfillment, billing, and analytics
A ticketing site sends a confirmation email, updates a loyalty balance and writes an audit record every time someone buys a ticket. Doing all three inside the purchase request makes it slow and brittle. Last month the email provider was down for ten minutes and every purchase failed. You will decouple the three jobs with Amazon SNS and Amazon SQS so each one can fail, slow down or retry without affecting the others.
:::

## Combine Amazon SQS queues and Amazon SNS topics deliberately

### Amazon SQS: the queue

Amazon Simple Queue Service (SQS) stores messages until a consumer processes them. A producer calls `SendMessage`. A consumer calls `ReceiveMessage`, processes the message, then calls `DeleteMessage`. Nothing is removed by reading: the consumer must delete the message when the work is done.

Facts the exam relies on, from the SQS quotas page:

- A message can be from 1 byte up to 1,048,576 bytes (1 MiB). Larger payloads are usually stored in S3 and the message carries a pointer.
- Messages are kept 4 days by default. The retention can be set from 60 seconds up to 14 days.
- A message can be delayed on delivery with **delay seconds**, up to 15 minutes.
- Batch calls carry up to 10 messages.

### Standard and FIFO queues

| | Standard queue | FIFO queue |
|---|---|---|
| Ordering | Best effort, may arrive out of order | Strict order within a message group |
| Delivery | At least once, duplicates possible | Exactly once processing within the deduplication window |
| Throughput | Very high, nearly unlimited | Limited per partition, higher in high-throughput mode |
| Name | any | must end in `.fifo` |
| Extra fields | none | `MessageGroupId` (required), `MessageDeduplicationId` |

Use FIFO when order or no-duplicates matters (bank operations on one account, inventory changes for one product). The `MessageGroupId` defines the ordering lane: messages with the same group id are delivered in order, and different groups can be processed in parallel. Use standard queues for everything else, because they scale further and design assumes consumers handle duplicates.

### Visibility timeout

When a consumer receives a message, SQS does not remove it. It hides it for the **visibility timeout** so other consumers do not process it at the same time. The default is 30 seconds, the minimum is 0 and the maximum is 12 hours. If the consumer deletes the message before the timeout ends, it is done. If not, the message becomes visible again and another consumer receives it, which is how retries happen.

Set the timeout longer than the time your consumer needs to process one message. If the timeout is too short, a slow but healthy consumer is still working when the message reappears and a second consumer duplicates the work. For AWS Lambda consumers, set the queue's visibility timeout comfortably above the function timeout, so a message is not handed to another invocation while the first one is still running. A consumer can also extend the timeout for one message with `ChangeMessageVisibility`.

### Short polling and long polling

With **short polling** `ReceiveMessage` returns immediately, even with an empty list, and may sample only some servers. With **long polling** you set `WaitTimeSeconds` (up to 20) so the call waits for a message to arrive and queries all servers. Long polling reduces empty responses, lowers cost and cuts latency. It is the recommended setting.

### Dead-letter queues

A message that keeps failing should not loop forever. A **dead-letter queue (DLQ)** is a second queue that receives messages after they were received `maxReceiveCount` times without being deleted. This is set in the source queue's **redrive policy**. The DLQ of a FIFO queue must also be FIFO, and a standard queue's DLQ must be standard. Put an alarm on the DLQ depth, investigate the messages, fix the bug, and then use the console's redrive feature to move messages back to the source queue.

### Amazon SNS: the topic

Amazon Simple Notification Service (SNS) is publish/subscribe. A publisher sends one message to a **topic**. SNS pushes a copy to every **subscription**: SQS queues, Lambda functions, HTTP endpoints, email, SMS, mobile push and others. Compared with SQS, SNS pushes and does not store messages for later polling, so a consumer that is down misses the message unless it is an SQS queue or the delivery is retried.

### The fanout pattern

Subscribe several SQS queues to one SNS topic. The publisher sends once. Each queue receives its own copy and each consumer processes at its own pace, with its own retries and DLQ. This is **fanout**, and it is the standard way to send one event to several independent jobs.

### SNS message filtering

By default every subscriber gets every message. A subscription can have a **filter policy**, a JSON document that matches on message attributes (or on the body, if you choose payload-based filtering). SNS delivers only matching messages to that subscriber. Filtering moves the "who needs this?" logic out of consumer code, which saves invocations and cost.

```json
{
  "eventType": ["purchase"],
  "amount": [{"numeric": [">=", 100]}]
}
```

**Short polling in a loop.** It returns empty responses constantly and costs money. Use long polling.

```oca-walkthrough
{
  "id": "dva3-l-1-1c-sns-sqs-fanout",
  "mode": "flow",
  "platform": "Amazon SNS and Amazon SQS",
  "title": "SNS topic fan-out to independent SQS queues",
  "caption": "One published event fans out to isolated queues so slow consumers do not block healthy ones.",
  "trademark": "Illustrative diagram based on AWS documentation. Amazon Web Services and AWS are trademarks of Amazon.com, Inc. or its affiliates. OpenCert Academy is not affiliated with AWS.",
  "nodes": [
    {
      "id": "pub",
      "label": "Order API",
      "sub": "Publish once"
    },
    {
      "id": "sns",
      "label": "SNS Topic",
      "sub": "Fan-out router"
    },
    {
      "id": "q1",
      "label": "SQS Billing",
      "sub": "Independent retries"
    },
    {
      "id": "q2",
      "label": "SQS Shipping",
      "sub": "Separate pace"
    },
    {
      "id": "dlq",
      "label": "SQS DLQ",
      "sub": "Inspect poison messages"
    }
  ],
  "steps": [
    {
      "label": "1. Publish order event",
      "note": "The producer sends one event without knowing every downstream consumer.",
      "activeNodes": [
        "pub"
      ]
    },
    {
      "label": "2. Fan out via SNS",
      "note": "The SNS topic copies the message to each subscribed SQS queue.",
      "activeNodes": [
        "sns"
      ]
    },
    {
      "label": "3. Isolate consumer work",
      "note": "Billing and Shipping drain their own queues at independent rates.",
      "activeNodes": [
        "q1",
        "q2"
      ]
    },
    {
      "label": "4. Capture failures in DLQ",
      "note": "Messages exceeding maxReceiveCount move to the dead-letter queue for inspection.",
      "activeNodes": [
        "dlq"
      ]
    }
  ]
}
```

## Tune visibility timeout, long polling, and dead-letter queues

Create the topic, the three queues and subscribe them. The AWS CLI v2 commands look like this:

```bash
TOPIC=$(aws sns create-topic --name ticket-purchased --query TopicArn --output text)

aws sqs create-queue --queue-name email-jobs-dlq
aws sqs create-queue --queue-name email-jobs \
  --attributes '{"VisibilityTimeout":"60","ReceiveMessageWaitTimeSeconds":"20"}'

QARN=$(aws sqs get-queue-attributes \
  --queue-url "$(aws sqs get-queue-url --queue-name email-jobs --query QueueUrl --output text)" \
  --attribute-names QueueArn --query Attributes.QueueArn --output text)

aws sns subscribe --topic-arn "$TOPIC" --protocol sqs --notification-endpoint "$QARN" \
  --attributes '{"RawMessageDelivery":"true"}'
```

The queue also needs a resource policy that lets the topic send to it (an `sqs:SendMessage` allow with `aws:SourceArn` set to the topic ARN). Without it the subscription is created but nothing arrives. That missing policy is the most common reason fanout "does nothing".

The redrive policy that sends failed messages to the DLQ after five tries:

```json
{"deadLetterTargetArn":"arn:aws:sqs:eu-west-1:111122223333:email-jobs-dlq","maxReceiveCount":"5"}
```

The consumer loop, with long polling and a delete after success:

```python
import boto3

sqs = boto3.client("sqs")
url = sqs.get_queue_url(QueueName="email-jobs")["QueueUrl"]

while True:
    resp = sqs.receive_message(
        QueueUrl=url, MaxNumberOfMessages=10, WaitTimeSeconds=20
    )
    for m in resp.get("Messages", []):
        send_email(m["Body"])                      # must be idempotent
        sqs.delete_message(QueueUrl=url, ReceiptHandle=m["ReceiptHandle"])
```

Now the purchase handler publishes once to the topic and returns. If the email provider is down, only `email-jobs` backs up. Loyalty and audit queues carry on, and the email messages are retried by the visibility timeout until the provider returns, or end up in the DLQ after five attempts.

:::predict Three independent services must each receive every new order event and process it at their own pace. Which pattern fits best?
Publish orders to an Amazon SNS topic and subscribe a dedicated Amazon SQS queue for each consumer service (SNS fan-out).
:::

:::warning Avoid polling a single queue from competing independent consumers
- **Visibility timeout shorter than processing time.** The message reappears while the first consumer is still working, so work is done twice. Measure the time and set the timeout above it.
- **Forgetting `DeleteMessage`.** The message reappears and loops until it reaches the DLQ. Delete only after the work succeeded.
- **Assuming standard queues keep order.** They do not. Use FIFO with a `MessageGroupId`, or make the consumer order-insensitive.
- **Fanout with no queue policy.** SNS cannot write to the queue until the queue policy allows the topic.
- **One shared queue for different jobs.** Each consumer then competes for messages meant for another job. Use one queue per consumer behind the topic.
- **Mixing queue types for the DLQ.** A FIFO queue needs a FIFO DLQ. A mismatch is rejected.
:::

:::exam-lens Select SQS standard, FIFO, SNS fan-out, and DLQ settings
- Choose SQS (pull, buffer, retry) versus SNS (push, fanout) and combine them for fanout.
- Choose FIFO for ordering and deduplication, standard for throughput, and know the role of `MessageGroupId`.
- Tune visibility timeout, long polling, retention and delay to a described symptom (duplicate processing, empty receives, lost messages).
- Configure a DLQ with `maxReceiveCount` and know that it needs monitoring and redrive.
- Use SNS filter policies to reduce unneeded deliveries.

Key takeaways:

- SQS holds messages until a consumer deletes them. The visibility timeout hides a received message, and its expiry causes a retry.
- Standard queues are at-least-once and unordered, FIFO queues preserve order per message group and deduplicate.
- Long polling (up to 20 seconds) is the efficient way to receive.
- A DLQ catches messages that exceed `maxReceiveCount`. Monitor it and redrive after fixing the cause.
- SNS publishes to many subscribers. SNS to SQS fanout gives each consumer its own buffer. Filter policies limit what each gets.
:::
