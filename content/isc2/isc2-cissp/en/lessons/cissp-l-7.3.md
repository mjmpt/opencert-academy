---
id: cissp-l-7.3
exam: isc2-cissp
exam_version: "Exam outline effective 2024-04-15"
objective_ids: [cissp-7.3]
lang: en
title: "Perform configuration management"
summary: "Security-focused configuration management: inventories, provisioning from approved images, secure baselines, configuration drift detection, automation with infrastructure as code, and the link to change control."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/pubs/sp/800/128/upd1/final
    title: "SP 800-128, Guide for Security-Focused Configuration Management (NIST)"
    checked: 2026-11-25
    expect: ["configuration management"]
  - url: https://csrc.nist.gov/glossary/term/baseline_configuration
    title: "Baseline configuration (NIST CSRC glossary)"
    checked: 2026-11-25
    expect: ["baseline"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A ransomware incident at a retail chain spreads fastest through 60 store servers that were each built by hand over eight years. Some have remote desktop open to the internet, some have old local admin passwords, and no two are configured alike. During recovery the team discovers it cannot even list what software ran on each server. The CIO asks for a plan so that the next rebuild takes hours, not weeks, and so that a dangerous setting cannot quietly reappear. The answer is security-focused configuration management.
:::

## What you need to know

### What configuration management is

**Configuration management (CM)** is the set of activities that establish and maintain the integrity of systems by controlling their configuration throughout the lifecycle. NIST SP 800-128 describes **security-focused configuration management**, which adds security goals to the classic IT discipline: known secure settings, controlled change and detection of unauthorized change.

### Inventory: knowing what you have

CM starts with an accurate **inventory** of hardware, software, cloud resources and their owners, often held in a **configuration management database (CMDB)**. Each item is a **configuration item (CI)** with attributes such as version, location, owner and relationships to other items. Without an inventory, you cannot patch, monitor or rebuild reliably.

### Baselines

A **baseline configuration** is a documented, reviewed and approved set of specifications for a system, used as the basis for builds, changes and audits. A security baseline defines settings such as:

- services and ports enabled, and everything else disabled;
- local accounts, password and lockout settings;
- logging and time settings;
- security tools installed (EDR, host firewall);
- encryption settings and approved protocols.

Organizations often start from published hardening benchmarks and adapt them. Baselines are versioned and change through the change process like any other configuration.

### Provisioning

Systems should be built from **approved images** or templates that already include the baseline, rather than by hand. For cloud and virtual infrastructure, provisioning is increasingly done by code. Provisioning also includes registering the new system in the inventory and monitoring tools.

### Automation and infrastructure as code

**Infrastructure as code (IaC)** defines servers, networks and cloud resources in text files that tools apply automatically. **Configuration management tools** apply and enforce settings on running systems. Benefits:

- consistency: every system built the same way;
- speed: rebuild in hours from code;
- review: changes go through version control and peer review;
- evidence: the code itself documents the configuration.

Risks: errors spread fast, and the pipeline and its credentials become high-value targets. Code needs review, testing and secret management.

### Drift detection and enforcement

**Configuration drift** is the gradual divergence of a running system from its baseline, through manual fixes, emergency changes or attacks. Controls compare actual configuration with the baseline on a schedule and either alert or automatically restore the approved state. Unexpected drift can also be a sign of compromise.

### CM and change management

Configuration management and change management work together. Change management decides **whether** a change may happen and records approval. Configuration management records **what** the configuration is before and after and detects changes that bypassed approval.

| Element | Question it answers |
|---|---|
| Inventory / CMDB | What do we have and who owns it? |
| Baseline | What should it look like? |
| Provisioning from images or code | How do we build it the same way every time? |
| Drift detection | Does it still look like the baseline? |
| Change management | Who approved changing it? |

### Configuration management in the cloud

Cloud platforms make configuration management both easier and more urgent. Easier, because every resource is created through an API, so templates and policies can define and check it. More urgent, because one wrong setting, such as a storage bucket made public, takes effect within seconds and can expose data to the whole internet. Cloud security posture management tools compare live cloud settings with the organization's baseline and with common benchmarks, and report drift. Policy engines in the cloud platform can also block non-compliant resources at creation, which turns the baseline into a guardrail rather than a report.

### Exceptions to the baseline

Some systems cannot meet every baseline setting, often because a vendor application needs an older protocol or a specific service. Record these as documented deviations: which setting, why, the compensating control, the owner and a review date. Undocumented deviations look exactly like drift or tampering, so they waste investigation time and hide real problems.

### Who owns configuration management

Configuration management needs clear roles. A configuration control board or the change advisory board approves baseline changes, system owners keep their configuration items accurate, and operations teams run the tooling. Security defines the security settings in the baseline and reviews drift reports.

## How it works in practice

### The retail chain's plan

```text
1. Inventory: agent-based discovery on all store servers -> CMDB with owner,
   software list, OS version. Unknown servers found: 7.
2. Baseline v1.0 for store servers: no inbound remote desktop from internet,
   unique local admin passwords managed by the vault, EDR, host firewall,
   logging to SIEM, only approved store applications.
3. Golden image built from baseline; IaC templates for the store network.
4. Rebuild stores in waves from the image (two stores per night).
5. Configuration tool checks every 4 hours; drift -> alert + automatic revert
   for security-critical settings (firewall, remote access, EDR status).
6. Baseline changes only via change board; version history kept in git.
```

### Measuring progress

| Measure | Before | After 6 months |
|---|---|---|
| Servers in inventory with owner | Unknown | 100% |
| Servers matching baseline | 0% | 96% |
| Time to rebuild a store server | Days | 3 hours |
| Drift events per month | Not measured | 14, mostly auto-reverted |

:::predict A server differs from its approved baseline after an emergency change, and the service owner says the setting is needed but cannot find an approval record. What should configuration management record next?
The owner should document the observed setting, affected service, business reason, risk, compensating controls, approver, and expiration or review date. The team should not silently overwrite the setting or treat the absence of a ticket as proof of malicious activity. Change management determines whether the exception is authorized; configuration management preserves what is running and compares it with the approved state. If the setting is unsafe, the service owner and change authority should plan a safe correction window. Monitoring should retain the evidence that showed the drift and alert if the exception changes again. A time limit prevents an emergency accommodation from becoming a permanent undocumented baseline. When the approved change is made, update the baseline and verify the resulting system state against it.
:::

:::warning Common pitfalls
- **No inventory.** You cannot secure or rebuild what you cannot list.
- **Baselines that nobody maintains.** A five-year-old baseline enforces old risks.
- **Hand-built systems.** Each is unique and hard to recover.
- **Ignoring drift.** Small manual changes add up to unknown states and hidden backdoors.
- **Treating IaC pipelines as low risk.** They control everything; protect them like production.
- **Confusing CM with change management.** One records and enforces configuration; the other approves changes.
:::

:::exam-lens Exam focus
- Explain inventory, configuration items and the CMDB.
- Describe baseline configurations and how they are created and maintained.
- Explain provisioning from images and automation with infrastructure as code.
- Describe configuration drift and its detection.
- Relate configuration management to change management.
:::

## Summary

- Configuration management maintains system integrity by controlling configuration across the lifecycle.
- An accurate inventory is the foundation.
- Baselines define approved secure settings and are versioned.
- Build systems from images or code, not by hand.
- Detect drift and restore the baseline; unexpected drift can signal compromise.
- Change management approves changes; configuration management records and enforces them.
