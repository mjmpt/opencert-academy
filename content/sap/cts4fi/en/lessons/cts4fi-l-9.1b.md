---
id: cts4fi-l-9.1b
exam: cts4fi
exam_version: "official SAP Learning certification page read 2026-12-11 (system based assessment)"
objective_ids: [s4fi-9.1]
lang: en
title: "Period-end closing in the general ledger"
summary: "Execute period-end closing activities including accruals, valuation runs, and period locking discipline."
origin: ai-draft
sources:
  - url: https://learning.sap.com/courses/customizing-core-settings-in-financial-accounting-in-sap-s4hana/configuring-the-header-and-line-items-of-financial-accounting-fi-documents
    title: "Configuring Header and Line Items of FI Documents (SAP Learning)"
    checked: 2026-12-11
    expect: ["Document type controls the document header", "maximum of 999 line items"]
  - url: https://learning.sap.com/courses/configuring-the-financial-closing-in-sap-s-4hana/managing-value-adjustments
    title: "Managing Value Adjustments (SAP Learning)"
    checked: 2026-12-11
    expect: ["flat-rate individual value adjustments for overdue receivables", "valuation run produces a valuation proposal"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
Period end lands with unposted accruals, open valuation proposals, and accountants still posting into the closing period. The controller sequences closing activities: subledger completeness, valuation transfers, accrual postings, reconciliation checks, then period locks. Closing order prevents locks freezing known errors into the ledger.
:::

## What you need to know

### Closing sequences subledgers before the general ledger

Financial closing configuration courses sequence activities so AP, AR, asset, and tax sub-processes complete before general ledger locking. Valuation runs for receivables and foreign currencies transfer into G/L before locks. The controller works a closing checklist in dependency order rather than posting enthusiasm. Sequence discipline is why closing calendars exist with owners per activity. Examiners seed out of order states expecting candidates to complete prerequisites before locking periods.

Subledgers finish. Valuations transfer. Then locks fall.

### Accruals and deferrals place results in correct periods

Accrual postings recognise expenses and income in the period they belong to regardless of invoice timing. Deferrals shift prepaid and received amounts across periods systematically. The controller posts accruals for uninvoiced services consumed in the closing period. Accrual quality determines month results credibility more than transaction volume does. Unaccrued consumption understates costs while overstating profit questions auditors pursue immediately.

Accruals move results into belonging periods.

### Reconciliation evidence precedes period locks

Subledger to G/L agreement, bank subaccount reconciliation, and asset subledger tie outs complete before periods lock. Differences investigated while posting remains possible become archaeology after locks demand reopening privileges. The controller reconciles reconciliation accounts to subledger balances with sign offs recorded. Locking discipline protects completed periods from casual interference thereafter. Special period postings remain available for genuine adjustments under closing role authority.

Reconcile first, lock second. Locks protect finished truth.

### Special periods handle year-end adjustments surgically

Posting period variants include special periods reserved for closing adjustments with restricted authorizations. Year end corrections post into special periods without reopening ordinary closed periods broadly. The controller uses special period authority sparingly for documented adjustments. Special period governance balances correction needs against period integrity. Posting authorizations from establishment lessons enforce who may touch specials.

Special periods are surgical tools, not reopened months.

### Reconcile an accrual across two periods
A cleaning contractor performed work in December and will send the invoice in January. The approved estimate is 12,000. For this exercise the accounting team records a December expense and an accrued liability of 12,000, reverses that estimate in January and posts the actual January invoice for 12,300. Ignore tax and currency differences.

Prepare a period-by-period comparison before reviewing the documents. December should include 12,000 of expense and the outstanding estimate. January should include a credit to expense of 12,000 from the reversal and a debit to expense of 12,300 from the invoice. The net January expense from these two entries is 300. Across both periods the expense equals the contractor’s final invoice.

The accounts payable team sends a screenshot showing the full January invoice. That image cannot establish whether the estimate was reversed. Ask the general ledger owner for the expense account movements and the corresponding liability movements. Verify the company code, posting dates, currency and references linking the estimate to the reversal. A January expense of 12,300 with no corresponding credit deserves investigation. A second December estimate for the same work could also leave a liability behind even when one reversal is present.

Suppose the team finds the reversal in February. A report spanning December through February could now show the expected combined total. The individual monthly statements still place the adjustment in a different period from the approved schedule. Ask the close owner to assess the timing difference under the organization’s correction process. Keep the affected period reports with the decision.

A reviewer should also check whether another team has already scheduled a correction. Posting a second reversal without locating the first would reduce expense twice and create an opposite discrepancy. Record the original estimate, invoice amount, reversal document and any correction reference in one reconciliation. Confirm the final remaining accrued liability for this contract independently from the vendor payable. The estimate can be cleared even while the vendor invoice remains unpaid.

:::predict A valuation proposal exists before the close, while the reconciliation account still matches its prior balance. Is the valuation complete?
No. A proposal is evidence of calculated adjustments, not proof that they transferred into the general ledger. Inspect the proposal status, resulting posting documents, and the reconciliation account balance. An unchanged balance may also indicate that no adjustment was calculated, so compare proposal detail before concluding. Post or resolve the proposal under the close procedure, reconcile the result, and only then consider the period lock.
:::

## How it works in practice

Sequence a period-end close from valuations through locks.

1. Complete subledger activities and valuation transfers for the period.
2. Post accruals for consumed uninvoiced services.
3. Reconcile subledgers to G/L reconciliation accounts with sign off.
4. Lock ordinary periods while preserving special period authority.
5. Post one documented special period adjustment and display it.

```bash
Closing checklist order: subledger completion, valuations, accruals, reconciliation, locks
Accrual posting: expense accrual document in correct period with reversal date
Reconciliation displays: subledger balances agreed to G/L accounts
Period lock: ordinary period closed, special period restricted posting succeeds
```

Checklist sequencing completes dependent activities before locks eliminate correction paths. Accrual documents place consumed services into belonging periods with reversal discipline. Reconciliation displays prove subledger agreement before locking. Period lock verification shows ordinary postings refused while authorised special period adjustments still succeed.

| Closing step | Must precede | Evidence |
|---|---|---|
| Subledger completion | Valuation runs | Open item clarity |
| Valuation transfer | Period locks | Posted adjustment documents |
| Accruals | Result determination | Accrual documents list |
| Reconciliation and locks | Next period opening | Signed tie outs and closed periods |

:::warning Common pitfalls
- **Locking before valuations transfer.** Allowances miss the period. Sequence dependencies first.
- **Accruals skipped for simplicity.** Results misstate belonging. Post accruals.
- **Locks before reconciliation.** Differences fossilise. Tie out first.
- **Special periods used casually.** Integrity erodes. Restrict to documented adjustments.
- **Checklist without owners.** Activities stall unnoticed. Assign accountability per step.
:::

:::exam-lens Exam focus
- Sequence general ledger closing activities in dependency order.
- Post accruals and deferrals into belonging periods.
- Reconcile subledgers before locking periods.
- Govern special posting periods for adjustments.
:::

```oca-lab
{
  "id": "cts4fi-91b-close",
  "title": "Resolve a closing valuation",
  "type": "branch",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "A valuation proposal exists, but the reconciliation account has not changed. Choose the first check.",
      "choices": [
        {
          "label": "Lock the period so the proposal cannot change.",
          "outcome": "The period closes with transfer status unresolved.",
          "verdict": "avoid",
          "explain": "Locking does not transfer a proposal and can obstruct close corrections."
        },
        {
          "label": "Inspect proposal status and its posting result for a generated FI document.",
          "outcome": "The review distinguishes a proposal from a posted entry.",
          "verdict": "best",
          "explain": "Proposal existence does not prove transfer; status and document evidence show the next gap.",
          "next": "post"
        }
      ]
    },
    "post": {
      "prompt": "No posting document exists, and the proposal contains adjustments. Choose the next action.",
      "choices": [
        {
          "label": "Manually change the reconciliation account balance.",
          "outcome": "The ledger balance may diverge from its supporting entries.",
          "verdict": "avoid",
          "explain": "Direct balance alteration bypasses the valuation document trail."
        },
        {
          "label": "Complete the approved transfer step, then reconcile the posted result before locking.",
          "outcome": "The team has a reconciled posting before the lock.",
          "verdict": "best",
          "explain": "The transfer creates ledger evidence; reconciliation validates it before the lock."
        }
      ]
    }
  }
}
```

## Summary

- The premature period lock comes first: read current cluster state before changing anything.
- **Closing sequences subledgers before the general ledger**: Financial closing configuration courses sequence activities so AP, AR, asset, and tax sub-processes complete before general ledger locking.
- **Accruals and deferrals place results in correct periods**: Accrual postings recognise expenses and income in the period they belong to regardless of invoice timing.
- **Reconciliation evidence precedes period locks**: Subledger to G/L agreement, bank subaccount reconciliation, and asset subledger tie outs complete before periods lock.
- **Special periods handle year-end adjustments surgically**: Posting period variants include special periods reserved for closing adjustments with restricted authorizations.
- Prove posted state with displayed documents and balances, not entry success alone.
