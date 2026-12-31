---
id: cism-l-4.a5
exam: cism
exam_version: "exam content outline effective 2026-11-03"
lang: en
objective_ids: [cism-4a5]
title: Classify incidents consistently and route them to the right team
summary: "Define incident categories, severity criteria, evidence needs, and escalation paths that teams can apply."
scenario: "Two security teams see the same suspicious login pattern. One opens a low-priority event, while another declares a major incident and notifies executives. The organization has no shared criteria for scope or severity."
sources:
  - url: https://www.isaca.org/credentialing/cism/cism-exam-content-outline
    title: "CISM Exam Content Outline"
    checked: 2026-12-31
    expect: ["incident classification/categorization"]
  - url: https://csrc.nist.gov/pubs/sp/800/61/r3/final
    title: "Incident Response Recommendations and Considerations for Cybersecurity Risk Management"
    checked: 2026-12-31
    expect: ["Incident Response Recommendations"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
origin: ai-draft
---

## Use shared categories to coordinate response

Incident classification gives teams a common way to describe events and route them for action. Categories can distinguish kinds of activity, such as unauthorized access, malware, data exposure, service disruption, or policy violation. Severity describes the level of impact and urgency. A category and severity together help determine owners, escalation, communication, and evidence handling.

The two teams classify the same login pattern differently. This creates inconsistent response and reporting. Before assigning blame, establish whether both teams used the same evidence, asset context, and criteria. A low-confidence alert may be an event for monitoring. Evidence of account compromise affecting a critical service may require immediate incident coordination.

A classification system should support decisions. If labels do not change who acts, how quickly, or what information is collected, they may add complexity without value. Define the purpose of each category and severity level.

## Define severity criteria

Severity can consider service impact, information sensitivity, affected population, privilege, threat activity, duration, and recovery difficulty. The organization should set criteria that are understandable and usable. A vendor score may inform analysis but should not automatically determine severity.

Define examples and boundary conditions. A suspected login from an unusual location may need investigation. A confirmed privileged account compromise may trigger incident leadership and service-owner involvement. A widespread outage may require continuity actions even if no hostile activity is confirmed. Criteria should support both security and business coordination.

| Criterion | Questions to ask | Evidence examples |
| --- | --- | --- |
| Service impact | Which business process is affected? | Owner report, service status, transaction backlog |
| Information exposure | What data may be viewed or changed? | Access logs, affected records, data classification |
| Scope | How many identities, systems, or users are involved? | Identity and asset records |
| Urgency | Is harm ongoing or likely to increase? | Current activity, attacker persistence, deadlines |
| Confidence | What is confirmed and what remains a hypothesis? | Correlated telemetry and investigation notes |

Do not wait for perfect certainty before escalating a credible high-impact event. Classification can change as evidence develops. The initial label should be marked as provisional when appropriate. Keep the reason for reclassification so later reviewers can understand the decision.

## Create a clear routing path

For each category and severity, identify the receiving role, response timing, required information, and escalation route. Analysts should know which incidents require a service owner, legal, privacy, communications, or executive. If a team is unavailable, the plan should provide an alternate path.

A ticketing system should capture time, source, affected asset, observed behavior, confidence, initial severity, actions, and owner. Avoid collecting unnecessary sensitive data. Link related alerts and incidents so multiple events can be analyzed together. A cluster of low-severity events may reveal one larger issue.

If teams disagree, use a defined process. The incident lead or designated authority reviews evidence and applies the criteria. A disagreement should not delay containment when there is a credible threat to a critical service. Record the temporary decision and revisit it as facts change.

## Distinguish events, incidents, and crises

An event is an observable occurrence. An incident is an event or set of events that meets the organization’s criteria for response. A crisis may require executive coordination because of broad business impact. Organizations may use different terms, so they should define them.

A security alert can be a false positive, a benign anomaly, or evidence of an incident. The organization should preserve a path to investigate without labeling every alert a major incident. Conversely, an event that affects safety, sensitive data, or critical availability may require escalation before the full scope is known.

Classification should not be confused with legal notification decisions. A high-severity incident may not trigger a particular reporting duty, while a narrower event may meet a contractual threshold. Legal and privacy advisers should assess applicable obligations using facts and timelines.

## Check consistency and quality

Review a sample of categorized incidents across teams. Compare initial labels, evidence, escalation timing, and later findings. If similar cases receive different treatment, determine whether criteria are unclear, staff need practice, or system context was missing.

Track reclassification rates, escalation delays, and incidents missing required fields. Do not treat fewer high-severity incidents as automatic improvement. Teams may simply be under-classifying. Pair metrics with case review and business impact.

Update the taxonomy when technology, threats, or obligations change. A new service may require a category for supplier or identity events. Keep names and required fields consistent across tools. Retire obsolete labels and communicate changes to staff.

## Apply the exam lens

When teams classify the same event differently, establish common criteria using impact, scope, urgency, evidence, and confidence. Define who can change severity and how the event reaches the proper decision makers. Classification should be revisited as facts develop.

A strong answer does not rely solely on a vendor score or wait for complete certainty before escalating credible high-impact activity. It separates categorization from legal notification and ensures that routing leads to accountable action.

:::brief Classification calibration
The response lead reviews both teams’ evidence, applies the shared criteria, and marks the initial severity provisional. The event is routed to identity and service owners. A later scope update changes the category, with the reason and notification path recorded.
:::

## Calibrate categories across tools and regions

Incident tools often have different default labels. One platform may call an event “critical” while the enterprise taxonomy uses “high.” Map local labels to shared definitions and preserve the original source value. This helps the organization compare reports without pretending that different scales mean the same thing.

Run calibration sessions with analysts, service owners, and incident leads. Present a sample case and ask each group to classify it using the written criteria. Compare the evidence they used. If a definition depends on customer count, privilege, or data type, provide examples and clear boundaries. Revise the taxonomy when teams repeatedly interpret the same rule differently.

Review whether classification affects reporting obligations. Severity can trigger internal escalation, but legal or contractual notification often depends on specific facts. The incident record should route those questions to qualified owners. A category should support the review without replacing it.


## Record provisional decisions

Incident classification can change as new evidence appears. Preserve the initial category, who assigned it, and why. When the incident lead changes severity, record which facts changed and which escalation or communication actions follow. This creates a useful audit trail and helps teams understand why a response accelerated or slowed.

A taxonomy should not be so complex that responders must search a manual during a fast-moving event. Provide a small set of primary categories and clear criteria, with more detailed subcategories when they support analysis. Review the taxonomy with people who use it, including regional teams and service owners.
