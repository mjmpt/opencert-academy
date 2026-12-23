---
id: sp8-l-2.1
exam: secplus-v8
exam_version: "V8, launched 2026-11-17, retirement estimated 3 years after launch"
objective_ids: [sp8-2.1]
lang: en
title: "Threats and vulnerabilities: threat intelligence, likelihood and impact, CVE and CVSS"
summary: "How threats are tracked and rated, how vulnerabilities are named and scored, and how to prioritize what to fix first."
origin: ai-draft
sources:
  - url: https://www.first.org/cvss/
    title: "Common Vulnerability Scoring System (FIRST)"
    checked: 2026-11-24
    expect: ["Common Vulnerability Scoring System"]
  - url: https://www.cisa.gov/known-exploited-vulnerabilities-catalog
    title: "Known Exploited Vulnerabilities Catalog (CISA)"
    checked: 2026-11-24
    expect: ["Known Exploited Vulnerabilities"]
  - url: https://csrc.nist.gov/pubs/sp/800/30/r1/final
    title: "SP 800-30 Rev. 1, Guide for Conducting Risk Assessments (NIST)"
    checked: 2026-11-24
    expect: ["risk assessment"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 1,400 findings, one emergency patching slot
A logistics firm's weekly vulnerability scan returns 1,400 findings across 600 servers and edge appliances. The infrastructure team can safely remediate roughly 100 items per week inside normal change windows. On Tuesday morning an industry sharing group warns that a ransomware crew is actively exploiting a flaw in a specific SSL VPN appliance. Three internet-facing gateways run the vulnerable version. The scanner scores that VPN flaw `8.1`, while a database flaw on an isolated internal VLAN scores `9.8`. The operations manager asks to patch the `9.8` first because "higher number means higher risk." The security lead must defend a different order.
:::

## Separating threats, vulnerabilities, and risk

Precise vocabulary keeps risk discussions grounded when change windows are tight:

- A **threat** is any event, actor, or condition capable of causing harm by exploiting a weakness: a ransomware operator, a malicious insider, a phishing campaign, or a regional power failure.
- A **vulnerability** is the weakness itself: an unpatched library, a permissive firewall rule, default credentials, or a missing approval step.
- **Risk** evaluates what happens when the two intersect. **NIST SP 800-30 Rev. 1** defines risk as a function of the **likelihood** that a threat exploits a vulnerability and the **impact** if exploitation succeeds.

A flaw scoring high on technical severity but buried behind three segmented firewalls with zero known exploits carries lower immediate likelihood than a moderate flaw exposed directly to the public internet and already weaponized by active threat groups.

## Threat intelligence sources and the life cycle

Threat intelligence converts raw external and internal observations into defensive decisions. Analysts divide it into three practical tiers:

- **Indicators of compromise (IOCs)**: concrete artifacts such as IP addresses, domain names, URLs, and file hashes. IOCs enable fast automated blocking, though they expire quickly because attackers rotate infrastructure.
- **Tactics, techniques, and procedures (TTPs)**: patterns describing how an adversary operates, such as gaining initial access through edge VPN flaws and pivoting with native remote administration tools. TTPs change slowly and guide durable detection engineering.
- **Strategic advisories and reports**: written context from vendors, CERTs, and sharing communities that informs executive priorities and investment.

| Source type | Concrete examples | Primary strength | Operational limit |
|---|---|---|---|
| Open source (OSINT) | Vendor bulletins, researcher blogs, public feeds | Broad coverage at zero license cost | High noise and uneven validation |
| Commercial | Paid threat feeds and curated analyst reports | Verified context and indicator enrichment | Budget and licensing cost |
| Government | CISA advisories and the KEV catalog | Authoritative focus on confirmed active threats | May lag private research briefly |
| Sharing communities | Industry ISACs and peer trust groups | Sector-specific attacks targeting similar stacks | Requires active participation and trust |
| Internal telemetry | SIEM logs, EDR detections, past incident tickets | Directly relevant to your environment | Limited to what has already touched you |

The **intelligence life cycle** prevents feed overload: define **requirements** first (what questions matter to defenders?), then execute **collection**, **processing**, **analysis**, **dissemination**, and **feedback**. Without clear requirements, teams ingest millions of indicators nobody acts on. For example, a regional logistics firm gains far more value from tracking ransomware groups attacking SSL VPN appliances and freight scheduling portals than from pulling every generic phishing domain registered globally. Processing normalizes formats (such as STIX/TAXII JSON feeds) and strips duplicates, while dissemination routes curated indicators directly to the firewall blocklist, SIEM correlation engine, and patch management team. Feedback closes the loop by recording which indicators generated real hits and which created noise.

## Operationalizing threat context in daily SOC triage

Raw indicators differ dramatically in durability and defensive value. A malicious IP address may be rented by an attacker for only forty-eight hours before switching to a new cloud host; blocking it indefinitely wastes firewall table entries and eventually blocks an innocent customer reassigned that address. By contrast, a documented adversary **TTP** (such as disabling Windows Defender via scheduled tasks or authenticating with stolen VPN session tokens) stays effective for months or years. Defenders who build detections around TTPs maintain coverage even when attackers rotate domains and file hashes every afternoon.

Equally important is matching **threat intelligence consumers** to the right level of detail. Security operations analysts need tactical IOCs and detection queries they can deploy immediately. Engineering architects need operational TTP breakdowns to prioritize MFA, segmentation, and logging investments. Executive leadership and the board need concise strategic briefs explaining which adversary groups target their sector, what business outage or extortion impact could follow, and which budget decisions reduce likelihood.

## CVE, CVSS, KEV, and zero-day flaws

Three standardized systems help scanners, vendors, and patch teams speak the same language:

- **Common Vulnerabilities and Exposures (CVE)**: assigns every publicly disclosed vulnerability a unique identifier such as `CVE-2026-12345`. A CVE ID is a **name and short description**, not a severity score.
- **Common Vulnerability Scoring System (CVSS)**: maintained by FIRST, CVSS scores a vulnerability from `0.0` to `10.0`. Its **base score** measures intrinsic properties: attack vector (network, adjacent, local, physical), attack complexity, privileges required, user interaction, and confidentiality/integrity/availability impact. Base scores map to qualitative bands (`None`, `Low`, `Medium`, `High`, `Critical`). Threat and environmental metrics adjust the base score for active exploitation and local asset criticality.
- **CISA Known Exploited Vulnerabilities (KEV) catalog**: lists CVEs backed by reliable evidence of real-world exploitation. Any CVE appearing on KEV moves from theoretical weakness to active operational hazard.

A **zero-day** vulnerability is one that attackers exploit before the vendor publishes a fix, or before defenders learn about it. Because no patch exists yet, teams rely immediately on **compensating controls**: disable or restrict the vulnerable feature, enforce upstream WAF or firewall filtering, isolate the host, increase logging and EDR alerting, and track the vendor advisory for emergency patching.

:::predict A scanner flags a Critical 9.8 flaw on an offline lab server and a High 8.1 flaw on an internet-facing VPN listed in CISA KEV. Which gets patched tonight?
Patch the **8.1 VPN flaw** first. Real-world exploitation (KEV) plus direct internet exposure drives immediate likelihood to high, and compromising the gateway exposes internal systems behind it. The offline 9.8 flaw lacks a reachable attack path today and can wait for a scheduled maintenance window.
:::

## Prioritizing the logistics firm's backlog

The security lead builds a four-factor triage matrix instead of sorting by base CVSS score alone:

```text
Finding             CVSS  KEV  Exposure         Asset value  Priority
------------------  ----  ---  ---------------  -----------  ------------------------
VPN gateway flaw    8.1   Yes  Internet-facing  High         1 (emergency patch now)
DB server flaw      9.8   No   Internal VLAN    High         2 (this week)
Web plugin flaw     7.5   Yes  Internet-facing  Medium       3 (this week)
Print server flaw   9.1   No   Internal legacy  Low          4 (next cycle + isolate)
```

To operationalize this weekly, the vulnerability team exports scanner results with CVE IDs and joins them against the downloaded KEV CSV feed:

```text
scanner_findings.csv  (cve, host, cvss)
kev.csv               (cveID, dateAdded, dueDate)
join on cve = cveID   -> 37 KEV-listed findings across 52 hosts
```

Those 37 KEV findings immediately jump to the front of the change queue. For the operations manager's ticket, the lead summarizes the rationale in one clear risk statement: "Active ransomware groups are exploiting this VPN flaw. Three public gateways run the vulnerable version. Compromise yields an internal foothold. Likelihood: high. Impact: high. Action: emergency vendor patch tonight."

:::warning Do not trust static base scores or stale IOCs
Sorting strictly by CVSS base score wastes scarce maintenance windows on unreachable flaws while exposed KEV vulnerabilities remain open. Likewise, IP addresses and domains inside IOC lists age rapidly; configure automatic expiration dates so old indicators do not trigger endless false positives or block legitimate cloud services.
:::

:::exam-lens What SY0-801 tests on sp8-2.1
Be ready to distinguish **threat**, **vulnerability**, and **risk** (`likelihood` and `impact`). Know that **CVE** identifies a flaw while **CVSS** scores it, and recognize when **threat intelligence** (such as CISA KEV), **exposure**, and **asset criticality** override a higher base CVSS score. Know the standard zero-day response when no patch is available.
:::
