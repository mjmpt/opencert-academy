---
id: cbr-l-2.1
exam: cbrops
exam_version: "v1.2 (200-201 CCNACBR)"
objective_ids: [cbr-2.1]
lang: en
title: "Attack surface and vulnerability"
summary: "The difference between an attack surface and a vulnerability, the digital, physical and human parts of the attack surface, how attack surface analysis works, and how reducing the surface lowers the number of vulnerabilities an attacker can reach."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/glossary/term/attack_surface
    title: "Attack surface (NIST CSRC glossary)"
    checked: 2026-11-25
    expect: ["attack surface"]
  - url: https://csrc.nist.gov/glossary/term/vulnerability
    title: "Vulnerability (NIST CSRC glossary)"
    checked: 2026-11-25
    expect: ["vulnerability"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A software company acquires a smaller competitor. On the day the deal closes, the security team gets a list of the competitor's assets: 40 public IP addresses, 12 domains, a dozen cloud accounts, a forgotten test website, a remote desktop gateway, 600 employees with email accounts, and an office building with a reception desk. The CISO wants two answers before the networks are connected: "How big is the attack surface we are inheriting?" and "Which vulnerabilities on it matter most?" The SOC analyst must keep the two ideas apart: the surface is where an attacker could try; the vulnerabilities are the weaknesses they could use.
:::

## What you need to know

### Definitions

- **Attack surface**: the set of points on the boundary of a system, a system element or an environment where an attacker can try to enter, cause an effect on, or extract data from it. It is about **exposure**: every reachable entry point.
- **Vulnerability**: a weakness in an information system, security procedures, internal controls or implementation that could be exploited by a threat source. It is about **weakness**: a flaw that makes an entry point usable.

An entry point with no vulnerability is still part of the attack surface; it is just not currently exploitable. A vulnerability on a system that no attacker can reach is real but not exposed. Risk is highest where the two meet: a reachable entry point with an exploitable weakness.

### Parts of the attack surface

| Part | Examples |
|---|---|
| Network / digital | Open ports, public IP addresses, VPN and remote desktop gateways, web applications, APIs, email servers, DNS records, cloud services, exposed storage |
| Software | Applications and libraries, browser plugins, third-party components, firmware |
| Physical | Building entrances, server rooms, unattended laptops, USB ports, printers |
| Human (social) | Employees who can be phished, help desk staff who reset passwords, contractors |
| Supply chain | Vendors with remote access, software updates, managed service providers |

The attack surface changes all the time: new cloud services, new employees, new software versions, forgotten test systems.

### Attack surface analysis and management

**Attack surface analysis** maps the entry points and evaluates them. **Attack surface management** does this continuously, often from an outsider's view: discover internet-facing assets, identify services and versions, find shadow IT and forgotten systems, and track changes. Typical steps:

1. **Discover** assets: IP ranges, domains, subdomains, certificates, cloud accounts.
2. **Enumerate** services: open ports, application versions, login pages.
3. **Assess** each entry point for vulnerabilities and misconfigurations.
4. **Prioritize** by exposure, vulnerability severity and asset value.
5. **Reduce** the surface and remediate the weaknesses.
6. **Monitor** for changes.

### Reducing the attack surface

Every entry point is a place where a new vulnerability might appear tomorrow. Reducing the surface lowers risk even before any vulnerability is known.

- Remove unused services, ports, accounts, software and test systems.
- Put management interfaces behind a VPN or zero trust access instead of the internet.
- Segment networks so internal entry points are not reachable from everywhere.
- Apply least privilege so each account exposes less.
- Harden configurations and disable unneeded features.
- Train staff to shrink the human surface.

### Vulnerability management versus surface reduction

| Activity | Question | Example |
|---|---|---|
| Attack surface reduction | Should this entry point exist at all? | Shut down the forgotten test website |
| Vulnerability management | Is this entry point exploitable, and how do we fix it? | Patch the VPN gateway's known flaw |

Both are needed. Patching without reducing the surface means patching more things forever; reducing the surface without patching leaves the necessary entry points weak.

### The attack surface from the attacker's side

Attackers map the surface before they look for vulnerabilities. They search certificate transparency logs for subdomains, scan public IP ranges for open ports, read job adverts that name the software a company uses, and collect employee names and email formats from public profiles. Defenders should run the same discovery against themselves, ideally from outside the network, because that is the view an attacker has. Anything that shows up in that view and has no owner is a priority to remove or claim.

## How it works in practice

The analyst runs external discovery against the acquired company and builds a surface inventory.

```text
Acquired company: external attack surface (M&A-SEC-02)

Entry point                         Exposure   Finding                         Action
rdgw.acme-old.example (RDP gateway) Internet   Supports old TLS, no MFA        Put behind company VPN, add MFA
test.acme-old.example (web)         Internet   Unmaintained CMS, 3 known CVEs  Decommission (no business owner)
vpn.acme-old.example                Internet   Patched, MFA on                 Keep, monitor; migrate in 90 days
12 cloud accounts                   Internet   2 storage buckets public        Make private, review contents
mail (600 mailboxes)                Internet   No DMARC enforcement            Set DMARC policy, phishing training
40 public IPs                       Internet   7 IPs with no known owner       Scan, identify, release unused
Reception / office                  Physical   Visitors not escorted           Badge policy, escort rule

Summary: 61 entry points discovered, 18 removed in first 30 days, 9 vulnerabilities remediated
```

### Reading the result

Removing the test website and seven orphaned IP addresses eliminated three known CVEs and an unknown number of future ones, without patching anything. Putting the RDP gateway behind the VPN removed it from the internet surface entirely, so its old TLS settings matter less while it is being replaced. The vulnerabilities that remain are on entry points the business actually needs, which makes vulnerability management smaller and more focused.

### What the SOC monitors afterwards

The SOC adds the remaining entry points to its monitoring: VPN logons, email security events, cloud configuration changes. It also schedules monthly external discovery, so a new forgotten test site shows up in weeks rather than after a breach.

### Worked surface review: remove the abandoned entry point first

The unowned test site is reachable and has known flaws, while the supplier gateway is required, reachable, and patched. The test site is the stronger surface-reduction candidate because the business has no identified owner or need for its public entry point. Before shutting it down, confirm the DNS name, hosting account, dependencies, and whether any team still uses it. Record the owner search and service inventory evidence, then remove the public route or retire the service through change control. Verify that the name no longer resolves to the site and that monitoring no longer observes the exposed service. If a business owner is found, reassess its necessity and assign ownership rather than silently disrupting a dependency.

The supplier gateway remains a required entry point, so patch status alone does not complete the review. Confirm its deployed version against the vendor advisory, restrict administrative access, review authentication and connection logs, and verify that the supplier's access is limited to the approved service. Track the gateway under vulnerability management and surface monitoring. If a flaw or unexpected exposure appears, use a patch, compensating restriction, or planned replacement; do not treat it as removable without assessing the operational dependency.

Keep the two outcomes distinct in the register. One is a candidate for retirement because the entry point is unnecessary; the other is a necessary service whose exposure and vulnerabilities require ongoing control. Record the decision owner, evidence date, and next review. A discovery scan can find an address, but only inventory and service-owner confirmation can establish whether it should exist.

:::warning Common pitfalls
- **Using the terms interchangeably.** The attack surface is exposure; a vulnerability is a weakness.
- **Counting only technical entry points.** People, buildings and suppliers are part of the surface.
- **Inventory once.** The surface changes daily; discovery must be continuous.
- **Patching what should be removed.** Unused systems should be decommissioned, not maintained.
- **Ignoring shadow IT.** Assets nobody knows about are often the weakest.
:::

:::exam-lens Exam focus
- Distinguish the attack surface (reachable entry points) from a vulnerability (exploitable weakness).
- Identify digital, software, physical, human and supply chain parts of the attack surface.
- Describe attack surface analysis and ways to reduce the surface.
- Explain how surface reduction and vulnerability management work together.
:::

:::predict An unowned test site is reachable and has known flaws; a supplier gateway is reachable, required, and patched. Which is a surface-reduction candidate and what remains for the gateway?
Decommission or otherwise remove the unowned test site after confirming no dependency. The gateway remains exposed and needs ownership, monitoring, hardening, and ongoing vulnerability management.
:::

## Summary

- The attack surface is every point where an attacker could try to get in or get data out.
- A vulnerability is a weakness that makes such a point exploitable.
- The surface includes network, software, physical, human and supply chain elements.
- Reducing the surface removes entry points before weaknesses are even known.
- Continuous discovery keeps the surface inventory current.
