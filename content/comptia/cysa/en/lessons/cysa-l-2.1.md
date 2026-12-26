---
id: cysa-l-2.1
exam: cysa
exam_version: "V4 (CS0-004), launched 2026-06-23"
objective_ids: [cysa-2.1]
lang: en
title: "Choosing the right vulnerability scanning method"
summary: "Asset discovery, internal and external scans, credentialed and agent-based scans, passive and active methods, and special care for fragile systems."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/pubs/sp/800/115/final
    title: "SP 800-115, Technical Guide to Information Security Testing and Assessment (NIST)"
    checked: 2026-11-23
    expect: ["technical guide to information security testing"]
  - url: https://www.cisecurity.org/cis-benchmarks
    title: "CIS Benchmarks (Center for Internet Security)"
    checked: 2026-11-23
    expect: ["benchmarks"]
  - url: https://csrc.nist.gov/glossary/term/attack_surface
    title: "Attack surface (NIST CSRC glossary)"
    checked: 2026-11-23
    expect: ["attack surface"]
  - url: https://csrc.nist.gov/pubs/sp/800/40/r4/final
    title: "SP 800-40 Rev. 4, Enterprise Patch Management Planning (NIST)"
    checked: 2026-11-23
    expect: ["patch management"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A hospital's quarterly vulnerability scan reports 40 findings on the network of medical devices and 6,000 on the corporate network. Three weeks later an infusion pump vendor tells you that an unauthenticated scan crashed two pumps during a test. At the same time the auditors want proof that every server is scanned with credentials. You need a scanning approach that is thorough for servers, gentle for fragile devices and honest about what each method can and cannot see.
:::

## What you need to know

### What a vulnerability scan does

A vulnerability scanner discovers assets, identifies services and software versions, and compares what it finds against a database of known weaknesses and misconfigurations. NIST SP 800-115, the technical guide to information security testing and assessment, treats scanning as one of several review and testing techniques, next to document review, log review, penetration testing and others. Scanning finds known issues at scale. It does not prove that an issue is exploitable, and it does not find unknown flaws.

### Choosing the method: the main decisions

**Credentialed (authenticated) versus non-credentialed.**

- A non-credentialed scan sees the system as a stranger on the network: open ports, banners, exposed services. It shows the attacker's view and finds fewer issues, with more guessing.
- A credentialed scan logs in (SSH, WinRM, SMB, API token) and inspects installed packages, patch levels, registry settings and configuration files. It finds far more, with fewer false positives, because it reads facts instead of inferring from banners. It needs a scan account with the least privilege that still works, protected like any privileged credential.

**Agent-based versus agentless.**

- Agents run on the host and report to a console. They scan laptops that roam off the network, need no inbound credentials and produce continuous results. The cost is deploying and maintaining software.
- Agentless scanning uses the network and credentials from a scanner. It suits servers and network devices that cannot take agents, but it depends on network reach and schedules.

**Active versus passive.**

- Active scans send probes. They are accurate and can disturb fragile systems.
- Passive scanning listens to traffic (a mirror port, flow data) and builds an inventory and a list of weaknesses without touching the devices. It is the safer choice for industrial and medical equipment, and it only sees what talks.

**Internal versus external.** An external scan from the internet shows what an attacker can reach. An internal scan shows what a user or malware on the inside can reach. You need both.

**Network, host and application layers.** A network scan finds exposed services. A host scan checks patches and configuration. Web and API scanning (dynamic testing) finds application flaws such as injection and broken access control; software composition analysis and static analysis look at code and libraries before release. Container and infrastructure-as-code scanners find issues in images and templates.

### Benchmarks and compliance scanning

Configuration compliance scans check a system against a baseline, such as a CIS Benchmark, rather than a CVE list. The CIS Benchmarks are consensus-based configuration guides for operating systems, cloud services and applications. A host can have no missing patches and still fail the benchmark because SMBv1 is on.

### Discovery comes first

You cannot scan what you do not know about. Asset discovery builds the inventory: network sweeps, DHCP and DNS records, cloud APIs, and endpoint management data. NIST defines the attack surface as the set of points where an unauthorized user can try to enter or extract data, and the inventory is its map. Shadow IT, forgotten test servers and cloud resources outside the scan scope are the usual surprises.

## How it works in practice

For the hospital you build a scanning plan with different treatment for each zone.

| Zone | Method | Reason |
| --- | --- | --- |
| Corporate servers | Credentialed, agentless, weekly | Accurate, patch level visible |
| Laptops | Agent-based, continuous | They roam off the network |
| DMZ and internet-facing | External non-credentialed monthly plus internal credentialed | Attacker view and truth |
| Medical devices | Passive monitoring, vendor-agreed active scan in a maintenance window | Fragile, safety critical |
| Cloud accounts | API-based posture scan, daily | Config changes quickly |
| Web applications | Authenticated dynamic scan on staging, code scan in the pipeline | Catch flaws before release |

**Step 1: discover.** A ping sweep and ARP data find hosts. You compare the result with the configuration management database (CMDB).

```text
$ nmap -sn 10.20.0.0/22 -oG - | grep Up | wc -l
913
CMDB lists 847 assets in this range. 66 unknown hosts to investigate.
```

**Step 2: set the scan profile.** For servers, enable credentialed checks with a dedicated account.

```text
Scan policy: Servers-Credentialed
  Credentials: svc-vulnscan (SSH key, sudo for read-only commands; Windows local admin via LAPS vault)
  Port range: default + 1-65535 on DMZ only
  Max simultaneous hosts: 20
  Max checks per host: 4
  Safe checks only: ON
  Time window: Sat 01:00-05:00
```

**Step 3: prove the credentials worked.** A credentialed scan that fails to log in quietly turns into a non-credentialed one. Check the "authentication succeeded" plugin result per host.

```text
Auth result summary
  Authentication succeeded: 801 hosts
  Authentication failed:     38 hosts  -> fix: expired key, firewall block, UAC remote restrictions
  Not attempted:              8 hosts  -> not in scope
```

Without this check, a clean report on 38 hosts means nothing.

**Step 4: scan fragile devices differently.** Agree with the vendor on a safe profile. Use passive discovery on the medical VLAN and an active scan limited to host discovery and service identification, in a maintenance window, with clinical staff on call and a rollback plan for each device class.

**Step 5: record exceptions.** Devices that cannot be scanned go into a register with the reason, the compensating control (segmentation, no internet route) and a review date.

## Comparing the methods

| Method | Sees | Strength | Weakness |
| --- | --- | --- | --- |
| Non-credentialed | Open ports, banners | Attacker's view, no access needed | Misses local issues, guesses |
| Credentialed | Patches, configuration | Accurate, deep | Credentials to protect |
| Agent-based | Host from inside | Roaming and offline hosts | Deploy and maintain agents |
| Passive | Traffic | Safe for OT and medical | Misses silent systems |
| Active | Probes the target | Accurate, complete | Can disrupt fragile systems |
| Dynamic app scan | Running application | Real behavior | Needs a test instance, not full coverage |
| Static and composition scan | Code and libraries | Early in the pipeline | Findings may not be reachable |

:::predict A credentialed scan reports successful authentication on 801 servers, fails on 38, and does not list 66 hosts found during discovery. Can the team report complete vulnerability coverage?
No. The results show two coverage gaps. Investigate the 38 authentication failures because those hosts may have received only a limited network view. Reconcile the 66 discovered hosts with the asset inventory, ownership records, and approved exclusions. Add them to scope or document why they are outside it. Report the scan method and authentication status per asset group, not just a total finding count. For medical devices, use the approved passive or vendor-agreed method and state its visibility limits. Schedule a follow-up scan after access or scope is corrected, then compare the results with the original inventory so the completion claim is supported by evidence.
:::

:::warning Common pitfalls
- **Treating a failed authentication as a clean host.** Always verify that credentials worked.
- **Scanning production fragile systems like servers.** A scan can crash a device. Use vendor guidance, windows and safe profiles.
- **Leaving scan accounts with domain admin rights.** Use least privilege and store the credential in a vault.
- **Scanning only what you know about.** Discover first, and treat unknown hosts as findings.
- **Relying on one method.** An external scan will not see missing patches, and a credentialed scan will not show what the firewall exposes.
- **Scanning too rarely.** A quarterly scan leaves 90 days between looks, longer than many exploits take to appear.
:::

:::exam-lens Exam focus
- Choose credentialed or not, agent or agentless, active or passive for a described asset and risk.
- Explain why discovery and inventory precede scanning.
- Distinguish vulnerability scanning from configuration benchmarking and from penetration testing.
- Recognize special handling for OT, medical and other fragile systems.
- Identify scan scope, authentication and frequency problems from a scenario.
:::

## Summary

- Scanners compare discovered software and settings with known weaknesses; they do not prove exploitability.
- Credentialed scans are accurate and need protected least-privilege accounts; non-credentialed scans show the outside view.
- Agents help roaming devices; passive scanning protects fragile ones.
- Inventory and discovery come first, and every unscannable asset needs a documented compensating control.
- Combine external, internal, host, application and configuration scanning.
