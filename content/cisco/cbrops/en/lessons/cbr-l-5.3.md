---
id: cbr-l-5.3
exam: cbrops
exam_version: "v1.2 (200-201 CCNACBR)"
objective_ids: [cbr-5.3]
lang: en
title: "Applying the NIST incident handling process to an event"
summary: "Walking one incident through the SP 800-61 Rev. 2 life cycle (preparation, detection and analysis, containment, eradication and recovery, post-incident activity), with the decisions and records each phase needs, and how Rev. 3 maps the same work to CSF 2.0."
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
At 06:40 on a Monday the help desk of a regional hospital group gets three calls: files on the radiology share have the extension `.lockd`, and a text file in each folder demands payment. The SOC analyst on the early shift confirms that the file server's disk activity is extremely high and that two more servers in the same subnet show the same pattern. The incident response plan exists and the team has rehearsed it. This lesson follows the incident through each phase of the NIST life cycle, showing what the team does, why it does it in that order, and what it writes down.
:::

## What you need to know

### The four phases

SP 800-61 Rev. 2 describes an incident response life cycle with four phases:

1. **Preparation.** Building the capability and preventing incidents: the plan, the team, tools, training, contact lists, and hardening that reduces the number of incidents.
2. **Detection and analysis.** Recognizing that an incident may be happening, validating it, working out its scope, prioritizing it and notifying the right people.
3. **Containment, eradication and recovery.** Limiting damage, removing the cause and restoring systems to normal operation.
4. **Post-incident activity.** Lessons learned, evidence retention and improvements.

The cycle is not strictly linear. Analysis continues during containment, and new findings during eradication can send the team back to detection and analysis. Post-incident lessons feed back into preparation.

### Preparation in practice

Preparation includes an incident response jump kit (laptop with forensic tools, cables, write blockers, clean media, contact sheet), communication channels that do not depend on the production network, access to logs and backups, and agreements with outside parties such as a forensic firm and the cyber insurer. Prevention also belongs here: patching, MFA, network segmentation and user awareness all reduce how many incidents reach the team.

### Detection and analysis in practice

Incidents are spotted through precursors (signs that an incident may happen, such as a threat report about a new exploit) and indicators (signs that one is happening or has happened, such as an EDR alert or a ransom note). The team validates the event, gathers facts, sets a severity, and opens an incident record with a timeline. It decides who to notify based on the plan. Analysis is about answering: what happened, which systems and data are involved, is it still happening, and how did it start?

### Containment, eradication and recovery in practice

Containment strategy depends on the incident type and the business. Options include isolating hosts, disabling accounts, blocking domains and IPs, and taking a service offline. NIST lists criteria for choosing a strategy: potential damage and theft of resources, the need to preserve evidence, service availability, the time and resources needed, effectiveness, and duration of the solution. Evidence should be collected before systems are wiped.

Eradication removes the cause: malware, attacker accounts, persistence mechanisms and the vulnerability that let them in. Recovery restores systems from clean backups or rebuilds them, resets credentials, and increases monitoring for a period to catch any return.

### Post-incident activity in practice

A lessons-learned meeting is held soon after the incident, while memories are fresh. It asks what happened and when, how well staff and management performed, what information was needed sooner, what should be done differently, and what indicators should be watched for in future. The team also decides how long to keep evidence, based on legal and regulatory needs.

### The Rev. 3 view

SP 800-61 Rev. 3 replaces the life cycle diagram with the CSF 2.0 functions. Preparation maps to Govern, Identify and Protect; detection to Detect; containment, eradication and analysis to Respond; restoration to Recover; and lessons learned to Identify's improvement category. The activities are the same; Rev. 3 places them inside overall cybersecurity risk management. The CyberOps exam still uses the Rev. 2 phases, so know both.

## How it works in practice

### Preparation (before Monday)

The hospital had offline, immutable backups tested quarterly, a ransomware playbook, an out-of-band phone bridge and a retainer with a forensic firm. These decisions, made months earlier, shape everything that follows.

### Detection and analysis (06:40 to 07:30)

```text
06:40  Help desk reports .lockd files on radiology share
06:48  SOC confirms: FS-RAD-01, FS-RAD-02, APP-PACS-03 high write I/O, ransom note
06:55  Severity high (clinical system impact). IR lead and CISO paged via phone bridge
07:05  EDR: rundll32 launched from C:\ProgramData\svc\ on all three, first at 02:14
07:20  Firewall: FS-RAD-01 sent 38 GB to 203.0.113.80 between 01:30 and 02:10
07:30  Scope: 3 servers encrypted; data likely stolen first (double extortion)
```

### Containment (07:30 to 09:00)

The IR lead chooses network isolation of the radiology subnet rather than shutting servers down, which keeps memory evidence. The team disables the service account seen launching the payload, blocks 203.0.113.80 at the firewall, and switches radiology to downtime procedures agreed with clinicians. Memory images and disk snapshots of the three servers are collected and hashed, with chain-of-custody forms.

### Eradication and recovery (Monday to Wednesday)

Forensics shows initial access through a VPN account without MFA, used at 23:50 Sunday. Eradication: reset the account and all service account passwords, enforce MFA on VPN for all users, remove the persistence task found on two servers, and patch the VPN appliance. Recovery: rebuild the three servers, restore data from the immutable backup from Sunday 22:00, validate with radiology staff, and keep heightened monitoring on the subnet for 30 days.

### Post-incident activity (the following week)

The lessons-learned meeting records what went well (backups, playbook, phone bridge), what did not (VPN accounts without MFA, exfiltration not alerted on), and actions with owners and dates: an alert on large outbound transfers, a quarterly review of VPN accounts, and an update to the breach notification checklist. Legal leads the notification process because patient data was likely taken.

:::warning Common pitfalls
- **Wiping before collecting evidence.** Root cause and legal duties need that evidence.
- **Containing too late or too broadly.** Choose a strategy using the NIST criteria, not panic.
- **Restoring without eradicating.** The attacker returns through the same door.
- **Skipping lessons learned.** The same gaps cause the next incident.
- **Losing the timeline.** One record with times in UTC is the backbone of every phase.
:::

:::exam-lens Exam focus
- Name the four phases of the SP 800-61 Rev. 2 life cycle in order.
- Place actions in the right phase: jump kit (preparation), validation (detection and analysis), isolation (containment), removal of malware (eradication), restore (recovery), meeting (post-incident).
- Know the criteria for choosing a containment strategy.
- Know that Rev. 3 maps the work to CSF 2.0 functions.
:::

## Case review: evidence, alternatives, and resolution

Begin by preserving the alert, timestamps, account identifier, source addresses, and relevant authentication records. Confirm the time zone and whether the logs use the same clock basis. Triage asks whether the event is credible and urgent. Scoping then identifies related accounts, hosts, sessions, and time boundaries. A maintenance ticket and jump-host record may explain the login, but a successful event without a named operator leaves an accountability gap. Contact the change owner and compare approved source, schedule, target list, and authentication method. Prioritize based on privilege, asset criticality, and evidence of active misuse. A suspicious privileged session on an exposed critical server can justify a narrow, reversible containment step before every related endpoint is identified. Preserve logs and session details first if that can be done without materially increasing risk. Do not wait for a complete incident narrative while an active session can change systems. Equally, do not disable a shared account across all infrastructure merely because one login is unclear; that can interrupt recovery and obscure attribution. Coordinate with the service owner and incident lead, choose the smallest safe control, and keep a record of the decision. Documentation is part of analysis because later responders need to know what was observed, what was inferred, and what remains unknown. Notification and reporting follow established thresholds and roles. Revisit scope after containment because the action itself may alter available evidence. The order is iterative, but evidence, impact, and authority should guide each step.

## Summary

- The NIST life cycle is preparation; detection and analysis; containment, eradication and recovery; post-incident activity.
- Phases loop: new evidence can send the team back to analysis.
- Containment choices balance damage, evidence, availability, effort and duration.
- Eradication removes the cause; recovery restores and monitors.
- Lessons learned feed back into preparation.

```oca-lab
{
  "id": "cbrops-5-3-branch-decision",
  "type": "branch",
  "title": "Sequence incident analysis",
  "prompt": "Choose the response supported by the evidence, then reassess after the new case fact appears.",
  "start": "sequence",
  "nodes": {
    "sequence": {
      "prompt": "A privileged shared account succeeds from a jump host during a maintenance window, but no operator is listed. What is the first defensible analysis action?",
      "choices": [
        {
          "label": "Disable the account on every server immediately and investigate afterward.",
          "verdict": "avoid",
          "outcome": "A broad lockout can interrupt unrelated services.",
          "explain": "A broad action can disrupt recovery and erase context. Preserve records and determine whether an active session presents immediate risk."
        },
        {
          "label": "Preserve authentication details and compare the source, target, time, and ticket with the change owner before setting scope.",
          "verdict": "best",
          "outcome": "The responder can reconstruct the order of the sign-in events.",
          "explain": "This resolves the strongest benign explanation while retaining evidence. Escalate promptly if a suspicious active privileged session remains.",
          "next": "followup"
        }
      ]
    },
    "followup": {
      "prompt": "The owner cannot confirm the login, and the privileged session is still active on a critical host. What is the next step?",
      "choices": [
        {
          "label": "Coordinate with the incident lead and apply a narrow authorized containment step while continuing scope analysis.",
          "verdict": "best",
          "outcome": "The incident lead can contain the observed activity within the approved scope.",
          "explain": "The active session and unresolved ownership justify prompt scoped containment. Preserve session and authentication evidence and document authorization."
        },
        {
          "label": "Wait until every related host is identified before acting.",
          "verdict": "avoid",
          "outcome": "A complete inventory becomes a barrier to timely containment.",
          "explain": "An active privileged session can cause harm while scope is being established. Use authorized proportionate containment."
        }
      ]
    }
  }
}
```

:::predict An alert shows failed logins followed by one successful login to a shared administration account. The same account is active on three servers during a maintenance window, and the ticket has no named operator. What analysis tasks come first, and what finding would justify containment before the full scope is known?
Preserve authentication records and confirm the maintenance owner, source, and target list. A suspicious active privileged session can justify narrow containment before full scope is known. Revisit the evidence before escalating the conclusion.
:::
