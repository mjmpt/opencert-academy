---
id: awsdop-l-040
exam: aws-devops-pro
exam_version: DOP-C02
objective_ids:
- awsdop-6-3
lang: en
title: Operationalize security findings and audit trails
summary: Operationalize security findings and audit trails. Covers audit coverage, findings, and investigation workflow.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/aws-certification/latest/devops-engineer-professional-02/devops-engineer-professional-02-domain6.html
  title: 'Content Domain 6: Security and Compliance'
  checked: '2026-12-13'
  expect:
  - Implement security monitoring and auditing solutions
  - Analyzing logs, metrics, and security findings
- url: https://docs.aws.amazon.com/guardduty/latest/ug/guardduty_findings_eventbridge.html
  title: Processing GuardDuty findings with Amazon EventBridge
  checked: '2026-12-13'
  expect:
  - create an EventBridge rule for GuardDuty findings
  - automatically archived with Suppression rules
- url: https://docs.aws.amazon.com/guardduty/latest/ug/findings_suppression-rule.html
  title: Suppression rules in GuardDuty
  checked: '2026-12-13'
  expect:
  - not sent to AWS Security Hub CSPM
  - Suppressed findings are not sent to AWS Security Hub CSPM, Amazon Simple Storage Service, Amazon Detective, or Amazon EventBridge
- url: https://docs.aws.amazon.com/config/latest/developerguide/config-concepts.html
  title: AWS Config terminology and concepts
  checked: '2026-12-13'
  expect:
  - read-only view into the source accounts
  - read-only view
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
A regional payments platform receives repeated security findings after a deployment changes an IAM policy and exposes an administrative endpoint. The on-call team sees alerts in several accounts but cannot tell which are actionable, while audit staff need evidence of configuration and API history. This lesson turns findings into a controlled workflow that preserves signal, correlates evidence, and limits response permissions.
:::

## What you need to know

### Build an event path with explicit stages

A security event workflow has four stages: collect, detect, route, and investigate or respond. CloudTrail supplies API audit events. GuardDuty evaluates supported activity and emits findings. EventBridge matches those findings and forwards them to a target. A ticket queue or notification channel gives a human an accountable place to investigate. The stages should be observable independently. A missing alert can result from no finding, a rule mismatch, target permissions, or delivery failure, and those failures require different fixes.

### Match GuardDuty events precisely

GuardDuty sends service events directly to EventBridge. An event pattern can match the source `aws.guardduty` and a detail type such as `GuardDuty Finding`. Rules should be scoped to the intended finding types or severity bands when the response differs, but should not discard unmatched events without an owner reviewing that choice. Start with a notification or case target. Test the rule with sample events and inspect the delivered payload. Keep the finding ID, account, Region, type, resource, and timestamps intact so that the case remains traceable to the original detection.

### Do not suppress the signal before routing

GuardDuty suppression rules automatically archive matching findings. Suppressed findings are not sent to EventBridge and several other downstream services. Therefore, a suppression rule is not merely a display preference if the organization depends on EventBridge for notification. Before adding one, identify the consumers and determine whether any need the event. Prefer precise criteria for known expected behavior, document the owner and expiration or review date, and test the event path after the rule changes. Monitor suppression changes as security-relevant configuration.

### Correlate the finding with CloudTrail

When a finding points to an exposed key or unexpected API usage, search CloudTrail for the relevant identity and time interval. CloudTrail event history is useful for recent management events in a Region, while a trail provides ongoing delivery to its configured destinations. Examine the principal, source address where available, event source, event name, request parameters, and response details. Avoid assuming that a finding alone identifies every action taken. Search surrounding events and record the time zone and event IDs. If data events were not selected for the relevant resource, the audit record may not include object-level activity.

### Add resource state from AWS Config

Config history can show a resource’s configuration over time and whether it matched a rule. Central aggregation helps an auditor review multiple accounts and Regions, but it is a read-only collection view. It cannot remediate a resource or deploy a missing rule to a source account. Use the source account’s deployment mechanism to establish recording and rules. In the case, compare the policy or endpoint state at the finding time with the prior configuration item. This gives responders context about what changed, while CloudTrail can help identify the API request responsible.

### Use alert thresholds and ownership carefully

Severity is useful for initial routing, but a severity label is not a complete risk assessment. Add business context such as environment tags and service ownership in the ticketing layer. Define response targets by impact and confidence. High-priority findings may page the security on-call; lower-priority findings may enter a queue for scheduled review. Do not silently drop lower-priority classes. Periodically sample them and compare them with confirmed incidents. A suppression filter that removes noise should be backed by evidence and reviewed when workload behavior changes.

## How it works in practice

### Apply safe automation boundaries

Some findings support a narrow response, but automated containment can cause an outage or destroy evidence. Design a response role with only the required actions and restrict its invocation to the trusted event path. Validate the target account and resource before acting. Prefer reversible changes, such as attaching a temporary quarantine control, when the runbook allows it. Record the finding ID and pre-action state. Require human approval for actions with broad blast radius, uncertain attribution, or data deletion. Test in a nonproduction account with representative event payloads, including malformed and duplicate delivery cases.

### Worked routing example

A security team wants a case whenever GuardDuty produces a finding in production. It creates an EventBridge rule that matches direct GuardDuty finding events, then targets a notification function that verifies required fields and opens a case. The function does not modify workloads. A separate approved runbook handles containment after a responder confirms the resource and scope. The pattern below illustrates the event match; the target and permissions are configured in the EventBridge rule, not embedded in this pattern.

### Verify the evidence chain

For each test, generate or use a vendor-provided sample finding in a nonproduction account, confirm that EventBridge matches it, and inspect the target delivery result. Confirm that the case contains the correct account, Region, finding ID, and resource. Then test the investigation path: open the finding, query CloudTrail for related API activity, and retrieve Config history where relevant. Confirm that an investigator can read evidence but cannot change trail settings or delete archive objects. Retain the test record with the monitoring change so audit staff can see that the full chain worked.

### Maintain auditability of the pipeline

The monitoring pipeline is itself infrastructure that can be changed or disabled. Use CloudTrail to audit changes to trails, event rules, target permissions, and suppression settings. Use Config rules or equivalent controls to detect missing or altered baseline resources. Route high-risk pipeline changes to an independent notification path where feasible. Protect the evidence archive and separate its administration from workload operations. Keep configuration in reviewed infrastructure code, but also verify deployed state because a successful deployment does not prove that every account and Region is covered.

### Choose the right service for each signal

CloudTrail answers what API request was recorded and by whom. AWS Config answers what configuration was recorded and whether it met a rule. GuardDuty identifies supported suspicious patterns and generates findings. EventBridge routes service events; it does not analyze raw logs as a threat detection engine. CloudWatch Logs can receive trail events and support search and metric filters. The exam scenario often names an outcome, such as centralized audit, anomalous activity alerts, or configuration compliance. Map that outcome to the service, then account for delivery, permissions, and evidence retention.

### Close a finding with evidence

A case is ready to close when the responder records the finding disposition, affected resource, relevant event IDs, configuration history, actions taken, and remaining uncertainty. If a credential was exposed, record the approved rotation or revocation action and verify that follow-on use stopped. If a public setting was corrected, verify the current state and preserve the prior configuration evidence. Update detection or routing only after root cause review. This approach makes future investigation faster and gives auditors a reproducible account of what the team observed and changed.

```json
{
  "source": ["aws.guardduty"],
  "detail-type": ["GuardDuty Finding"]
}
```

## Comparison

| Response stage | Evidence or control | Decision to record |
| --- | --- | --- |
| Detect | GuardDuty finding and severity | Whether the event meets the team’s triage threshold |
| Route | EventBridge rule and target delivery result | Which queue or responder owns the case |
| Investigate | CloudTrail events and Config history | What activity and resource changes are confirmed |
| Contain | Approved runbook and scoped response role | What reversible action was taken and who authorized it |

:::predict A finding is absent from the case queue after broad suppression but remains archived. What should be checked?
Check whether suppression matches it. Suppressed findings do not reach EventBridge; review consumers before changing the rule.
:::

:::warning Common pitfalls
- Automatically isolating a resource from an unverified finding. Confirm account, Region, resource, and impact first.
- Reusing the monitoring role for containment. Give response automation only the actions its runbook needs.
- Treating severity as the complete business priority. Add workload ownership and exposure context to triage.
- Closing a case without saving event identifiers and the investigation query. Preserve enough detail for a second responder to reproduce the conclusion.
- Testing only successful event delivery. Include duplicate and malformed payloads in nonproduction tests.
:::

:::exam-lens Exam focus
- Route GuardDuty findings through EventBridge to an owned notification or case target.
- Preserve account, Region, finding, resource, and timestamp identifiers during triage.
- Correlate a finding with CloudTrail activity and AWS Config history before remediation.
- Scope automated response permissions and require approval for broad or irreversible actions.
:::

## Summary

- A finding starts an investigation; it does not prove the full incident.
- Event routing, case ownership, and response permissions need separate controls.
- Validate identity and resource context before containment.
- Keep investigation evidence reproducible and record the remaining uncertainty.
