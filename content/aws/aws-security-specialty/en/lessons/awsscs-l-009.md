---
id: awsscs-l-009
exam: aws-security-specialty
exam_version: SCS-C03, in use beginning 2025-12-02
objective_ids:
- awsscs-detect-1.3
lang: en
title: Diagnose CloudWatch alarm gaps and false confidence
summary: Trace an alert from metric or log input through alarm state and action configuration.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/aws-certification/latest/security-specialty-03/security-specialty-03-domain1.html
  title: 'Content Domain 1: Detection (AWS Certified Security Specialty)'
  checked: '2026-12-13'
  expect:
  - Analyze the functionality, permissions, and configuration of resources
  - Create metrics, alerts, and dashboards
- url: https://docs.aws.amazon.com/AmazonCloudWatch/latest/monitoring/CloudWatch_Alarms.html
  title: Using Amazon CloudWatch alarms
  checked: '2026-12-13'
  expect:
  - A metric alarm watches a single CloudWatch metric
  - A log alarm monitors the results of a CloudWatch Logs Insights query
  - CloudWatch doesn’t test or validate the actions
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
A security operations center receives no notification when authentication failures rise sharply in an application. The CloudWatch dashboard shows a graph, but responders cannot tell whether the alarm evaluated the intended data, entered ALARM, or failed to invoke its action. The service owner needs a diagnostic sequence that preserves the distinction between detection and notification.
:::

## What you need to know

### Follow the alert chain

A CloudWatch alarm is a chain of dependencies. A metric alarm evaluates one metric or a metric math expression against a threshold over evaluation periods. A log alarm evaluates results from a scheduled CloudWatch Logs Insights query. A composite alarm evaluates the states of other alarms. The alarm can then invoke configured actions such as publishing to an SNS topic or creating an investigation or incident. A dashboard graph is not proof that this whole chain works.

For a missing notification, inspect the alarm state and its history first. If it never entered ALARM, troubleshoot the input, dimensions, query, threshold, period, or missing-data treatment. If it entered ALARM but no notification arrived, inspect the configured action and target. CloudWatch does not validate that configured actions exist, and AWS warns that it does not detect certain resulting SNS or EC2 action errors. An alarm can therefore evaluate correctly while its downstream route is broken.

A metric alarm identifies a specific metric or expression. Dimensions are part of metric identity. A custom metric with the right namespace and name but missing dimensions may not represent the intended workload. For a log alarm, the scheduled Logs Insights query must return the expected aggregate result. Confirm the query's log group selection, time range, parsing assumptions, and returned fields before changing the alarm threshold. Otherwise the response can hide an ingestion or query defect by making the threshold easier to cross.

### Interpret alarm states carefully

`OK` means the evaluated data is not breaching under the configured rule. `ALARM` means the rule is breached. `INSUFFICIENT_DATA` means the alarm does not have enough data to evaluate as configured; it can occur when a resource does not emit metrics under certain conditions or when metric data is absent. AWS documents that some resources emit no metric data in specific states and that each alarm can specify how missing data is treated. Do not assume every `INSUFFICIENT_DATA` state means an attack or an alarm service failure.

Composite alarms can reduce noise by requiring a combination of underlying alarm states. That filtering also creates a dependency: a composite that remains OK may reflect a false condition in one child alarm. Trace each child alarm and verify its state, input, and evaluation history. Composite alarms can send notifications and create certain operational records, but they cannot perform EC2 or Auto Scaling actions. Select actions that match the alarm type and intended response.

Alarm actions occur on state changes, with a documented exception for Auto Scaling actions. A test that manually sets an alarm state is temporary until the next comparison. A test notification or state change should not be mistaken for proof that the underlying metric or log query is correct. Keep production tests controlled and record which stage each test exercised.

## How it works in practice

For an authentication failure alert, begin with a known time range and a harmless test event. Confirm that the source log arrived in the intended log group. Run the Logs Insights query directly and check that it returns the count the alarm should evaluate. Then inspect the alarm's state history and configured action target.

```text
Input: application authentication events
Query: count matching failures by evaluation window
Alarm: threshold comparison over configured periods
Action: SNS topic or approved incident workflow
```

For a metric alarm, inspect the namespace, metric name, dimensions, statistic, threshold, and evaluation periods. For a log alarm, inspect the query, schedule, selected groups, and aggregate output. For a composite alarm, trace the rule expression and each referenced alarm. Do not adjust all three layers at once. Change one identified defect, then rerun the test and record whether the alarm transitions and whether the action target receives it.

A practical investigation table in the incident record can track timestamp, producer evidence, alarm input result, alarm state, and action result. If the log event never arrived, fix producer logging before modifying the alarm. If the query result is zero despite the event being present, inspect parsing and filters. If the alarm enters ALARM but the SNS subscriber sees nothing, validate the topic ARN, topic policy, subscriptions, and any relevant delivery status. If the alarm action is invalid, repair that target and test it separately.

Finally verify the recovery path. An alarm that enters ALARM once but does not return to OK may have stale input, missing-data behavior, or a threshold unsuitable for the operational pattern. The objective is to troubleshoot the complete security monitoring solution, not merely make a colored dashboard tile appear. Preserve enough evidence to show which stage was tested and what changed.

### Diagnostic comparison

| Alarm stage | Evidence to inspect | Common fault |
|---|---|---|
| Producer and ingestion | Log event or metric in expected account, Region, and time range | Missing source data or wrong scope |
| Alarm input | Metric dimensions or Logs Insights result | Wrong metric identity, query, or filter |
| Evaluation | State and alarm history | Threshold, periods, or missing-data behavior |
| Composite rule | Child alarm states and rule expression | One dependency never reaches required state |
| Action | Configured target and delivery evidence | Invalid or unauthorized SNS or incident target |

### Diagnostic review: preserve the detection-to-response boundary

Start with the exact metric, namespace, dimensions, and time range shown on the dashboard. Confirm that the alarm evaluates the same series rather than a similar graph, and inspect its state history around the increase. If no ALARM transition occurred, investigate the threshold, evaluation periods, statistic, and missing-data configuration before touching the notification target. If the alarm did enter ALARM, inspect its action configuration and history, verify the SNS topic ARN and publish permissions, and check whether delivery reached the subscriber. A confirmed notification delivery still does not prove that the human responder saw or acknowledged it, so include an on-call receipt test in the response exercise. Keep the event and alarm timestamps aligned, since delayed metric publication can shift evaluation. Use a controlled test signal and a named responder to validate the full chain without creating an unbounded production alarm. Document where the chain stopped, then make the narrow correction and repeat the same evidence check.

:::predict Authentication failures rise sharply and the dashboard has a graph, but no responder received a notice; what sequence proves whether detection or notification failed?
Inspect the alarm's metric and dimensions, threshold, evaluation window, state history, and missing-data treatment first. If it entered ALARM, verify the configured action, topic ARN, publish permission, and delivery record with a controlled test; a graph alone proves neither evaluation nor notification.
:::
```oca-lab
{
  "id": "awsscs-009-alarm-to-notification",
  "type": "branch",
  "title": "Find where the authentication alert chain stopped",
  "start": "evaluate",
  "nodes": {
    "evaluate": {
      "prompt": "Authentication failures rise sharply and the dashboard graphs the metric, but responders hear nothing. What is the first diagnostic split?",
      "choices": [
        {
          "label": "Replace the SNS topic immediately because any silent alert must be a notification failure.",
          "verdict": "avoid",
          "outcome": "A possible metric or evaluation mismatch is left unexamined and the target may not be the fault.",
          "explain": "First determine whether the alarm entered ALARM. If it did not, investigate its evaluated series and settings before the action path."
        },
        {
          "label": "Inspect the alarm’s exact metric dimensions and state history to determine whether it entered ALARM.",
          "verdict": "best",
          "outcome": "The next check is selected based on whether detection evaluated the intended series and changed state.",
          "explain": "A graph does not prove alarm evaluation. The metric, dimensions, threshold, and state history establish whether detection occurred.",
          "next": "notify"
        }
      ]
    },
    "notify": {
      "prompt": "The alarm history confirms an ALARM transition, but no responder received the message. What should the owner verify?",
      "choices": [
        {
          "label": "Lower the alarm threshold further and wait for another authentication spike.",
          "verdict": "avoid",
          "outcome": "Changing the detection threshold adds no evidence about the failed notification action.",
          "explain": "The alarm already entered ALARM. Inspect its configured action and delivery records, then test with a responder present."
        },
        {
          "label": "Check the configured topic ARN, publish authorization, action history, and subscriber delivery using a controlled test.",
          "verdict": "best",
          "outcome": "The owner can pinpoint whether the action, topic permission, or final delivery failed.",
          "explain": "Once detection is confirmed, trace the notification chain and verify receipt. A valid graph or alarm state alone does not establish delivery."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Treating a dashboard graph as an alarm test.** Check the alarm's input and state history separately.
- **Lowering the threshold before validating the query.** Confirm the event is ingested and the query returns the intended count.
- **Reading `INSUFFICIENT_DATA` as an attack signal.** Check whether the monitored resource emits data in that state and review missing-data treatment.
- **Assuming CloudWatch validated an SNS action.** Verify the target exists and can receive the action.
- **Ignoring child alarms in a composite.** Trace every condition in the composite rule.
- **Using a manual state change as end-to-end proof.** It tests a temporary state, not the producer or query path.
:::

:::exam-lens Exam focus
- Differentiate metric, log, and composite alarm inputs.
- Trace failures from producer data to alarm evaluation to action delivery.
- Interpret `INSUFFICIENT_DATA` in light of missing data and resource behavior.
- Validate dimensions, query results, state history, and configured action targets.
- Recognize that composite alarms can reduce noise but depend on child alarm correctness.
:::

## Summary

- A functioning graph does not prove an alarm action works.
- Metric dimensions and Logs Insights query results determine what the alarm evaluates.
- State history separates input and evaluation problems from action delivery problems.
- CloudWatch does not validate that every configured action target is usable.
- End-to-end verification should test each stage with a controlled event.
