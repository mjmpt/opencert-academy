---
id: cbr-l-5.1
exam: cbrops
exam_version: "v1.2 (200-201 CCNACBR)"
objective_ids: [cbr-5.1]
lang: en
title: "Management concepts: asset, configuration, mobile device, patch and vulnerability management"
summary: "The routine programs that keep an environment known, consistent and up to date: asset management, configuration management, mobile device management, patch management and vulnerability management, how they depend on each other, and what the SOC gains from each."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/pubs/sp/800/40/r4/final
    title: "SP 800-40 Rev. 4, Guide to Enterprise Patch Management Planning (NIST)"
    checked: 2026-11-25
    expect: ["patch management"]
  - url: https://csrc.nist.gov/pubs/sp/800/128/upd1/final
    title: "SP 800-128, Guide for Security-Focused Configuration Management of Information Systems (NIST)"
    checked: 2026-11-25
    expect: ["configuration management"]
  - url: https://csrc.nist.gov/glossary/term/mobile_device_management
    title: "Mobile device management (NIST CSRC glossary)"
    checked: 2026-11-25
    expect: ["mobile device"]
  - url: https://csrc.nist.gov/glossary/term/vulnerability_management
    title: "Vulnerability management (NIST CSRC glossary)"
    checked: 2026-11-25
    expect: ["vulnerability"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A mid-sized insurance company had a breach that started on a file server nobody remembered owning. It was not in the inventory, so it was never scanned; it was not in the patch tool, so it was two years behind on updates; and it ran with the default local administrator password from its original build. The new CISO asks the SOC lead to explain how the five management programs on the audit plan (asset, configuration, mobile device, patch and vulnerability management) fit together, and which failure let the attacker in. The answer is that all five failed at once, and they failed because the first one did.
:::

## What you need to know

### Asset management

Asset management keeps an accurate, current inventory of hardware, software, cloud resources and data, with an owner for each. You cannot protect, patch, scan or monitor what you do not know exists. A good inventory records the asset's name, type, location, owner, business purpose, criticality and the software it runs. Sources include network discovery scans, DHCP and DNS records, endpoint agents, cloud provider APIs and purchasing records. Comparing these sources is how unknown assets are found: a device that appears in DHCP leases but has no endpoint agent is a gap.

For the SOC, the inventory gives context to every alert. "Malware on host 10.1.4.22" becomes "malware on the payroll database server, owned by finance, critical", which changes the priority immediately.

### Configuration management

Configuration management sets approved secure baselines for each type of system and keeps systems at those baselines. NIST SP 800-128 describes the phases: planning, identifying and implementing configurations, controlling configuration changes, and monitoring. Baselines come from sources such as CIS Benchmarks or vendor hardening guides, adjusted for the organization. Tools apply them automatically (group policy, configuration management agents, infrastructure as code) and report drift, which is any difference between the running configuration and the baseline.

For the SOC, drift is a signal. An unexpected new local administrator, a disabled audit policy or a firewall rule nobody approved may be the first sign of an attacker.

### Mobile device management

Mobile device management (MDM) enrolls phones and tablets, applies policies (screen lock, encryption, minimum OS version), deploys and removes apps, and can lock or wipe a lost device. Many organizations now use broader unified endpoint management that covers laptops too. For bring-your-own-device programs, containerization or app protection policies separate work data from personal data, so the company can wipe only its own data.

For the SOC, MDM gives compliance state (is this phone jailbroken, is it patched?) that conditional access can use to block risky devices from email and cloud apps.

### Patch management

Patch management is the process of finding, testing, approving and installing updates. SP 800-40 Rev. 4 frames it as preventive maintenance that should be planned, not handled as a fire drill. A mature program defines maintenance groups with their own schedules, uses risk to decide urgency (an actively exploited flaw on an internet-facing system gets an emergency change), and measures time to patch. It also has a plan for systems that cannot be patched: compensating controls such as isolation, and a documented risk decision.

### Vulnerability management

Vulnerability management is the continuous cycle of discovering weaknesses, prioritizing them, fixing or mitigating them, and verifying the fix. Discovery uses authenticated and unauthenticated scans, agent data, software inventories and external attack surface monitoring. Prioritization combines severity (for example CVSS), exploitability (is it in a known exploited list?), exposure (is it reachable from the internet?) and asset criticality. Not every vulnerability is fixed by a patch: some need a configuration change, an upgrade or retirement of the system.

### How they connect

The programs form a chain:

```text
Asset inventory  ->  defines scope for everything else
Configuration    ->  secure baseline for each asset type
MDM              ->  inventory and baseline for mobile devices
Vulnerability    ->  finds weaknesses on the known assets
Patch            ->  fixes many of the weaknesses found
```

A gap at the start breaks every later link. An asset missing from the inventory is not scanned, not patched and not checked for drift.

### Measuring the programs

Each program needs a few simple measures so management can see whether it works. Useful examples are the percentage of discovered devices that are in the inventory, the percentage of systems that match their baseline, the share of mobile devices that are enrolled and compliant, the median days to patch critical updates, and the number of known exploited vulnerabilities older than their deadline. Trends over months matter more than one snapshot, and each measure should have an owner who explains changes.

## How it works in practice

### Tracing the insurer's breach

The SOC lead writes the root cause analysis in terms of the chain:

```text
Asset:          FS-OLD-02 built 2019 for a project, never registered
Configuration:  default local admin password, SMBv1 enabled
Vulnerability:  never scanned (scanner targets came from the inventory)
Patch:          not in patch tool, 26 months behind
Detection:      no EDR agent, so first alert came from the firewall (outbound C2)
```

### The fix plan

The plan starts with discovery: compare DHCP, DNS, AD computer objects, network scans and cloud APIs against the inventory every week, and open a ticket for every unknown device. Every new asset must be registered before it gets a production IP. The scanner and the patch tool take their targets from the inventory automatically, and a weekly report lists assets that are in the inventory but missing from either tool. Configuration baselines include a unique local admin password managed by a tool such as Windows LAPS. For mobile devices, conditional access blocks email on any device that is not enrolled in MDM.

The SOC gets a new detection too: an alert for any host that sends traffic but is not in the inventory.

:::warning Common pitfalls
- **Inventory as a one-time project.** It decays within months unless it is fed continuously.
- **Scanning from a stale list.** Unknown assets are never scanned.
- **Patching without testing or without a deadline.** Both cause problems: outages or long exposure.
- **Treating CVSS as the only priority input.** Exploitation and exposure matter as much as severity.
- **Ignoring drift alerts.** They can be the first sign of an intrusion.
:::

:::exam-lens Exam focus
- Define asset, configuration, mobile device, patch and vulnerability management.
- Explain why asset management comes first.
- Know the difference between finding vulnerabilities and fixing them with patches.
- Recognize MDM features: enrollment, policy, remote lock and wipe, containerization.
:::

## Case review: evidence, alternatives, and resolution

The contradictory records make inventory reconciliation the first decision. A retired label may be an administrative error, a reused device name, or a delayed record. The management check-in proves that some enrolled endpoint using that identity contacted the service, but it does not by itself prove the physical device or current owner. Compare the serial number, enrollment ID, assigned user, last check-in, and network authentication record. Verify whether the scanner result maps to the same hardware and whether the vulnerable component is installed. If the device is active and exposed, prioritize a supported patch or compensating control based on exploitability, business role, and deployment risk. If it is truly retired, confirm wipe or disposal evidence and correct the inventory so the stale record does not hide a different asset. Configuration management supplies the approved state; patch management changes software; vulnerability management ranks and tracks the weakness; asset management identifies ownership and criticality. These records must agree enough to support a decision. A patch pushed to the wrong device can disrupt a field workflow, while closing a real exposure because of a stale label leaves risk untreated. Keep the ticket linked to the confirmed identifier and record the verification source, owner, change window, validation result, and any exception expiry. Follow up by fixing the synchronization gap that created the contradiction.

## Summary

- Asset management gives the scope and context for every other program.
- Configuration management keeps systems at secure baselines and flags drift.
- MDM brings phones and tablets under policy and compliance checks.
- Patch management installs updates on a planned, risk-based schedule.
- Vulnerability management finds, prioritizes, fixes and verifies weaknesses.

:::predict A monthly report flags an exposed library on a mobile device used by a field supervisor. The asset register lists the device as retired, while mobile management reports a check-in yesterday and the vulnerability scanner shows an old operating system. Should the team close the finding as stale, patch immediately, or first reconcile the records? Give the evidence that resolves the competing explanations.
Reconcile the device identity using serial and enrollment identifiers before closing or patching. If active and affected, prioritize a supported fix; if retired, verify wipe or disposal and correct the stale record. Revisit the evidence before escalating the conclusion.
:::
