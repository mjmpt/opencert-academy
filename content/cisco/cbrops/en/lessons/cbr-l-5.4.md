---
id: cbr-l-5.4
exam: cbrops
exam_version: "v1.2 (200-201 CCNACBR)"
objective_ids: [cbr-5.4]
lang: en
title: "Mapping analysis elements to NIST incident handling steps"
summary: "Placing common SOC analysis tasks (log review, triage, scoping, prioritization, evidence collection, documentation, notification and reporting) into the right step of the NIST incident handling process, and understanding why the order matters."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/pubs/sp/800/61/r2/final
    title: "SP 800-61 Rev. 2, Computer Security Incident Handling Guide (NIST, withdrawn)"
    checked: 2026-11-25
    expect: ["incident handling"]
  - url: https://csrc.nist.gov/pubs/sp/800/61/r3/final
    title: "SP 800-61 Rev. 3, Incident Response Recommendations and Considerations for Cybersecurity Risk Management (NIST)"
    checked: 2026-11-25
    expect: ["incident response"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A new tier 1 analyst at a managed security service provider is reading the provider's runbook, which lists 14 tasks an analyst might perform on a case. The shift lead asks the analyst to sort the tasks into the NIST incident handling steps so they understand when each one happens and who usually owns it. The list includes items such as "check the alert against the asset inventory", "decide incident priority", "image the hard drive", "update the ticket timeline", "notify the customer" and "write the final report". Some items appear in more than one step. Sorting them is a common exam task too.
:::

## What you need to know

### Detection and analysis: the busiest step for analysts

Most SOC analysis work sits in detection and analysis. SP 800-61 Rev. 2 breaks it down into several activities:

- **Attack vectors.** Recognizing the likely vector: external or removable media, attrition (brute force), web, email, impersonation, improper usage, loss or theft of equipment.
- **Signs of an incident.** Precursors and indicators from IDS and IPS alerts, SIEM correlation, antivirus and EDR, file integrity tools, logs, network flows, public vulnerability information and reports from people.
- **Sources of precursors and indicators.** Knowing which tool or log produced the evidence and how reliable it is.
- **Incident analysis.** Validating the event (true or false positive), profiling networks and systems, understanding normal behaviour, using log retention, correlating events, keeping clocks synchronized, using a knowledge base and searching the internet for indicator information, running packet sniffers, and filtering data.
- **Incident documentation.** Recording status, indicators, related events, actions taken, chain of custody, impact assessments, contact information, comments and next steps in an issue tracking system.
- **Incident prioritization.** Using functional impact, information impact and recoverability to decide priority.
- **Incident notification.** Telling the people and groups named in the plan, by the methods in the plan.

### Containment, eradication and recovery

Analysis does not stop here. Tasks in this step include choosing a containment strategy, gathering and handling evidence (with chain of custody), identifying the attacking hosts where useful, removing malware and accounts, and restoring and validating systems. Analysts support it by confirming whether containment worked: does the indicator still appear in logs after the block?

### Post-incident activity

Analysts contribute to lessons learned, help build new detections from the indicators, and provide data for metrics such as the number of incidents handled and time per incident. Evidence retention decisions also happen here.

### Preparation

Analysis-related preparation includes building playbooks, tuning detections, keeping asset inventories and network diagrams current, synchronizing clocks with NTP, and setting log retention, so that analysis is possible when an incident happens.

### Why the order matters

Several tasks look similar but belong to different steps. Collecting evidence for analysis (detection and analysis) is different from evidence handling for legal purposes during containment, although both need care. Notification happens early, as soon as the incident is validated and prioritized, not only at the end. Documentation runs through every step. On the exam, focus on what the task achieves: if it confirms and scopes, it is analysis; if it limits damage, it is containment; if it removes the cause, it is eradication; if it restores service, it is recovery; if it improves next time, it is post-incident.

### Prioritization factors in detail

NIST describes three factors for deciding priority. **Functional impact** is the effect on business functions: none, low (minimal effect, all critical services still work), medium (some critical services are lost to some users) or high (a critical service is lost to all users). **Information impact** is the effect on the confidentiality, integrity and availability of data: none, privacy breach (personal data was accessed or taken), proprietary breach (unclassified proprietary data such as protected critical infrastructure information) or integrity loss (sensitive data was changed or deleted). **Recoverability** is the effort needed to recover: regular (predictable with existing resources), supplemented (predictable with more resources), extended (unpredictable, needs more resources and time) or not recoverable (for example data that was published). An analyst who records each factor in the ticket makes the priority easy to defend and easy to review later.

### Documentation fields

An incident record should hold at least: current status, a summary, indicators, related incidents, actions taken by every team member, chain of custody where relevant, impact assessments, contact information for involved parties, a list of evidence, analyst comments and next steps. Access to the record is restricted, because it may contain sensitive details about vulnerabilities and people.

## How it works in practice

### The analyst's sorted list

```text
Preparation
  * Keep asset inventory and network diagrams current
  * Confirm NTP sync on log sources
  * Maintain playbooks and contact lists

Detection and analysis
  * Check the alert against the asset inventory (context, criticality)
  * Correlate the alert with firewall, proxy and EDR logs
  * Decide true or false positive
  * Determine scope: other hosts, users and data affected
  * Decide incident priority (functional and information impact, recoverability)
  * Notify the customer according to the plan
  * Update the ticket timeline (also in every later step)

Containment, eradication and recovery
  * Isolate the host and block the IOCs
  * Image the hard drive and memory, record chain of custody
  * Remove persistence and reset credentials
  * Confirm the IOC no longer appears after the block

Post-incident activity
  * Write the final report and attend the lessons-learned review
  * Turn indicators into new detections
```

### Discussing the hard cases

The shift lead points out two items the analyst first placed in the wrong step. "Image the hard drive" was put in detection and analysis because images are analyzed. In the NIST process, evidence gathering is listed under containment, eradication and recovery, although the analysis of that evidence feeds back into understanding the incident. "Notify the customer" was put at the end. Notification belongs in detection and analysis, right after prioritization, because the customer may need to make decisions during containment.

:::warning Common pitfalls
- **Treating notification as the last step.** It happens early, guided by the plan.
- **Forgetting documentation runs throughout.** Every step updates the record.
- **Confusing validation with containment.** Confirming an alert is analysis, blocking is containment.
- **Skipping clock synchronization.** Correlation fails when log sources disagree on time.
- **Mixing up prioritization factors.** NIST uses functional impact, information impact and recoverability.
:::

:::exam-lens Exam focus
- Assign analysis tasks to NIST steps: preparation, detection and analysis, containment eradication and recovery, post-incident activity.
- Know the activities listed under detection and analysis: vectors, signs, sources, analysis, documentation, prioritization, notification.
- Know the three prioritization factors.
- Recognize that evidence gathering and handling sit in the containment step.
:::

## Case review: evidence, alternatives, and resolution

The response coordinator should use the organization’s incident authority and escalation process. Engage the SOC and system owner to preserve relevant access and transfer logs, identify the account and device, and determine whether copying occurred or was only attempted. Legal, security leadership, and the contract or compliance owner should assess contractual and regulatory duties. The supplier may need prompt coordination, but an authorized contact should share only verified information through an approved channel. A manager’s urgency is important, yet a speculative external statement can create confusion or disclose protected details. Do not delay a required report while waiting for perfect certainty; instead, legal and compliance staff should establish the applicable threshold and deadline from the governing contract and rules. For a defense contractor, the program and contract context can affect reporting, so identify the affected system boundary, data marking, customer, and applicable clause before asserting a particular duty. HR may be relevant if employee conduct is involved, but it should not be presumed that the user acted intentionally. Communications staff can prepare consistent messages once facts and authority are established. Law enforcement, insurers, customers, and suppliers may be stakeholders depending on impact and policy. Maintain a contact log with time, person, channel, facts shared, and decisions. The two competing risks are under-notification and uncontrolled disclosure. Role clarity and documented escalation resolve them: preserve evidence, identify the data and systems, convene authorized decision makers, and make timely, accurate notifications.

## Summary

- Most analyst work is in detection and analysis.
- Prioritize with functional impact, information impact and recoverability.
- Notify early, as the plan says.
- Evidence handling, removal and restoration belong to containment, eradication and recovery.
- Documentation runs through every step; lessons learned close the loop.

:::predict A contractor reports that a project folder containing controlled technical drawings was copied to an unmanaged laptop. The endpoint owner is traveling, the supplier asks for details, and a manager suggests contacting the regulator immediately. Who should be engaged first, and what facts should be established before external statements?
Engage the incident lead, SOC, system owner, legal, and contract or compliance owner. Establish verified scope and applicable reporting duties before an authorized external statement. Revisit the evidence before escalating the conclusion.
:::
