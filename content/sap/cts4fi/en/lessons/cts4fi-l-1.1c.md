---
id: cts4fi-l-1.1c
exam: cts4fi
exam_version: "official SAP Learning certification page read 2026-12-11 (system based assessment)"
objective_ids: [s4fi-1.1]
lang: en
title: "Posting periods and authorizations for a new company code"
summary: "Open posting periods, maintain posting period variants, and control who may post into open periods."
origin: ai-draft
sources:
  - url: https://learning.sap.com/courses/customizing-core-settings-in-financial-accounting-in-sap-s4hana/configuring-the-header-and-line-items-of-financial-accounting-fi-documents
    title: "Configuring Header and Line Items of FI Documents (SAP Learning)"
    checked: 2026-12-11
    expect: ["Document type controls the document header", "maximum of 999 line items"]
  - url: https://learning.sap.com/courses/customizing-core-settings-in-financial-accounting-in-sap-s4hana/common-practices-for-implementing-sap-s-4hana
    title: "Common Practices for Implementing SAP S/4HANA (SAP Learning)"
    checked: 2026-12-11
    expect: ["legally independent company becomes a company code"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

The new company code exists and assignments are complete, yet the first test posting fails with period errors. Nobody opened the go-live period, and posting authorizations stop the accountant role from entering documents. The consultant maintains posting period variant settings and authorization groups so legitimate postings flow. Period control is daily FI operations embedded in establishment tasks.

## What you need to know

### Posting period variants group company codes

A posting period variant collects period settings for one or more company codes. Variants define for all account types which periods are open, closed, or open only for specific posting types. The variant assigns to the company code and governs every posting date check. The consultant maintains the go-live period open for account types while future periods stay closed. Variant sharing across company codes applies uniform close discipline group wide where desired.

Variants are the switchboard for period openness across codes.

### Posting period maintenance balances control and flow

Period maintenance sets from and to periods per account type and posting type, with special periods for year end adjustments. Opening too much invites backdated chaos, opening too little blocks legitimate entry. The consultant opens the current period for all account types and keeps special periods controlled. Closing procedures later lock periods account type by account type. C_TS4FI tasks expect this maintenance because wrong period states are the most common first posting failure in practice systems.

Open narrowly what work needs now. Close methodically at period end.

### Authorization groups restrict privileged posting

Posting authorizations limit which users may post into certain periods or account types, protecting closed period integrity. Authorization groups in variant maintenance and user authorization objects enforce the partition between daily posters and closing specialists. The consultant grants the accountant role normal period posting while reserving special periods to closing roles. Authorization design prevents both accidental backposting and privileged period abuse. Establishment tasks verify posting succeeds for authorised roles and fails correctly for others.

Period openness without authorizations surrenders control. Pair them.

### Period errors diagnose establishment gaps

Posting failures citing periods almost always mean variant assignment, period maintenance, or authorizations, in that diagnostic order. The consultant checks company code variant assignment in the code record, variant period rows, then user authorizations. The scenario first posting failed on variant maintenance, not user error. Structured period diagnosis converts panic re-entry into three quick displays. This diagnostic order is examinable system task behaviour.

Period failures read variant, maintenance, authorizations in order.

Verification means reading the posted result back through a second view rather than remembering the transaction you entered. For the blocked first posting, display the document or balance with a read-only Fiori app or report, then check the fields that grade the task: company code, document type, posting date in the correct period, amounts on the right accounts, and cleared status where clearing applies. Watch the knock-on effects too: a payment run that posts documents but leaves exceptions unexplained, a valuation run whose proposal was never transferred, or an asset acquisition capitalised in the wrong area all pass the initial entry while failing the accounting outcome. Record the document numbers, run identifiers, and displayed balances with dates in the ticket, because on a system based assessment the posted state inside the practice system is the only evidence that counts, and behaviour after your posting is what the grader inspects. Treat the blocked first posting as a convergence problem rather than a single transaction: related master data, account determination, document types, and period settings must agree before postings land correctly, and when two views disagree the posted journal truth wins over configuration intentions. Build second-source checks matched to the object type. Company code setup proves itself through assigned chart of accounts and fiscal year variant displays. Document types prove themselves through number ranges and allowed account types. Payment runs prove themselves through proposal contents, exception lists, and cleared items. Asset postings prove themselves through asset master records, depreciation areas, and posted documents. When sources disagree, fix the source layer feeding the mistaken view rather than editing posted results by hand. Record outputs with timestamps, enrol a peer to reproduce your checks without your narration, and only then declare completion. That discipline converts lucky postings into defensible accounting, and under assessment time pressure it also stops the most expensive failure mode of all: moving to the next task while the previous one quietly posted to the wrong period, account, or company code. Keep correction paths in mind while you work, because reversal documents, reset clearings, and reposted corrections preserve audit history far better than silent edits, and graders in practice systems inspect document chains and run logs rather than final balances alone when judging whether a task was performed properly.

## How it works in practice

Open the go-live period and prove authorised posting works in the new code.

1. Assign or create the posting period variant for the company code.
2. Open the current period for all account types and control special periods.
3. Grant accountant role posting authorization for open periods.
4. Post a test document into the period and display it.
5. Attempt posting into a closed period and confirm correct rejection.

```bash
SPRO: Financial Accounting > Financial Accounting Global Settings > Document > Posting Periods
Define Variants for Open Posting Periods: OB52
Assign variant to company code, maintain periods per account type
Test posting: FB50 in the open period displays the journal entry
```

Variant maintenance in OB52 controls period openness per account type group. Assignment to the company code activates the variant for date checks. Posting a real test document proves the whole chain because period validation runs at entry time. The closed period attempt verifies rejection behaviour, completing control proof in both directions.

| Control | Location | Effect |
|---|---|---|
| Period variant | Company code assignment | Which rules apply |
| Period maintenance | Variant period rows | Open or closed evidence |
| Authorization group | User security objects | Who may post where |
| Posting type rows | Special period handling | Year end adjustment access |

## Common pitfalls

- **Assuming new codes post freely.** Variants start closed by design. Open go-live periods deliberately.
- **Opening all periods forever.** Backposting chaos follows. Open current, control specials.
- **Ignoring authorization groups.** Closing roles lose protection. Partition posting rights.
- **Re-entering documents when periods fail.** Settings cause rejection. Display variant first.
- **Closing without account type thought.** Debtor and creditor periods differ at close. Maintain per type.

## Exam focus

- Maintain posting period variants and assignments.
- Open and close periods per account type.
- Apply posting authorizations by role.
- Diagnose period posting failures systematically.

## Summary

- The blocked first posting comes first: read current cluster state before changing anything.
- **Posting period variants group company codes**: A posting period variant collects period settings for one or more company codes.
- **Posting period maintenance balances control and flow**: Period maintenance sets from and to periods per account type and posting type, with special periods for year end adjustments.
- **Authorization groups restrict privileged posting**: Posting authorizations limit which users may post into certain periods or account types, protecting closed period integrity.
- **Period errors diagnose establishment gaps**: Posting failures citing periods almost always mean variant assignment, period maintenance, or authorizations, in that diagnostic order.
- Prove posted state with displayed documents and balances, not entry success alone.
