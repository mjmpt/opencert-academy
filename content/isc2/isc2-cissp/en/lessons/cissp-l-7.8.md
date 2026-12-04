---
id: cissp-l-7.8
exam: isc2-cissp
exam_version: "Exam outline effective 2024-04-15"
objective_ids: [cissp-7.8]
lang: en
title: "Implement and support patch and vulnerability management"
summary: "Patch and vulnerability management as a planned, risk-based, tested and measured process: asset inventory, discovery, prioritization, testing, deployment, verification, exceptions and metrics."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/pubs/sp/800/40/r4/final
    title: "SP 800-40 Rev. 4, Guide to Enterprise Patch Management Planning (NIST)"
    checked: 2026-11-25
    expect: ["patch management"]
  - url: https://csrc.nist.gov/glossary/term/vulnerability_management
    title: "Vulnerability management (NIST CSRC glossary)"
    checked: 2026-11-25
    expect: ["vulnerability"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A university IT department patches Windows desktops every month without trouble. But an audit finds a different picture elsewhere: 30 percent of Linux servers are more than a year behind, the VPN appliance missed a critical fix for seven weeks, laboratory instruments run an operating system that the vendor no longer supports, and nobody knows who is responsible for patching the cloud databases created by research groups. When a critical VPN vulnerability is actively exploited worldwide, the CIO asks how fast the university can be sure every affected system is fixed. Nobody can answer. The task is to turn patching from a monthly desktop routine into an enterprise patch and vulnerability management program.

## What you need to know

### Vulnerability management and patch management

**Vulnerability management** is the continuous process of identifying, evaluating, treating and reporting vulnerabilities in systems and software. **Patch management** is the part that acquires, tests, deploys and verifies software updates. Not every vulnerability has a patch, and not every patch fixes a security flaw, but the two processes work together. NIST SP 800-40 Rev. 4 frames patching as **preventive maintenance** that should be planned, not handled as a series of emergencies.

### The cycle

1. **Asset inventory**: know every system, its software, version, owner and importance. Patching cannot cover what nobody knows exists.
2. **Discovery**: find vulnerabilities through scanners, vendor advisories, software inventory comparison, threat intelligence and bug reports.
3. **Prioritization**: decide what to fix first.
4. **Testing**: check the patch does not break important functions, in proportion to risk.
5. **Deployment**: roll out in stages, using automation where possible.
6. **Verification**: confirm the patch is installed and the vulnerability is gone, often by rescanning.
7. **Reporting and metrics**: track coverage and time to remediate.

### Risk-based prioritization

Prioritize using severity plus context:

- technical severity (for example a CVSS score);
- **known exploitation**: is the vulnerability actively exploited? Catalogs of known exploited vulnerabilities help here;
- **exposure**: internet-facing or internal;
- **asset importance**: what data and services depend on it;
- compensating controls already in place.

An actively exploited flaw on an internet-facing VPN appliance comes first, even before a higher-scored flaw on an isolated system.

### Maintenance groups and deployment rings

NIST SP 800-40 suggests grouping assets into **maintenance groups** with similar characteristics and patching approaches, such as managed desktops, servers, network devices, cloud services and devices that cannot be patched normally. Deployment often uses **rings**: a pilot group first, then wider groups, so problems surface early.

### Emergency patching

Some vulnerabilities need action within days or hours. The program defines an **emergency process**: who decides, how testing is shortened, which change approvals apply and how to communicate. Emergency patching follows the emergency change process; it does not bypass control entirely.

### When you cannot patch

Some systems cannot be patched quickly or at all: medical and lab instruments certified with a specific OS, industrial controllers, end-of-life products. Options:

- **mitigate**: change configurations, disable vulnerable features;
- **isolate**: network segmentation, strict access controls;
- **monitor**: extra detection around the system;
- **replace**: plan retirement and budget for it;
- **accept**: a documented risk acceptance with an owner and expiry date.

### Responsibilities

Every asset needs an owner responsible for patching, including cloud resources created outside central IT. In cloud services, the shared responsibility model decides who patches what: the provider patches the platform for managed services, while the customer patches its own virtual machines and applications.

### Metrics

| Metric | What it shows |
|---|---|
| Coverage: assets scanned and managed | Visibility gaps |
| Mean time to remediate, by severity | Speed |
| Percentage remediated within target | Compliance with service levels |
| Number of overdue critical vulnerabilities | Current risk exposure |
| Number of active risk exceptions | Accepted, untreated risk |

### Third-party and supply chain software

Many vulnerabilities sit in components the organization did not write: libraries inside applications, firmware in network devices and agents installed by vendors. A software bill of materials (SBOM) lists the components in a product and helps answer "are we affected?" when a new flaw is published in a popular library. Contracts with vendors should state how fast they will deliver security fixes and how they will notify customers.

### Communicating with system owners

Patch programs succeed when owners understand their part. Publish the schedule of maintenance windows, explain why targets differ by severity, and give each owner a simple view of their overdue items. Escalate items that stay overdue to the owner's manager on a fixed rule, not case by case, so that pressure is fair and predictable.

## How it works in practice

### The university's program

```text
Inventory: agent + cloud API discovery; every server and cloud database gets an
  owner (research group lead for research systems)
Maintenance groups: desktops | Linux servers | Windows servers | network and VPN |
  cloud PaaS (provider patched) | lab instruments (cannot patch)
Targets: actively exploited + internet-facing: 72 h | critical: 14 days |
  high: 30 days | others: next cycle
Rings: IT staff pilot (day 1) -> 10% (day 3) -> all (day 7) for desktops;
  test then production for servers
Emergency: CISO + change manager decide; abbreviated test; emergency change record
Lab instruments: separate VLAN, access only from instrument PCs, monitoring,
  replacement budget requested; risk exceptions expire in 12 months
Verification: weekly authenticated rescans; dashboard by owner
```

### The VPN question, answered next time

When the next actively exploited VPN flaw appears, the inventory lists all affected appliances in minutes, the emergency process applies the fix within 48 hours, and a rescan confirms closure. The CIO gets a single answer: all affected systems fixed, verified, at a stated time.

## Common pitfalls

- **Patching only what is easy.** Desktops get patched; servers, network devices and appliances fall behind.
- **No inventory.** Unknown assets stay unpatched forever.
- **Prioritizing by score alone.** Known exploitation and exposure matter more.
- **Skipping verification.** Failed installs leave systems vulnerable while reports say "done".
- **Treating unpatchable systems as someone else's problem.** Isolate, monitor and plan replacement.
- **Bypassing change control for emergencies.** Use a fast, defined emergency path instead.

## Exam focus

- Describe the steps of vulnerability and patch management.
- Prioritize vulnerabilities by risk, including known exploitation and exposure.
- Explain testing, staged deployment and verification.
- Choose compensating actions when patching is not possible.
- Identify useful metrics for the program.

## Summary

- Vulnerability management finds and treats weaknesses; patch management deploys fixes.
- An accurate asset inventory with owners comes first.
- Prioritize by severity, active exploitation, exposure and asset value.
- Test in proportion to risk, deploy in rings and verify by rescanning.
- Unpatchable systems need isolation, monitoring, replacement plans or formal risk acceptance.
- Measure coverage and time to remediate, not just the number of patches.
