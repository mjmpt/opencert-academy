---
id: soa-l-1.2b
exam: soa-c03
exam_version: "exam guide revision history lists 1.0 (2025-09-30), 1.1 (2026-06-01), 1.2 (2026-10-29)"
objective_ids: [soa-1.2]
lang: en
title: "Responding to alarms with EventBridge and Systems Manager Automation"
summary: "Event rules and targets in Amazon EventBridge, and Systems Manager Automation runbooks that remediate an issue without a manual login."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/eventbridge/latest/userguide/eb-what-is.html
    title: "What is Amazon EventBridge"
    checked: 2026-12-08
    expect: ["amazon eventbridge", "rule", "target"]
  - url: https://docs.aws.amazon.com/systems-manager/latest/userguide/systems-manager-automation.html
    title: "AWS Systems Manager Automation"
    checked: 2026-12-08
    expect: ["runbook", "automation", "eventbridge events"]
  - url: https://docs.aws.amazon.com/AmazonCloudWatch/latest/monitoring/alarm-evaluation.html
    title: "Amazon CloudWatch alarm evaluation"
    checked: 2026-12-08
    expect: ["alarm actions", "in alarm"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A batch worker runs on a set of EC2 instances. Every few nights a worker process runs out of disk space, the queue stops, and the on-call engineer wakes up to fix it by hand. The team wants the fix to run automatically when the disk alarm fires, record what it did, and still notify a person. Your change ticket covers an event rule, a remediation runbook, and a test that proves the automation works before it runs at 03:00 on a real night.

## What you need to know

### Events, rules and targets in EventBridge

Amazon EventBridge is an event bus service. An event is a small JSON record that describes something that happened, such as a CloudWatch alarm changing state, an EC2 instance changing state, or a deployment finishing. A **rule** matches events by their pattern, and each rule sends matching events to one or more **targets**. Targets can be a Systems Manager Automation document, an AWS Lambda function, an SNS topic, an SQS queue and others.

Rules keep the connection between a signal and an action loose. The alarm does not need to know what the remediation does. You can add a second target, such as an SNS notification, without changing the alarm. EventBridge also keeps the routing in one place that you can review and version.

An EventBridge rule on an alarm needs a pattern that matches the CloudWatch alarm state change event. Use the console's sample event to build the pattern, and filter on the alarm name so that only the disk alarm starts the runbook.

### Systems Manager Automation and runbooks

AWS Systems Manager Automation runs a set of steps against AWS resources. The set of steps is an **Automation document**, which operators often call a **runbook**. A runbook can:

- run a command on an instance through Systems Manager,
- call an AWS API,
- wait for a condition,
- branch on the result,
- and stop with a clear success or failure.

Automation runs without SSH access, so operators do not need inbound ports open to perform the fix. It also records each execution, with its inputs, outputs and step results. That record is useful in audits and post-incident reviews. The Automation documentation lists the ways you can start an automation, including a rule that runs on EventBridge events.

Runbooks can be AWS-owned, shared, or written by your team. For a custom fix, write a small document with a clear name, parameters for the instance ID and the threshold, and steps that are safe to repeat. Repeatable steps matter because an event can be delivered more than once.

### Designing a safe automatic response

Automatic remediation is powerful, so design it carefully:

- **Limit the scope.** Use parameters or tags to target only the instances that the runbook supports.
- **Make steps idempotent.** Cleaning a temp directory twice should not fail the second time.
- **Keep a human in the loop for risky actions.** Notify the on-call person on every run, even when the fix succeeds.
- **Fail closed.** If a step cannot confirm a safe state, stop and raise an alarm instead of guessing.
- **Test in a non-production account first.** Trigger the alarm on purpose and read the Automation execution history.

## How it works in practice

The ticket asks for three pieces: an alarm, a runbook, and an EventBridge rule that connects them.

1. The CloudWatch alarm `batch-disk-full` watches the `disk_used_percent` metric from the CloudWatch agent. It goes to ALARM when the value stays above 90 percent.
2. The Automation runbook `Custom-CleanBatchTemp` runs a command on the instance. The command removes files older than 7 days from the temporary spool directory, reads the disk usage again, and fails if usage is still above 85 percent.
3. The EventBridge rule matches the alarm state change to ALARM for `batch-disk-full`. Its targets are the runbook and an SNS topic for the on-call engineer.

The EventBridge rule pattern matches the alarm, for example:

```json
{
  "source": ["aws.cloudwatch"],
  "detail-type": ["CloudWatch Alarm State Change"],
  "detail": {
    "alarmName": ["batch-disk-full"],
    "state": { "value": ["ALARM"] }
  }
}
```

The rule creation itself is a CLI task:

```bash
aws events put-rule \
  --name batch-disk-remediation \
  --event-pattern file://disk-alarm-pattern.json \
  --state ENABLED

aws events put-targets \
  --rule batch-disk-remediation \
  --targets 'Id=1,Arn=arn:aws:sns:eu-west-1:111122223333:batch-oncall'
```

The Automation target needs an IAM role that EventBridge can assume, with permission to start the document. Use the console to create the rule with the Automation target, or add the target with the role ARN in the CLI. Keep the target permissions as narrow as possible.

Test the response before the real night. Run the automation manually with a test instance ID:

```bash
aws ssm start-automation-execution \
  --document-name Custom-CleanBatchTemp \
  --parameters InstanceId=i-0abc1234def567890,MaxAgeDays=7
```

Then check the execution status with `aws ssm describe-automation-executions`. A status of `Success` means the steps passed. A status of `Failed` shows the step that stopped and the output it produced. Both results belong in the change record.

### Comparing response options

| Option | Best for | Limitation |
|---|---|---|
| EventBridge rule to Automation | Fixed, tested fixes on AWS resources | Needs a runbook and an IAM role |
| Alarm action only (SNS) | Human decision required | Wakes a person every time |
| Auto Scaling action | Capacity problems | Does not fix a full disk |
| Manual SSH session | One-off investigation | No record, needs inbound access |

## Common pitfalls

1. **Matching every alarm.** A rule without an alarm name filter starts the runbook for unrelated alarms. Match the exact alarm.
2. **Runbooks that are not repeatable.** An event can arrive twice. Write steps that are safe to run again.
3. **No notification.** A fix that runs silently hides the fact that the disk fills every week. Always notify, and review the trend.
4. **Over-broad permissions.** A role with `*` on every resource lets a bad parameter damage other instances. Scope the role to the resources the runbook needs.
5. **Testing only the happy path.** Run the failure path too, for example a cleanup that still leaves the disk too full, so the runbook fails loudly.

## Exam focus

- Build an EventBridge rule that matches a CloudWatch alarm state change and routes it to a target.
- Choose Systems Manager Automation to remediate an issue without inbound access.
- Describe how an Automation runbook is parameterised, tested and recorded.
- Decide when an automatic response is safe and when a human must approve it.
- Explain why steps should be idempotent and roles should be narrow.

## Summary

- EventBridge routes events from alarms and other services to targets with rules.
- A Systems Manager runbook is a repeatable set of steps that runs without SSH.
- Filter rules on the exact alarm so the response matches only the intended signal.
- Make steps idempotent, scope the IAM role, and fail closed when the state is unclear.
- Test the runbook manually, then check the execution record.
- Always notify a person, and review repeated runs as a sign of a deeper problem.
