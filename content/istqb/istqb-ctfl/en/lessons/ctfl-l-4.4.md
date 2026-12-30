---
id: ctfl-l-4.4
exam: istqb-ctfl
exam_version: "CTFL Syllabus v4.0.1 (2024-09-15)"
objective_ids: [ctfl-4.4]
lang: en
title: "Experience-based test techniques: error guessing, exploratory testing, and checklists"
summary: "Distinguish error guessing and fault attacks, run structured session-based exploratory testing using charters and debriefs, and design concise, high-value checklists that complement formal black-box and white-box testing."
origin: ai-draft
sources:
  - url: https://istqb.org/certifications/certified-tester-foundation-level-ctfl-v4-0/
    title: "Certified Tester Foundation Level (CTFL) v4.0 Overview (ISTQB)"
    checked: '2026-12-30'
    expect:
      - Certified Tester Foundation Level (CTFL) v4.0
      - Test Analysis
  - url: https://csrc.nist.gov/glossary/term/defect
    title: "Defect glossary term (NIST CSRC)"
    checked: '2026-12-30'
    expect:
      - defect
  - url: https://csrc.nist.gov/glossary/term/penetration_testing
    title: "Penetration testing glossary term (NIST CSRC)"
    checked: '2026-12-30'
    expect:
      - penetration testing
      - security
review:
  expert: { by: '', date: '' }
  second: { by: '', date: '' }
status: draft
---

:::brief The bug no specification ever mentioned
A document upload tool passes every equivalence partition, boundary value, and unit branch test. Minutes after beta launch, an experienced QA engineer drags a zero-byte PDF named `Q4 report (final)%.pdf` onto the uploader, loses Wi-Fi midway, and reconnects. The progress bar freezes permanently at 99% and locks the user's draft folder. Formal specs rarely list flaky mobile networks or percent-encoded filenames; experience-based techniques catch them deliberately.
:::

## Overview of experience-based techniques

**Experience-based test techniques** harness the tester's domain knowledge, intuition, historical defect awareness, and investigative skills to design and execute tests. They do not replace black-box or white-box techniques; they **complement** them by exposing unexpected failure modes that systematic models and code structure checks overlook.

| Technique | Core mechanism | Structure level | Primary strength | Key limitation |
|---|---|---|---|---|
| **Error guessing** | Anticipate likely mistakes and construct targeted **fault attacks** | Low (or list-driven via fault taxonomies) | Quickly hits classic programmer traps and past bug clusters | Strongly tied to personal recall of prior failures |
| **Exploratory testing** | **Simultaneously** design, execute, and evaluate tests while learning | Low to moderate (higher when **session-based** with charters) | Ideal under sparse specs, rapid change, or tight deadlines | Harder to reproduce identically; depends on tester skill |
| **Checklist-based testing** | Work through a curated list of experience-based test conditions/questions | Moderate | Repeatable guidelines without slow detailed scripts | Risk of staleness, bloat, or inconsistent depth if too vague |

## Error guessing and fault attacks (FL-4.4.1)

**Error guessing** anticipates where errors, defects, and failures are most likely to appear based on three primary sources of knowledge:

1. **How the application worked in the past** (areas with recurring regressions or fragile legacy modules).
2. **Types of errors developers commonly make** (off-by-one loops, null dereferences, time-zone assumptions, missing authorization checks).
3. **Failures observed in similar applications** (industry incidents, browser quirks, payment webhook retries, concurrent write races).

### Common fault attack categories

The CTFL v4.0 syllabus highlights six recurring categories where error-guessing tests frequently expose defects:

| Category | Classic examples to probe |
|---|---|
| **Input** | Valid input wrongly rejected, empty strings, missing required parameters, unexpected Unicode or emoji, leading/trailing spaces |
| **Output** | Truncated decimal rounding, broken character encoding, wrong locale date format, stale cached summary |
| **Logic** | Missing `else`/default case, inverted boolean condition, wrong operator (`&&` vs `||`), skipped state check |
| **Computation** | Division by zero, integer overflow, floating-point precision drift (`0.1 + 0.2`), wrong tax formula operand |
| **Interfaces** | Parameter count/type mismatch, swapped arguments, expired API token, HTTP `429` or timeout retry mishandling |
| **Data** | Uninitialized default value, duplicate primary key, orphaned foreign key, corrupted migration from null to zero |

### Structured error guessing with fault attacks

**Fault attacks** turn ad hoc intuition into a repeatable practice. Testers create or adopt a written **list of plausible errors, defects, and failures** built from:

- Personal and team testing experience
- Historical defect trackers and production incident postmortems
- Public common-failure knowledge (for example, OWASP security patterns during penetration testing and security reviews)

For each entry on the fault list, the tester designs targeted test cases intended to trigger that specific error or expose the corresponding failure. For example, a fault attack against a date picker systematically tests February 29 on leap and non-leap years, Daylight Saving Time spring-forward gaps, and midnight UTC rollovers.

:::predict A team keeps seeing production bugs caused by stale browser caches after deployments. How would they convert that painful history into a fault attack?
Add a concrete cache-invalidation attack item to the team's fault list (for example: *"Load the app before deploy, deploy a breaking API payload change, then submit the form without hard-refreshing"*). Every major release executes that attack explicitly, turning past lessons into structured prevention.
:::

## Exploratory testing and session-based testing (FL-4.4.2)

In **exploratory testing**, the tester **simultaneously designs, executes, and evaluates tests** while actively learning how the software behaves. Rather than following frozen step-by-step scripts, each observation informs the very next experiment. A tester might try uploading a large CSV, notice a slow preview spinner, and immediately investigate canceling mid-upload or opening a second browser tab against the same record.

Exploratory testing delivers maximum value when:

- Specifications are **missing, incomplete, or rapidly shifting**
- Testing operates under **significant time pressure**
- Teams want to **complement formal scripted suites** with fresh human investigation

Its effectiveness relies heavily on **experienced testers** who combine domain knowledge with strong analytical thinking, curiosity, and creativity. Testers routinely weave formal techniques right inside exploratory runs (for instance, spotting an integer field and applying boundary value checks on the fly).

### Structuring discovery with session-based testing

Unbounded exploring can lose focus or leave stakeholders guessing what was covered. **Session-based testing** adds lightweight structure without killing adaptability:

1. **Test charter**: A concise mission statement defining clear **test objectives** (treated as high-level test conditions).
2. **Time box**: A fixed duration (typically 45 to 90 minutes) protecting uninterrupted focus.
3. **Test session sheet**: Lightweight notes recording steps explored, coverage items exercised, open questions, defects found, and time breakdown.
4. **Debriefing**: A brief post-session conversation where the tester shares findings, risks, and follow-up ideas with stakeholders (such as developers or the product owner).

| Charter element | Concrete example (checkout coupon module) |
|---|---|
| **Target / scope** | Promo code field and cart subtotal recalculation on mobile web |
| **Resources / tools** | Two test accounts (guest, loyalty), expired/valid/stackable codes, network throttling |
| **Mission / objective** | Discover rounding errors, double-submission glitches, and unclear rejection messages when applying or removing promo codes |
| **Time box** | 60 minutes (plus 10-minute debrief with checkout developer) |

Session-based testing gives managers transparent progress reporting while keeping skilled testers free to chase anomalies as soon as they appear.

:::warning Do not confuse exploratory testing with random clicking
Random clicking has no charter, no learning loop, no notes, and no debrief. Effective **exploratory testing** is disciplined, hypothesis-driven investigation guided by a clear test objective and recorded discoveries.
:::

## Checklist-based testing (FL-4.4.3)

In **checklist-based testing**, testers design, implement, and execute tests covering **test conditions drawn from a checklist**. Checklists distill hard-won knowledge about what matters to users, what frequently breaks, or which quality heuristics apply across similar features (for example, usability heuristics or accessibility checks).

Checklists support both **functional** and **non-functional** testing:

- **Form validation checklist**: *"Does trimming whitespace preserve valid inputs? Are error messages keyboard-accessible?"*
- **Release security checklist**: *"Does every authenticated endpoint return `403` when accessed with another tenant's resource ID?"*
- **Usability checklist**: *"Does the interface show clear recovery steps when a destructive action fails?"*

### Rules for writing effective checklists

Well-crafted checklists follow clear editorial discipline:

- **Phrase items as direct questions** that can be checked independently and unambiguously (avoid vague reminders like *"Test security"*).
- **Exclude automated checks**: Do not waste human checklist attention on rules CI linters or automated tests already enforce reliably.
- **Exclude entry and exit criteria**: Keep readiness gates in test plans, not inside test condition checklists.
- **Keep items concise and current**: Retire items that stop catching defects once teams internalize the habit, and add items capturing newly discovered high-severity defects.
- **Prevent checklist bloat**: Overly long checklists trigger fatigue and skimming; split by feature area or risk tier instead.

### The variability versus repeatability trade-off

When detailed scripted test cases do not exist, checklists offer practical guidance and baseline consistency across testers. However, **high-level checklists invite interpretation**: two testers executing the same item (*"Check empty-state behavior"*) may try different inputs and user flows.

- **Upside**: Greater variety of exploration often yields **broader overall defect coverage** across a team.
- **Downside**: **Lower repeatability** and less identical step-by-step comparability across release cycles.

If legal compliance or audit rules demand identical step-level execution every time, pair checklists with formal scripted cases.

:::exam-lens Recognizing experience-based techniques on CTFL v4.0 FL-4.4
- **Simultaneous design, execution, and evaluation** -> **Exploratory testing**.
- **Time box + test charter + session sheet + debriefing** -> **Session-based testing**.
- **Anticipating common errors/defects + curated fault lists** -> **Error guessing / fault attacks**.
- **Direct checkable questions, pruned regularly, no automated/entry-exit items, higher coverage variability** -> **Checklist-based testing**.
- Remember: **none** of these techniques replaces black-box or white-box methods in regulated contexts; they complement formal approaches and shine when specs are incomplete or schedules are tight.
:::
