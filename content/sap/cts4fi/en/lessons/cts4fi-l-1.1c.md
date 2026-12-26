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

:::brief Scenario
The new company code exists and assignments are complete, yet the first test posting fails with period errors. Nobody opened the go-live period, and posting authorizations stop the accountant role from entering documents. The consultant maintains posting period variant settings and authorization groups so legitimate postings flow. Period control is daily FI operations embedded in establishment tasks.
:::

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

### Resolve competing explanations from the record

Compare the account-type-specific period row and the user authorization group for G/L posting. The successful vendor posting argues against a general variant assignment failure. The evidence narrows the issue to the S account-type row or authorization for the relevant group; inspect both before changing period openness. Keep the evidence attached to the configuration or posting record, including the company code, relevant date, document identity when one exists, and the display used. A successful save message proves only that the interface accepted an action. It does not prove that the correct company code, account type, period, or control was used. Reproduce the result with a read-only display and compare the smallest set of facts that can separate the plausible causes. If a correction is necessary, make it through the approved configuration or accounting process and preserve the original document trail.


:::predict A user receives a posting period error for date 2026-12-29 in company code F230. The period variant display shows December open for account type S, the company code is assigned to that variant, and the same user can post a vendor line but not a G/L line. What should the administrator compare next?

Compare the account-type-specific period row and the user authorization group for G/L posting. The successful vendor posting argues against a general variant assignment failure. The evidence narrows the issue to the S account-type row or authorization for the relevant group; inspect both before changing period openness.
:::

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

:::warning Common pitfalls
- **Assuming new codes post freely.** Variants start closed by design. Open go-live periods deliberately.
- **Opening all periods forever.** Backposting chaos follows. Open current, control specials.
- **Ignoring authorization groups.** Closing roles lose protection. Partition posting rights.
- **Re-entering documents when periods fail.** Settings cause rejection. Display variant first.
- **Closing without account type thought.** Debtor and creditor periods differ at close. Maintain per type.
:::

:::exam-lens Exam focus
- Maintain posting period variants and assignments.
- Open and close periods per account type.
- Apply posting authorizations by role.
- Diagnose period posting failures systematically.
:::

### Preserve a discriminating evidence trail

Keep the diagnosis narrow. Do not open every account type or a wide date range to make one posting succeed. A broader opening can permit unrelated backdated entries and obscure the account-specific cause. Record the requested posting date, derived fiscal period, account type, user, and authorization result. Compare a working vendor posting with the failed G/L posting under the same date and company code. That side-by-side evidence separates a period row problem from a company code assignment problem and gives the closing owner a precise correction request.

## Summary

- The blocked first posting comes first: read current cluster state before changing anything.
- **Posting period variants group company codes**: A posting period variant collects period settings for one or more company codes.
- **Posting period maintenance balances control and flow**: Period maintenance sets from and to periods per account type and posting type, with special periods for year end adjustments.
- **Authorization groups restrict privileged posting**: Posting authorizations limit which users may post into certain periods or account types, protecting closed period integrity.
- **Period errors diagnose establishment gaps**: Posting failures citing periods almost always mean variant assignment, period maintenance, or authorizations, in that diagnostic order.
- Prove posted state with displayed documents and balances, not entry success alone.
