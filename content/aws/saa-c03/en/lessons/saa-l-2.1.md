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
    checked: 2026-12-23
    expect: ["amazon sqs", "queue"]
  - url: https://docs.aws.amazon.com/AWSSimpleQueueService/latest/SQSDeveloperGuide/sqs-dead-letter-queues.html
    title: "Using dead-letter queues in Amazon SQS"
    checked: 2026-12-23
    expect: ["dead-letter queue"]
  - url: https://docs.aws.amazon.com/AWSSimpleQueueService/latest/SQSDeveloperGuide/sqs-fifo-queues.html
    title: "Amazon SQS FIFO queues"
    checked: 2026-12-23
    expect: ["first-in-first-out", "exactly-once"]
  - url: https://docs.aws.amazon.com/sns/latest/dg/welcome.html
    title: "What is Amazon SNS?"
    checked: 2026-12-23
    expect: ["amazon sns", "publish"]
  - url: https://docs.aws.amazon.com/eventbridge/latest/userguide/eb-what-is.html
    title: "What is Amazon EventBridge?"
    checked: 2026-12-23
    expect: ["eventbridge", "event bus"]
  - url: https://docs.aws.amazon.com/cli/latest/userguide/cli_sqs_code_examples.html
    title: "Amazon SQS examples using AWS CLI"
    checked: 2026-12-23
    expect: ["send-message", "receive-message", "delete-message"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/sqs/delete-message.html
    title: "AWS CLI command reference: delete-message"
    checked: 2026-12-23
    expect: ["receipthandle", "most recent"]
  - url: https://docs.aws.amazon.com/AWSSimpleQueueService/latest/SQSDeveloperGuide/sqs-visibility-timeout.html
    title: "Amazon SQS visibility timeout"
    checked: 2026-12-23
    expect: ["visibility timeout", "delete"]
  - url: https://docs.aws.amazon.com/AWSSimpleQueueService/latest/SQSDeveloperGuide/FIFO-queues-exactly-once-processing.html
    title: "Exactly-once processing in Amazon SQS"
    checked: 2026-12-23
    expect: ["deduplication interval", "message deduplication id"]
  - url: https://docs.aws.amazon.com/sns/latest/dg/sns-message-filtering-scope.html
    title: "Amazon SNS subscription filter policy scope"
    checked: 2026-12-23
    expect: ["messageattributes", "messagebody"]
  - url: https://docs.aws.amazon.com/sns/latest/dg/subscribe-sqs-queue-to-sns-topic.html
    title: "Subscribing an Amazon SQS queue to an Amazon SNS topic"
    checked: 2026-12-23
    expect: ["sqs:sendmessage", "access policy"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Checkout incident: the invoice worker stalled
An online shop accepts orders but also renders an invoice and sends a confirmation before responding to the browser. During a sale, the invoice service runs out of workers. Customers see a timeout and retry. The payment team sees two attempts for some of the same orders. The change ticket asks for a checkout that can acknowledge a durable order while the downstream workers catch up. The confirmation must tell the customer whether the order is pending or paid.
:::

## Separate the order decision from background work

Keep order validation and the decision about whether to accept the order on the request path. An accepted order must have a durable record. Show a pending payment state if authorization takes place asynchronously. Once payment succeeds, the invoice and email workflows can start independently. A receipt that says payment succeeded before the payment result arrives is a product error, even if the queue works exactly as configured.

Publishing an event and writing an order are two operations. If the order write succeeds and the publish fails, downstream systems never see that order unless the producer retries. One design is to write an outbox record together with the order in one transaction. A separate publisher copies that event to the messaging service and records that it sent it. A retry between sending the message and recording success can produce another delivery. Keep a stable order or event ID so consumers can detect repeats. The durable record also gives support a place to check order state independently of the queue.

## Choose the handoff that matches the consumer

| Requirement | Service | What to verify |
|---|---|---|
| Hold invoice jobs until workers have capacity | Amazon SQS | A worker processes an item and explicitly deletes it after success |
| Deliver the same event to billing and notifications independently | Amazon SNS with separate SQS subscriptions | Each team receives a copy in its own queue and manages its own retry backlog |
| Send warehouse events to different targets based on event fields | Amazon EventBridge | An event matches the rule pattern and reaches the intended target |

A standard SQS queue is a good starting point when invoice jobs can run in any order and the handler can process the same order ID safely more than once. Two workers reading a single queue compete for work. If fulfillment and email each need a copy, subscribe a queue for each system to the SNS topic. A slow email worker then leaves a backlog in the email queue without holding up fulfillment. EventBridge fits a case where routes depend on several fields. For example, a rule can send order events from a specific application to an auditing target while another rule handles warehouse events.

An SNS subscription filter evaluates message attributes unless the subscription explicitly configures `FilterPolicyScope` as `MessageBody`. If the application writes `total` into its JSON body, either set the filter scope to the body or publish `total` as a message attribute and filter on the attribute. Sending an event directly to SQS verifies the queue consumer. To verify the end-to-end subscription, publish to SNS as well and confirm that the queue policy allows the specific topic ARN to call `sqs:SendMessage`.

## Follow one message through an invoice queue

The AWS CLI user guide provides [Amazon SQS command examples](https://docs.aws.amazon.com/cli/latest/userguide/cli_sqs_code_examples.html) for sending, receiving and deleting messages. This walkthrough adapts those three operations to a sample invoice job. Resource names and output are illustrative. No AWS account or CLI installation is needed for the walkthrough.

```oca-walkthrough
{
  "id": "saa-l-2-1-sqs-receipt",
  "mode": "flow",
  "platform": "Amazon SQS",
  "title": "Send, receive and acknowledge an invoice job",
  "caption": "Illustrated command sequence adapted from the Amazon SQS examples for AWS CLI v2.",
  "trademark": "Amazon SQS and AWS are trademarks of Amazon.com, Inc. or its affiliates. OpenCert Academy is not affiliated with AWS.",
  "nodes": [
    {"id": "send", "label": "Send", "sub": "send-message"},
    {"id": "receive", "label": "Receive", "sub": "receive-message"},
    {"id": "commit", "label": "Save invoice", "sub": "Order ORD-1042"},
    {"id": "delete", "label": "Acknowledge", "sub": "delete-message"}
  ],
  "steps": [
    {"label": "Send the job", "note": "The producer sends an order ID. SQS assigns a MessageId.", "activeNodes": ["send"]},
    {"label": "Read the job", "note": "The response contains the body, MessageId and the receipt handle for this delivery. The visibility countdown starts.", "activeNodes": ["receive"]},
    {"label": "Commit the invoice", "note": "The worker commits the invoice against the stable order ID. If this receive times out, a later delivery can look up the saved invoice.", "activeNodes": ["commit"]},
    {"label": "Delete this delivery", "note": "After the invoice is durable, pass the latest receipt handle to delete-message. The MessageId identifies the message but cannot acknowledge a receipt.", "activeNodes": ["delete"]}
  ]
}
```

In an AWS sandbox, start with an existing standard queue. Substitute its URL for `queue_url` and use the Region that owns the queue. The caller needs permission for the three operations on that queue. Use a disposable message because the final command deletes it. The order number stands in for a job's real business identifier.

```bash
queue_url='https://sqs.eu-west-1.amazonaws.com/111122223333/invoices-training'
aws sqs send-message --queue-url "$queue_url" --message-body 'ORD-1042'
aws sqs receive-message --queue-url "$queue_url" \
  --max-number-of-messages 1 --wait-time-seconds 10 --visibility-timeout 60
```

The first command returns a `MessageId`. The second returns at most one available message with its `Body` and `ReceiptHandle`. Another worker can receive the job first, so an empty response is possible even though the send succeeded. Repeat the test on a queue with no other consumer if you need to trace a single delivery. The ten-second wait applies to the receive request. The sixty-second visibility timeout applies to the returned message. Set the client's HTTP response timeout above the polling wait.

After saving the invoice, use the `ReceiptHandle` copied from that receive response to acknowledge it. When a job is delivered again, use the newer receipt handle from that delivery. The command produces no output on success. A stale receipt handle can appear to succeed without deleting the message.

```bash
receipt_handle='<ReceiptHandle from the most recent receive response>'
aws sqs delete-message --queue-url "$queue_url" --receipt-handle "$receipt_handle"
```

## Design for redelivery and investigate from the queue boundary

Suppose the worker reads the order at 10:00:00 and saves the invoice at 10:00:16. It crashes before the delete request. Around 10:01:00, after the visibility period expires, another worker can receive the same job. The second worker uses the order ID to find the completed invoice and acknowledges its own delivery. A unique database key prevents two invoice rows when both workers race. Other effects such as emailing an invoice need their own repeat-safe handling.

FIFO queues support ordered delivery within a message group. For example, all the changes for a particular order can share a group ID while other orders use different group IDs. A FIFO queue deduplicates sends during its five-minute deduplication interval. That addresses repeated sends during the interval. A consumer that loses its receipt or fails after doing work can still see the message again, so the invoice record must still tolerate retries.

Configure a dead-letter queue when the team needs a place to inspect jobs after repeated receives without successful completion. For example, set `maxReceiveCount` to five and investigate a job with an invalid customer identifier before sending it back. Create the dead-letter queue first. Choose a receive threshold that gives transient failures time to recover. For standard queues, keep the dead-letter retention longer than the source retention because the original enqueue timestamp counts toward expiry.

On an incident, compare the age of the oldest queued job with the business deadline and examine the consumer's processing time and errors. A rising backlog during a sale can justify more workers. A single invalid job may instead call for a data fix. Long polling reduces empty receive requests, but slower polling cannot fix a worker that repeatedly times out before committing its work.

:::predict The invoice row exists, but the worker crashed before `delete-message`. What happens after the visibility timeout?
The job is eligible to be received again. The next worker looks up the stable order ID, recognizes the saved invoice and deletes the message using the handle from its own receive response.
:::

:::exam-lens Decide which boundary needs to change
Use a queue to buffer work, a topic to deliver copies to independent subscribers, and an event bus when routing rules select targets based on the event. When an option promises that a visibility setting eliminates all duplicate side effects, look for the consumer's idempotency strategy. If the question requires order, identify which messages must stay together before choosing the message group.
:::
