---
id: awsdop-l-032
exam: aws-devops-pro
exam_version: DOP-C02
objective_ids:
- awsdop-5-2
lang: en
title: Choose and diagnose automatic EC2 recovery
summary: Match EC2 status signals to appropriate recovery actions and investigate failures.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/aws-certification/latest/devops-engineer-professional-02/devops-engineer-professional-02-domain5.html
  title: DOP-C02 Domain 5 task statements
  checked: '2026-12-13'
  expect:
  - Implement configuration changes in response to events
- url: https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/cloudwatch-recovery.html
  title: Configure CloudWatch action based recovery on an EC2 instance
  checked: '2026-12-13'
  expect:
  - StatusCheckFailed_System
  - instance is in the running state
- url: https://docs.aws.amazon.com/AmazonCloudWatch/latest/monitoring/alarm-actions.html
  title: CloudWatch alarm actions
  checked: '2026-12-13'
  expect:
  - actions happen only on state transitions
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
A media company runs a stateful reporting instance that must retain its instance ID and network identity during host trouble. During a maintenance review, operators discover that an alarm watches a generic CPU metric and attempts recovery whenever the host is busy. They need to distinguish host impairment from guest operating system failure and configure a response that matches the actual signal.
:::

## What you need to know

### Read the status check that failed
EC2 status checks expose different failure layers. A system status check concerns the AWS infrastructure required to use the instance. An instance status check evaluates the instance software and network reachability from the instance. Attached EBS status checks report volume impairment. These signals have different likely owners and remedies. A single generic “instance unhealthy” label loses useful diagnostic information.

CloudWatch action based recovery is designed for an underlying hardware or software issue that causes a system status check failure. Its alarm watches `StatusCheckFailed_System`. If configured and supported, the recovery action attempts to move the running instance to different hardware. It retains the instance identity and network addresses described in the EC2 documentation, while data in memory is lost during recovery.

An instance status check failure points toward the guest or its configuration. Investigate operating system reachability, boot logs, resource exhaustion, and network configuration. A reboot action may fit a confirmed instance health problem, but it does not move the instance to a different host. A system failure and an instance failure are not interchangeable merely because both affect availability.

### Select a response with known limits
Recovery has eligibility conditions. The instance must be running, the instance type must support recovery, and available replacement capacity must exist. Service events or capacity constraints can prevent recovery. Reaching the daily recovery attempt limit is another documented failure condition. A configured action is therefore an automated attempt, not a guarantee of restoration.

CloudWatch alarm actions generally run on a state transition. They do not continuously repeat simply because an alarm remains in ALARM. A recovery workflow should also notify operators and capture the outcome. Alarm actions for EC2 are supported on standard metric alarms; the CloudWatch documentation distinguishes these from several multi-time-series and log alarm types.

| Signal or symptom | Likely layer | First response to consider |
|---|---|---|
| `StatusCheckFailed_System` | AWS host or underlying system | Supported recovery action, then inspect outcome |
| `StatusCheckFailed_Instance` | Guest operating system or instance networking | Inspect logs and configuration; consider reboot when appropriate |
| Application health endpoint fails, EC2 checks pass | Application or dependency | Inspect application telemetry and dependent services |
| Attached EBS status check fails | Storage path or volume | Investigate volume impairment and replacement design |

Do not attach a host recovery action to a high CPU alarm. CPU pressure may be a workload issue and moving hosts does not fix a bad query, memory leak, or capacity plan. Conversely, an application health check may fail while EC2 status checks remain green. Monitor the layer that corresponds to the desired recovery behavior.

## How it works in practice

For the reporting instance, the operations engineer verifies its instance type supports action based recovery and confirms it is not part of an incompatible service event. The engineer creates a standard CloudWatch metric alarm on the per-instance system status check metric. The alarm threshold is a failed system check, with an evaluation period chosen to match the response objective and the service’s monitoring configuration. The recovery action is attached to the alarm, and an SNS topic sends the outcome to the operations team.

A command can inspect instance status and scheduled events:

```bash
aws ec2 describe-instance-status \
  --instance-ids i-0123456789abcdef0 \
  --include-all-instances
```

The command returns status information that helps the operator determine whether the instance is running and which checks have failed. Confirm the AWS CLI output fields against the API reference and the current account before using it in a runbook. Keep the instance ID as an explicit parameter, and do not infer production identity from a display name alone.

After an alarm action fires, review both alarm history and the EC2 status. If recovery succeeded, confirm application-level health, not just the instance state. The instance can be running while a service remains unavailable because a process did not restart or a dependency is unhealthy. If the action failed, check the AWS Health Dashboard, instance type support, current state, and recovery capacity conditions. Do not respond by repeatedly changing alarm thresholds without identifying which prerequisite failed.

For an instance status check failure, obtain system logs and application logs through the available access path. A reboot may clear transient problems, but it can also erase useful in-memory diagnostic context. Capture relevant telemetry before a restart when operationally feasible. If the guest cannot be reached, inspect boot output and recent configuration changes, then use a recovery procedure that preserves evidence and data requirements.

### Validate the alarm before relying on it

A test plan should confirm the metric namespace, instance dimension, threshold, evaluation periods, missing data treatment, and action target. A metric with the wrong instance dimension can produce a valid alarm on the wrong resource. Missing data can temporarily put a status alarm into INSUFFICIENT_DATA even when the instance is healthy. Do not configure this state as a failure signal that triggers a disruptive response.

Document the recovery objective and what the action preserves or loses. Recovery keeps the instance identity and addresses stated by AWS, but in-memory data is lost. For a stateful workload, confirm that durable storage and application recovery procedures address that consequence. If the workload is in an Auto Scaling group, consider whether replacement behavior is already provided and whether an individual recovery action conflicts with the fleet design.

:::predict The instance must retain identity; system status is impaired and instance status healthy. Which signal should trigger recovery?
Use system status check failure. CPU pressure does not establish a host failure.
:::
```oca-lab
{
  "id": "awsdop-32-branch-01",
  "type": "branch",
  "title": "Check EC2 recovery",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "The instance must retain identity during host trouble. What signal fits recovery?",
      "choices": [
        {
          "label": "Trigger recovery on CPU load.",
          "verdict": "avoid",
          "outcome": "A healthy host may restart during busy periods.",
          "explain": "CPU pressure is not proof of host impairment."
        },
        {
          "label": "Use system status check failure.",
          "verdict": "best",
          "outcome": "Recovery follows the host signal and preserves instance identity.",
          "explain": "System status is the matching host signal.",
          "next": "second"
        }
      ]
    },
    "second": {
      "prompt": "The system check passes after recovery. How should the operator verify that the application is back?",
      "choices": [
        {
          "label": "Close the ticket when the CPU graph returns to normal.",
          "verdict": "avoid",
          "outcome": "The workload may still be unavailable.",
          "explain": "CPU usage alone cannot demonstrate that the expected instance is serving requests."
        },
        {
          "label": "Match the instance ID to the original and run the application health check.",
          "verdict": "best",
          "outcome": "Both identity and service behavior are verified.",
          "explain": "A healthy host can still run an application that failed to start."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Using `StatusCheckFailed_Instance` for host recovery.** Select the system status metric for host-level recovery.
- **Using CPU saturation as evidence of host failure.** Investigate workload pressure and application metrics separately.
- **Assuming recovery is guaranteed.** Verify support, running state, service events, capacity, and attempt limits.
- **Treating a running instance as a healthy service.** Confirm application endpoints and dependencies after recovery.
- **Treating missing metrics as a failed check.** Configure missing data behavior so gaps do not trigger risky actions.
- **Ignoring memory loss.** Plan for volatile application state during a host migration and reboot.
:::

:::exam-lens Exam focus
- Match the system status metric to EC2 recovery actions.
- Distinguish host, guest, storage, and application failures.
- Recognize eligibility constraints and the limits of automated recovery.
- Verify service health after an infrastructure action completes.
:::

## Summary

- System status checks concern infrastructure; instance checks point toward the guest or its network path.
- Recovery uses a CloudWatch alarm on `StatusCheckFailed_System` for supported instances.
- Recovery can fail when prerequisites or replacement capacity are unavailable.
- A successful EC2 action still requires application-level verification.
- Preserve diagnostic evidence and account for loss of in-memory state.
