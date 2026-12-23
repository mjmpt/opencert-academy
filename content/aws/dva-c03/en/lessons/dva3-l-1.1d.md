---
id: dva3-l-1.1d
exam: dva-c03
exam_version: "DVA-C03, in use beginning 2026-12-01"
objective_ids: [dva3-1.1]
lang: en
title: "Event-driven patterns with Amazon EventBridge and AWS Step Functions"
summary: Event buses, rules and event patterns, schedules and dead-letter queues, and when a Step Functions state machine is the better coordinator.
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/eventbridge/latest/userguide/eb-rules.html
    title: "Amazon EventBridge rules"
    checked: 2026-12-13
    expect: ["rule", "event bus"]
  - url: https://docs.aws.amazon.com/eventbridge/latest/userguide/eb-event-patterns.html
    title: "Amazon EventBridge event patterns"
    checked: 2026-12-13
    expect: ["event pattern"]
  - url: https://docs.aws.amazon.com/eventbridge/latest/userguide/eb-rule-dlq.html
    title: "Using dead-letter queues in EventBridge"
    checked: 2026-12-13
    expect: ["dead-letter"]
  - url: https://docs.aws.amazon.com/step-functions/latest/dg/concepts-error-handling.html
    title: "Handling errors in Step Functions workflows"
    checked: 2026-12-13
    expect: ["retry", "catch"]
  - url: https://docs.aws.amazon.com/step-functions/latest/dg/concepts-standard-vs-express.html
    title: "Choosing workflow type in Step Functions"
    checked: 2026-12-13
    expect: ["express", "standard"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Multi-step fulfillment needs branching, waits, and compensation
A logistics company wants to react to three things: a parcel scan event from its own application, a file landing in an S3 bucket, and a nightly job at 02:00. Each should start different code, and a new team wants to add a fourth consumer without touching the producers. Later the same company needs a multi-step "return parcel" process: create a label, wait for a customer to scan it, refund the payment, and compensate if the refund fails. You will use Amazon EventBridge for the first need and AWS Step Functions for the second.
:::

## Compare Amazon EventBridge routing and AWS Step Functions workflows

### Amazon EventBridge: bus, event, rule, target

Amazon EventBridge is a serverless event router. The pieces:

- **Event**: a JSON document that says something happened. It always has fields such as `source`, `detail-type` and `detail`, plus metadata like `time` and `account`.
- **Event bus**: the pipe events are sent to. Every account has a **default** bus that receives events from AWS services. You can create **custom** buses for your applications and receive events from SaaS partners on partner buses.
- **Rule**: attached to a bus, it either matches events by an **event pattern** or fires on a **schedule**. A matching event is sent to the targets you attach to the rule.
- **Target**: where the event goes, for example a Lambda function, an SQS queue, an SNS topic, a Step Functions state machine, a Kinesis stream, an API destination (an HTTPS endpoint) or another bus.

Rules do not poll. The producer calls `PutEvents` (or an AWS service emits the event automatically), and the bus evaluates the rules and pushes to targets.

### Event patterns

An event pattern is JSON that mirrors the event's structure. A field matches when its value is in the list you give. Lists mean "any of". You can also match on prefixes, numeric ranges, field existence and more.

```json
{
  "source": ["logistics.parcels"],
  "detail-type": ["ParcelScanned"],
  "detail": {
    "status": ["DELIVERED", "RETURNED"],
    "weightKg": [{"numeric": [">", 20]}]
  }
}
```

This matches only delivered or returned parcels heavier than 20 kg. Everything else is ignored by this rule and costs the consumer nothing. Filtering at the bus is cheaper and simpler than receiving everything and discarding in code.

### Schedules

A rule can run on a schedule instead: a **rate** expression (`rate(5 minutes)`) or a **cron** expression (`cron(0 2 * * ? *)`, six fields, in UTC for rules). EventBridge Scheduler is a newer service for one-time and recurring schedules with its own time zone support, but the exam guide's concepts are the same: a clock produces an event that starts a target.

### Reliability: retries and dead-letter queues

EventBridge retries delivery to a target when it fails with a retryable error. You can set a **retry policy** per target (maximum age of the event and maximum retry attempts) and attach a **dead-letter queue**, an SQS queue that receives events that could not be delivered. Without a DLQ, an event that cannot be delivered after retries is dropped. Remember this difference: the DLQ for EventBridge catches **delivery** failures to the target. Failures that happen inside the target's code are the target's responsibility (a Lambda function has its own DLQ or destination).

EventBridge also offers an **archive** to store events and a **replay** to send archived events back to a bus, which helps when a new consumer needs history or after a bug was fixed.

### Schema and testing

The schema registry stores event structures and can generate code bindings, so teams agree on the shape of an event. During development you can test a pattern against a sample event in the console or with `aws events test-event-pattern`.

### AWS Step Functions: orchestration

A Step Functions **state machine** is defined in **Amazon States Language (ASL)**, a JSON document. States include `Task` (do work, for example invoke Lambda or call an AWS API directly), `Choice` (branch), `Parallel`, `Map` (iterate), `Wait`, `Pass`, `Succeed` and `Fail`. The built-in **integrations** let a state call the APIs of many AWS services without writing glue Lambda functions.

Error handling is declared, not coded: a `Retry` block sets error names, interval, backoff rate and maximum attempts. A `Catch` block routes to a recovery state when retries run out, which is how you implement **compensation** (undo the previous steps).

Two workflow types:

| | Standard | Express |
|---|---|---|
| Duration | Long running (up to a year) | Short (up to five minutes) |
| Execution model | Exactly-once, full history kept | At-least-once, results go to CloudWatch Logs |
| Pricing | Per state transition | Per number of executions and duration |
| Use for | Order processing, approvals, human wait | High-volume event processing, streaming ETL |

Standard workflows can also wait for a task token, so a state pauses until an external system (or a person) calls back with `SendTaskSuccess` or `SendTaskFailure`.

### When to use which

Use EventBridge to **route** events to independent consumers (choreography). Use Step Functions when you need an ordered process with branching, waiting, retries and rollback in one visible definition (orchestration). They combine well: an EventBridge rule starts a state machine.

**Choreographing a process that needs rollback.** Many rules reacting to each other cannot easily undo steps. Use Step Functions with a `Catch` path.

## Model event rules, retries, and catch paths explicitly

Create a custom bus and two rules with the AWS CLI v2:

```bash
aws events create-event-bus --name logistics

aws events put-rule --event-bus-name logistics --name delivered-parcels \
  --event-pattern file://pattern.json

aws events put-targets --event-bus-name logistics --rule delivered-parcels \
  --targets 'Id=notify,Arn=arn:aws:lambda:eu-west-1:111122223333:function:notify-customer,DeadLetterConfig={Arn=arn:aws:sqs:eu-west-1:111122223333:eb-dlq},RetryPolicy={MaximumRetryAttempts=5,MaximumEventAgeInSeconds=3600}'

aws events put-rule --name nightly-cleanup --schedule-expression 'cron(0 2 * * ? *)'
```

For a Lambda target, the function needs a resource policy that lets EventBridge invoke it (`aws lambda add-permission` with principal `events.amazonaws.com` and the rule ARN as source). A missing permission is the usual reason a rule matches but nothing runs. SQS, SNS and other targets also need permission, either a resource policy on the target or an IAM role that EventBridge assumes for the target.

Producer code publishes with a custom bus name:

```python
import json, boto3
eb = boto3.client("events")
resp = eb.put_events(Entries=[{
    "EventBusName": "logistics",
    "Source": "logistics.parcels",
    "DetailType": "ParcelScanned",
    "Detail": json.dumps({"parcelId": "P-1042", "status": "DELIVERED", "weightKg": 22}),
}])
assert resp["FailedEntryCount"] == 0   # PutEvents can partially fail
```

Check `FailedEntryCount`: `PutEvents` returns success for the call even when some entries failed.

For the "return parcel" process, the ASL below retries the refund twice with backoff and, if it still fails, runs a compensation step:

```json
{
  "StartAt": "CreateLabel",
  "States": {
    "CreateLabel": {"Type": "Task", "Resource": "arn:aws:states:::lambda:invoke",
      "Parameters": {"FunctionName": "create-label", "Payload.$": "$"}, "Next": "Refund"},
    "Refund": {"Type": "Task", "Resource": "arn:aws:states:::lambda:invoke",
      "Parameters": {"FunctionName": "refund-payment", "Payload.$": "$"},
      "Retry": [{"ErrorEquals": ["States.TaskFailed"], "IntervalSeconds": 2,
                 "MaxAttempts": 2, "BackoffRate": 2.0}],
      "Catch": [{"ErrorEquals": ["States.ALL"], "Next": "CancelLabel"}],
      "End": true},
    "CancelLabel": {"Type": "Task", "Resource": "arn:aws:states:::lambda:invoke",
      "Parameters": {"FunctionName": "cancel-label", "Payload.$": "$"}, "End": true}
  }
}
```

:::predict When should a team choose AWS Step Functions over direct EventBridge rules alone?
Choose Step Functions when the workflow needs explicit state transitions, parallel branches, waits, retries, or rollback steps tracked in one execution.
:::

:::warning Avoid hiding complex workflow state inside chained Lambda calls
- **Rule matches but target never runs.** Check the target's permission (Lambda resource policy, SQS queue policy, IAM role). EventBridge reports the failure in the `FailedInvocations` metric.
- **Believing `PutEvents` is all or nothing.** Inspect `FailedEntryCount` and retry the failed entries.
- **No DLQ on a rule target.** Undeliverable events are lost after the retry window.
- **Pattern too broad or mistyped.** A pattern that never matches produces silence. Test with `test-event-pattern` and a real sample event.
- **Using Standard workflows for very high volume short jobs.** Per-transition pricing adds up. Express workflows fit that case.
- **Writing retries inside every Lambda in a workflow.** Declare `Retry` and `Catch` in the state machine, so behavior is visible in one place.
:::

:::exam-lens Pick EventBridge choreography versus Step Functions orchestration
- Pick EventBridge for routing and filtering events to multiple targets, and Step Functions for coordinated, multi-step workflows.
- Write or read an event pattern and decide whether an event matches.
- Know schedule rules (rate and cron), archives and replay, and DLQs for failed target delivery.
- Choose Standard versus Express workflows from duration, volume and exactly-once needs.
- Apply `Retry` and `Catch` in a state machine for error handling and compensation.

Key takeaways:

- EventBridge routes events from a bus to targets with rules, using event patterns or schedules.
- Add retry policy and a DLQ to targets. Check `FailedEntryCount` after `PutEvents`.
- Archive and replay help new consumers and recovery.
- Step Functions state machines (ASL) orchestrate steps with declared Retry, Catch, Choice, Parallel and Map.
- Standard workflows are long running and exactly-once, Express workflows are short and high volume.
:::
