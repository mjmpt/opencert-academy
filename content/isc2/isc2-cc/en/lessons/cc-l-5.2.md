---
id: cc-l-5.2
exam: isc2-cc
exam_version: "exam outline effective 2026-09-01"
objective_ids: [cc-5.2]
lang: en
title: "Security operations: hardening, patching, configuration and change management, and logging"
summary: "The daily work that keeps systems secure: hardening with secure baselines, patch management, configuration and change management, and collecting, protecting and reviewing logs, with a SIEM bringing them together."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/glossary/term/configuration_management
    title: "Configuration management (NIST CSRC glossary)"
    checked: 2026-12-23
    expect: ["configuration management"]
  - url: https://csrc.nist.gov/glossary/term/patch_management
    title: "Patch management (NIST CSRC glossary)"
    checked: 2026-12-23
    expect: ["patch management"]
  - url: https://csrc.nist.gov/glossary/term/log_management
    title: "Log management (NIST CSRC glossary)"
    checked: 2026-12-23
    expect: ["log management"]
  - url: https://csrc.nist.gov/pubs/sp/800/40/r4/final
    title: "SP 800-40 Rev. 4, Guide to Enterprise Patch Management Planning (NIST)"
    checked: 2026-12-23
    expect: ["enterprise patch management"]
  - url: https://csrc.nist.gov/glossary/term/security_information_and_event_management
    title: "Security information and event management (NIST CSRC glossary)"
    checked: 2026-12-23
    expect: ["security information and event management"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Unapproved firewall edit triggers an outage during peak hours
A logistics company is hit by ransomware through a VPN appliance that had a known critical flaw. The patch had been available for seven weeks. During the investigation, the team finds that nobody knew which firmware the appliance ran, a colleague had changed its admin settings without a ticket, and the appliance's logs rotated after 24 hours, so the first days of the attack were lost. The new operations security lead is asked to fix the basics so the next attack is either stopped or visible.
:::

## Coordinate hardening, patching, change management, and logging

### Hardening

**Hardening** reduces a system's **attack surface**, the set of ways an attacker could get in. Typical steps:

- Remove or disable **unneeded services, ports, software and accounts**.
- **Change default passwords** and settings.
- Apply **secure configuration settings**, such as disabling old protocols (SMBv1, TLS 1.0) and enabling host firewalls.
- Limit administrative access and use separate admin accounts.
- Enable logging and time synchronization.

Organizations define **secure baselines**: documented minimum configurations for each system type. Industry benchmarks and vendor security guides help build them. New systems are built from the baseline, often using templates or images.

### Patch management

**Patch management** is the process of identifying, acquiring, testing, installing and verifying patches (updates that fix flaws or add features). A typical process:

1. **Inventory**: know every system and its software versions.
2. **Monitor** vendor advisories and vulnerability feeds.
3. **Assess and prioritize** by severity, exposure (internet-facing first) and known exploitation.
4. **Test** in a non-production environment where possible.
5. **Deploy** in a planned window, in stages.
6. **Verify** that the patch is installed, often with a vulnerability scan.
7. **Document** and handle exceptions.

Critical patches for internet-facing systems, especially those under active exploitation, may need an **emergency change** within days or hours. When a patch cannot be applied, use **compensating controls**, such as restricting access, while planning a fix.

### Configuration management

**Configuration management** keeps systems in a known, approved state over their life. It includes:

- A **configuration baseline** for each system.
- A **configuration management database (CMDB)** or inventory recording hardware, software, versions and owners.
- **Drift detection**: tools compare actual settings to the baseline and flag differences.

### Change management

**Change management** controls how changes to systems are requested, assessed, approved, implemented and reviewed, so changes do not cause outages or security gaps. Typical steps:

1. **Request** with a description, reason and plan.
2. **Impact and risk assessment**, including security impact.
3. **Approval** by the right authority, often a **change advisory board (CAB)** for significant changes.
4. **Testing** and a **rollback plan**.
5. **Implementation** in a scheduled window.
6. **Review and documentation**, updating the baseline.

Types: **standard** (pre-approved, low-risk, routine), **normal** (needs assessment and approval) and **emergency** (urgent fixes with fast approval, documented afterwards). Unauthorized changes are themselves security events.

### Logging and monitoring

**Logs** record events: logins, failures, privilege changes, configuration changes, network connections, application errors. **Log management** covers generating, transmitting, storing, analyzing and disposing of logs. Good practice:

- Log the events that matter (authentication, admin actions, security tool alerts).
- **Synchronize time** across systems (NTP) so events can be correlated.
- **Centralize** logs off the source system, so an attacker cannot erase them easily.
- **Protect integrity** with access control and write-once storage where needed.
- **Retain** logs long enough for investigations and legal duties.
- **Review** them, automatically and by people.

A **SIEM (security information and event management)** system collects logs from many sources, normalizes them, correlates events, raises alerts and supports investigations. Many SIEMs add **SOAR** features to automate response steps.

### Other daily operations

- **Vulnerability scanning** on a schedule (covered in security testing).
- **Endpoint protection** management.
- **Backup** checks and restore tests.
- **Account reviews** and removal of stale accounts.

### Monitoring the monitors

Security tools can fail silently. An agent stops sending logs, a scanner loses its credentials, a SIEM rule breaks after an update. Good operations teams watch the health of their own tools: alerts when a log source goes quiet for more than an hour, a weekly report of scanner coverage, and a check that every new server appears in the SIEM. Attackers often try to disable logging early, so a log source that suddenly goes quiet can itself be a sign of an incident.

## Preserve baselines and centralized audit trails

The operations lead's program:

```text
Inventory: CMDB of all servers, network devices, appliances, firmware versions
Hardening: baseline per type (Windows server, Linux, network appliance)
  - Defaults changed, unused services off, admin access from jump host only
  - Drift check weekly; alerts to the owner
Patching SLAs
  - These deadlines are this organization’s risk-based targets, not universal NIST deadlines
  - Critical + internet-facing or actively exploited: 72 hours (emergency change)
  - Critical internal: 14 days; High: 30 days; others: next monthly cycle
  - Verification scan after each cycle; exceptions need compensating control
Change management
  - All config changes through tickets; CAB weekly; standard changes pre-approved
  - Unauthorized change detected by drift tool = security incident
Logging
  - All appliances, servers and identity systems send logs to the SIEM
  - NTP on every device; 13 months retention; admins cannot delete logs
  - SIEM alerts: VPN logins from new countries, admin changes outside windows
```

### What would have changed

With the inventory, the vulnerable VPN appliance would have been listed with its firmware version. The advisory would have matched it, and as an internet-facing device with a known exploit it would have been patched within 72 hours. Its admin change would have needed a ticket, and the drift tool would have flagged the unauthorized edit. Its logs would have been in the SIEM for over a year, not 24 hours.

### First results

After two months, the time to patch critical internet-facing flaws drops from 49 days to 3. The drift tool finds 12 servers with old TLS settings, which are fixed through standard changes.

Build a repeatable operational rhythm that links vulnerability discovery, patch testing, baseline drift checks, and change tickets. Before rolling out a risky update, verify that the rollback steps work and confirm how monitoring will detect unexpected errors immediately after deployment. Forward authentication, firewall, and configuration change logs to a tamper-resistant central platform with synchronized timestamps so investigators can reconstruct events reliably across hosts. Routine discipline in hardening, patching, and logging prevents many incidents outright and dramatically shortens investigation time when an unexpected failure occurs during production hours.

For the VPN appliance, the security lead verifies the actual model and firmware against the vendor advisory before scheduling work; an inventory entry alone can be stale. The change ticket records the affected service, approved maintenance window, tested backup, recovery steps, business owner, and approver. The technician first applies the update to a representative non-production unit when available, then stages the production change and checks VPN availability, administrator access, and authentication logs. After deployment, confirm the reported firmware version, run the organization’s vulnerability check again, and compare the appliance’s configuration with its approved baseline. Confirm that its log source is still sending events with synchronized timestamps and that expected test events reach the SIEM. Keep the vendor release note, ticket, verification output, and any exception together. NIST SP 800-40 Rev. 4 describes enterprise patch management as identifying, prioritizing, acquiring, installing, and verifying patches; it does not prescribe one deadline for every organization. The 72-hour, 14-day, and 30-day values above are this company’s chosen targets and should be adjusted through documented risk decisions and applicable obligations.

:::predict Why should security logs be forwarded to a centralized system instead of stored only on the local server?
Centralized logging supports correlation across systems and protects logs from local deletion or tampering if a server is compromised.
:::

:::warning Avoid emergency changes without rollback plans or records
- **No complete inventory**, so some systems are never patched.
- **Patching without verifying** installation.
- **Emergency changes with no record afterwards.**
- **Logs kept only on the device**, where attackers can delete them.
- **Collecting logs nobody reviews.**
:::

:::exam-lens Identify what strong change management prevents
- Describe hardening and secure baselines.
- Describe the patch management process and prioritization.
- Explain configuration management and drift detection.
- Describe change management steps and change types.
- Explain log management good practice and the role of a SIEM.

Key takeaways:

- Hardening shrinks the attack surface using secure baselines.
- Patch management needs inventory, prioritization, testing, deployment and verification.
- Configuration management keeps systems at an approved baseline.
- Change management assesses, approves and records changes.
- Central, time-synced, protected logs feed a SIEM for detection and investigation.
:::
