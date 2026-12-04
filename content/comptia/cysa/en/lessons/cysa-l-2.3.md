---
id: cysa-l-2.3
exam: cysa
exam_version: "V4 (CS0-004), launched 2026-06-23"
objective_ids: [cysa-2.3]
lang: en
title: "Prioritizing and mitigating vulnerabilities"
summary: "Using CVSS, EPSS, the CISA KEV catalog and business context to decide what to fix first, and common fixes for web and system flaws."
origin: ai-draft
sources:
  - url: https://www.first.org/cvss/
    title: "Common Vulnerability Scoring System (FIRST)"
    checked: 2026-11-23
    expect: ["common vulnerability scoring system"]
  - url: https://www.first.org/epss/
    title: "Exploit Prediction Scoring System (FIRST)"
    checked: 2026-11-23
    expect: ["exploit prediction scoring system"]
  - url: https://www.cisa.gov/known-exploited-vulnerabilities-catalog
    title: "Known Exploited Vulnerabilities Catalog (CISA)"
    checked: 2026-11-23
    expect: ["known exploited vulnerabilities"]
  - url: https://owasp.org/www-project-top-ten/
    title: "OWASP Top 10 (OWASP)"
    checked: 2026-11-23
    expect: ["web application security risks"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

Monday's scan shows 9,400 open findings, of which 612 are rated Critical or High. The patch team can do about 80 changes a week. The CISO asks which 80. Sorting by CVSS gives a list that begins with a local privilege escalation on a lab server. Meanwhile a vulnerability in the VPN gateway rated 8.8 is on a government list of flaws exploited in the wild. Prioritization means deciding what to fix first using more than a single score, and being able to explain the order to people who own the systems.

## What you need to know

### Why severity is not risk

CVSS Base measures how bad a flaw can be in a standard worst-case frame. Risk adds three things the score ignores: how likely exploitation is, how exposed the asset is and how much the asset matters. NIST SP 800-40 Rev. 4 frames patching as risk-based management of maintenance. Treat the base score as the starting point, not the verdict.

### Inputs to a priority decision

| Input | Question | Source |
| --- | --- | --- |
| Severity | How damaging is the flaw? | CVSS base, vendor rating |
| Exploit likelihood | Will someone exploit it soon? | EPSS, exploit availability |
| Known exploitation | Is it exploited now? | CISA KEV catalog, vendor and ISAC alerts |
| Exposure | Can an attacker reach it? | Network position, internet-facing, segmentation |
| Asset criticality | What does the asset do or hold? | CMDB, business impact analysis |
| Compensating controls | Is something already blocking exploitation? | WAF rule, segmentation, EDR |
| Remediation effort and risk | What would the fix cost or break? | Change management |
| Regulatory deadlines | Does a rule demand a date? | Compliance requirements |

### EPSS and KEV

- The **Exploit Prediction Scoring System (EPSS)**, run by FIRST, estimates the probability that a CVE will be exploited in the wild in the next 30 days, as a value from 0 to 1. A CVE with a 0.92 EPSS and a Medium CVSS may deserve attention before a 9.8 with 0.001.
- The **Known Exploited Vulnerabilities (KEV)** catalog is CISA's list of vulnerabilities with evidence of active exploitation. US federal civilian agencies must remediate listed items by a due date, and many private organizations use it as a strong signal. If it is on KEV and you have it, treat it as urgent.
- Exploit code in public repositories or in exploitation frameworks raises the likelihood even before KEV lists it.

### Environmental context

- **Exposure.** Internet-facing beats internal. A flaw reachable only from a management VLAN with MFA is lower.
- **Asset criticality.** Domain controllers, identity providers, payment systems and backup servers rank above lab machines.
- **Data sensitivity.** A medium flaw on a database of health records outranks a high one on a kiosk.
- **Attack path.** A low flaw on a jump host that connects to everything can be a stepping stone.
- **Compensating controls.** A WAF rule blocking the exploit pattern or an isolated network lowers urgency but does not remove the flaw.

### Service level targets

Organizations set target times to remediate based on priority, such as 48 hours for exploited internet-facing criticals, 14 days for other criticals, 30 days for highs and 90 days for mediums. Keep them realistic, approved by management and measured.

## How it works in practice

You build a repeatable ranking for the 612 findings.

**1. Enrich each CVE.** Join the findings with CVSS, EPSS and KEV data and with asset tags.

```text
CVE             CVSS  EPSS   KEV  Asset                Exposure   Criticality
CVE-2023-4966   9.4   0.97   yes  vpn-gw-01            Internet   High
CVE-2024-3400   10.0  0.96   yes  fw-edge-02           Internet   High
CVE-2022-31705  8.2   0.01   no   lab-esx-03           Internal   Low
CVE-2021-44228  10.0  0.97   yes  inventory-api-02     Internal   Medium
CVE-2023-12345  5.9   0.62   no   shop-web-03          Internet   High
```

(The identifiers illustrate the pattern; always read the live data.)

**2. Apply rules.** A simple scheme:

```text
P1: KEV = yes AND exposure = Internet           -> 48 hours
P2: KEV = yes OR (EPSS >= 0.5 AND criticality >= Medium) -> 7 days
P3: CVSS >= 7.0 AND (Internet OR criticality = High)     -> 14 days
P4: CVSS >= 7.0 other                                    -> 30 days
P5: everything else                                      -> next cycle or 90 days
```

**3. Run it as a query.** Example in a SIEM or data tool:

```text
| inputlookup findings.csv
| lookup kev.csv cve OUTPUT kev
| lookup epss.csv cve OUTPUT epss
| eval priority=case(kev="yes" AND exposure="Internet","P1",
                     kev="yes" OR (epss>=0.5 AND crit!="Low"),"P2",
                     cvss>=7 AND (exposure="Internet" OR crit="High"),"P3",
                     cvss>=7,"P4", true(),"P5")
| stats count by priority
```

Result: P1 3 findings, P2 21, P3 70, P4 140, P5 the rest. You now have 24 items that must move this week and a defensible reason for each.

**4. Communicate.** For each P1, send the system owner the asset, CVE, why it is urgent (KEV and internet exposure), the fix and the deadline. Add what you will do if they cannot patch in time (virtual patch, isolation).

**5. Re-rank as news arrives.** A new KEV entry or exploit release moves items up. Re-run the ranking at least weekly.

### Worked comparison

| Finding | CVSS | Pure CVSS rank | Risk rank | Why |
| --- | --- | --- | --- | --- |
| Local escalation, lab server | 9.8 | 1 | Last | No exposure, no data, no exploitation |
| VPN flaw, KEV listed | 8.8 | 3 | First | Exploited now, internet-facing, access to network |
| Web flaw, public exploit, payment site | 6.5 | 8 | Second | Likely, exposed, high-value data |

## Common pitfalls

- **Sorting by CVSS only.** It sends effort to unreachable flaws while exploited ones wait.
- **Ignoring asset data.** Without a good inventory and criticality, prioritization is guesswork. Fix the CMDB too.
- **Treating EPSS as a certainty.** It is a probability, not a verdict. A low value still carries some chance.
- **Letting compensating controls become permanent.** A temporary WAF rule needs an expiry and a plan to patch.
- **Skipping the owner conversation.** A ranking nobody accepts achieves nothing. Agree service levels in advance.
- **Never re-ranking.** Priorities shift when exploitation starts.

## Exam focus

- Rank a set of vulnerabilities using severity, exploitation, exposure and asset value.
- Explain what EPSS and KEV add to CVSS and when each dominates a decision.
- Choose a remediation timeline and justify it.
- Recognize when compensating controls are an acceptable interim step.
- Identify the missing data that prevents good prioritization, such as an inventory.

## Summary

- Risk equals threat, vulnerability and impact in context; CVSS captures only part of that.
- KEV signals active exploitation, EPSS estimates likelihood, exposure and criticality set the stakes.
- Convert the logic into rules and queries so ranking is consistent and repeatable.
- Tie priorities to agreed remediation deadlines and re-rank as threat news changes.
- Explain every ranking to the owners in business terms.
