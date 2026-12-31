---
id: cisa-l-5B5
exam: cisa
exam_version: "exam content outline effective 2024-08-01"
lang: en
objective_ids: [cisa-5B5]
title: "Evaluate security incident response"
summary: "A suspected account compromise is contained quickly, but responders disable the account before preserving relevant logs and do not notify the business owner about affected transactions."
sources:
  - url: https://www.isaca.org/credentialing/cisa/cisa-exam-content-outline
    title: "CISA Exam Content Outline"
    checked: 2026-12-31
    expect: ["Security Incident Response Management"]
  - url: https://csrc.nist.gov/pubs/sp/800/61/r2/final
    title: "Computer Security Incident Handling Guide"
    checked: 2026-12-31
    expect: ["incident response", "incident handling"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
origin: ai-draft
---

:::brief Operating scenario
A suspected account compromise is contained quickly. Responders disable the account before preserving relevant logs and do not notify the business owner about affected transactions. Service is restored, but the team cannot establish what the account changed or whether customers were affected.
:::

## Establish incident response governance

Incident response is an organized capability to prepare for, detect, analyze, contain, eradicate, recover from, and learn from security events. The organization should define what qualifies as an incident, who has authority, how events are prioritized, and how response connects with business continuity, legal, privacy, communications, and service operations.

Review the incident response policy, plans, roles, escalation criteria, and approval. Identify the incident commander or equivalent, security analysts, system owners, executives, communications staff, legal and privacy contacts, and external providers. Check alternates and contact paths. A plan that depends on one person or one unavailable system may fail when needed.

The account case shows a tension between rapid containment and evidence preservation. Procedures should help responders make timely decisions while protecting information needed to understand scope and impact. The auditor should determine whether authority, playbooks, and technical capabilities support both objectives.

## Evaluate preparation and detection

Preparation includes trained personnel, communication methods, tools, access, evidence handling, and relationships with suppliers or authorities. Review whether responders can reach plans and logging systems during an identity or network failure. Determine whether staff exercise realistic incidents and update procedures based on results.

Detection may come from monitoring, users, providers, customers, or external notifications. Assess intake channels, triage criteria, severity decisions, and event-to-incident escalation. Test a sample of alerts and reports to see whether they were assessed promptly and consistently. A security event should not be ignored merely because its source is unusual or lacks a complete explanation.

Incident classification should capture impact and uncertainty. Review severity criteria for confidentiality, integrity, availability, safety, legal obligations, and business disruption. A preliminary category may change as evidence emerges. Confirm that escalation is revisited when new facts alter scope.

## Assess analysis and containment

Responders need to determine affected accounts, systems, data, time range, attack path, and business impact. Review investigation records, timelines, evidence sources, hypotheses, and confidence. Compare technical indicators with business transactions and supplier activity. Ensure that the team distinguishes confirmed facts from assumptions.

Containment options depend on the threat and business consequences. Disabling an account can stop misuse but may destroy a useful session or prevent an essential service from operating. Isolation, credential reset, session revocation, firewall restrictions, or other actions should be selected with clear authority and risk awareness. Emergency action may be necessary, followed by retrospective review.

In the scenario, responders should preserve relevant logs and account activity when feasible before changing state. If immediate containment cannot wait, alternate evidence sources and documentation can still support later analysis. The audit should assess whether the organization had a controlled method, not criticize a decision without understanding timing and risk.

## Review eradication and recovery

Eradication removes the cause or persistence of the incident, such as compromised credentials, malicious artifacts, or vulnerable configurations. Verify that corrective actions address the attack path rather than only the visible symptom. Check whether related accounts, systems, and suppliers were examined.

Recovery restores trusted service. Review validation criteria, business owner acceptance, monitoring, data reconciliation, and heightened observation. A password reset alone may not restore trust if sessions remain active or access tokens were exposed. A system can be technically available while unauthorized changes remain undiscovered.

The business owner should receive information needed to assess transactions and customer impact. Communication should follow approved channels and protect sensitive details. Determine whether affected users or external parties require notification under applicable organizational processes and obligations; legal interpretation belongs to qualified owners.

## Preserve evidence and learn

Evidence handling should protect integrity, access, timestamps, and chain of custody when required. Define what to collect, who may collect it, where it is stored, and how access is logged. Preserve records according to policy and relevant obligations. Avoid unnecessary collection of unrelated personal information.

Post-incident review should identify root causes, control failures, response strengths, and corrective actions. Include relevant technical and business stakeholders. Track owners, dates, and effectiveness evidence. A lessons-learned meeting without changes or follow-up does not improve the capability.

| Response phase | Audit evidence | Key question |
| --- | --- | --- |
| Detection and triage | Alert, report, classification | Was the event escalated using defined criteria? |
| Analysis | Timeline, scope, evidence records | Are facts separated from assumptions? |
| Containment | Decision, actions, approvals | Was harm limited while preserving needed evidence? |
| Recovery | Validation and owner acceptance | Is service trusted and business impact understood? |
| Improvement | Root cause and action log | Were corrective actions verified? |

## Follow the account compromise

Trace the initial alert, account activity, response decision, log preservation, containment, transaction review, and customer impact assessment. Check whether investigators can identify what the account changed and when. If logs were missing or altered, determine the cause and whether other records can help.

The audit conclusion should evaluate response governance, timeliness, evidence quality, coordination, recovery, and learning. Avoid judging success solely by how quickly the account was disabled. Recommendations may improve preservation procedures, business owner notification, transaction review, or evidence retention. Follow-up should examine a later incident or exercise to confirm that improvements work.

## Measure response capability beyond speed

Response measures can include time to acknowledge, time to contain, scope determination, recovery validation, stakeholder notification, and closure of corrective actions. Define the start and end points for each. Fast containment is not a complete success metric if evidence is lost, affected transactions remain unknown, or a service returns before trust is established.

Compare metrics across incident types and severity while accounting for complexity and supplier delays. Review cases that exceeded targets and determine whether causes led to staffing, tooling, or procedure changes. Avoid ranking teams by raw response time when the cases differ substantially. Management needs measures that reveal where decisions or dependencies slow a safe response.

## Check coordination with external parties

Supplier incidents may require rapid exchange of indicators, timelines, and customer impact information. Review contact paths, authority to share evidence, confidentiality conditions, and escalation if a provider does not respond. Exercise a scenario where the organization's normal contact is unavailable. Follow-up should verify that alternate contacts and evidence access are usable.

:::exam-lens Follow the event through recovery and learning
Evaluate preparation, detection, analysis, containment, evidence, business coordination, recovery, and corrective action. Response quality includes limiting harm and restoring a trusted service with accountable decisions.
:::
