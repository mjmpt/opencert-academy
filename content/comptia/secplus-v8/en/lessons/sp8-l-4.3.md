---
id: sp8-l-4.3
exam: secplus-v8
exam_version: "V8, launched 2026-11-17, retirement estimated 3 years after launch"
objective_ids: [sp8-4.3]
lang: en
title: "\"Vulnerability management: identify, prioritize, remediate, verify and report\""
summary: "Scanning, IPAM, CSPM and code review to find weaknesses, then a repeatable cycle to fix them, prove the fix and handle outside reports."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/pubs/sp/800/40/r4/final
    title: "SP 800-40 Rev. 4, Guide to Enterprise Patch Management Planning (NIST)"
    checked: 2026-11-24
    expect: ["patch"]
  - url: https://learn.microsoft.com/en-us/azure/defender-for-cloud/concept-cloud-security-posture-management
    title: "Cloud security posture management (Microsoft Learn)"
    checked: 2026-11-24
    expect: ["posture"]
  - url: https://www.rfc-editor.org/rfc/rfc9116
    title: "RFC 9116, A File Format to Aid in Security Vulnerability Disclosure (security.txt)"
    checked: 2026-11-24
    expect: ["security.txt"]
  - url: https://csrc.nist.gov/pubs/sp/800/115/final
    title: "SP 800-115, Technical Guide to Information Security Testing and Assessment (NIST)"
    checked: 2026-11-24
    expect: ["testing"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

An e-commerce company has a scanner, a cloud console full of recommendations and a long list of open tickets, but no process. The same findings appear month after month. A security researcher emailed the support address about a flaw in the checkout API and got an automated reply. Three weeks later the researcher posted about it publicly. The new vulnerability manager is asked to build a cycle that finds weaknesses, fixes the right ones first, proves they are fixed and gives outsiders a proper way to report.

## What you need to know

### The vulnerability management cycle

Vulnerability management is a loop, not a scan:

1. **Identify** weaknesses.
2. **Analyze**: confirm and prioritize them.
3. **Respond**: remediate, mitigate or accept.
4. **Validate** the fix.
5. **Report** to owners and leadership.

NIST SP 800-40 frames patching as routine preventive maintenance and stresses planning, so patches flow through a predictable process rather than emergency efforts.

### Identification methods

- **Vulnerability scans**: authenticated (credentialed) scans log in and see installed software and settings, which finds more than unauthenticated scans from outside.
- **Application security testing**: **static analysis** of source code, **dynamic analysis** of running applications, and **package monitoring** for vulnerable libraries in dependencies.
- **Code review**: humans read changes, often with tools that point to risky patterns.
- **Cloud security posture management (CSPM)**: continuously checks cloud resources against best practices and policies, such as public storage or missing MFA. Microsoft Defender for Cloud provides CSPM as one of its capabilities.
- **IP address management (IPAM)**: knowing which addresses are in use helps find devices the scanner does not cover.
- **Threat feeds**, **penetration testing** (SP 800-115 describes testing techniques and planning), and **system and process audits**.
- **Responsible disclosure program** and **bug bounty**: let outsiders report flaws. RFC 9116 defines `security.txt`, a file at `/.well-known/security.txt` that tells researchers where to report. Its `Contact` and `Expires` fields are required.

### Analysis

- **Confirmation**: is the finding real? A **false positive** reports a flaw that is not there. A **false negative** misses a real flaw, which is worse because nobody acts.
- **Prioritization** using CVSS, CVE details, exploitation status, exposure and asset value.
- **Exposure factor**: how much of the asset's value a successful exploit would destroy.
- **Environmental variables**: is the host internet-facing? Are compensating controls in place?
- **Organizational impact** and **risk tolerance**: how much risk leadership accepts.

### Response

- **Patching**: the main fix.
- **Compensating controls**: when a patch is not possible yet, block the port, add a WAF rule, isolate the host.
- **Segmentation**: limit what a vulnerable system can reach.
- **Insurance**: transfers financial impact, not the vulnerability.
- **Exceptions and exemptions**: a formal, time-limited acceptance of a risk, signed by the owner, with a review date.

### Validation and reporting

- **Rescanning** after the fix shows the finding is gone.
- **Audit** and **verification**: spot checks that fixes and exceptions are real.
- **Reporting**: trends per owner, time to remediate, overdue findings, exceptions.

| Method | Finds | Misses |
|---|---|---|
| Unauthenticated scan | Exposed services, banners | Local software, settings |
| Authenticated scan | Missing patches, local configuration | Logic flaws in custom apps |
| SAST | Code flaws before release | Runtime and configuration issues |
| DAST | Runtime web flaws | Code paths not exercised |
| CSPM | Cloud misconfigurations | Flaws inside workloads |
| Penetration test | Chained, real-world attack paths | Breadth across every asset |

### Patch management in practice

Patching is the most common response, so it needs its own routine. NIST SP 800-40 recommends planning patch management as part of normal operations: define maintenance groups of similar assets, test patches on a small pilot group first, then deploy in waves, with a rollback plan for each wave. Emergency patches for actively exploited flaws follow the same steps faster, not a different, improvised path. Devices that cannot be patched on time, such as medical or industrial systems, need documented compensating controls. Track two numbers: the share of assets that are fully patched, and the mean time from patch release to deployment. Leadership can follow both, and both show whether the process works.

### Who fixes what

Security teams find and prioritize vulnerabilities, but they rarely fix them. System owners, developers and cloud teams do the work. Clear ownership, agreed due dates and a fair escalation path turn a scan report into actual fixes. Without that, the security team becomes a source of reports that nobody reads.

## How it works in practice

The manager defines service levels and the workflow.

```text
Remediation targets (from discovery date)
  Critical or on CISA KEV, internet-facing : 7 days
  High                                     : 30 days
  Medium                                   : 90 days
  Low                                      : next maintenance cycle
Workflow
  Scan (weekly, authenticated) + CSPM (continuous) + SAST/package scan (each build)
  -> dedupe and confirm -> ticket to asset owner with due date
  -> fix -> automatic rescan closes ticket, or reopens it
  -> exception requires owner + CISO signature, max 90 days
Monthly report: open by severity, overdue by team, mean time to remediate
```

### Publishing security.txt

```text
https://shop.example/.well-known/security.txt
Contact: mailto:security@shop.example
Expires: 2027-11-30T23:00:00.000Z
Policy: https://shop.example/security/disclosure
Preferred-Languages: en
```

Reports to the security address go to a monitored queue with a five-day response target. The checkout API flaw is fixed in two days and the researcher is credited.

### A false positive

The scanner flags an old web server version on a load balancer. The team checks: the vendor backported the fix and kept the version banner. They record the evidence and mark it false positive, with a note to recheck after the next update. They do not simply hide the finding.

## Common pitfalls

- **Scanning without owners and due dates.** Findings pile up forever.
- **Unauthenticated scans only.** They miss most local vulnerabilities.
- **Closing tickets without rescanning.** Validation proves the fix.
- **Exceptions with no end date.** Accepted risk must be reviewed.
- **No reporting channel for outsiders.** Researchers go public instead. Publish security.txt and answer.

## Exam focus

- Put the vulnerability management steps in order and choose identification methods.
- Distinguish false positives and false negatives, and explain why false negatives are dangerous.
- Prioritize with CVSS, exploitation, exposure factor, environment and risk tolerance.
- Choose a response: patch, compensating control, segmentation, insurance or exception.
- Explain validation by rescanning and the role of reporting and disclosure programs.

## Summary

- Vulnerability management is a cycle: identify, analyze, respond, validate, report.
- Use scans, code analysis, CSPM, pen tests and outside reports together.
- Confirm findings and prioritize by real risk, not score alone.
- Patch when you can, compensate when you cannot, and time-limit exceptions.
- Rescan to prove fixes. Publish security.txt so researchers can reach you.
