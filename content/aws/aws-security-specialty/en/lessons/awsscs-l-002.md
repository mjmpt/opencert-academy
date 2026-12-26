---
id: awsscs-l-002
exam: aws-security-specialty
exam_version: SCS-C03, in use beginning 2025-12-02
objective_ids:
- awsscs-detect-1.1
lang: en
title: Route security findings into actionable workflows
summary: Use EventBridge rules and targets to move GuardDuty findings to responders
  while preserving useful context and retention.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/aws-certification/latest/security-specialty-03/security-specialty-03-domain1.html
  title: 'Content Domain 1: Detection (AWS)'
  checked: '2026-12-13'
  expect:
  - Aggregate security and monitoring events
  - Create metrics, alerts, and dashboards to detect anomalous data and events
- url: https://docs.aws.amazon.com/guardduty/latest/ug/guardduty_findings_eventbridge.html
  title: Processing GuardDuty findings with Amazon EventBridge
  checked: '2026-12-13'
  expect:
  - GuardDuty automatically publishes (sends) findings as events to Amazon EventBridge
  - create an EventBridge rule and a target for GuardDuty
- url: https://docs.aws.amazon.com/eventbridge/latest/userguide/eb-event-bus.html
  title: Amazon EventBridge event bus (AWS)
  checked: '2026-12-13'
  expect:
  - EventBridge then evaluates the event against each rule defined for that event
    bus
  - EventBridge then sends the event to the targets specified for that rule.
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
A payment platform's security team receives GuardDuty findings in several account consoles, but the on-call engineer sees only email summaries with no link to the affected resource. During a response, analysts discover that an automatically suppressed finding never reached the notification workflow. The team must route selected events centrally, retain investigation data, and define what suppression means for the workflow.
:::

## What you need to know

### EventBridge is a routing layer

GuardDuty automatically publishes findings as events to Amazon EventBridge. EventBridge evaluates incoming events against rules on an event bus. A matching rule sends an event to one or more configured targets. Targets can include services such as Amazon SNS, Lambda, and Kinesis. The rule pattern selects relevant fields, while the target determines what happens next.

This separation matters operationally. A detector can produce a finding while a broken or overly narrow rule prevents delivery to the responder. Conversely, an overly broad rule can create alert fatigue. Treat detection, matching, target permissions, and human response as separate checkpoints. A successful rule match is not proof that the target accepted the event or that the right person acted on it.

GuardDuty findings use an EventBridge event with a `source` of `aws.guardduty` and a `detail-type` of `GuardDuty Finding`. The event includes account, Region, event identifier, and finding detail. Matching on stable outer fields and selected detail values is usually clearer than trying to encode every possible threat subtype in one rule. Keep the original event context available to investigators, even if a notification message is shortened.

### Findings, aggregation, and suppression

GuardDuty creates an EventBridge event for each finding with a unique finding ID. Later occurrences of the same finding type can be aggregated. New unique findings are sent near real time. Subsequent occurrences are grouped according to the notification frequency, which an administrator can set to 15 minutes, one hour, or the default six hours. This affects repeat notifications, not the initial new finding behavior.

GuardDuty findings are stored for 90 days. If investigations or compliance needs require longer retention, send finding events to a storage platform such as Amazon S3. Keep the retention decision aligned with access control, lifecycle policy, and incident evidence requirements. A notification inbox is not an evidence archive.

Manually archived findings and findings suppressed by suppression rules behave differently for EventBridge delivery. GuardDuty documentation states that automatically archived findings from suppression rules are not sent to EventBridge, including subsequent occurrences after suppression. Therefore, a suppression rule can remove an event from a downstream workflow. Use suppression only when that outcome is intended and documented. If teams need the record for trend analysis, validate whether another supported export or view meets that need.

### Select a target based on response needs

SNS can fan out a notification to subscribers. Lambda can enrich an event or create a ticket using a controlled integration. Kinesis can feed downstream processing. Each additional component introduces permissions, retry behavior, operational ownership, and failure modes. Choose the simplest path that meets the response and audit requirement.

For a human notification, include enough context to triage: account, Region, severity, finding type, resource identifier, and a link or reference to the source record. Avoid putting secrets or unnecessary personal data in email. For automated remediation, require a narrow event pattern, a bounded action, and a recovery plan. High-impact actions should usually require human review unless the organization has explicitly approved that automation.

| Design choice | Good fit | Check before relying on it |
|---|---|---|
| EventBridge to SNS | Notify a response group or subscribed endpoint | Topic policy, subscription confirmation, recipient ownership |
| EventBridge to Lambda | Enrich, deduplicate, or open a ticket | Execution role, errors, idempotency, and source-event retention |
| EventBridge to stream or storage workflow | Longer-term analytics or downstream processing | Delivery monitoring, partitioning, retention, and access controls |
| GuardDuty console only | Small team performing direct review | Review frequency, account visibility, and escalation coverage |

## How it works in practice

The payment platform wants a notification for high-severity GuardDuty findings in production accounts. The security account owns the receiving rule and SNS topic. First, the team verifies that the relevant GuardDuty administrator and member-account event flow is configured. Next, it creates an event pattern limited to GuardDuty finding events and the intended severity threshold. The exact numeric severity is chosen from the organization's documented response policy, rather than copied blindly into every environment.

A representative event pattern can be reviewed as JSON:

```json
{
  "source": ["aws.guardduty"],
  "detail-type": ["GuardDuty Finding"],
  "detail": {
    "severity": { "numeric": [">=", 7] }
  }
}
```

The team tests the rule with a safe sample or dedicated test account. It checks the rule's match, the target invocation, SNS topic policy, and subscriber confirmation. It then verifies that the message contains the originating account and Region. If a Lambda target creates tickets, the handler uses the finding ID as an idempotency key so repeated deliveries do not create a pile of duplicate tickets.

The rule owner also defines what happens on delivery failure. EventBridge target permissions must allow invocation, and target errors need an observable path. Alert delivery failures should themselves create an operational signal. Review the rule's metrics and target configuration after changes. Keep a test finding identifier and expected result in the runbook, but do not assume a sample event tests every downstream integration detail.

For retention, the security team decides whether to export the full finding event to an S3 bucket with controlled access and a documented lifecycle. Analysts can then search retained data independently of the shorter GuardDuty finding retention period. The export path should record failures and preserve enough metadata to correlate the archived record with the live finding.

Finally, the team reviews suppression rules with service owners. A rule may be reasonable for a known benign test resource, but it should be narrowly scoped and periodically reviewed. If the risk changes, remove or revise the suppression. The design record should say whether suppression intentionally prevents EventBridge notification, so responders do not mistake silence for absence of activity.

### Routing review: verify the event that disappeared

Use one finding identifier as a trace key. Compare its source account and Region, finding type, and severity with the EventBridge rule pattern, then inspect whether it matched and which target was invoked. A target that received another finding does not prove this event followed the same path. Review suppression as a deliberate routing decision: determine whether the event is hidden only from a notification or also removed from a response queue, and document who may suppress it and how that action is audited. The analyst needs a link to the affected resource and enough source context to begin triage. After adjusting the rule, replay or generate a safe representative event and confirm both the central record and the intended on-call notification. Avoid broadening every rule to forward all findings without considering volume and ownership; selected routing should preserve meaningful signals while retaining a way to investigate suppressed records.

:::predict Several GuardDuty findings arrive in account consoles, but one suppressed finding never starts notification; what should the response owner verify before changing suppression?
Trace the finding through the routing rule and target, and confirm whether suppression intentionally excludes it from downstream workflow. Define suppression semantics explicitly, preserve the finding for investigation when required, and test a representative selected event through the central notification path with the affected resource link intact.
:::
```oca-lab
{
  "id": "awsscs-002-finding-route-suppression",
  "type": "branch",
  "title": "Trace the suppressed finding through central routing",
  "start": "trace",
  "nodes": {
    "trace": {
      "prompt": "An automatically suppressed GuardDuty finding did not notify the on-call engineer. What should the responder inspect first?",
      "choices": [
        {
          "label": "Trace the finding ID through the EventBridge pattern, suppression decision, and target invocation record.",
          "verdict": "best",
          "outcome": "The team can identify whether the event was excluded, failed to match, or failed at delivery.",
          "explain": "A missing notice can occur at multiple points. Following one finding and its event records preserves the distinction before a rule is changed.",
          "next": "semantics"
        },
        {
          "label": "Disable every suppression rule and forward all findings to the same email target.",
          "verdict": "avoid",
          "outcome": "Notification volume may increase while the original routing failure remains unidentified.",
          "explain": "Broadly removing suppression does not show where this finding left the path and can overwhelm responders. Trace the selected event first."
        }
      ]
    },
    "semantics": {
      "prompt": "The rule intentionally suppresses a low-priority finding from email. What should the security owner confirm?",
      "choices": [
        {
          "label": "Confirm the finding remains available for investigation where required, and document exactly which downstream action suppression skips.",
          "verdict": "best",
          "outcome": "Analysts can distinguish notification filtering from loss of the underlying investigation record.",
          "explain": "Suppression needs an explicit workflow meaning and audit trail. A quiet notification path should not silently erase evidence the team needs. "
        },
        {
          "label": "Treat suppression as proof the finding is harmless and delete its record.",
          "verdict": "avoid",
          "outcome": "The team loses the ability to review the finding and its affected resource later.",
          "explain": "Suppression is a routing choice, not a threat verdict. Preserve records according to the response and retention requirements."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Creating a rule without a target.** A pattern by itself does not notify or process anyone.
- **Assuming the rule sees every possible finding.** Suppression rules can prevent automatically archived findings from reaching EventBridge.
- **Treating a notification as durable evidence.** Plan explicit retention for findings needed beyond the service retention period.
- **Using a broad pattern for automated changes.** Narrow the match and constrain permissions before enabling remediation.
- **Ignoring repeat-event frequency.** Understand aggregation before interpreting quiet periods as resolved incidents.
- **Testing only the detector.** Exercise rule matching, target permissions, subscriber delivery, and the responder handoff.
:::

:::exam-lens Exam focus
- Distinguish event production from EventBridge routing and target processing.
- Select an event pattern that captures the required security findings.
- Recognize the delivery effect of GuardDuty suppression rules.
- Choose targets according to notification, automation, and retention needs.
- Check aggregation frequency and downstream failure visibility.
:::

## Summary

- GuardDuty sends findings to EventBridge, where rules route matching events to targets.
- A working detector does not guarantee a successful notification or response.
- Suppression can prevent findings from entering downstream EventBridge workflows.
- Use explicit storage when longer retention is required.
- Test the entire route, including target permissions and human ownership.
