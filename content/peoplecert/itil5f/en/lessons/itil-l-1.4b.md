---
id: itil-l-1.4b
exam: itil5f
exam_version: "syllabus version 5.0 (February 2026), exam launched 12 February 2026"
objective_ids: [itil-1.4]
lang: en
title: "Value co-creation in practice"
summary: "Apply value co-creation to service use, feedback, and joint improvement decisions."
origin: ai-draft
sources:
  - url: https://www.peoplecert.org/browse-certifications/it-governance-and-service-management/ITIL-1/itil-5-foundation-version-50-4154
    title: "ITIL Foundation (Version 5) (PeopleCert)"
    checked: 2026-12-11
    expect: ["Discover how value is co-created", "Value co-creation", "Digital product and service management concepts", "value creation"]
  - url: https://www.itil.com/professionals/certifications/ITIL-Foundation-Version-5
    title: "ITIL Foundation (Version 5) (ITIL)"
    checked: 2026-12-12
    expect: ["product and service lifecycle"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Annual Benefits Enrolment Crisis
Every year during the first week of benefits enrolment, payroll deduction defects spike. HR coordinators paste outdated employee lists from legacy spreadsheets, managers approve coverage changes after the cutoff, and employees receive three ambiguous email notices so they re-submit duplicate elections out of anxiety. The IT provider tuned database performance twice, yet error rates barely budged. Putting value co-creation into practice means establishing a joint operating rhythm with observable consumer commitments, unambiguous confirmations, and rapid shared feedback loops.
:::

## Designing consumer practice into the service

Value co-creation fails when consumer duties stay informal ("please submit clean data early"). Busy campaign weeks always fall back on written rhythms or old habits. Operationalizing co-creation requires making **consumer responsibilities** just as concrete and observable as provider service levels:

| Co-creation lever | Concrete provider action | Concrete consumer action | Value leak prevented |
|---|---|---|---|
| **Agreed campaign rhythm** | Publish freeze windows and staff same-day defect triage | Enforce T-48h data cutoff and assign a named HR pre-check owner | Dirty pasted records and late approvals corrupting pay runs |
| **Trustworthy confirmations** | Display one unambiguous final status, effective date, and correction path | Communicate official confirmation rule to employees before opening | Anxious employees submitting duplicate elections and flooding support |
| **Fast shared feedback loop** | Share daily defect root-cause breakdown with HR | Adjust manager reminders and intake templates inside the same week | Separate quarterly slide decks that arrive months after payroll errors hit |
| **Shared outcome measure** | Track **first-time-correct enrolments** together (not just IT ticket count) | Own data-accuracy portion of the same single metric | Local optimization where IT closes tickets fast while enrolment accuracy stays flat |

## Interactive decision lab: turning co-creation into an operating rhythm

Step through two consecutive governance calls during the enrolment review to eliminate recurring defects and rebuild employee trust.

```oca-lab
{
  "id": "itil-l-1-4b-cocreation-branch",
  "type": "branch",
  "title": "Operationalizing value co-creation during benefits enrolment",
  "prompt": "Make two consecutive service-management decisions to turn one-sided technical tuning into effective provider-consumer co-creation.",
  "trademark": "Illustrative governance exercise. ITIL is a registered trademark of PeopleCert. OpenCert Academy is not affiliated with or endorsed by PeopleCert.",
  "start": "s1",
  "nodes": {
    "s1": {
      "prompt": "Step 1: After two months of IT server tuning, first-week enrolment errors remain at 14%. Defect logs show half stem from stale HR spreadsheet uploads and late manager approvals, while half stem from confusing confirmation screens. What should the service owner propose next?",
      "choices": [
        {
          "label": "Establish a joint campaign operating rhythm: written HR input cutoffs with a named checker, rewritten final confirmations, and a weekly shared review tracking first-time-correct enrolments",
          "outcome": "True joint co-creation rhythm",
          "verdict": "best",
          "explain": "Value co-creation requires observable contributions from both provider and consumer governed by one shared outcome metric and a fast feedback loop.",
          "next": "s2"
        },
        {
          "label": "Ask IT engineering to add more server capacity and tighten IT ticket-closure SLA targets from 8 hours to 4 hours",
          "outcome": "One-sided local optimization",
          "verdict": "avoid",
          "explain": "Faster servers and faster ticket closure cannot prevent stale consumer uploads or confusing employee confirmations; enrolment accuracy will remain flat."
        }
      ]
    },
    "s2": {
      "prompt": "Step 2: During campaign week, a developer suggests removing the final confirmation summary step to shave 90 seconds off back-office batch processing, even though employees will no longer see clearly which submission is final. How should the service owner decide?",
      "choices": [
        {
          "label": "Approve the removal to maximize back-office processing throughput",
          "outcome": "Erodes consumer trust and triggers duplicate work",
          "verdict": "avoid",
          "explain": "Trust is a core component of perceived value. Ambiguous confirmations during high-anxiety payroll weeks cause employees to re-submit duplicates and contact support."
        },
        {
          "label": "Keep the unambiguous final confirmation state visible to employees and measure whether duplicate submissions drop",
          "outcome": "Protects trust at the point of use",
          "verdict": "best",
          "explain": "In high-stakes moments, a clear, trustworthy final state protects perceived value and prevents duplicate tickets far more than shaving 90 seconds off a background job."
        }
      ]
    }
  }
}
```

## Reading workarounds and trust signals

Every workaround is a diagnostic map of where co-creation leaked. When HR coordinators keep private backup lists or employees phone a favourite payroll clerk to ask "did my change really go through?", the official path has failed on utility, clarity, or trust.

Run a short **weekly defect huddle** during high-volume cycles rather than waiting for a quarterly steering committee. Reading top defect causes together lets the provider clarify one UI screen while the consumer fixes one intake habit in the very same week, proving both sides learn from live use.

:::predict Predict before checking: why does measuring IT ticket-resolution speed separately from HR data accuracy often keep enrolment error rates stuck year after year?
Because separate activity metrics reward each group for optimizing its own silo (IT closes tickets faster; HR finishes uploads on time) without exposing how handoffs, late approvals, and unclear confirmations interact. One **shared outcome measure** (first-time-correct enrolments) forces both sides to fix root causes together.
:::

:::exam-lens ITIL Foundation (Version 5) objective itil-1.4 practical checkpoints
- Translate value co-creation into **observable consumer actions** (cutoffs, checkers, approvals) paired with provider actions (clear confirmations, rapid defect triage).
- Favor **short, shared feedback loops** governed by a single joint outcome measure over separate, slow departmental reports.
- Treat **workarounds** and **trust erosion** (ambiguous final states) as actionable design feedback rather than user error.
:::
