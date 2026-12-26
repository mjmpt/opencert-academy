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

:::brief Scenario
Monday's scan shows 9,400 open findings, of which 612 are rated Critical or High. The patch team can do about 80 changes a week. The CISO asks which 80. Sorting by CVSS gives a list that begins with a local privilege escalation on a lab server. Meanwhile a vulnerability in the VPN gateway rated 8.8 is on a government list of flaws exploited in the wild. Prioritization means deciding what to fix first using more than a single score, and being able to explain the order to people who own the systems.
:::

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

### Worked example: turn a ranked list into a change decision

A vulnerability manager receives three findings before a weekly change board. The first is a KEV-listed VPN weakness on a gateway used by remote staff. The second is a high CVSS issue on a development server with no route from user or internet networks. The third is a medium-rated web flaw on the public payment portal. The board needs an order and a defensible explanation, not a single number copied from a scanner.

The manager first checks that each product and version match the affected asset. Stale inventory can make an accurate advisory irrelevant to a particular host. The VPN owner confirms the gateway version, and the team checks the vendor's remediation guidance. Because the finding is known exploited and the gateway is exposed, the manager asks for the earliest safe change window. The owner checks redundancy, backup configuration, and a rollback plan. If an immediate patch is not possible, the team documents a temporary reduction in exposure and a firm reassessment date.

For the development server, the manager verifies that isolation is real. The host still needs patching, but its present reachability and business role support a later slot. The exception must be narrow, owned, and time limited if the patch is deferred. For the payment portal, the team confirms that the vulnerable component is in the request path and that the proposed update has passed staging checks. It is scheduled after the gateway, while the application owner prepares monitoring and rollback steps.

The record captures CVSS severity, EPSS context, KEV status, asset exposure, data and service importance, known safeguards, owner, due date, and decision rationale. These fields help explain why two findings with similar scores receive different dates. They also make reassessment possible when exposure changes or a new advisory appears. The manager reviews the order at the next cycle, because risk is a current decision rather than a permanent property of a ticket.

:::predict The team has two open findings: a lower-scored flaw on an internet-facing VPN listed in the KEV catalog, and a higher-scored local issue on an isolated lab host. Which should receive the earlier change slot?
Prioritize the VPN flaw because confirmed exploitation, internet exposure, and access to the business network raise its practical risk. Check EPSS and CVSS for additional context, then verify the affected product and available fix. The lab issue still needs an owner and review date, but its higher base score does not override the VPN's immediate exposure and exploitation evidence.
:::

```oca-lab
{
  "id": "cysa-23-priority-branch-v1",
  "type": "branch",
  "title": "Choose the first vulnerability change",
  "start": "gateway",
  "nodes": {
    "gateway": {
      "prompt": "The VPN gateway is internet-facing and its confirmed flaw appears in KEV. The patch passed staging. Which change request gets the first slot?",
      "choices": [
        {
          "label": "Patch the isolated lab host because its CVSS is higher",
          "verdict": "avoid",
          "outcome": "The exposed gateway remains the more urgent business risk.",
          "explain": "A base score alone omits exploitation status and reachable service context."
        },
        {
          "label": "Schedule the VPN patch in the earliest safe window",
          "verdict": "best",
          "outcome": "The actively exploited exposed gateway is addressed first.",
          "explain": "KEV status, external exposure, and validated remediation support urgent scheduling.",
          "next": "followup"
        }
      ]
    },
    "followup": {
      "prompt": "The gateway cannot be patched until a short maintenance window tomorrow. What should the owner record today?",
      "choices": [
        {
          "label": "Close the finding because a maintenance window is booked",
          "verdict": "avoid",
          "outcome": "The vulnerable condition is still present and untracked.",
          "explain": "A future change appointment is not evidence that remediation completed."
        },
        {
          "label": "Record a bounded temporary exposure reduction and the patch deadline",
          "verdict": "best",
          "outcome": "The risk has an owner, interim action, and dated follow-up.",
          "explain": "A temporary measure does not replace the scheduled validated fix."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Sorting by CVSS only.** It sends effort to unreachable flaws while exploited ones wait.
- **Ignoring asset data.** Without a good inventory and criticality, prioritization is guesswork. Fix the CMDB too.
- **Treating EPSS as a certainty.** It is a probability, not a verdict. A low value still carries some chance.
- **Letting compensating controls become permanent.** A temporary WAF rule needs an expiry and a plan to patch.
- **Skipping the owner conversation.** A ranking nobody accepts achieves nothing. Agree service levels in advance.
- **Never re-ranking.** Priorities shift when exploitation starts.
:::

:::exam-lens Exam focus
- Rank a set of vulnerabilities using severity, exploitation, exposure and asset value.
- Explain what EPSS and KEV add to CVSS and when each dominates a decision.
- Choose a remediation timeline and justify it.
- Recognize when compensating controls are an acceptable interim step.
- Identify the missing data that prevents good prioritization, such as an inventory.
:::

## Summary

- Risk equals threat, vulnerability and impact in context; CVSS captures only part of that.
- KEV signals active exploitation, EPSS estimates likelihood, exposure and criticality set the stakes.
- Convert the logic into rules and queries so ranking is consistent and repeatable.
- Tie priorities to agreed remediation deadlines and re-rank as threat news changes.
- Explain every ranking to the owners in business terms.
