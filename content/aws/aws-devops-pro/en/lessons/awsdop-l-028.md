---
id: awsdop-l-028
exam: aws-devops-pro
exam_version: DOP-C02
objective_ids:
- awsdop-4-3
lang: en
title: Turn signals into bounded operational responses
summary: Connect alarms and health signals to safe notification, scaling, and remediation actions.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/aws-certification/latest/devops-engineer-professional-02/devops-engineer-professional-02-domain4.html
  title: DOP-C02 Domain 4 task statements (AWS)
  checked: '2026-12-13'
  expect:
  - Alert notification and action capabilities
  - Configuring health checks
- url: https://docs.aws.amazon.com/eventbridge/latest/userguide/eb-what-is.html
  title: What Is Amazon EventBridge? (AWS)
  checked: '2026-12-13'
  expect:
  - filter, transform, and deliver events
  - EventBridge Scheduler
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
A subscription service sees periodic latency spikes during a partner data import. The on-call engineer receives several unrelated alarms, while the service sometimes scales after the spike has passed. The reliability team wants responses tied to meaningful signals, with human review for actions that could interrupt customer traffic.
:::

## What you need to know

### Signals have different meanings

A metric alarm evaluates a metric over configured periods and transitions among states such as OK, alarm, and insufficient data. The state transition can notify a topic or invoke a supported action. The signal should represent a customer or operational condition, not simply a convenient counter. CPU utilization may explain saturation, but request latency, error rate, queue age, and healthy capacity often describe impact more directly. Pair a symptom metric with diagnostic metrics so the responder can tell whether a scale action is likely to help.

An alarm is not the same as an event rule. CloudWatch alarms evaluate metric data over time and report state changes. EventBridge rules match events emitted by AWS services or applications and route matching records. Both can participate in a response workflow, but their inputs differ. Use a metric alarm for a measured threshold or anomaly; use an event rule for a discrete change such as a health event or resource state transition. Avoid translating every event into an alarm when the event already contains the required condition.

### Choose an action with a controlled blast radius

Some alarm actions notify people. Others invoke automation, recover an instance under supported conditions, or adjust capacity through a scaling integration. Automatic scaling is appropriate when a workload has a known relationship between load and capacity and when the scaling policy has tested bounds. Define minimum and maximum capacity based on service limits and budget controls. Configure cooldown or stabilization behavior as appropriate to the scaling service. Monitor whether new capacity becomes healthy; a desired capacity number does not prove the application is ready.

Remediation should be proportional to confidence. A reversible action with a narrow scope can be automated after tests. An action that changes network access, deletes data, or shifts all production traffic should require approval or a runbook with explicit safeguards. Make the automation idempotent, verify preconditions, record the initiating alarm or event, and stop safely when the resource is outside the expected state. A response that repeatedly retries an unsafe action can turn a local incident into a broader outage.

### Health checks and dependency awareness

A health check answers a particular question. A load balancer target health check tells whether a target passes its configured checks. A Route 53 health check can inform routing decisions based on endpoint or calculated health. These checks do not automatically establish that every user workflow works. A process may answer a basic probe while failing its database dependency. Design checks that are fast, bounded, and aligned with the failure domain. Avoid making a shared dependency failure cause every instance to fail readiness unless removing all capacity is the intended response.

When a health check affects routing or replacement, define recovery behavior and test it. A false unhealthy result can remove good capacity. A false healthy result can continue routing requests to a failing application. Keep checks independent from the response when possible: collect the check result, compare it with service-level indicators, and monitor the action that follows. Document which component owns the check and how quickly it should converge after a recovery.

### Configuration remediation

AWS Config can evaluate resource configuration against rules. A noncompliant result can lead to a notification or remediation action. The rule detects a configuration condition; the remediation document or automation performs the correction. Test both pieces with a controlled nonproduction resource. Scope permissions to the intended resource types and actions. If the required fix depends on context, such as an approved exception or maintenance window, route the finding for review rather than applying a blanket correction.

## How it works in practice

Suppose a worker service accumulates messages because import demand exceeds normal capacity. The team first identifies the queue-age metric as the customer-impact signal and checks that the worker can process messages safely in parallel. A scaling policy adds workers within an approved range. A separate alarm notifies the operations topic if age continues to rise or if errors increase. This avoids treating every brief CPU increase as an incident.

The workflow has four steps. First, publish queue age and worker error metrics with consistent dimensions for service and environment. Second, configure an alarm that evaluates a sustained condition rather than a single noisy datapoint. Third, attach the scaling policy where the service supports that alarm or metric-based scaling pattern. Fourth, add a notification action for the sustained failure state and an alarm for insufficient data if missing telemetry itself matters. Validate the exact metric, period, statistic, and scaling integration in the selected service documentation before deployment.

For an event-based response, a health or configuration event can match an EventBridge rule and invoke an approved Systems Manager automation or Lambda function. The handler should first read the current resource state, confirm that it still matches the expected condition, and then perform a limited correction. It should write a structured result with the event identifier, resource identifier, action, and outcome. Send failed actions to a queue or other supported failure destination and notify the responsible team. Never put credentials or complete customer payloads in the notification.

Use a dry-run or nonproduction environment to test the full sequence. Generate the threshold or configuration condition, verify that the intended rule or alarm changes state, confirm the target receives the event, and observe the final resource state. Then test a duplicate event and a target permission failure. Record detection latency, action latency, and rollback steps. A single successful manual invocation does not validate the alarm, rule, IAM permissions, and failure path together.

CloudWatch dashboards can place the triggering metric, related errors, capacity, and action status together. An alarm description should name the affected service, point to the runbook, and state what the alarm does. It should not imply that an automated action is guaranteed. Review alarm noise after real traffic changes. If a team routinely silences an alarm, improve its signal or ownership rather than normalizing the silence.

## Comparison

| Signal or control | Best use | Response consideration |
|---|---|---|
| CloudWatch metric alarm | Threshold or anomaly over time | Tune evaluation and missing-data behavior |
| EventBridge rule | Discrete service or application event | Match the event contract and permission path |
| Load balancer health check | Target eligibility for routing | A bad check can remove healthy targets |
| AWS Config rule | Resource configuration compliance | Detection and remediation are distinct steps |

:::predict A queue-age alarm fires after a partner import, and the scaling action raises desired capacity, but new instances remain unhealthy. What should the response workflow do?
Hold further scale increases at the configured bound and notify the operator with the alarm and health evidence. Check whether the workload can use the added capacity and why targets fail health checks. Do not treat desired capacity as proof of ready service.
:::

:::warning Common pitfalls
- **Scaling on a weak proxy metric alone.** Confirm the metric correlates with demand and useful capacity.
- **Allowing unbounded capacity growth.** Set service and cost limits and monitor actual healthy capacity.
- **Making a probe depend on every backend.** A shared dependency issue can remove the entire fleet.
- **Treating compliance detection as remediation.** Configure, scope, and test the remediation separately.
- **Automating high-impact changes without guardrails.** Verify preconditions and require review for broad effects.
- **Ignoring insufficient telemetry.** Decide whether missing data should page, hold state, or trigger investigation.
:::

:::exam-lens Exam focus
- Match metric conditions to alarms and discrete events to event routing.
- Choose scaling, notification, health-check, or remediation actions based on the failure mode.
- Separate detection from corrective automation and account for permissions.
- Bound automated actions and make their outcomes observable.
:::

## Summary

- A useful signal reflects service impact and supports a clear decision.
- Alarms evaluate metrics; event rules route matching events.
- Scaling and health-check actions need limits and verification of healthy capacity.
- AWS Config identifies noncompliance; remediation is a separately controlled action.
- Test the end-to-end trigger, permissions, action, duplicate path, and failure handling.
