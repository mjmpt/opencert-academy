---
id: crisc-l-2A3
exam: crisc
exam_version: "exam content outline effective 2025-11-03"
lang: en
objective_ids: [crisc-2A3]
title: "Vulnerability management from scan to decision"
summary: "Explains how to find, validate, prioritize, and remediate vulnerabilities, and how CVSS, asset criticality, and known exploitation data fit into a repeatable management process."
sources:
  - url: https://www.isaca.org/credentialing/crisc/crisc-exam-content-outline
    title: "CRISC Exam Content Outline"
    checked: 2027-01-01
    expect:
      - "vulnerability management"
      - "identify threats and vulnerabilities to the organization's people, processes, and technologies"
  - url: https://csrc.nist.gov/pubs/sp/800/40/r4/final
    title: "NIST SP 800-40 Rev. 4, Enterprise Patch Management"
    checked: 2027-01-01
    expect:
      - "enterprise patch management is the process of identifying, prioritizing, acquiring, installing, and verifying the installation of patches, updates, and upgrades throughout an organization"
      - "patching as a critical component of preventive maintenance for computing technologies"
  - url: https://www.first.org/cvss/
    title: "FIRST Common Vulnerability Scoring System (CVSS)"
    checked: 2027-01-01
    expect:
      - "common vulnerability scoring system"
      - "produce a numerical score reflecting its severity"
      - "translated into a qualitative representation (such as low, medium, high, and critical)"
  - url: https://csrc.nist.gov/glossary/term/vulnerability
    title: "NIST Glossary: vulnerability"
    checked: 2027-01-01
    expect:
      - "weakness in an information system, system security procedures, internal controls, or implementation that could be exploited or triggered by a threat source"
  - url: https://www.cisa.gov/known-exploited-vulnerabilities-catalog
    title: "CISA Known Exploited Vulnerabilities Catalog"
    checked: 2027-01-01
    expect:
      - "known exploited vulnerabilities catalog"
review:
  expert: { by: "Hermes technical review AI", date: "2027-01-01" }
  second: { by: "Hermes editorial review AI", date: "2027-01-01" }
status: published
origin: ai-draft
---

:::brief Brightline Retail's patch backlog

Brightline Retail operates 420 stores and a distribution center. Its monthly scan produces 14,000 open findings. The security team has three analysts, and the next maintenance window is in nine days. The CIO asks the vulnerability manager for a short list to fix in the window and a reason for every item left out. The current report is sorted by scanner severity, and the top 50 entries are all on servers that nobody has identified as business critical. One finding on the payment switch has a lower score but appears on an exploitation watch list.

:::

## A vulnerability is a weakness, not a risk

NIST defines a vulnerability as a weakness in an information system, system security procedures, internal controls, or implementation that could be exploited or triggered by a threat source. The definition covers more than unpatched software. A missing approval step, a shared administrator password, and an undocumented network path are vulnerabilities too.

A threat is an actor or condition that could exploit the weakness. Risk combines the threat, the weakness, the likelihood of exploitation, and the business impact. "We have 380 critical findings" describes weaknesses; "our payment switch could be taken offline during the holiday peak" describes a risk.

Vulnerability management is the program that finds, validates, prioritizes, and follows through on those weaknesses. It includes scanning and patching, but it also includes asset inventory, ownership, exceptions, and reporting.

## The cycle from discovery to verification

A repeatable cycle has seven steps.

1. Know the assets. You cannot protect or patch a system you cannot name, locate, and assign to an owner.
2. Discover weaknesses. Combine authenticated scans, configuration reviews, application testing, vendor advisories, and reported findings.
3. Validate. Confirm the finding is real, reachable, and applicable to the installed version. Remove false positives before they consume remediation time.
4. Prioritize. Use severity, exploitation evidence, asset criticality, and exposure.
5. Remediate or mitigate. Patch, reconfigure, remove the service, segment the network, or apply a compensating control.
6. Verify. Rescan or inspect the system to confirm the fix, and update the record.
7. Report. Show trends, overdue items, exceptions, and repeat findings.

Patch management is part of this cycle. NIST SP 800-40 describes it as the process of identifying, prioritizing, acquiring, installing, and verifying patches, updates, and upgrades across the organization, and calls patching a critical component of preventive maintenance. The word verifying is easy to skip: a change ticket is not evidence that the vulnerable service stopped answering on the old version.

## Reading CVSS without worshiping the number

The Common Vulnerability Scoring System provides a way to capture the principal characteristics of a vulnerability and produce a numerical score reflecting its severity. That score can be translated into a qualitative representation such as low, medium, high, or critical. CVSS is useful because it gives different teams a common way to describe the technical severity of a weakness.

It is not a business priority score. A base score describes the weakness and its exploitability in general terms. It does not know whether the system faces the internet, holds regulated data, supports a revenue process, or already has a compensating control. Two organizations can hold the same CVSS 8.1 finding and reach different decisions.

Use CVSS as one input. Pair it with exploitation evidence, asset criticality, and exposure. Then write the reason for the priority in plain language so the owner can challenge it.

## A worked prioritization for one maintenance window

Brightline's vulnerability manager pulls four findings into a comparison table.

| Finding | CVSS | Known exploited | Asset | Exposure | Window decision |
|---|---|---|---|---|---|
| VPN appliance | 9.8 | Yes | Remote access gateway | Internet facing | Patch first, verify remote access after change |
| Payment switch | 7.5 | Yes | Store payment authorization | Internal, partner link | Patch in window, add monitoring until verified |
| Reporting server | 8.1 | No | Internal analytics | Authenticated users only | Patch after the window, track due date |
| Test lab | 9.1 | No | Development only | Isolated network | Mitigate by restricting access, review in 30 days |

The highest score belongs to the VPN appliance, and it is also known to be exploited and internet facing, so it goes first. The payment switch has a lower score than the reporting server, but it is known to be exploited and supports a revenue process, so it moves ahead of the higher scoring internal server. The test lab has a high score and low exposure, so the team records a compensating control and a review date instead of spending the window on it.

This is the difference between sorting a report and managing vulnerability risk. The manager can explain each decision to the CIO in one sentence, and the owners know what is expected before the window opens.

## Known exploitation and threat context

The CISA Known Exploited Vulnerabilities Catalog lists vulnerabilities that have been observed in exploitation. It records identifiers, vendor and product names, dates added, and due dates. The catalog is a signal that a weakness is not theoretical. A catalog entry should raise priority above a similar score with no exploitation evidence.

The catalog is not a complete list of every exploited vulnerability, and absence from it does not prove that a weakness is safe. Use it with vendor advisories, sector reporting, and internal incident data. If a vendor reports active exploitation of a product in use, the risk is real even before a catalog entry appears.

When a patch cannot be applied in time, record a compensating control and an exception. The control might be network segmentation, disabling the vulnerable feature, virtual patching at a gateway, or added monitoring. The exception needs an owner, an expiry date, and a condition for review. "Waiting for the next outage" is a plan, not a control.

## Measuring the program, not the backlog

A shrinking finding count can mean the program is working, or it can mean the team stopped scanning a noisy subnet. Track measures that show whether risk is moving: the share of high severity findings past their due date, the median time from discovery to verified fix, the number of repeat findings on the same asset, scan coverage against the asset inventory, and the age of open exceptions.

Pair each measure with a quality check. A median fix time that falls because the team closes tickets without rescanning is not an improvement. A rising repeat finding rate may point to a broken patch process. Report these measures beside the business processes they affect, not as a standalone dashboard.

:::predict A scanner reports a CVSS 9.8 vulnerability on an isolated test server that holds no production data and has no route to the corporate network. The operations team asks whether it must be patched this week. What should the vulnerability manager say?

The score describes technical severity, not business priority. The manager should confirm the isolation and the data, record the finding with the evidence, and set a due date that matches the asset's criticality and the organization's policy. If the server is truly isolated, a compensating control or restricted access may be enough until the next maintenance window. The decision and the reason belong in the record, because the isolation could change.

:::

:::exam-lens Ranking vulnerabilities by exposure, not severity alone

A vulnerability is not a threat and not a risk, and this objective also separates technical severity from organizational priority. A scenario may show a scan report, an exploited finding, a patch delay, or a dashboard that counts findings. The sequence is to validate the finding, combine CVSS with exploitation evidence and asset context, choose a response, and verify the result. Common confusions include treating the CVSS score as the priority, treating a patch as the only possible response, and assuming that a system is safe because it is not internet facing. Another confusion is treating the Known Exploited Vulnerabilities Catalog as a complete list.

:::

:::warning A patch count is not a risk measure

A report that counts closed tickets can hide a failed verification step. If the team closes a finding when the change is approved rather than when the fix is confirmed, the backlog falls while the exposure remains. Require a rescan or a configuration check before closure, and keep the verification evidence with the finding.

:::

## Back to Brightline's window

The vulnerability manager sends the CIO a two page plan. The VPN appliance and payment switch are scheduled for the window, with a verification step for each. The reporting server gets a due date after the window. The test lab gets a network restriction, an owner, and a review date. The remaining 13,996 findings are grouped by owner and due date, not pasted into the email.

After the window, the rescan confirms the VPN appliance and payment switch are fixed. The team adds a check for findings that reappear on the same asset within 30 days. The CIO now has a defensible answer for the audit committee: the organization is not fixing every finding at once, but it can explain why each one waits or moves.
