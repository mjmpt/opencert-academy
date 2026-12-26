---
id: cts4fi-l-1.1b
exam: cts4fi
exam_version: "official SAP Learning certification page read 2026-12-11 (system based assessment)"
objective_ids: [s4fi-1.1]
lang: en
title: "Company code assignments: controlling area, credit control, and ledgers"
summary: "Assign controlling area, credit management, business area, and ledger related settings to new company codes."
origin: ai-draft
sources:
  - url: https://learning.sap.com/courses/customizing-core-settings-in-financial-accounting-in-sap-s4hana/common-practices-for-implementing-sap-s-4hana
    title: "Common Practices for Implementing SAP S/4HANA (SAP Learning)"
    checked: 2026-12-11
    expect: ["legally independent company becomes a company code"]
  - url: https://learning.sap.com/courses/customizing-core-settings-in-financial-accounting-in-sap-s4hana/configuring-the-header-and-line-items-of-financial-accounting-fi-documents
    title: "Configuring Header and Line Items of FI Documents (SAP Learning)"
    checked: 2026-12-11
    expect: ["Document type controls the document header", "maximum of 999 line items"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
Postings begin failing at period close because the new company code lacks a controlling area assignment and ledger expectations were never confirmed with group accounting. The consultant completes the assignment layer: controlling area link, credit control area, and parallel currency expectations with the group template. Assignments turn a created company code into an integrated FI unit.
:::

## What you need to know

### Controlling area assignment links FI to CO

Assigning a controlling area to the company code lets cost allocations post between FI and CO coherently. One controlling area may serve multiple company codes on the same chart of accounts. Without assignment, CO relevant postings fail or land without cost object discipline. The consultant assigns the group controlling area and confirms cost centre master data visibility from the new code. C_TS4FI respects application boundaries while recognising assignment dependencies that block FI tasks in integrated systems.

FI postings with cost objects need the CO assignment present.

### Credit control area assignment governs customer risk

Customer credit checks reference credit control areas assigned to company codes. A company code without assignment skips structured credit limit evaluation for its customers in integrated scenarios. The consultant assigns the regional credit control area and verifies customer master credit data appears. Assignment completeness is part of establishment tasks even when credit processes sit outside FI exam weight. Structural checklists exist because forgotten assignments surface as process gaps months after go-live.

Credit assignments shape customer processes from the first order.

### Ledger and currency expectations align with group reporting

Parallel currencies and ledger groups determine how postings translate into group reporting views. Company codes share the same chart of depreciation in asset contexts only when ledger and currency settings align, an analogy for FI ledger coherence. The consultant confirms leading ledger assignment and parallel currency setup with group accounting before first postings. Misaligned currency expectations produce translation surprises in consolidation that no FI posting fix can repair later.

Currency and ledger alignment is a group reporting prerequisite.

### Assignment checklists prevent structural debt

Establishment procedures list assignments systematically: chart, fiscal variant, controlling area, credit control, company code global parameters, and posting period variants. Each item gets verified in its display transaction. The consultant works the checklist in the practice system and records evidence per item. C_TS4FI system tasks reward checklist completeness because graders inspect assignment states, not intentions. Structural debt avoided at creation is cheaper than structural surgery after documents exist in periods.

Checklists with display evidence beat memory during establishment.

:::predict At close, company code F220 can post FI expense lines but cost center assignment fails. The company code display shows chart INT1; the assignment report has a blank controlling area, while the user role has the expected FI posting authorization. What is the strongest diagnosis and next evidence check?

The blank controlling area is the strongest cause because the failure is specific to CO integration while FI posting authorization is present. Verify the intended controlling area and chart compatibility with the approved group template, then inspect the assignment after correction and retest a controlled cost object posting.
:::

## How it works in practice

Complete assignment settings for the new company code against the group template.

1. Assign the controlling area and verify cost centre visibility.
2. Assign the credit control area for regional customer credit processes.
3. Confirm leading ledger and parallel currency expectations with group settings.
4. Work the establishment assignment checklist item by item.
5. Display each assignment record as completion evidence.

```bash
SPRO: Enterprise Structure > Assignment > Financial Accounting > Assign Company Code to Controlling Area
Maintain: Assign company code to credit control area
Verify: Company code segment display shows controlling area and credit control area
```

Assignment transactions write cross module links the bare company code record cannot express. Controlling area assignment enables CO integration for account postings carrying cost objects. Credit control assignment activates credit evaluation paths. Display verification per assignment proves linkage because tables, not forms, hold the graded state.

| Assignment | Enables | Missing symptom |
|---|---|---|
| Controlling area | CO allocations and cost objects | Cost postings fail or strand |
| Credit control area | Customer credit evaluation | Limits ignored in code scope |
| Ledger setup | Parallel valuation views | Group translation surprises |
| Chart and variant | Accounts and periods | Posting blocks |

### Worked example: verify cross-module assignment before allocation

Company code F221 posts an ordinary expense invoice successfully, but a later allocation to cost center CC410 is rejected. The consultant saves the document number and exact message, checks that CC410 is valid in the requested period, and opens the company-code assignment display. The display shows chart INT1 but no controlling area. The approved group template names CA20. Before changing the link, the consultant confirms that F221 and INT1 are compatible with CA20 and that the controlling area has the intended company-code scope. A controlled test then posts a small expense carrying CC410. The result is checked in both FI and CO views rather than inferred from the FI document alone.

This test does not complete the entire assignment checklist. The credit control area is checked separately against the regional customer process, and the leading ledger plus parallel currencies are confirmed with group accounting. Each result gets its own display evidence and owner. If the CO test works but customer credit data is unavailable, the team has localized the remaining gap instead of undoing a valid controlling link. A close checklist marks assignments independently so success in one integration path does not stand in for all company-code setup. The evidence distinguishes configuration state, test result, and outstanding work, which helps avoid structural changes based on a generic “posting failed” report.
:::warning Common pitfalls
- **Creation equals completion mindset.** Assignments remain after the code exists. Work the checklist.
- **Controlling area forgotten.** CO postings fail mysteriously. Assign during establishment.
- **Credit assignment skipped.** Customer risk processes bypass the code. Assign regionally.
- **Ledger expectations unconfirmed.** Consolidation absorbs surprises later. Align with group accounting.
- **No per item evidence.** Graders inspect states. Display every assignment.
:::

:::exam-lens Exam focus
- Assign controlling areas to company codes.
- Assign credit control areas for customer processes.
- Align ledger and currency expectations.
- Verify assignments with display evidence.
:::

```oca-lab
{
  "id": "cts4fi-11b-assignment-triage",
  "title": "Trace a controlling area assignment",
  "type": "branch",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "A CO cost object posting fails while a basic FI expense posting succeeds. The company code assignment display is blank for controlling area. The finance template names CA10, but its chart compatibility has not been checked. Choose what to verify before assigning.",
      "choices": [
        {
          "label": "Confirm CA10 and chart compatibility against the approved template, then inspect the assignment display and repeat a controlled test.",
          "outcome": "The review confirms whether CA10 fits this company code.",
          "verdict": "best",
          "explain": "The blank assignment is relevant, but compatibility and approved scope must be confirmed before a structural link is changed.",
          "next": "second"
        },
        {
          "label": "Assign CA10 immediately because the name appears in the template.",
          "outcome": "The template name alone drives a configuration change.",
          "verdict": "avoid",
          "explain": "Assign CA10 immediately because the name appears in the template. The blank assignment is relevant, but compatibility and approved scope must be confirmed before a structural link is changed."
        }
      ]
    },
    "second": {
      "prompt": "The FI test succeeded, while CO failed and the assignment is blank. Which evidence should you capture after the controlled correction?",
      "choices": [
        {
          "label": "Change the user role to broad administrator and retry the CO posting.",
          "outcome": "The assignment remains unverified despite wider permissions.",
          "verdict": "avoid",
          "explain": "The symptom points to an integration assignment. Broadening user rights does not repair it and increases access unnecessarily. Change the user role to broad administrator and retry the CO posting."
        },
        {
          "label": "Capture the company code to controlling area assignment, template reference, and successful CO test document or result.",
          "outcome": "The handoff includes a reproducible CO test.",
          "verdict": "best",
          "explain": "The symptom points to an integration assignment. Broadening user rights does not repair it and increases access unnecessarily."
        }
      ]
    }
  }
}
```

### Preserve a discriminating evidence trail

A useful comparison is the same posting with and without a cost object, recorded in a nonproduction client. If the ordinary expense line posts but the cost-center line fails, the contrast is meaningful only when company code, account, period, and user remain constant. Capture those controls so the result does not get attributed to the controlling area when a different variable changed. The assignment display is evidence of configuration; the controlled posting is evidence of behavior. Together they support a bounded conclusion and reduce the chance of repairing a role issue with a structural change.

## Summary

- The close failure from missing assignments comes first: read current cluster state before changing anything.
- **Controlling area assignment links FI to CO**: Assigning a controlling area to the company code lets cost allocations post between FI and CO coherently.
- **Credit control area assignment governs customer risk**: Customer credit checks reference credit control areas assigned to company codes.
- **Ledger and currency expectations align with group reporting**: Parallel currencies and ledger groups determine how postings translate into group reporting views.
- **Assignment checklists prevent structural debt**: Establishment procedures list assignments systematically: chart, fiscal variant, controlling area, credit control, company code global parameters, and posting period variants.
- Prove posted state with displayed documents and balances, not entry success alone.
