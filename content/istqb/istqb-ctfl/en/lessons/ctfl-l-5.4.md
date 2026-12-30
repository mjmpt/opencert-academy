---
id: ctfl-l-5.4
exam: istqb-ctfl
exam_version: "CTFL Syllabus v4.0.1 (2024-09-15)"
objective_ids: [ctfl-5.4, ctfl-5.5]
lang: en
title: "Configuration management for testware and defect management workflows"
summary: "Use configuration management baselines, version control, and traceability to keep testware consistent, and write complete, reproducible defect reports managed through a clear triage workflow."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/glossary/term/configuration_management
    title: "NIST CSRC Glossary: Configuration Management"
    checked: '2026-12-30'
    expect: ["configuration management", "control"]
  - url: https://csrc.nist.gov/glossary/term/traceability
    title: "NIST CSRC Glossary: Traceability"
    checked: '2026-12-30'
    expect: ["traceability", "requirements"]
  - url: https://git-scm.com/book/en/v2/Getting-Started-About-Version-Control
    title: "Pro Git: About Version Control"
    checked: '2026-12-30'
    expect: ["version control", "revision"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Phantom failure on a hospital lab-results portal
An integration tester runs a regression pack on build `v4.2.1-rc3` and sees PDF lab reports lose their reference-range column. She opens a quick ticket saying "PDF broken, high priority" without build ID, browser version, sample order ID, or steps to reproduce. The assigned developer pulls the latest `main` branch (`v4.2.2-dev`), views a different patient PDF, sees the column intact, and marks the ticket "Cannot Reproduce." Two days later, the hospital rejects the release candidate after doctors report the missing column on production-like data. Both **configuration management** and **defect management** failed in the same incident.
:::

## How configuration management supports testing

**Configuration management (CM)** provides the discipline for identifying, controlling, and tracking work products throughout development and testing (FL-5.4.1, K2). In testing, those controlled work products are called **configuration items** and include test plans, test strategies, test conditions, test cases, test scripts, test data sets, test results, test logs, test reports, and the software components under test (often called **test items**).

Complex assets such as an entire staging test environment are also tracked as composite configuration items: CM records every component inside the environment (database engine version, container image digest, OS patch level, feature flag settings, mock service version), their exact versions, and how they relate to one another.

When a configuration item is reviewed and formally approved for testing, it becomes a **baseline**. From that point onward, any change must pass through a controlled change process rather than silent ad-hoc editing. Because CM records every transition from one baseline to the next, a team can **revert to a previous baseline** whenever needed to reproduce an older test result, confirm a regression, or pass an external regulatory audit.

To support testing effectively, CM establishes three guarantees:

- **Unique identification and version control:** Every configuration item (including every test item inside the software under test) receives a unique ID and version number, and all modifications are tracked under version control.
- **Change tracking and relationship mapping:** CM records which versions changed, why, by whom, and how artifacts connect (for example, requirement `REQ-214` maps to test case `TC-089`, which runs against service `pdf-renderer:4.2.1-rc3` using fixture `lab-panel-v2.json`). This guarantees unbroken **traceability** across the entire test process.
- **Unambiguous referencing inside testware:** Test cases, test logs, and defect reports point to exact versions and IDs rather than vague labels like "latest staging" or "the spreadsheet John emailed last week."

In modern DevOps pipelines, automated CM integrates directly with continuous integration, continuous delivery, and continuous deployment: Git commits tag application code alongside automated test scripts, container registries pin immutable image digests, and infrastructure-as-code templates recreate identical ephemeral test environments on demand.

:::predict A tester updates an automated regression script to match a redesigned checkout button on a feature branch, but runs the new script against an older release branch still using the previous layout. Every test fails. Which CM guarantee broke down?
**Version alignment and unambiguous referencing between configuration items.** The test scripts and the test item (application release branch) must be version-controlled together or pinned to matching baselines so the correct testware revision executes against the matching software build.
:::

## Defect management workflow from discovery to closure

Because discovering defects is a central testing objective, teams need a shared **defect management process** followed by every stakeholder (FL-5.5.1, K3). Notice an important precision in CTFL terminology: when a tester first logs an unexpected observation, it is strictly an **anomaly** (ISO/IEC/IEEE 29119-3 calls defect reports *incident reports*). During triage and investigation, the anomaly may prove to be a genuine code defect, or it may turn out to be a false positive caused by bad test data, an environment glitch, a user misunderstanding, or an unapproved change request.

Anomalies can be reported in any SDLC phase, and teams should ideally handle **static testing findings** (such as static analysis alerts or review defects) through a comparable workflow so nothing falls through the cracks.

At a minimum, a defect management process defines:

1. **Classification rules** (severity, priority, affected component, root-cause category).
2. **A lifecycle workflow** taking each report cleanly from discovery to closure:
   - **Log (New/Open):** Record the anomaly with enough reproducible detail and evidence.
   - **Analyze and classify:** Reproduce the behavior, eliminate duplicates or false positives, assign severity and priority, and link affected requirements or risk items.
   - **Decide response:** Choose whether to fix now, defer to a later release, mark as duplicate, reject (not a defect / works as designed), or convert into a change request.
   - **Fix and confirmation test:** Developer resolves the defect; tester runs confirmation testing (re-testing) on the fixed build and regression checks on impacted areas.
   - **Close (or Re-open):** Close if confirmation testing passes; re-open with fresh evidence if the failure persists.

Well-run defect reports serve **three distinct objectives**:

- Give developers and engineers enough precise evidence to diagnose and resolve the problem quickly.
- Supply objective data for tracking the quality of the work product (open counts, severity trends, defect density).
- Reveal patterns that drive **process improvement** across development and testing (for instance, repeated misconfigurations pointing to missing CM automation or ambiguous requirements).

## Anatomy of a complete defect report

Comparing a vague ticket against a complete CTFL v4.0 dynamic-testing defect report shows why completeness slashes triage time:

| Defect report field | Purpose | Hospital lab portal example |
|---|---|---|
| **Unique identifier** | Tracks the report unambiguously across tools, commits, and release notes (often auto-generated) | `DEF-4812` |
| **Title (summary)** | Concise one-line description combining component, condition, and failure | `PDF lab report omits reference-range column for chemistry panels with >12 analytes` |
| **Date, issuing org, author & role** | Establishes accountability and audit trail (often auto-populated) | `2026-12-28`, Clinical IT QA, Maya Chen (Integration Tester) |
| **Test object & test environment** | Exact version/build under test plus OS, browser, DB, config flags, and hardware | `pdf-renderer:4.2.1-rc3`, `portal-api:4.2.1-rc3`, Chrome 131 on Windows 11, staging cluster `eu-west-2` |
| **Context of the defect** | Test case, test activity, SDLC phase, test technique, checklist, or synthetic test data | System integration testing, `TC-PDF-014` (BVA >12 rows), synthetic fixture `chem-panel-15.json` |
| **Description & reproduction evidence** | Numbered steps to reproduce plus attached logs, DB dumps, screenshots, or recordings | 1. Log in as `clinician_qa` 2. Open order `ORD-9021` 3. Click Export PDF. Attached: `def4812-missing-col.png`, `renderer-err.log` |
| **Expected vs actual results** | Removes guesswork about why the observation counts as a failure | **Expected:** Reference-range column renders on page 1 and wraps cleanly to page 2. **Actual:** Column header and all range values vanish when row count exceeds 12. |
| **Severity (impact)** | Degree of negative impact on stakeholders, operations, or requirements | `High` (clinicians may misread out-of-range lab results without manual lookup) |
| **Priority (urgency to fix)** | Business and scheduling urgency for resolving the defect | `Urgent / P1` (blocks upcoming hospital go-live candidate) |
| **Status** | Current lifecycle state in the workflow | `Open` (later `Waiting to be fixed`, `Awaiting confirmation testing`, `Re-opened`, `Closed`, `Deferred`, `Duplicate`, or `Rejected`) |
| **References** | Links to test cases, requirements, risk items, or related defects | `REQ-LAB-044`, `TC-PDF-014`, `RISK-09` |

:::warning Do not confuse severity with priority
**Severity** measures technical or stakeholder *impact* of the defect; **priority** measures *how soon* the team must fix it. A spelling mistake inside a tiny internal admin footer has **low severity and low priority**, while a typo in the company name on a regulatory launch splash page may have **low technical severity yet high business priority**. Conversely, a crash triggered only inside a deprecated single-customer migration script can carry **high severity yet low priority**.
:::

## Interactive scenario: defect report completeness and triage

Step through the hospital lab-results portal incident and decide how to move the report forward without losing time or masking a release-blocking defect.

```oca-lab
{
  "id": "ctfl-l-5-4-defect-triage",
  "type": "branch",
  "title": "Defect report completeness and triage workflow",
  "prompt": "A tester submitted a two-word ticket ('PDF broken, high priority') and a developer on a newer branch replied 'Cannot Reproduce'. Guide the triage properly.",
  "trademark": "ISTQB is a registered trademark of the International Software Testing Qualifications Board. OpenCert Academy is independent and not affiliated with or endorsed by ISTQB.",
  "start": "intake",
  "nodes": {
    "intake": {
      "prompt": "As triage lead looking at the incomplete ticket, what is your best immediate action?",
      "choices": [
        {
          "label": "Close the ticket as Rejected immediately so it stops hurting the open-bug metric",
          "verdict": "avoid",
          "outcome": "Potentially severe clinical defect silently dropped",
          "explain": "Closing an uninvestigated anomaly just to make metrics look clean hides real risk. A missing field means you need more evidence, not premature rejection."
        },
        {
          "label": "Request missing CM and reproduction fields: exact build/environment ID, test data fixture, numbered steps, expected vs actual results, and logs/screenshots",
          "next": "retest",
          "verdict": "best",
          "outcome": "Reproducible evidence gathered against the exact baseline",
          "explain": "Good triage keeps anomalies visible while gathering unambiguous version references (`pdf-renderer:4.2.1-rc3`), test data (`chem-panel-15.json`), expected vs actual behavior, and logs so developers reproduce the exact same failure."
        },
        {
          "label": "Assign the ticket to all backend developers at once and raise its priority to P0 without reproducing",
          "verdict": "avoid",
          "outcome": "Thrashing multiple teams with zero actionable detail",
          "explain": "Escalating priority without build ID, steps, or logs wastes engineering time across teams that cannot even verify whether they share the failing baseline."
        }
      ]
    },
    "retest": {
      "prompt": "Developers checked out baseline `pdf-renderer:4.2.1-rc3`, reproduced the bug using `chem-panel-15.json`, and merged a fix into `4.2.1-rc4`. What moves the defect report to Closed?",
      "choices": [
        {
          "label": "Move the report directly to Closed as soon as the developer merges the pull request",
          "verdict": "avoid",
          "outcome": "Skipped confirmation and regression verification",
          "explain": "Merging code does not confirm the defect is fixed in a built test item. The report should move to 'Awaiting confirmation testing' until testing verifies the fix in the target environment."
        },
        {
          "label": "Set status to 'Awaiting confirmation testing', re-run `TC-PDF-014` plus related PDF regression tests on `4.2.1-rc4`, and close only when expected results pass",
          "verdict": "best",
          "outcome": "Verified closure with traceability preserved",
          "explain": "Running confirmation testing on the exact fixed baseline proves the original failure disappeared, regression testing guards nearby layouts, and recording the passing build ID preserves full CM traceability before closing."
        }
      ]
    }
  }
}
```

:::exam-lens What CTFL v4.0 expects on Sections 5.4 and 5.5
On **configuration management (5.4)**, watch for keywords like **configuration item**, **baseline** (approved item modifiable only via change control), **revert to reproduce**, and **traceability**. On **defect management (5.5, K3)**, expect practical scenarios asking you to spot *missing* essential fields in a draft defect report (build/environment, expected vs actual results, steps to reproduce, severity vs priority, logs/screenshots, or references) or to choose the right next lifecycle status (never close before confirmation testing passes, and keep anomalies triaged consistently across dynamic and static testing).
:::
