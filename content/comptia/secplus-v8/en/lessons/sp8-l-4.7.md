---
id: sp8-l-4.7
exam: secplus-v8
exam_version: "V8, launched 2026-11-17, retirement estimated 3 years after launch"
objective_ids: [sp8-4.7]
lang: en
title: "\"Incident response: preparation, identification, investigation, containment, recovery and lessons learned\""
summary: "The incident response activities in order, the forensic duties during investigation, and the reporting obligations that follow."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/pubs/sp/800/61/r3/final
    title: "SP 800-61 Rev. 3, Incident Response Recommendations and Considerations for Cybersecurity Risk Management (NIST)"
    checked: 2026-11-24
    expect: ["incident response"]
  - url: https://csrc.nist.gov/pubs/sp/800/86/final
    title: "SP 800-86, Guide to Integrating Forensic Techniques into Incident Response (NIST)"
    checked: 2026-11-24
    expect: ["forensic"]
  - url: https://www.cisa.gov/stopransomware
    title: "StopRansomware (CISA)"
    checked: 2026-11-24
    expect: ["ransomware"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

At 22:15 on a Thursday, the EDR console of a regional transport company shows a ransomware binary blocked on one file server and an unknown remote access tool running on two others. The on-call engineer's first reaction is to reboot all three servers and restore from backup. The incident response lead tells him to stop. Rebooting would destroy evidence in memory, and restoring before the attacker is removed would let them return. Over the next five days, the team works through the full incident response process, and the board later asks for a written lessons learned report.

## What you need to know

### Why a process

Incidents are stressful. People act fast and skip steps. A written process, rehearsed in advance, keeps the team focused on the right order: understand, contain, remove, recover, learn. NIST SP 800-61 Rev. 3 places incident response inside the organization's overall cybersecurity risk management and links it to the NIST Cybersecurity Framework 2.0 functions, so preparation and improvement are part of normal work, not only of a crisis.

### The activities

1. **Preparation**: an incident response plan with roles, contact lists, legal and communications contacts, tools (EDR, forensic kits, clean laptops), access to backups, and training. Also hardening and logging, so incidents are rarer and easier to investigate.
2. **Detection and identification**: noticing that something is wrong and deciding it is an incident. Sources: alerts, user reports, threat feeds, outside notifications.
3. **Analysis and investigation**: scope (which systems, accounts and data), the attack timeline, the entry point, and the attacker's tools. Severity and priority come from this.
4. **Containment**: stop the spread. Short-term containment isolates hosts or blocks accounts. Long-term containment keeps business running safely while the cleanup is prepared, for example with a temporary clean server.
5. **Eradication**: remove the cause. Delete malware and persistence, close the entry point, reset compromised credentials, patch the exploited flaw.
6. **Recovery**: restore systems from known good backups or rebuild them, then monitor closely for signs of return.
7. **Lessons learned**: a review after the incident: what happened, what worked, what failed, and what changes to make.

### Training and testing

- **Training**: responders learn tools and procedures. Staff learn how to report.
- **Tabletop exercise**: the team talks through a scenario around a table. It finds unclear roles and missing contacts cheaply.
- **Simulation**: a realistic exercise, sometimes with a red team, that tests technical response.

### Root cause analysis and threat hunting

- **Root cause analysis** asks why the incident was possible, not only how it happened. "The VPN had no MFA" is a root cause. "The attacker logged into the VPN" is a symptom.
- **Threat hunting** searches proactively for attackers that alerts did not catch, based on hypotheses such as "if this group were here, we would see remote tools on servers".

### Digital forensics

NIST SP 800-86 describes how to integrate forensic techniques into incident response: collection, examination, analysis and reporting.

- **Legal hold**: an instruction to preserve relevant data because of possible litigation or investigation. Normal deletion stops.
- **Chain of custody**: a record of who collected each item of evidence, when, how it was stored and every transfer. Without it, evidence may not be accepted.
- **Acquisition**: collect evidence in **order of volatility**, most volatile first: CPU registers and cache, memory, network state and running processes, then disk, then remote logs and backups.
- **Preservation**: keep evidence unchanged. Work on copies. Hash the originals.
- **Reporting**: a factual account of findings.
- **E-discovery**: finding and producing electronic records for legal proceedings.

| Phase | Main question | Example action |
|---|---|---|
| Preparation | Are we ready? | IR plan, contacts, tabletop |
| Detection | Is this an incident? | Triage EDR alert, declare incident |
| Analysis | How big is it? | Timeline, scope, entry point |
| Containment | How do we stop the spread? | Isolate hosts, disable accounts |
| Eradication | How do we remove it? | Delete malware, patch, reset credentials |
| Recovery | How do we return to normal safely? | Restore, monitor |
| Lessons learned | What do we change? | Report, action items with owners |

## How it works in practice

The IR lead's log of the five days:

```text
Thu 22:15  Detection: EDR blocked ransomware on FS-01; RAT on FS-02, FS-03
Thu 22:30  Incident declared, severity High. IR plan activated. Legal + CISO called
Thu 22:40  Containment: EDR network isolation of FS-01..03 (no reboot)
Thu 23:00  Acquisition: memory images of all three, hashed (SHA-256), chain of
           custody forms started; firewall and VPN logs exported
Fri 02:00  Analysis: entry via VPN account of a vendor, no MFA, password reused
           from a public breach. Attacker active for 6 days. 2 more hosts found
Fri 09:00  Containment: vendor account disabled; all VPN sessions reset
Sat        Eradication: RAT and scheduled tasks removed; hosts rebuilt from gold
           images; all admin and service passwords rotated; MFA on VPN enforced
Sun        Recovery: data restored from immutable backup (Wed, pre-compromise
           check passed); enhanced monitoring for 30 days
Tue        Lessons learned meeting
```

### Why not reboot

Memory held the attacker's tools, network connections and possibly encryption keys. A reboot erases all of it. Isolation through EDR stops the spread while keeping the evidence.

### Lessons learned output

```text
Root cause: vendor VPN account without MFA; no review of third-party access
Actions:
  1. MFA for all remote access (owner: network lead, 14 days)
  2. Quarterly third-party access review (owner: IAM lead)
  3. Alert on VPN logins from new countries (owner: SOC)
  4. Update IR plan: EDR isolation before any reboot (owner: IR lead)
```

### Reporting duties

Legal checks whether personal data was taken and which notification rules apply: regulators, customers, partners and the insurer. CISA's StopRansomware resources also encourage reporting ransomware incidents to the authorities.

## Common pitfalls

- **Rebooting or wiping before collecting evidence.** Contain first with isolation, collect volatile data, then clean up.
- **Restoring before eradication.** The attacker returns through the same door.
- **Skipping chain of custody.** Evidence without a record may be useless in court.
- **Ending at recovery.** Lessons learned is where future incidents are prevented.
- **Fixing the symptom, not the root cause.** Removing malware without closing the VPN gap invites a repeat.
- **No contact list for legal and communications.** Notification deadlines can be short.

## Exam focus

- Put incident response activities in the right order and identify the current phase in a scenario.
- Distinguish containment, eradication and recovery actions.
- Explain tabletop exercises, simulations, root cause analysis and threat hunting.
- Apply forensic concepts: legal hold, chain of custody, order of volatility, preservation, e-discovery.

## Summary

- Prepare, detect, analyze, contain, eradicate, recover, learn.
- Contain without destroying evidence. Isolation beats rebooting.
- Collect evidence in order of volatility and keep chain of custody.
- Eradicate the cause, including credentials and the entry point, before recovery.
- Lessons learned produce owned actions that close the root cause.
