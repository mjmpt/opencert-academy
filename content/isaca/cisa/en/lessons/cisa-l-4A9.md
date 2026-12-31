---
id: cisa-l-4A9
exam: cisa
exam_version: "exam content outline effective 2024-08-01"
lang: en
objective_ids: [cisa-4A9]
title: "Evaluate operational log management end to end"
summary: "A bank retains server logs, but application and identity records use different time settings and separate owners, leaving an investigation unable to attribute a customer limit change."
sources:
  - url: https://www.isaca.org/credentialing/cisa/cisa-exam-content-outline
    title: "CISA Exam Content Outline"
    checked: 2026-12-31
    expect: ["Operational Log Management", "Evaluate the organization's log management program"]
  - url: https://csrc.nist.gov/pubs/sp/800/53/r5/upd1/final
    title: "Security and Privacy Controls for Information Systems and Organizations"
    checked: 2026-12-31
    expect: ["Audit and Accountability", "Access Control"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
origin: ai-draft
---

:::brief Operating scenario
A bank retains server logs, but application and identity records use different time settings and separate owners. An investigation cannot establish which account changed a customer limit.
:::

## Logs support operations, security, and audit

Operational logs record events from systems, applications, identity services, networks, databases, jobs, and providers. They help teams troubleshoot, detect misuse, verify changes, and reconstruct activity. A log program should define what to record, where records go, who can access them, how long they are kept, and how alerts are investigated.

The bank retains server logs, but application and identity records use different time settings and separate owners. The investigator cannot correlate the customer limit change. The audit should assess event coverage, timestamps, identifiers, integrity, retention, access, and operational response across the service boundary.

:::brief A change has an actor but no matching identity event
The application log shows that account 781 changed a customer limit at 09:14. The identity provider records the account's login at 09:22. The teams use different clocks and the application account is shared. The evidence cannot reliably show who made the change. The log design needs consistent time handling and attributable identities.
:::

## Define events that matter

Logging should follow risk and business process. Relevant events may include authentication, privilege changes, configuration updates, access to sensitive records, transaction approvals, failed processing, security alerts, and administrative activity. The organization should identify which events support its objectives and obligations.

Too little logging creates blind spots. Logging everything without purpose can create cost, privacy exposure, and noise. Define events, fields, sources, and expected use. For a customer limit change, the record may need actor, target, old and new values, time, approval, source system, and outcome.

Review whether log sources cover the full process. If a cloud provider records administrative access but the organization cannot retrieve it, the shared responsibility is incomplete. If a batch job updates customer values, its events should link to the initiating request and resulting records.

## Protect log integrity and access

Logs can contain sensitive data and evidence about control failures. Restrict access and modification. Separate routine operations from log administration where practical. Preserve records against accidental deletion or unauthorized alteration. The program should record who accesses or changes logging configuration.

Check where logs are stored and how they are transferred. A central repository can improve correlation but introduces a critical service and access target. Determine whether logs are encrypted where appropriate, whether retention is enforced, and whether failures in collection trigger an alert.

Avoid putting secrets or unnecessary personal data in logs. Review fields and redaction behavior. A security team may need account identifiers but not full sensitive record content. Retention and access should match purpose and applicable requirements.

| Log control | Audit question | Evidence |
| --- | --- | --- |
| Event selection | Do records support business and security objectives? | Logging standard, risk analysis, event samples |
| Time and identity | Can events be correlated to a person and sequence? | Time configuration, identity mapping, account records |
| Collection | Are important sources received reliably? | Agent status, ingestion metrics, source reconciliation |
| Integrity | Can records be altered or deleted without detection? | Access roles, immutable storage evidence, admin logs |
| Retention | Are records kept for the required period and purpose? | Retention settings, deletion logs, exception approvals |
| Monitoring | Do alerts reach owners and lead to action? | Rules, alert tickets, investigation outcomes |

## Correlate records across systems

Correlation depends on consistent timestamps, identifiers, and context. Systems may use different time zones, precision, or clock sources. Define how time is synchronized and represented. Record the original time and any normalization used in analysis.

User identity may also differ across systems. A person may use a federated identity, local account, service account, or provider identity. Maintain mappings that preserve attribution. Shared accounts weaken the ability to identify who acted. If a shared identity is unavoidable, use additional records and compensating review.

Test a real event across sources. Trace login, authorization, application action, database update, and notification. Compare timestamps and identifiers. If one link is missing, determine whether another reliable source can fill the gap. A collection of logs is not a timeline until the events can be connected.

## Monitor, alert, and investigate

Log management includes review and response, not only storage. Define which conditions produce alerts, who receives them, severity, response times, and escalation. Thresholds should balance detection with alert volume. A queue of unreviewed alerts is not effective monitoring.

Sample alerts and investigate whether they were triaged, assigned, resolved, and linked to incidents or changes. Check whether false positives lead to rule tuning and whether missed events are examined after incidents. Metrics should show source coverage, ingestion failure, alert backlog, response, and recurring issues.

Operational teams need logs for service health. Security teams may need different event sources and retention. Governance should coordinate these needs so logs are available without unnecessary access. A service owner should know how to obtain records during an incident.

## Assess retention and capacity

Retention should reflect business, operational, security, and legal needs. Identify which record types require different periods. Expire records when the approved period ends unless a justified hold applies. A blanket one-year rule may be too long for some data and too short for other evidence.

Capacity planning should consider event volume, peak activity, new systems, and retention. If storage fills, the system may drop records or stop collecting. Monitor ingestion and storage growth. Test that alerts occur before capacity threatens coverage.

## Work through the customer limit change

The auditor selects a limit change and traces identity, application, database, and approval events. The team checks clock configuration, account mapping, log completeness, and whether administrators can modify records. It verifies that the application event includes old and new values and that the approval can be linked.

The records use different clocks and a shared account. The report should state that attribution and sequencing are unreliable for this process. It should not claim a specific employee made the change without evidence. Recommendations can include consistent time configuration, unique accounts, improved event fields, and tested correlation.

## What this objective tests

Look for risk-based event coverage, reliable collection, protected integrity, consistent timestamps and identities, usable retention, and alert follow-up. Logs support a conclusion only when the organization can trust and correlate them.

:::exam-lens Follow an event across its sources
Choose the response that checks event coverage, identity, time, integrity, and investigation. Storage duration alone does not establish an effective log management program.
:::
