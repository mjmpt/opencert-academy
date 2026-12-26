---
id: cissp-l-7.6
exam: isc2-cissp
exam_version: "Exam outline effective 2024-04-15"
objective_ids: [cissp-7.6]
lang: en
title: "Conduct incident management"
summary: "Running an incident from detection to lessons learned: preparation, detection and analysis, response and mitigation, reporting, recovery, remediation and improvement, with roles, severity levels and communication."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/pubs/sp/800/61/r3/final
    title: "SP 800-61 Rev. 3, Incident Response Recommendations and Considerations (NIST)"
    checked: 2026-11-25
    expect: ["incident response"]
  - url: https://csrc.nist.gov/pubs/sp/800/83/r1/final
    title: "SP 800-83 Rev. 1, Guide to Malware Incident Prevention and Handling (NIST)"
    checked: 2026-11-25
    expect: ["malware"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
At 02:40 on a Sunday, the EDR console of an engineering firm shows file encryption starting on three file servers. The on-call analyst is new. She is unsure whether she may disconnect servers without asking someone, who that someone is, and whether to call the CEO. By the time the incident manager answers her third call, 40 percent of the shared drives are encrypted. The post-incident review finds no shortage of tools, only a shortage of preparation: no severity levels, no authority to contain, no contact list and no tested playbook. This lesson covers how incident management should run, step by step.
:::

## What you need to know

### Events, alerts and incidents

An **event** is any observable occurrence, such as a login or a file change. An **alert** is a notification that an event may matter. A **security incident** is an occurrence that actually or imminently jeopardizes the confidentiality, integrity or availability of information or systems, or violates security policy. Triage turns alerts into incidents, or closes them.

### Incident management as part of risk management

NIST SP 800-61 Rev. 3 places incident response inside the organization's overall cybersecurity risk management, aligned with the NIST Cybersecurity Framework 2.0 functions: govern, identify, protect, detect, respond and recover. Earlier editions described a lifecycle of preparation; detection and analysis; containment, eradication and recovery; and post-incident activity. The CISSP outline names the steps below, which map onto both views.

### Preparation

Preparation happens before any incident: an incident response policy and plan, a defined team with roles (incident manager, analysts, communications, legal, IT operations, executive sponsor), **severity levels** with escalation rules, **pre-approved authority** to contain (for example, the on-call analyst may isolate hosts), contact lists, playbooks for common scenarios such as ransomware, phishing and data loss, tools ready to use, and regular exercises.

### Detection

Incidents are detected by monitoring tools (SIEM, EDR, IDS), by users and helpdesk reports, and by outside parties such as customers, partners, researchers or law enforcement. Good detection depends on the logging and monitoring program.

### Response and analysis

The team confirms the incident, determines scope (which systems, accounts and data), sets severity, and starts an **incident record** with a timeline of every action. Evidence is preserved from the start, because the case may end in legal action or insurance claims.

### Mitigation (containment)

**Containment** limits damage and spread. Short-term containment acts fast: isolate hosts, disable compromised accounts, block malicious domains. Longer-term containment keeps business running while the full fix is prepared, such as moving users to clean systems. Containment decisions balance damage against business impact and evidence preservation, which is why authority must be agreed in advance.

### Reporting

Reporting has internal and external parts. Internally: escalate by severity to management and executives. Externally: regulators, data protection authorities, customers, insurers, law enforcement and partners may need to be told, often within legal deadlines. Legal and communications teams coordinate what is said, by whom and when.

### Recovery

**Recovery** restores systems and services to normal operation: rebuild from known-good images, restore data from clean backups, reset credentials, and monitor closely for signs that the attacker returns. Systems go back into production in priority order agreed with the business.

### Remediation

**Remediation** removes the root cause and the attacker's foothold so the incident does not repeat: patch the exploited vulnerability, remove persistence mechanisms, fix the misconfiguration, strengthen the control that failed. Remediation can take longer than recovery.

### Lessons learned

A **post-incident review** (blameless where possible) asks what happened, what went well, what did not and what to change. Actions get owners and dates. Lessons feed back into preparation: playbooks, detection rules, training and architecture.

| Step | Key question | Example output |
|---|---|---|
| Preparation | Are we ready? | Plan, roles, playbooks, authority, exercises |
| Detection | Is something wrong? | Alert or report |
| Response | What is happening and how bad is it? | Scope, severity, incident record |
| Mitigation | How do we stop the damage? | Hosts isolated, accounts disabled |
| Reporting | Who must know? | Executive brief, regulator notice |
| Recovery | How do we restore service? | Systems rebuilt, data restored |
| Remediation | How do we prevent a repeat? | Root cause fixed |
| Lessons learned | What do we improve? | Action list with owners |

### Communication during an incident

Communication fails more often than technology during incidents. Set a fixed rhythm of updates, such as every hour for a severity 1 incident, even when there is nothing new. Use a channel the attacker cannot read: if email or chat may be compromised, move to a separate bridge or out-of-band tool. Keep one person responsible for external statements, coordinated with legal, so that customers and regulators hear one consistent message.

## How it works in practice

### The ransomware playbook, first hour

```text
T+0     EDR alert: mass file encryption on file servers (severity 1 by definition)
T+5     On-call analyst isolates affected servers via EDR (pre-approved authority);
        disables the account seen running the encryption process
T+10    Incident manager paged; bridge opened; incident record started
T+20    Scope: identify patient zero, other hosts with the same indicators,
        check backups are intact and offline copy unaffected
T+30    CISO and legal informed; legal starts notification assessment
T+45    Block attacker command-and-control domains at proxy and DNS
T+60    Executive brief: impact, actions, next update time
```

### After the incident

Recovery restores file shares from immutable backups, rebuilds servers from images and resets all admin passwords. Remediation patches the VPN appliance the attacker used and enforces phishing-resistant MFA on remote access. The review leads to clearer severity definitions, a written authority matrix and a quarterly ransomware tabletop exercise.

:::predict An analyst sees encryption activity on several file servers, but the response plan does not say who may isolate a server and the incident manager is not answering. What should the organization have established before this event?
The incident plan should name an on-call decision maker, define severity and escalation, and grant the analyst pre-approved authority to take proportionate containment action such as isolating a confirmed affected host. It should also state how to preserve evidence, record the decision, and notify operations so containment does not create avoidable business harm. In the current event, the analyst should follow the documented emergency route, preserve the alert and timeline, and use only authority already granted by policy. The team should not wait for an unavailable executive when an approved urgent action is necessary. Afterward, the review should identify the authority gap, assign an owner and due date, and exercise the revised playbook. Clear authority turns a tool alert into timely, accountable response.
:::

:::warning Common pitfalls
- **No pre-agreed authority to contain.** Delays while people wait for permission let damage grow.
- **Wiping systems before collecting evidence.** Preserve what you need first.
- **Restoring before removing the attacker.** Attackers return through the same foothold.
- **Forgetting legal deadlines.** Regulatory notification clocks can start at discovery.
- **Treating recovery as the end.** Without remediation and lessons learned, the incident repeats.
- **Blaming individuals in reviews.** Blame hides the process failures you need to fix.
:::

:::exam-lens Exam focus
- Distinguish events, alerts and incidents.
- Put incident management steps in order and describe each.
- Choose containment actions and balance them against business impact and evidence.
- Explain internal and external reporting duties.
- Distinguish recovery from remediation and explain lessons learned.
:::

## Summary

- Preparation decides how well every other step goes.
- Detection comes from tools, people and outside parties.
- Response scopes and rates the incident and preserves evidence.
- Mitigation contains damage quickly under pre-approved authority.
- Recovery restores service; remediation removes the root cause.
- Lessons learned feed improvements back into preparation.
