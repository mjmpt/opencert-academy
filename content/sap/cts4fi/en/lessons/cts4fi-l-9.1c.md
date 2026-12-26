---
id: cts4fi-l-9.1c
exam: cts4fi
exam_version: "official SAP Learning certification page read 2026-12-11 (system based assessment)"
objective_ids: [s4fi-9.1]
lang: en
title: "Balance carryforward, ledgers, and closing reconciliation"
summary: "Carry balances into the new fiscal year across ledgers and reconcile closing balances for audit."
origin: ai-draft
sources:
  - url: https://learning.sap.com/courses/customizing-core-settings-in-financial-accounting-in-sap-s4hana/configuring-the-header-and-line-items-of-financial-accounting-fi-documents
    title: "Configuring Header and Line Items of FI Documents (SAP Learning)"
    checked: 2026-12-11
    expect: ["Document type controls the document header", "maximum of 999 line items"]
  - url: https://learning.sap.com/certifications/sap-certified-associate-sap-s-4hana-for-financial-accounting
    title: "C_TS4FI certification (SAP Learning)"
    checked: 2026-12-11
    expect: ["Accounts Payable", "Create a House Bank"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A new fiscal year begins and opening balances must carry forward for balance sheet accounts while profit and loss accounts reset through retained earnings logic. Ledgers including parallel valuation views carry consistently. The consultant executes balance carryforward, verifies opening balances, and reconciles closing to opening for auditors. Carryforward correctness opens every new year cleanly.
:::

## What you need to know

### Balance carryforward moves balance sheet accounts

At fiscal year change, balance carryforward rolls balance sheet account balances into the new year so opening balances equal prior closing balances. Profit and loss accounts close into retained earnings presentation per statement structure rather than carrying individual balances forward. The consultant runs carryforward for all ledgers and verifies opening displays. Carryforward discipline is mechanical but unforgiving: errors here misstate opening statements all year.

Balance sheet balances roll. P and L closes to retained presentation.

### All ledgers carry forward consistently

Parallel ledgers representing accounting principles receive carryforward per ledger so group and local views open coherently. The central balance carryforward programme in general ledger accounting forwards customer balances as well when executed across ledgers. The consultant confirms each ledger opening equals its closing per account. Ledger selective mistakes create principle views diverging from day one of the new year. Multi ledger verification is tedious and indispensable.

Every ledger opens equal to its own closing balances.

### Reconciliation proves closing integrity to auditors

Closing reconciliation compares subledger balances, asset registers, and bank accounts against G/L closing balances with differences investigated before sign off. The consultant produces reconciliation evidence per account family. Clean carryforward after reconciled closes gives auditors a straight line from prior year audit to new year opening. Reconciliation breaks discovered after carryforward contaminate two years simultaneously.

Reconciled closes carry cleanly. Unreconciled breaks contaminate twice.

### New year posting readiness completes the cycle

Fresh posting periods open in the new fiscal year variant while prior year periods lock except special adjustment access. Documents post into new year periods with carryforward balances as opening context. The consultant posts a first new year document and displays opening balances beside it. New year readiness verification is the final closing act. Lessons cycle back to establishment period discipline with mature closing context now attached.

New periods open only after carryforward proves balances.

### Build an opening balance bridge
The year-end team reviews a balance sheet account in two ledgers. In the first ledger, the approved closing balance is 92,000 and the opening balance is 92,000. In the second ledger, the closing report shows 94,500 while the new year opens at 92,000. Both reports use the same company code and currency. The reviewer must explain 2,500 in the second ledger without introducing a change in the first.

Check the time each report was generated. The original close package contained 92,000 in both ledgers. A later adjustment of 2,500 was approved for the second ledger alone. Trace the adjustment to its document and posting period, then determine whether the opening report was generated before or after the adjustment became visible. A saved report can become stale even when the underlying figures are correct.

Request a fresh comparison from the same ledger and account using the same currency view. If the refreshed opening agrees with 94,500, archive the updated evidence and identify the superseded report. If the difference remains, check the carryforward status and applicable processing instructions with the close owner. Do not copy the second ledger’s adjustment into the first to make both balances equal. Their approved closing figures differ for a documented reason.

A separate check applies to income and expense accounts. A reviewer who expects every expense account to open with its prior year total will flag normal year-end activity as an error. Reconcile the appropriate retained earnings treatment using the organization’s account mapping. Keep that calculation separate from the direct balance sheet comparison.

Finish the review with one line per ledger showing the original report time, approved adjustments, revised closing amount and current opening amount. This makes the explanation reproducible if another late document arrives after the first sign-off.

:::predict One ledger shows opening balances that match the prior close, while another ledger differs. What is the correct next verification?
Compare closing and opening balances account by account within each ledger, using the same company code and fiscal year boundary. A match in one ledger cannot establish that all parallel valuation views carried forward. The difference may be a ledger-specific carryforward issue or a comparison made across unlike contexts. Confirm the ledger identity and run evidence first, then investigate the ledger whose own opening does not equal its closing. Do not compensate by editing the opening balance manually.
:::

## How it works in practice

Execute balance carryforward and verify new year opening balances.

1. Run balance carryforward for the general ledger across ledgers.
2. Verify balance sheet opening balances equal prior closing balances.
3. Confirm customer balances carried forward in the programme scope.
4. Reconcile subledger closing balances to G/L before sign off.
5. Open new year periods and post a first document as readiness proof.

```bash
Balance carryforward programme execution across all ledgers
Opening balance displays: new year equals prior closing per account
Customer balance carryforward included in central programme scope
New year test posting lands in opened period with correct balances
```

Carryforward execution rolls balance sheet accounts into the new year per ledger. Opening balance displays prove equality with prior closing balances account by account. Central programme scope includes customer balances forwarded alongside G/L accounts. New year period opening plus test posting verifies readiness operationally instead of assuming calendar rollover worked.

| Carryforward element | Treatment | Verification |
|---|---|---|
| Balance sheet accounts | Balances roll forward | Opening equals closing |
| Profit and loss accounts | Close to retained presentation | Statement structure |
| Parallel ledgers | Each ledger rolls separately | Per ledger equality |
| Subledger balances | Included in carryforward scope | Partner balance continuity |

:::warning Common pitfalls
- **Carryforward skipped for small codes.** Opening statements break. Run centrally always.
- **One ledger verified, others assumed.** Parallel views diverge. Check every ledger.
- **Customer balances forgotten.** AR ageing breaks new year. Include programme scope.
- **Reconciliation after carryforward.** Breaks contaminate two years. Tie out before rolling.
- **New year periods assumed open.** First postings fail publicly. Test post early.
:::

:::exam-lens Exam focus
- Execute balance carryforward across ledgers.
- Verify opening balances equal closing balances.
- Include subledger balances in carryforward scope.
- Prove new year posting readiness with test documents.
:::

## Summary

- The new year opening balances comes first: read current cluster state before changing anything.
- **Balance carryforward moves balance sheet accounts**: At fiscal year change, balance carryforward rolls balance sheet account balances into the new year so opening balances equal prior closing balances.
- **All ledgers carry forward consistently**: Parallel ledgers representing accounting principles receive carryforward per ledger so group and local views open coherently.
- **Reconciliation proves closing integrity to auditors**: Closing reconciliation compares subledger balances, asset registers, and bank accounts against G/L closing balances with differences investigated before sign off.
- **New year posting readiness completes the cycle**: Fresh posting periods open in the new fiscal year variant while prior year periods lock except special adjustment access.
- Prove posted state with displayed documents and balances, not entry success alone.
