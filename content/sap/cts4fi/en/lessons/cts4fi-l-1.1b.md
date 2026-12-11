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

## Scenario

Postings begin failing at period close because the new company code lacks a controlling area assignment and ledger expectations were never confirmed with group accounting. The consultant completes the assignment layer: controlling area link, credit control area, and parallel currency expectations with the group template. Assignments turn a created company code into an integrated FI unit.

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

Verification means reading the posted result back through a second view rather than remembering the transaction you entered. For the close failure from missing assignments, display the document or balance with a read-only Fiori app or report, then check the fields that grade the task: company code, document type, posting date in the correct period, amounts on the right accounts, and cleared status where clearing applies. Watch the knock-on effects too: a payment run that posts documents but leaves exceptions unexplained, a valuation run whose proposal was never transferred, or an asset acquisition capitalised in the wrong area all pass the initial entry while failing the accounting outcome. Record the document numbers, run identifiers, and displayed balances with dates in the ticket, because on a system based assessment the posted state inside the practice system is the only evidence that counts, and behaviour after your posting is what the grader inspects. Treat the close failure from missing assignments as a convergence problem rather than a single transaction: related master data, account determination, document types, and period settings must agree before postings land correctly, and when two views disagree the posted journal truth wins over configuration intentions. Build second-source checks matched to the object type. Company code setup proves itself through assigned chart of accounts and fiscal year variant displays. Document types prove themselves through number ranges and allowed account types. Payment runs prove themselves through proposal contents, exception lists, and cleared items. Asset postings prove themselves through asset master records, depreciation areas, and posted documents. When sources disagree, fix the source layer feeding the mistaken view rather than editing posted results by hand. Record outputs with timestamps, enrol a peer to reproduce your checks without your narration, and only then declare completion. That discipline converts lucky postings into defensible accounting, and under assessment time pressure it also stops the most expensive failure mode of all: moving to the next task while the previous one quietly posted to the wrong period, account, or company code. Keep correction paths in mind while you work, because reversal documents, reset clearings, and reposted corrections preserve audit history far better than silent edits, and graders in practice systems inspect document chains and run logs rather than final balances alone when judging whether a task was performed properly.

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

## Common pitfalls

- **Creation equals completion mindset.** Assignments remain after the code exists. Work the checklist.
- **Controlling area forgotten.** CO postings fail mysteriously. Assign during establishment.
- **Credit assignment skipped.** Customer risk processes bypass the code. Assign regionally.
- **Ledger expectations unconfirmed.** Consolidation absorbs surprises later. Align with group accounting.
- **No per item evidence.** Graders inspect states. Display every assignment.

## Exam focus

- Assign controlling areas to company codes.
- Assign credit control areas for customer processes.
- Align ledger and currency expectations.
- Verify assignments with display evidence.

## Summary

- The close failure from missing assignments comes first: read current cluster state before changing anything.
- **Controlling area assignment links FI to CO**: Assigning a controlling area to the company code lets cost allocations post between FI and CO coherently.
- **Credit control area assignment governs customer risk**: Customer credit checks reference credit control areas assigned to company codes.
- **Ledger and currency expectations align with group reporting**: Parallel currencies and ledger groups determine how postings translate into group reporting views.
- **Assignment checklists prevent structural debt**: Establishment procedures list assignments systematically: chart, fiscal variant, controlling area, credit control, company code global parameters, and posting period variants.
- Prove posted state with displayed documents and balances, not entry success alone.
