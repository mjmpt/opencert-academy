---
id: sp8-l-2.1
exam: secplus-v8
exam_version: "V8, launched 2026-11-17, retirement estimated 3 years after launch"
objective_ids: [sp8-2.1]
lang: en
title: "\"Threats and vulnerabilities: threat intelligence, likelihood and impact, CVE and CVSS\""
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

## Scenario

A logistics firm's weekly scan reports 1,400 vulnerabilities across 600 servers and network devices. The infrastructure team can safely patch about 100 a week inside its change windows. On Tuesday a threat feed from the firm's industry sharing group says a ransomware crew is actively exploiting a flaw in a popular VPN appliance. Three of the firm's internet-facing gateways run the affected version. The scanner rates that flaw 8.1, while a database flaw on an internal server scores 9.8. The security lead must decide what goes first and explain the choice to the operations manager, who wants to fix "the highest numbers" first.

## What you need to know

### Threats, vulnerabilities and risk

- A **threat** is anything that can exploit a weakness and cause harm: an attacker, a piece of malware, an insider, a flood or a power failure.
- A **vulnerability** is the weakness itself: a software flaw, a misconfiguration, a missing patch, a weak process.
- **Risk** combines the two. NIST SP 800-30 describes risk as a function of the **likelihood** that a threat exploits a vulnerability and the **impact** if it does. A severe flaw on a system no attacker can reach has a lower likelihood. A modest flaw on a gateway that criminals are scanning for right now has a high likelihood.

### Threat intelligence

Threat intelligence is information about threats that helps you decide what to do. It comes in different forms:

- **Indicators of compromise (IOCs)**: malicious IP addresses, domains, URLs and file hashes. They are precise but age quickly, because attackers change infrastructure.
- **Tactics, techniques and procedures (TTPs)**: how a group operates, such as "gains access through VPN flaws, then uses remote management tools". TTPs change slowly and are more useful for defense planning.
- **Reports and advisories**: written analysis from vendors, governments and researchers.

Sources:

| Source | Examples | Strength | Limit |
|---|---|---|---|
| Open source (OSINT) | Public advisories, researcher blogs, vendor bulletins | Free, broad | Volume, uneven quality |
| Commercial | Paid threat feeds and analyst reports | Curated, context | Cost |
| Government | CISA advisories and the KEV catalog | Authoritative, focused on real exploitation | May lag private sources |
| Sharing communities | Industry ISACs, peer groups | Sector-specific | Needs trust and participation |
| Internal | Your own logs, incidents, EDR telemetry | Most relevant to you | Only what you have already seen |

The **intelligence life cycle** runs from requirements (what do we need to know?) through collection, processing, analysis and dissemination to feedback. Without clear requirements, teams drown in feeds they never use.

### Naming vulnerabilities: CVE

The **Common Vulnerabilities and Exposures (CVE)** program gives each publicly known vulnerability a unique identifier, such as `CVE-2026-12345`. The ID lets a scanner, a vendor advisory, a threat feed and a patch ticket all refer to the same flaw without confusion. A CVE entry is a name and a short description. It is not a score.

### Scoring vulnerabilities: CVSS

The **Common Vulnerability Scoring System (CVSS)** is maintained by FIRST. It turns the characteristics of a flaw into a score from 0.0 to 10.0. The base metrics describe the flaw itself:

- **Attack vector**: network, adjacent, local or physical. Network is the most exposed.
- **Attack complexity**: are special conditions needed?
- **Privileges required** and **user interaction**: does the attacker need an account, or a user to click?
- **Impact** on confidentiality, integrity and availability.

CVSS maps scores to qualitative ratings: none, low, medium, high and critical. The base score is the same for every organization. Threat and environmental metrics let you adjust it for real exploitation and for how important the affected system is to you. Many teams use only the base score, which is the root of the operations manager's mistake.

### Known exploitation: the KEV catalog

CISA publishes the **Known Exploited Vulnerabilities (KEV)** catalog, a list of CVEs with reliable evidence of exploitation in the wild. U.S. federal agencies must fix KEV entries by set due dates. Any organization can use it as a strong priority signal. A flaw on the KEV list is no longer theoretical.

### Zero-day

A **zero-day** is a vulnerability that attackers exploit before the vendor has a fix, or before defenders know about it. There is no patch to apply, so the response is compensating controls: block the exposed service, add detection rules, isolate the system, and watch the vendor's advisory.

## How it works in practice

The security lead builds a priority list using four factors, not one.

```text
Finding           CVSS  KEV  Exposure          Asset value  Priority
----------------  ----  ---  ----------------  -----------  --------
VPN gateway flaw  8.1   Yes  Internet-facing   High         1 (patch tonight)
DB server flaw    9.8   No   Internal VLAN     High         2 (this week)
Web plugin flaw   7.5   Yes  Internet-facing   Medium       3 (this week)
Print server flaw 9.1   No   Internal, legacy  Low          4 (next cycle,
                                                              compensate now)
```

### Explaining the order

The VPN flaw goes first because three conditions line up: attackers are using it now (KEV and the sharing group), the gateways face the internet, and they are the front door to the network. The database flaw has a higher base score but sits on an internal network segment behind the gateways. If the gateways are breached first, the database flaw becomes reachable, which is one more reason to close the gateway flaw first.

### Using the data efficiently

The scanner exports findings with CVE IDs. The team downloads the KEV catalog in CSV or JSON and joins the two lists on the CVE field:

```text
scanner_findings.csv  (cve, host, cvss)
kev.csv               (cveID, dateAdded, dueDate)
join on cve = cveID   -> 37 findings are on KEV, across 52 hosts
```

Those 37 move to the top of the queue. The rest are sorted by exposure and asset value, then by score.

### Writing the risk statement

For the operations manager the lead writes one line per top item: "A known ransomware crew is exploiting this flaw. Our three VPN gateways are exposed. If exploited, the attacker gets a foothold on the internal network. Likelihood high, impact high. Fix: vendor patch in tonight's emergency change."

## Common pitfalls

- **Sorting by CVSS base score alone.** The base score ignores exploitation and your environment.
- **Treating a CVE ID as a severity.** It is only a name.
- **Collecting feeds without requirements.** Decide what questions intelligence must answer, or nobody reads it.
- **Trusting IOCs for too long.** IP addresses and domains change quickly. Expire old indicators.
- **Assuming no patch means no action.** For a zero-day, apply compensating controls and monitoring.

## Exam focus

- Distinguish threat, vulnerability and risk, and explain risk as likelihood and impact.
- Name threat intelligence sources and say which fits a situation.
- Explain what CVE provides and what CVSS measures.
- Prioritize remediation using exploitation status, exposure and asset value, not score alone.
- Recognize a zero-day and the response when no patch exists.

## Summary

- Threats exploit vulnerabilities. Risk depends on likelihood and impact.
- Intelligence comes from open, commercial, government, community and internal sources.
- CVE names a vulnerability. CVSS scores its severity from 0 to 10.
- The CISA KEV catalog lists vulnerabilities known to be exploited.
- Combine score, exploitation, exposure and asset value to set priorities.
- A zero-day has no patch yet, so compensating controls and detection carry the load.
