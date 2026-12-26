---
id: awsdop-l-030
exam: aws-devops-pro
exam_version: DOP-C02
objective_ids:
- awsdop-5-1
lang: en
title: Correlate service events with incident workflows
summary: Route AWS Health and audit events into a response process with clear ownership and evidence.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/aws-certification/latest/devops-engineer-professional-02/devops-engineer-professional-02-domain5.html
  title: DOP-C02 Domain 5 task statements (AWS)
  checked: '2026-12-13'
  expect:
  - Integrating AWS event sources
  - event-driven architectures
- url: https://docs.aws.amazon.com/systems-manager/latest/userguide/incident-manager.html
  title: AWS Systems Manager Incident Manager (AWS)
  checked: '2026-12-13'
  expect:
  - will no longer be open to new customers starting November 7, 2025
  - response plans
- url: https://docs.aws.amazon.com/eventbridge/latest/userguide/eb-what-is.html
  title: What Is Amazon EventBridge? (AWS)
  checked: '2026-12-13'
  expect:
  - AWS services
  - zero or more targets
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
A media company receives a notice that an AWS service issue may affect a production Region. At nearly the same time, a deployment role makes several API calls and the application begins returning errors. Responders need to distinguish a provider-side event from a change made in the account, preserve evidence, and notify the service owner without treating every notice as proof of customer impact.
:::

## What you need to know

### AWS Health and CloudTrail answer different questions

AWS Health provides information about AWS service events that can affect an account or resource, including scheduled changes and operational issues. The event scope and affected resources matter. A broad service notice may not affect every resource in a Region, and a resource-specific event may have a narrower impact. Route and classify the event, then compare the affected account, Region, service, and resource identifiers with the application's actual dependencies.

CloudTrail records activity involving supported AWS API operations. It can identify a principal, event time, API name, source address or service context, and affected resource fields when included. Use it to investigate what control-plane actions occurred. It does not show every data-plane request or explain application behavior by itself. Pair it with application logs, metrics, and traces when investigating customer-facing failure. Preserve event IDs and timestamps to correlate records across systems, accounting for time zones and delayed delivery.

An event-driven system should not assume that one source is the entire incident record. AWS Health can indicate a provider condition while CloudTrail shows a recent configuration change. CloudWatch can show when errors rose, and an application trace can identify the failing dependency. A responder should test both hypotheses rather than automatically rolling back the last deployment or declaring an AWS outage. The evidence should lead to a bounded action.

### Event routing and notification

EventBridge can route AWS service events and application events to targets based on event patterns. A rule can notify an SNS topic, enqueue work, or invoke a supported workflow. Keep broad collection separate from paging policy. Store or route relevant events for later review, while creating high-priority notifications only for events that meet documented conditions. This avoids turning a useful event feed into noise.

A notification should name the affected service, environment, account, Region, resource, source event identifier, and the next step. It should link to a runbook or authenticated console view. It should not include credentials or unredacted customer payloads. Define escalation ownership and a fallback if the notification target is unavailable. Delivery to a topic is not the same as acknowledgement by an on-call person, so monitor the response process where possible.

### Incident workflow availability and design

AWS Systems Manager Incident Manager combines response plans, engagements, runbooks, chat channels, and post-incident analysis. AWS documentation states that the service is no longer open to new customers starting November 7, 2025, while existing customers can continue using it. Therefore, a new account should not plan its incident process around gaining access to Incident Manager. Existing customers should verify their account eligibility and current service documentation before making a dependency on it.

The underlying operational pattern remains broadly useful: classify the signal, notify an owner, provide a response procedure, coordinate updates, capture actions, and review the incident afterward. Teams can implement these steps with services already available to them, such as EventBridge, SNS, SQS, Lambda, Step Functions, CloudWatch, and their established incident-management system. Choose based on current service availability, regional needs, data handling, and operational ownership. Do not confuse an exam objective example with a guarantee that a named service accepts new customers.

### Evidence and response safety

Keep original events or durable references long enough for investigations and audit needs. Limit who can read them. Record the rule version, target result, responder acknowledgement, remediation decision, and final outcome. If an automated action is used, log the precondition, resource identifier, action, and result. A workflow should stop when evidence is incomplete or when the affected resource is outside the approved scope.

A runbook should separate observation from change. First establish impact and likely cause. Then select a reversible mitigation, if one is needed, and confirm the result with customer-facing signals. Rollback is not always safe: a new configuration may have repaired a prior defect or the observed fault may be independent. Require approval for actions with broad blast radius. After recovery, capture a timeline and identify which detection or routing gap delayed response.

## How it works in practice

A service owner wants to correlate AWS Health notices and suspicious deployment changes with a rise in 5xx errors. The platform creates two event routes. One selects relevant Health events for the account and Region and sends them to an operations queue. The other routes selected CloudTrail-derived events, such as changes to deployment or network configuration, to an audit queue. A metric alarm separately signals a sustained increase in application errors. The response process correlates all three streams by time and resource, rather than treating one as definitive.

Begin with a limited test in a nonproduction account. Capture actual event examples and confirm their source, detail type, and field values. Create separate EventBridge rules so a change to Health filtering does not unintentionally alter audit routing. Test allowed and excluded events. Configure target resource policies and IAM roles for the specific event bus and destinations. Use least privilege, including read access only to the logs and queues responders need.

A normalization step can attach service ownership and severity from an internal catalog. It should preserve the original event ID and source timestamp. If the catalog lookup fails, send the event to a review queue instead of inventing an owner. The notification should state that a possible impact was detected, show the evidence references, and identify the first diagnostic checks. It should not say that the account is affected unless the event scope and resource mapping support that conclusion.

During the incident, the responder checks the Health event scope, compares the timeline with CloudTrail changes, and examines the alarm's related metrics. If a recent deployment changed a security group, the responder verifies the change request and current connectivity before rollback. If the Health event is broad but the affected resource list excludes the service, the team continues investigating the application signals. Every decision is tied to observed data and recorded in the incident timeline.

The workflow should handle delays and duplicates. AWS service events may arrive after the initial symptom. Deduplicate using stable source event identifiers when present, but retain later updates that change status or scope. Use separate records for updates rather than overwriting the original evidence. Alert on queue age and processing failures. If an integration is down, the queue buffers work, and the runbook describes how to restore and replay it safely.

After recovery, compare detection time, notification time, acknowledgement time, mitigation, and customer recovery. Identify whether the signal was missing, the event pattern was too narrow, target permission failed, or ownership data was stale. Change the rule or runbook through review, then exercise the path again. A post-incident review should improve the system, not merely document that a notification was sent.

## Comparison

| Evidence source | What it helps establish | What it does not establish alone |
|---|---|---|
| AWS Health | AWS service event scope and status | That a particular customer request failed |
| CloudTrail | Supported API activity and caller context | Full application or data-plane behavior |
| CloudWatch metric or log | Measured operational symptoms | The complete cause of a symptom |
| Application trace | Request path and dependency timing | Provider-wide service health |

:::predict AWS Health reports a possible regional service issue while CloudTrail shows a deployment role changed a load balancer setting minutes before errors rose. What should incident routing tell responders?
Route both records with their source identifiers and timestamps, then compare the Health event scope with affected resources and correlate the API change with application metrics and logs. Neither record alone proves root cause. Use the combined evidence to choose a bounded response.
:::

:::warning Common pitfalls
- **Treating a Health notice as proof of impact.** Match its scope to the account, Region, and resources.
- **Treating CloudTrail as application logging.** Correlate it with service metrics and application evidence.
- **Paging on every event.** Separate collection from severity and escalation policy.
- **Assuming a response service is available to every account.** Check current enrollment and service availability.
- **Automatically rolling back the newest change.** Validate evidence and preserve a safe approval boundary.
- **Discarding source identifiers during normalization.** Keep references that let investigators find original records.
:::

:::exam-lens Exam focus
- Distinguish AWS Health, CloudTrail, application events, and CloudWatch signals.
- Route selected events through EventBridge to notification and processing targets.
- Build an incident workflow that preserves evidence, ownership, and acknowledgement.
- Account for service availability constraints when choosing an operational design.
:::

## Summary

- AWS Health describes service events; CloudTrail records supported API activity.
- Neither source alone establishes the full customer impact or root cause.
- EventBridge can route events, while queues preserve work through consumer interruptions.
- Incident workflows need ownership, evidence, escalation, and safe change controls.
- Confirm current service eligibility before depending on an AWS incident-management feature.
