---
id: awsscs-l-003
exam: aws-security-specialty
exam_version: SCS-C03, in use beginning 2025-12-02
objective_ids:
- awsscs-detect-1.1
lang: en
title: Design alarms that produce useful security signals
summary: Choose metric or log alarms, handle missing data deliberately, and validate
  notifications before depending on an alert.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/aws-certification/latest/security-specialty-03/security-specialty-03-domain1.html
  title: 'Content Domain 1: Detection (AWS)'
  checked: '2026-12-13'
  expect:
  - Create metrics, alerts, and dashboards to detect anomalous data and events
  - Create and manage automations to perform regular assessments and investigations
- url: https://docs.aws.amazon.com/AmazonCloudWatch/latest/monitoring/CloudWatch_Alarms.html
  title: Using Amazon CloudWatch alarms
  checked: '2026-12-13'
  expect:
  - A metric alarm watches a single CloudWatch metric
  - An alarm invokes actions only when the alarm changes state
  - You can specify how each alarm treats missing data
- url: https://docs.aws.amazon.com/AmazonCloudWatch/latest/monitoring/AlarmThatSendsEmail.html
  title: Using Amazon CloudWatch alarms (AWS)
  checked: '2026-12-13'
  expect:
  - CloudWatch doesn't test or validate the actions that you specify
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
A logistics company sees a CloudWatch dashboard turn gray for a critical API's error-rate alarm during a deployment. The on-call team assumed gray meant healthy and did not notice that the metric had stopped arriving. A second alarm is permanently red because it uses an invalid SNS topic ARN. The monitoring owner must make states interpretable and verify that alarm actions reach a real responder.
:::

## What you need to know

### Metrics and logs answer different questions

A CloudWatch metric alarm watches one metric or the result of a metric math expression. It compares values with a threshold across evaluation periods. This is useful when a workload emits a stable numerical signal, such as request failures or queue depth. Dimensions matter: a metric with the wrong namespace, name, or dimension set may not contain the data the alarm expects.

A log alarm evaluates results from a scheduled CloudWatch Logs Insights query. It can detect patterns in log data without first creating metric filters. Use this when the condition is naturally expressed as a query over events, such as a recurring authentication rejection pattern. Review query cost, schedule, log retention, and evaluation timing as part of the design. Neither metric nor log alarms understand business context unless the signal or query expresses it.

Composite alarms combine the states of other alarms using a rule expression. They can reduce noise by notifying only when a combination of conditions is met. For example, an infrastructure alarm and an application error alarm may both need to be in alarm before a broad incident notification fires. Composite alarms can send SNS notifications and create investigation or incident records, but they cannot perform EC2 or Auto Scaling actions. Keep the underlying alarms visible for diagnosis.

### State and missing data

An alarm can be in `OK`, `ALARM`, or `INSUFFICIENT_DATA`. `INSUFFICIENT_DATA` is not automatically equivalent to either success or failure. Some resources emit metrics only under certain conditions. AWS gives an unattached EBS volume as an example that might not send metric data. The correct interpretation depends on the monitored resource and expected signal cadence.

Decide how missing data should be treated. For a heartbeat metric, missing data may indicate the workload or telemetry path failed. For a metric emitted only when activity occurs, no datapoint may be normal. Document the expected behavior and use the alarm's missing-data setting accordingly. Also create separate monitoring for telemetry pipelines when their failure would make important alerts blind.

### Actions and notification reliability

CloudWatch alarms can invoke actions such as publishing to SNS, starting an investigation, or creating an OpsItem or incident, depending on alarm type. CloudWatch does not validate that configured actions exist or detect all errors from attempts to invoke nonexistent actions. A saved alarm configuration is not proof of successful delivery.

Alarm actions generally run when the alarm changes state. Auto Scaling actions are an exception and can continue to be invoked once per minute while the alarm remains in its new state. This distinction matters when diagnosing duplicate notifications or repeated scaling behavior. Use alarm history to examine state changes and timestamps. CloudWatch retains alarm history for 30 days, so export or capture evidence separately if policy requires longer retention.

Cross-account metric alarms can watch metrics in other accounts when cross-account functionality is enabled. Some combinations have limitations, including cross-account composite alarms. Central monitoring architecture must account for supported alarm types and metric access, not assume every alarm can be moved unchanged into the security account.

| Alarm type | Input evaluated | Useful when | Design concern |
|---|---|---|---|
| Metric alarm | Metric or metric math result | A numerical signal has stable meaning | Correct namespace, dimensions, periods, and missing-data choice |
| Log alarm | Scheduled Logs Insights query result | A pattern is easier to express over log events | Query scope, schedule, permissions, and log availability |
| Composite alarm | States of other alarms | A combination should reduce noise | Underlying states must remain diagnosable; no EC2 action support |

## How it works in practice

The logistics team monitors an API's error count and a telemetry heartbeat. The error alarm pages the service owner when the defined threshold is breached over selected periods. The heartbeat alarm treats missing data as a problem because the agent is expected to publish continuously. This prevents a silent collector from making the main dashboard appear quiet.

The team configures a notification destination, then validates it in a controlled change. It confirms the SNS topic ARN and policy, verifies the subscription, and causes a safe state transition using a non-production test alarm or the documented `SetAlarmState` mechanism. A forced state is temporary until the next alarm comparison, so it tests the notification path but does not prove that the metric is correct. The team separately checks that the alarm has the intended namespace, metric name, and dimensions.

For example, the alarm definition review records these decisions:

```text
Signal: Api5xxCount
Source: application metric from production service
Dimensions: Service=shipping-api, Environment=prod
Missing data: breaching for the independent telemetry heartbeat
Action: SNS topic owned by the on-call platform group
Test evidence: state transition, notification receipt, owner acknowledgement
```

The team avoids setting missing data to breaching for every metric. Some metrics are sparse by nature. For those, the owner compares the alarm period with expected emission and decides whether a missing point should be ignored, treated as a breach, or treated as non-breaching. The reason is written down so future changes do not flatten different telemetry patterns into one policy.

To reduce repeated pages, the team creates a composite alarm over a service health alarm and a security-relevant anomaly alarm. The composite sends a notification when the documented combination is met. The underlying alarms remain on the dashboard for the responder. The team does not use a composite alarm to perform an EC2 action because that action type is not supported there.

After deployment, the monitoring owner reviews alarm history, state transitions, and delivery evidence. If an alarm remains in `INSUFFICIENT_DATA`, the investigation checks the resource's metric publication conditions, dimensions, account access, and Region. If it remains in `ALARM` without notification, the team checks the configured action, topic permissions, subscription status, and history. These are separate failure paths and should not be collapsed into a vague statement that CloudWatch is broken.

### Alarm review: distinguish state from delivery

The gray dashboard does not tell the responder that the API recovered. Inspect the alarm's state reason, evaluation periods, threshold, and treatment of missing data, then confirm the expected metric is still arriving during the deployment. If the metric stopped, the alarm may be in an insufficient-data state rather than a normal state. For the permanently red alarm, validate the configured SNS topic ARN against the intended topic and check that the alarm action can publish to it. A correct alarm state and a delivered notification are separate acceptance checks. Use a controlled test window with the responder present, record the state transition and delivery result, and restore the approved production settings after the test. Keep the notification destination under an owner who can maintain it. This prevents teams from interpreting a color alone as proof that either detection or response is working.

:::predict A critical API alarm turns gray during deployment and another stays red because its SNS topic ARN is invalid; what should the monitoring owner check first?
Treat gray as insufficient or missing metric data until the alarm configuration and metric stream are checked, not as healthy. Separately validate the exact SNS topic ARN, permissions, and delivery using a controlled alarm action test, then document evaluation state and responder receipt.
:::

:::warning Common pitfalls
- **Reading `INSUFFICIENT_DATA` as healthy.** Determine whether the metric should have been emitted and alarm on missing telemetry where appropriate.
- **Assuming the alarm action was validated.** Confirm the destination exists and perform a safe end-to-end notification test.
- **Using a metric alarm for an event pattern without a metric.** Consider a log alarm or a service finding workflow when that better matches the signal.
- **Letting a composite hide its component states.** Keep underlying alarms visible for diagnosis.
- **Applying one missing-data policy to every metric.** Match behavior to the signal's expected cadence.
- **Confusing alarm state testing with metric validation.** A forced state tests action delivery, not the metric definition.
:::

:::exam-lens Exam focus
- Select metric, log, or composite alarms based on the signal and intended decision.
- Interpret `INSUFFICIENT_DATA` in relation to expected metric publication.
- Verify action destinations and distinguish alarm evaluation from notification delivery.
- Use composite conditions to reduce noise while retaining diagnostic detail.
- Account for cross-account and action-type limitations in centralized designs.
:::

## Summary

- Metric alarms evaluate metric values, while log alarms evaluate scheduled query results.
- Composite alarms combine alarm states and can reduce notification noise.
- Missing-data behavior must match the signal's expected publication pattern.
- CloudWatch does not validate configured actions, so test actual delivery.
- Alarm history helps diagnose state transitions but has bounded retention.
