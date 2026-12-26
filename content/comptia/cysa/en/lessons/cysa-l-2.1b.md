---
id: cysa-l-2.1b
exam: cysa
exam_version: "V4 (CS0-004), launched 2026-06-23"
objective_ids: [cysa-2.1]
lang: en
title: "Scan planning: scope, scheduling, sensitivity and secure development integration"
summary: "How to plan scans around business windows, scanner placement, scope and the software development pipeline."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/pubs/sp/800/115/final
    title: "SP 800-115, Technical Guide to Information Security Testing and Assessment (NIST)"
    checked: 2026-11-23
    expect: ["technical guide to information security testing"]
  - url: https://www.cisecurity.org/cis-benchmarks
    title: "CIS Benchmarks (CIS)"
    checked: 2026-11-23
    expect: ["benchmarks"]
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
An e-commerce company ran a full scan on a Friday afternoon, the busiest sales hour of the week. The scanner opened thousands of connections to the checkout service, response times tripled and the support line filled with customer complaints. Separately, the development team ships twice a day, and the monthly scan means a vulnerable library can sit in production for weeks. You need a plan that scans often enough to be useful and carefully enough to be safe.
:::

## What you need to know

### Scope

Scope defines which assets, networks, accounts and applications a scan covers, and which it excludes. A written scope protects the business (no surprise scans of partner systems) and the analyst (clear authority). It should list:

- IP ranges, domains and cloud accounts in scope.
- Exclusions, such as third-party hosted systems you do not own, with the reason.
- Systems needing special handling, such as OT, medical and legacy devices.
- Who approves changes to scope.

Scanning systems you do not own without permission can break law and contract. For cloud and SaaS, follow the provider's penetration testing and scanning policy.

### Scheduling and frequency

How often you scan should follow risk, change rate and exposure. Internet-facing systems and assets that change daily need more frequent checks than stable internal systems. Compliance regimes may set minimums, but a minimum is not a goal. Pair scheduled scans with event-driven scans: after a new server is built, after a patch is applied (to verify) and when a high-profile vulnerability is announced.

Maintenance windows keep load off production. Choose windows when business impact is lowest, tell the service owners, and agree who stops the scan if it causes trouble.

### Scanner placement and network design

- **Internal scanners** inside zones see what an internal user sees and can authenticate to hosts. Place them so firewall rules do not hide targets. Firewalls between the scanner and targets can cause false negatives.
- **External scanners** (often cloud-hosted by a provider) represent the internet's view.
- **Remote scan engines** or agents cover branch offices and cloud networks without opening broad rules.
- **Bandwidth and performance.** Limit concurrent hosts and checks, and use safe checks that avoid crashing services. Consider rate limits for fragile applications.

### Sensitivity and templates

Scanners offer templates: discovery only, basic network, full audit, web application, compliance. A scan with all plugins and default accounts can be disruptive. "Sensitivity level" settings decide how aggressive checks are, and whether the scanner tests for denial of service. Keep separate policies per asset group instead of one global profile.

### Integrating with software development

Scanning is cheaper before release. Common stages in a secure development pipeline:

| Stage | Method | Finds |
| --- | --- | --- |
| Code commit | Static application security testing (SAST), secrets scanning | Insecure code patterns, committed keys |
| Build | Software composition analysis (SCA) | Vulnerable open-source libraries, license issues |
| Package | Container image scanning, infrastructure-as-code scanning | Vulnerable base images, risky templates |
| Test | Dynamic application security testing (DAST) | Runtime flaws such as injection and misconfiguration |
| Deploy | Policy checks, configuration baselines | Drift from standards |
| Run | Runtime vulnerability scanning, cloud posture management | New CVEs in deployed software |

A software bill of materials (SBOM) lists the components inside a build, so when a new CVE appears you can answer "where do we use that library?" in minutes. The OWASP Top 10 gives a shared language for the application issues scanners look for, such as injection, broken access control and vulnerable components.

### Compliance scanning

Scanning against a baseline (a CIS Benchmark or an internal standard) checks configuration, not only patches. Tailor the baseline to your environment and record approved deviations.

## How it works in practice

You fix both problems in the e-commerce firm.

**1. Write the scope and schedule.**

```text
Scanning standard v2
Internet-facing (shop.example.com, api.example.com): external scan weekly (Tue 03:00 UTC), plus after each release
Internal servers: credentialed weekly, Sat 01:00-05:00 local
Laptops: agent, continuous, report daily
Checkout service: scan only with scanner at 5 requests/second, safe checks, never during Fri 12:00-20:00 local
Cloud accounts: daily posture scan via API, plus on every IaC change
Out of scope: payment processor hosted pages (contract forbids), partner API gateway
```

**2. Place the scanners.** An internal scanner in the server VLAN, a remote engine in the cloud virtual network and an external scan from a provider outside your network. A firewall rule allows the scanner's address to reach management ports on targets and is logged.

**3. Add pipeline checks.** The CI configuration fails a build when a critical SCA finding has a fix available, and warns on medium findings.

```text
# CI job (generic)
- run: sca-scan --fail-on critical --only-fixed
- run: sast-scan --baseline main --fail-on high
- run: iac-scan terraform/ --fail-on high
- run: image-scan registry.example/shop:$BUILD --fail-on critical
```

**4. Verify after patching.** When a team deploys a fix, rescan only that asset, compare to the previous result and close the finding when the scanner no longer sees it.

```text
Finding: openssl 1.1.1k on web-04 (CVE-2021-3711)
Rescan 2026-11-23 02:40: package openssl 3.0.13 installed -> RESOLVED
```

**5. Handle the SBOM.** A new critical vulnerability in a library appears. Search the SBOM store.

```text
$ grep -l '"name": "log4j-core"' sbom/*.json
sbom/shop-2026-11-20.json
sbom/inventory-api-2026-11-18.json
```

Two applications use it. You know where to patch without scanning the whole estate.

### Planning table

| Decision | Questions to ask |
| --- | --- |
| Scope | What is in, what is out, who approved? |
| Frequency | How exposed, how fast does it change, what do rules require? |
| Window | When is business impact lowest, who is on call? |
| Placement | Can the scanner reach targets, and are firewalls blocking it? |
| Intensity | What do safe checks and rate limits protect? |
| Pipeline | Which stage finds this cheapest? |

:::predict The checkout service slows during a scheduled scan, while a new release is deployed the same day. What should the scan owner do before resuming?
Pause or reduce the scan according to the agreed stop conditions, notify the service owner, and record the time and observed impact. Confirm the scanner's concurrency and request limits, then choose a low-impact window approved for the checkout service. The release also warrants an event-driven check, but it should use a safe profile and an authorized staging or production target. Verify scanner reachability and scope before interpreting a quiet result. Keep the payment processor and other third-party systems excluded unless the contract and owner explicitly authorize testing. After the adjusted scan, compare service health and scan coverage, document any deferred checks, and schedule them rather than counting interrupted work as complete.
:::

```oca-lab
{
  "id": "cysa-scan-plan-branch-01",
  "type": "branch",
  "title": "Recover a disruptive scan",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "Checkout response time rises during an authorized scan and the owner reports customer impact. What should the scan owner do?",
      "choices": [
        {
          "label": "Pause or throttle according to the stop plan, notify the owner, and record the impact.",
          "verdict": "best",
          "outcome": "The service is protected and the scan interruption is documented.",
          "explain": "The agreed stop condition exists to limit operational harm.",
          "next": "second"
        },
        {
          "label": "Continue at the same rate until every check finishes.",
          "verdict": "avoid",
          "outcome": "Customer impact may continue or increase.",
          "explain": "Completeness does not justify ignoring the approved service impact controls."
        }
      ]
    },
    "second": {
      "prompt": "The scan was interrupted and a new release is scheduled. How should the remaining assessment be planned?",
      "choices": [
        {
          "label": "Mark the scan complete because the scanner produced a report.",
          "verdict": "avoid",
          "outcome": "The report may conceal incomplete coverage.",
          "explain": "An interrupted assessment needs explicit coverage and follow-up records."
        },
        {
          "label": "Agree on a safer window and profile, verify scope, then record and run any deferred checks.",
          "verdict": "best",
          "outcome": "The team resumes with controlled load and a clear coverage record.",
          "explain": "A rescheduled scan must account for service sensitivity and the release change."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Scanning at peak business time.** Agree windows and rate limits with service owners.
- **Firewalls hiding targets.** A scan from the wrong place produces a quiet report and false confidence.
- **Failing builds on every medium finding.** Teams will find ways around the gate. Fail on what matters, track the rest.
- **No SBOM or inventory.** You cannot find affected systems when a library flaw is announced.
- **Scanning third parties without permission.** Check contracts and provider policy.
- **Never verifying fixes.** A closed ticket is a claim. A rescan is proof.
:::

:::exam-lens Exam focus
- Build a scan plan from scope, frequency, window, placement and intensity.
- Explain where in a development pipeline each type of scan fits.
- Describe why verification scans follow remediation.
- Recognize how firewalls, bandwidth and sensitivity settings affect scan results.
- Identify the legal and contractual boundaries of scanning.
:::

## Summary

- Scope, schedule, placement and intensity should be written, approved and tied to risk.
- Event-driven scans complement scheduled ones.
- Shift left: SAST, SCA, image, IaC and DAST at the stage where they are cheapest.
- An SBOM turns a library CVE into a quick search.
- Verify every remediation with a rescan.
