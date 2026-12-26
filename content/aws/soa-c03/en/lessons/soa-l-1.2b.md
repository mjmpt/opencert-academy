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

:::brief Scenario
A batch worker runs on a set of EC2 instances. Every few nights a worker process runs out of disk space, the queue stops, and the on-call engineer wakes up to fix it by hand. The team wants the fix to run automatically when the disk alarm fires, record what it did, and still notify a person. Your change ticket covers an event rule, a remediation runbook, and a test that proves the automation works before it runs at 03:00 on a real night.
:::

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

:::warning Common pitfalls
1. **Matching every alarm.** A rule without an alarm name filter starts the runbook for unrelated alarms. Match the exact alarm.
2. **Runbooks that are not repeatable.** An event can arrive twice. Write steps that are safe to run again.
3. **No notification.** A fix that runs silently hides the fact that the disk fills every week. Always notify, and review the trend.
4. **Over-broad permissions.** A role with `*` on every resource lets a bad parameter damage other instances. Scope the role to the resources the runbook needs.
5. **Testing only the happy path.** Run the failure path too, for example a cleanup that still leaves the disk too full, so the runbook fails loudly.
:::

:::exam-lens Exam focus
- Build an EventBridge rule that matches a CloudWatch alarm state change and routes it to a target.
- Choose Systems Manager Automation to remediate an issue without inbound access.
- Describe how an Automation runbook is parameterised, tested and recorded.
- Decide when an automatic response is safe and when a human must approve it.
- Explain why steps should be idempotent and roles should be narrow.
:::

### Establish whether the volume or instance is limiting work

A claims-processing batch takes 38 minutes instead of its usual 19. During the run, the gp3 volume reports 15,500 IOPS against a provisioned 16,000, throughput of 180 MiB/s against 250 MiB/s, and a rising queue. The EC2 instance's EBS bandwidth metric is also near its documented ceiling. The storage team proposes increasing volume throughput. The application owner proposes a larger instance. A third explanation is that a recent query change doubled the number of reads. The volume data alone cannot choose among these. IOPS near the configured value suggests an IOPS constraint, while instance bandwidth saturation suggests a second ceiling. Compare the number of operations and bytes with a normal run and review the job's query and release timeline. If operation count doubled while bytes per operation stayed similar, the workload changed. If volume throughput is below its setting but the instance is saturated, raising the volume limit alone is unlikely to help.

Use aligned time windows. A daily average can erase a 10-minute saturation interval, and a whole-instance metric can conceal which attached volume is busy. Compare the exact batch start and end, and inspect volume-specific queue, read and write operations, and bytes. Check whether backup, snapshot, or another scheduled workload overlapped. A prior run from a different dataset is not a fair baseline unless the input size and job phase are comparable. Record those qualifications so the team does not overstate what the graphs prove.

Distinguish IOPS from throughput by looking at operation size and volume. A workload that performs many small reads can consume IOPS without reaching a high byte rate. Large sequential transfers can use substantial throughput with fewer operations. The two metrics are related through average operation size, but they are not interchangeable. Raising one parameter when the other is constrained can increase cost without shortening the job. The instance EBS limit adds another boundary: a volume may be configured above what the instance can deliver. That is why the proposal must include both the volume configuration and the instance's EBS capability.

The least disruptive next step is to confirm the workload change and current ceilings, then pick one reversible intervention. If the query change explains a doubling in reads, test the query correction in a controlled environment before provisioning more storage. If the instance is demonstrably at its bandwidth limit during the relevant phase, evaluate an instance configuration with adequate EBS bandwidth and estimate cost. If the volume reaches its IOPS setting while the instance has headroom, an IOPS increase is a better matched trial. Define a success criterion such as batch duration and queue reduction, then compare the same workload after the change.

Keep the original settings and observation window in the change ticket. If the first change fails, revert or reassess instead of stacking a larger instance and higher volume limits together. Multiple simultaneous changes make attribution difficult. The goal is not merely to make a chart look quieter. It is to restore the batch service level with a measured, supportable change and a clear rollback path.

:::predict The batch uses 15,500 of 16,000 provisioned IOPS, 180 of 250 MiB/s throughput, and the instance is at its EBS bandwidth ceiling. What should be established before changing volume throughput?
Establish whether the workload changed and whether the instance ceiling is the active limit. The volume is not at its throughput setting, so increasing that setting alone may not improve delivery. Compare query and operation counts with a comparable run.
:::

```oca-lab
{
  "id": "soa-c03-1-2b-batch-storage-limit",
  "title": "Choose a measured batch performance change",
  "prompt": "Use the batch measurements to select the next administrative investigation.",
  "start": "read-evidence",
  "nodes": {
    "read-evidence": {
      "prompt": "The claims batch uses 15,500 of 16,000 IOPS and 180 of 250 MiB/s; the EC2 instance EBS bandwidth is at its ceiling. Which proposal is best supported?",
      "choices": [
        {
          "label": "Increase gp3 throughput immediately because the job duration doubled.",
          "verdict": "avoid",
          "outcome": "The proposed setting does not match the observed saturated boundary",
          "explain": "Throughput remains below the volume setting while the instance EBS ceiling is reached. Raising volume throughput alone may not increase delivered bandwidth."
        },
        {
          "label": "Compare workload operation counts and instance EBS capability with a matched run, then evaluate an instance change if the ceiling persists.",
          "next": "verify-change",
          "verdict": "best",
          "outcome": "The measured instance constraint and workload change are both tested",
          "explain": "The instance ceiling is direct evidence, but a changed query or job volume may also explain the regression. A matched comparison keeps the proposal tied to the active workload."
        }
      ]
    },
    "verify-change": {
      "prompt": "A matched run confirms the instance EBS ceiling during the same batch phase, with no increase in operation count. What makes the next change reviewable?",
      "choices": [
        {
          "label": "Change one instance capacity variable in an approved window, then compare batch duration and queue behavior and retain rollback details.",
          "verdict": "best",
          "outcome": "The intervention has a measurable result and recovery path",
          "explain": "The repeated ceiling supports an instance-level trial. One change and a matched workload make its effect attributable, while rollback details limit operational risk."
        },
        {
          "label": "Increase instance size and volume IOPS and throughput together so every storage limit has extra margin.",
          "verdict": "avoid",
          "outcome": "Cost rises and the result cannot be attributed to one limit",
          "explain": "The evidence identifies an instance bandwidth ceiling and does not show volume throughput saturation. Simultaneous changes obscure whether any one adjustment helped."
        }
      ]
    }
  },
  "type": "branch"
}
```

## Summary

- EventBridge routes events from alarms and other services to targets with rules.
- A Systems Manager runbook is a repeatable set of steps that runs without SSH.
- Filter rules on the exact alarm so the response matches only the intended signal.
- Make steps idempotent, scope the IAM role, and fail closed when the state is unclear.
- Test the runbook manually, then check the execution record.
- Always notify a person, and review repeated runs as a sign of a deeper problem.
