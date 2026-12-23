---
id: netp-l-3.1
exam: netplus
exam_version: "V9 (N10-009), launched 2024-06-20"
objective_ids: [netp-3.1]
lang: en
title: "Organizational processes: documentation, change management and life cycle"
summary: "The processes that keep networks stable: documentation (diagrams, inventories, baselines), change management, configuration management, asset and life-cycle management, and policies such as acceptable use and SLAs."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/glossary/term/configuration_management
    title: "Configuration management (NIST CSRC glossary)"
    checked: 2026-11-24
    expect: ["configuration management"]
  - url: https://csrc.nist.gov/pubs/sp/800/128/final
    title: "NIST SP 800-128, Security-Focused Configuration Management"
    checked: 2026-11-24
    expect: ["configuration management"]
  - url: https://csrc.nist.gov/glossary/term/baseline
    title: "Baseline (NIST CSRC glossary)"
    checked: 2026-11-24
    expect: ["baseline"]
  - url: https://csrc.nist.gov/glossary/term/service_level_agreement
    title: "Service level agreement (NIST CSRC glossary)"
    checked: 2026-11-24
    expect: ["service level agreement"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Friday afternoon unapproved change causes a two-hour outage
A logistics company had a four-hour outage last Friday. An engineer changed a routing setting on the core switch at 15:00 to fix a small issue, did not tell anyone, and the change broke the link to the warehouse. Nobody else knew what had changed, the last saved configuration was eight months old, and the network diagram still showed a firewall that had been replaced. The incident review asks for processes so this does not happen again. This lesson covers the organizational side of network operations.
:::

## Maintain diagrams, baselines, SOPs, and change control workflows

### Documentation

Good documentation answers "what is there, how is it connected and how should it behave":

- **Physical diagrams** show devices, racks, cable runs and ports.
- **Logical diagrams** show VLANs, subnets, routing, VPNs and trust zones.
- **Layer 1, 2 and 3 views**: many teams keep separate diagrams for cabling, switching and routing.
- **Rack diagrams** (elevations) show what sits in each rack unit.
- **IP address management (IPAM)** records subnets, assignments, reservations and DNS names.
- **Asset inventory** lists hardware and software with serial numbers, locations, owners, warranty and support dates.
- **Baselines** record normal behavior: bandwidth, CPU, error rates, latency at different times. A baseline tells you whether today's numbers are unusual.
- **Standard operating procedures** and **runbooks** describe routine and emergency tasks step by step.

### Change management

A change management process makes changes planned, reviewed and reversible:

1. **Request**: what will change, why, which systems, risk, test plan and **rollback plan**.
2. **Review and approval**: a change advisory board (CAB) or approver checks risk and timing. **Standard changes** (low risk, pre-approved, repeatable) skip full review; **emergency changes** get fast approval and a review afterward.
3. **Scheduling**: a **maintenance window** when impact is lowest, communicated to users.
4. **Implementation** following the plan.
5. **Verification and documentation**: test, update diagrams and records, close the change.

### Configuration management

Configuration management keeps devices in a known, approved state:

- **Golden configurations** and templates for each device role.
- **Backups** of running configurations after every change (automated by a network configuration tool).
- **Version control** to compare configurations over time and see exactly what changed.
- **Drift detection**: alert when a device's configuration differs from the approved baseline.
- NIST SP 800-128 describes security-focused configuration management: plan, identify and implement configurations, control changes and monitor.

### Life-cycle management

Every device has a life cycle: plan, buy, deploy, operate, maintain, retire. Track **end of life (EOL)** and **end of support (EOS)** dates from vendors, because devices without security updates become risks. Plan **software and firmware updates**, test them, and keep a decommissioning procedure that wipes configurations and data before disposal.

### Policies and agreements

| Document | Purpose |
|---|---|
| Acceptable use policy (AUP) | What users may and may not do on the network |
| Service level agreement (SLA) | Measurable commitments, such as 99.9 % availability or 4-hour response |
| Memorandum of understanding (MOU) | Less formal agreement between parties |
| Non-disclosure agreement (NDA) | Protects confidential information shared with partners |
| Password and remote access policies | Rules for credentials and VPN use |
| Data retention and incident response policies | How long logs and data are kept; how incidents are handled |

### Incident and problem management

Change management prevents some outages, but others still happen. Two related processes handle them:

- **Incident management** restores service as fast as possible: log the incident, classify its priority by impact and urgency, work it, communicate with users, close it.
- **Problem management** finds and removes the **root cause** so incidents stop repeating. A problem record can stay open after the incident is closed, until the underlying cause (a firmware bug, a design flaw) is fixed.

Incidents often reveal missing documentation or missing changes in the change log. A **post-incident review** asks what happened, why, how it was detected, how it was fixed, and what will prevent it next time, without blaming individuals, so people report honestly.

### Hardening and security baselines

A **security baseline** is the minimum set of settings every device of a type must have: disabled unused services, secure management protocols, logging to a central server, banner text, password and AAA settings. Configuration management tools compare each device with its baseline and report differences, which turns policy into something you can check every day.

## Track asset life cycles from procurement through retirement

The company introduces a lightweight process:

1. **Change requests** in the ticket system with required fields: description, devices, risk (low, medium, high), test steps, rollback steps, window, approver.
2. **Weekly CAB** of 30 minutes for medium and high-risk changes; standard changes (adding a VLAN to an access port, for example) are pre-approved.
3. **Maintenance windows**: Tuesday and Thursday 21:00 to 23:00 for production network changes.
4. **Configuration backups**: a tool logs in to every switch, router and firewall each night and after each change, stores configurations in version control and sends a diff:

```
--- core-sw1 2026-11-20
+++ core-sw1 2026-11-21
 router ospf 1
- network 10.20.0.0 0.0.255.255 area 0
+ network 10.20.0.0 0.0.0.255 area 0
```

The Friday mistake would have shown up as this one-line diff within minutes, and the rollback would have taken one command.

5. **Documentation owner** per site, with diagrams reviewed quarterly and after every major change.
6. **Baselines**: monitoring keeps 90 days of interface utilization and latency, so "is it slow?" has a number to compare.

Schedule high-risk firmware upgrades inside approved maintenance windows with verified config backups, backout triggers, and post-change smoke tests assigned to named engineers.

:::predict Why must every standard change ticket include a documented rollback plan before approval?
A rollback plan gives engineers a tested path back to the last known working state if unexpected failures occur during the change window.
:::

:::warning Avoid skipping documentation updates after an emergency hotfix
- **Changes without a rollback plan.** When something breaks, people improvise under pressure. Write the rollback first.
- **Diagrams that are never updated.** Wrong documentation is worse than none. Make updates part of closing a change.
- **No configuration backups.** Rebuilding from memory takes hours. Back up automatically.
- **Emergency changes with no review afterward.** The same emergency repeats. Review every emergency change.
- **Ignoring end-of-support dates.** Unpatched devices stay in the network for years. Track and plan replacements.
- **No baseline.** You cannot tell normal from abnormal. Collect performance data continuously.
- **Processes so heavy that people avoid them.** If a trivial change needs a week of approvals, engineers start making changes on the side. Keep standard changes pre-approved and fast, and spend review time on risky changes only.
:::

:::exam-lens Apply change advisory board steps, SOPs, and life-cycle policies
- Identify documentation types: physical and logical diagrams, rack diagrams, IPAM, inventories, baselines, SOPs.
- Explain change management steps, approvals, maintenance windows and rollback.
- Explain configuration management, golden configurations, backups and drift.
- Describe life-cycle management (EOL, EOS, updates, decommissioning) and policies such as AUP, SLA, MOU and NDA.

Key takeaways:

- Documentation records what exists, how it connects and what normal looks like.
- Change management makes changes planned, approved, scheduled and reversible.
- Configuration management keeps devices in an approved, backed-up, versioned state.
- Life-cycle management tracks devices from purchase to secure disposal.
- Policies and agreements set rules and measurable commitments.
:::
