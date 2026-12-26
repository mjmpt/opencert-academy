---
id: cissp-l-7.11
exam: isc2-cissp
exam_version: "Exam outline effective 2024-04-15"
objective_ids: [cissp-7.11]
lang: en
title: "Implement disaster recovery processes"
summary: "What happens when a disaster is declared: response and declaration, roles and personnel, communications, damage assessment, restoration in priority order, return to normal, and the training that makes the plan work."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/pubs/sp/800/34/r1/upd1/final
    title: "SP 800-34 Rev. 1, Contingency Planning Guide for Federal Information Systems (NIST)"
    checked: 2026-11-25
    expect: ["contingency planning"]
  - url: https://csrc.nist.gov/glossary/term/recovery_time_objective
    title: "Recovery time objective (NIST CSRC glossary)"
    checked: 2026-11-25
    expect: ["recovery time objective"]
  - url: https://csrc.nist.gov/glossary/term/recovery_point_objective
    title: "Recovery point objective (NIST CSRC glossary)"
    checked: 2026-11-25
    expect: ["recovery point objective"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A burst water main floods the basement data center of a regional distribution company at 05:30 on a weekday. Power to the room is cut by the fire service. The company has a disaster recovery plan, a cloud recovery environment and recent backups. Yet the first two hours are lost: the person who could declare a disaster is on a flight, the call tree lists staff who left two years ago, nobody knows in which order to restore systems, and the warehouse keeps calling the helpdesk to ask whether they should start loading trucks. The systems come back eventually, but the board asks why a plan that existed did not work. The answer is that a DR plan is a process carried out by people, and every part of that process must be ready.
:::

## What you need to know

### Disaster recovery and its place

**Disaster recovery (DR)** restores information systems and IT services after a major disruption, often at an alternate site. It is part of the wider **contingency planning** described in NIST SP 800-34, which also includes business continuity, crisis communications and incident response. DR is driven by the **recovery time objective (RTO)**, the time within which a system must be restored, and the **recovery point objective (RPO)**, the point in time to which data must be recovered. Both come from the business impact analysis.

### Response: from event to declaration

The first phase is to notice the event, protect people and decide whether it is a disaster.

- **Life safety first**: evacuate, account for staff, follow emergency services.
- **Initial notification**: on-call staff alert the DR coordinator.
- **Initial assessment**: what happened, what is affected, how long it may last.
- **Declaration**: an authorized person declares a disaster, which activates the plan, the alternate site and any contracts. The plan must name who can declare, with **alternates**, and the criteria, such as "data center unavailable for more than four hours".

### Personnel and roles

A DR plan names teams and roles, each with primary and alternate staff:

| Role or team | Responsibility |
|---|---|
| DR coordinator / incident commander | Leads the recovery, makes decisions, tracks progress |
| Damage assessment team | Inspects the site, estimates time to repair |
| Recovery teams (infrastructure, applications, data) | Restore systems at the alternate site in priority order |
| Communications lead | Internal and external messages |
| Business liaison | Confirms which processes are working and what users need |
| Security | Keeps controls in place at the alternate site, watches for opportunistic attacks |

People must know their role before the day. Contact details are kept current and available offline, because email and phones on the company network may be down.

### Communications

Communications cover several audiences: staff (what to do, where to work), management and the board (status and decisions), customers and partners (impact and expected recovery), suppliers (what you need from them), regulators where required, and the media. Use pre-approved message templates, a single spokesperson, a fixed update rhythm and channels that do not depend on the failed site.

### Assessment

The **damage assessment** answers: what is damaged, what can be salvaged, how long will repair take? It decides whether to recover at the alternate site or wait for the primary site. It also identifies safety risks and evidence needed for insurance.

### Restoration

Systems are restored in the **priority order** set by the BIA, not in the order people shout loudest. Typical order: core infrastructure first (network, identity, DNS, security tools), then the most critical business systems, then the rest. For each system, the recovery team follows a runbook, verifies data integrity, confirms the recovered point meets the RPO, and gets business users to validate that the system works before announcing it.

Security does not stop during recovery. Alternate sites need the same access controls, logging and patch levels. Restoring from backups that may contain malware, as after ransomware, requires scanning and clean rebuilds. Attackers also exploit disasters with phishing that pretends to be recovery updates.

### Return to normal

When the primary site is repaired, operations move back in a planned, tested way, which is itself a risky change. The least critical systems often move first, so problems are found before critical systems are at risk. DR ends only when normal operations are restored and the alternate site is returned to standby.

### Training and awareness

Plans work only if people know them. Training covers each team's tasks, the declaration process, communications and the tools at the alternate site. New staff in DR roles are trained when they join, and everyone takes part in regular exercises. After every exercise and real event, the plan is updated.

## How it works in practice

### The distribution company's revised first hours

```text
05:30  Flood detected; facilities evacuates basement; on-call engineer alerts DR coordinator
05:45  DR coordinator (alternate, because primary is travelling) reviews criteria:
       data center down > 4 h likely -> declares disaster at 06:00
06:00  Call tree via out-of-band messaging; teams assemble on the DR bridge
06:15  Communications: staff notice (work from home, warehouse: wait for 08:00 update);
       customer notice drafted with legal
06:30  Restoration starts in cloud recovery environment:
         1. network and VPN, identity, DNS, EDR and SIEM forwarding
         2. warehouse management system (RTO 4 h)
         3. order portal (RTO 6 h)
         4. email and file services (RTO 24 h)
09:40  Warehouse system validated by warehouse manager; trucks loading resumes
       Data loss: 12 minutes (RPO 15 min met)
```

### Evidence for the lessons-learned review

The team records the timeline, decisions, RTO and RPO achieved for each system, and gaps found: two runbooks referenced old server names, and one firewall rule at the recovery site was missing.

### Decide whether to recover or wait

After the basement flood, facilities reports that the room is unsafe and power restoration has no reliable estimate. The DR coordinator uses the documented declaration criteria and consults the alternate coordinator because the primary is unreachable. The damage assessment team does not enter the room until cleared by emergency services. Meanwhile, the recovery teams use the BIA order: restore network access, identity, DNS and security monitoring before starting the warehouse system. The warehouse manager asks to bring up the order portal first, but the portal depends on identity and shared network services. The coordinator explains the dependency and gives the warehouse a scheduled status update rather than promising a time unsupported by evidence. Once the warehouse system is available, its owner checks a representative workflow and confirms the recovered data point is within the RPO. The communications lead records the customer message and next update time. This sequence gives teams a safe basis to act while keeping business stakeholders informed about what is known, what remains blocked and which service will be validated next.

:::predict The flood makes the primary data center unsafe, the primary coordinator is unreachable, and the warehouse requests its application before identity and network services are restored. What should the alternate coordinator do?
Apply the documented declaration criteria, take the coordinator role, and restore shared dependencies in BIA priority order. Keep staff safe, communicate the next status time, and have the warehouse owner validate the application and recovered data before announcing service restoration.
:::


```oca-lab
{
  "id": "cissp-711-disaster-recovery-branch",
  "type": "branch",
  "title": "Coordinate disaster recovery",
  "start": "declare",
  "nodes": {
    "declare": {
      "prompt": "A flood makes the primary data center unsafe. The primary coordinator is unreachable, and the warehouse asks to restore its application before identity and network services. What should the alternate coordinator do?",
      "choices": [
        {
          "label": "Apply the declaration criteria and restore shared dependencies in BIA priority order while sending the warehouse a scheduled status update.",
          "verdict": "best",
          "outcome": "Recovery starts under an authorized lead and follows service dependencies.",
          "explain": "The alternate role and declaration criteria keep the response moving. Identity and network services support the warehouse application, so the BIA sequence and a clear update are appropriate.",
          "next": "validate"
        },
        {
          "label": "Wait for the primary coordinator and start the warehouse application first to satisfy the loudest request.",
          "verdict": "avoid",
          "outcome": "Declaration is delayed and the requested service may lack dependencies.",
          "explain": "The plan names an alternate for coordinator absence, and restoration follows BIA priorities rather than request volume. Shared dependencies need to be restored first."
        }
      ]
    },
    "validate": {
      "prompt": "The warehouse application is running in the recovery environment, but the warehouse manager has not checked a representative workflow or the recovered data point. What should the team do before announcing restoration?",
      "choices": [
        {
          "label": "Announce that recovery is complete because the application process is running.",
          "verdict": "avoid",
          "outcome": "A process start is mistaken for business recovery.",
          "explain": "The plan requires data integrity and RPO checks plus business user validation. A running process does not establish that the workflow or recovered records are usable."
        },
        {
          "label": "Have the warehouse manager validate a representative workflow, confirm the recovery point against the RPO, and record the result.",
          "verdict": "best",
          "outcome": "The recovery claim is supported by operational and data evidence.",
          "explain": "Business validation confirms that the service supports the work, while the recovery point check demonstrates whether the data loss target was met."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **One person can declare a disaster.** Always name alternates and clear criteria.
- **Contact lists stored only on company systems.** Keep current copies available offline.
- **Restoring in the wrong order.** Follow BIA priorities, starting with shared infrastructure.
- **Lowering security at the alternate site.** Recovery environments need the same controls.
- **Skipping business validation.** A restored system is not recovered until users confirm it works.
- **Forgetting the return to the primary site.** It is a planned, risky change of its own.
:::

:::exam-lens Exam focus
- Describe the DR process: response, declaration, assessment, restoration and return.
- Identify DR roles and the need for alternates.
- Plan communications for internal and external audiences.
- Apply BIA priorities, RTO and RPO during restoration.
- Explain why training and post-event updates are part of DR.
:::

## Summary

- DR restores IT services after a major disruption; it is part of contingency planning.
- Life safety comes first; then assess and formally declare a disaster.
- Every role has trained primary and alternate staff with offline contact details.
- Communicate early and regularly with staff, leaders, customers, suppliers and regulators.
- Restore in BIA priority order, keep security controls and get business validation.
- Train teams and update the plan after every exercise and event.
