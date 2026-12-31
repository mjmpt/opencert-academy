---
id: cisa-l-4A7
exam: cisa
exam_version: "exam content outline effective 2024-08-01"
lang: en
objective_ids: [cisa-4A7]
title: "Coordinate incidents and investigate recurring problems"
summary: "A retailer's order service has repeated delays, and operations closes tickets after queue restarts without checking for lost orders or recurring causes."
sources:
  - url: https://www.isaca.org/credentialing/cisa/cisa-exam-content-outline
    title: "CISA Exam Content Outline"
    checked: 2026-12-31
    expect: ["Problem and Incident Management", "Evaluate the organization’s problem and incident management program"]
  - url: https://csrc.nist.gov/pubs/sp/800/53/r5/upd1/final
    title: "Security and Privacy Controls for Information Systems and Organizations"
    checked: 2026-12-31
    expect: ["Incident Response", "Audit and Accountability"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
origin: ai-draft
---

:::brief Operating scenario
A retailer's order service has repeated delays. Operations closes tickets after restarting a queue but does not check whether orders were lost or whether a common cause remains.
:::

## Restore service and learn why it failed

Incident management restores service or contains an event that disrupts operations. Problem management investigates causes and prevents recurrence. An incident can be resolved before its root cause is known. A recurring problem can exist even when each individual incident is closed quickly.

The retailer restarts a queue and closes delay tickets. Orders may still be missing, duplicated, or delivered late. The auditor should determine how incidents are classified, prioritized, assigned, communicated, resolved, and reviewed. It should also assess whether recurring events are linked to a problem investigation and corrective action.

:::brief The restart clears the queue, not the cause
The queue stalls every Monday after a batch upload. An operator restarts the service, and the ticket is marked resolved. No one compares the queue to order records or reviews the batch volume. The organization restores processing but does not establish whether business records are complete or why the incident recurs.
:::

## Define incident categories and severity

An incident process should define what qualifies as an incident, how impact and urgency are assessed, and who can declare a major event. Categories should help route work without hiding business effect. A technical alert may be low severity until it affects a critical customer process.

Severity criteria should consider affected services, users, locations, data, duration, and operational consequence. The process should identify escalation thresholds and communication duties. If severity is set only by the person receiving the ticket, similar events can receive inconsistent treatment.

Review whether incidents are recorded in a central system or coordinated across teams. A provider may maintain one ticket while internal operations logs another. The organization should link records enough to understand end-to-end impact and responsibility.

## Check detection, response, and closure

Detection sources include monitoring alerts, service desk reports, user complaints, security tools, vendor notices, and operational checks. Determine whether important events reach a staffed channel and whether monitoring covers the service boundary. A quiet dashboard can mean the system is healthy, or that telemetry is missing.

Response procedures should assign an owner, preserve relevant evidence, contain impact, restore service, and communicate with stakeholders. A major incident may require coordination among technology, business, security, legal, privacy, and providers. The process should state who leads and who can authorize disruptive actions.

Closure criteria should include service restoration and, where needed, verification that business records are complete. A ticket should retain timeline, actions, communications, impact, and resolution. A status of “closed” should not hide unresolved customer effects or a known workaround.

| Incident stage | Audit question | Evidence |
| --- | --- | --- |
| Detect | Do alerts and reports cover material service conditions? | Monitoring, tickets, complaints, provider notices |
| Classify | Are severity and priority applied consistently? | Criteria, sampled incident records |
| Respond | Are roles, actions, and communications clear? | Timeline, assignments, messages, approvals |
| Restore | Is service and business data checked? | Recovery evidence, reconciliation, user confirmation |
| Close | Are unresolved items and owners recorded? | Closure criteria, follow-up, customer impact |
| Learn | Are recurring causes investigated and corrected? | Problem records, root-cause analysis, action testing |

## Separate a workaround from a permanent correction

A workaround can reduce immediate impact. It does not necessarily remove the cause. The process should record known errors, temporary steps, risk, owner, and conditions for replacement. Staff should know when a workaround is safe and when to escalate.

Problem investigation should look for patterns across incidents, changes, components, and providers. Root-cause analysis should be evidence-based. “User error” or “network issue” is not a useful cause without explaining what failed and how the control will change.

Corrective actions need owners and verification. If the queue stalls because batch volume exceeds a threshold, test capacity or scheduling changes. If messages are lost during restart, adjust processing and reconciliation. Confirm that later runs no longer produce the condition.

## Preserve evidence and protect sensitive details

Incident records may contain personal data, system details, or security evidence. Restrict access to people who need it and preserve records according to policy. For a suspected security incident, coordinate with response specialists before actions alter evidence or disrupt systems.

Audit can inspect incident handling without taking over response. Document what records were reviewed and how conclusions were reached. If evidence is incomplete, state the limitation. A retrospective interview alone may not establish the sequence of technical events.

## Review incident trends and service impact

Metrics can show volume, response time, resolution time, recurrence, backlog, and service impact. Define each measure and validate the source. A shorter average resolution time can conceal a few severe incidents. Ticket counts can rise because monitoring improved. Use trends with context and review significant outliers.

Service owners should receive information that supports action. If recurring delays exceed a threshold, determine whether the owner reviews them and allocates corrective work. If the same incident type returns after closure, challenge whether the issue was actually resolved.

## Work through the order queue

The auditor selects several Monday incidents and compares ticket timelines, batch schedules, queue depth, order records, and restart actions. It reconciles source orders with completed orders and examines whether failures were escalated. The team finds that incidents were closed when the queue restarted, but no reconciliation confirmed that every order processed.

The finding should distinguish service restoration from transaction integrity. It should identify the missing reconciliation and recurring problem process. A suitable action assigns an owner, defines counts and exceptions, investigates the batch trigger, and verifies correction through later runs.

## Review major events after recovery

A post-incident review should reconstruct the timeline, identify what worked and failed, and assign corrective actions. Include detection delay, escalation, provider coordination, customer impact, and recovery verification. Do not frame the review only as an individual performance issue. System design, staffing, monitoring, and unclear procedures can contribute. Check whether action owners receive time and authority to complete changes, then verify that repeat incidents decline or the risk is otherwise reduced.

## What this objective tests

Look for consistent classification, timely response, verified restoration, evidence preservation, trend analysis, and root-cause correction. An incident ticket can close while the underlying problem and business impact remain unresolved.

:::exam-lens Check both restoration and recurrence
Choose the response that restores service, confirms business outcomes, and links recurring events to a verified corrective action. A quick restart is not proof that the service is reliable.
:::
