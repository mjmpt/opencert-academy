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

Verification means reading the posted result back through a second view rather than remembering the transaction you entered. For the premature period lock, display the document or balance with a read-only Fiori app or report, then check the fields that grade the task: company code, document type, posting date in the correct period, amounts on the right accounts, and cleared status where clearing applies. Watch the knock-on effects too: a payment run that posts documents but leaves exceptions unexplained, a valuation run whose proposal was never transferred, or an asset acquisition capitalised in the wrong area all pass the initial entry while failing the accounting outcome. Record the document numbers, run identifiers, and displayed balances with dates in the ticket, because on a system based assessment the posted state inside the practice system is the only evidence that counts, and behaviour after your posting is what the grader inspects. Treat the premature period lock as a convergence problem rather than a single transaction: related master data, account determination, document types, and period settings must agree before postings land correctly, and when two views disagree the posted journal truth wins over configuration intentions. Build second-source checks matched to the object type. Company code setup proves itself through assigned chart of accounts and fiscal year variant displays. Document types prove themselves through number ranges and allowed account types. Payment runs prove themselves through proposal contents, exception lists, and cleared items. Asset postings prove themselves through asset master records, depreciation areas, and posted documents. When sources disagree, fix the source layer feeding the mistaken view rather than editing posted results by hand. Record outputs with timestamps, enrol a peer to reproduce your checks without your narration, and only then declare completion. That discipline converts lucky postings into defensible accounting, and under assessment time pressure it also stops the most expensive failure mode of all: moving to the next task while the previous one quietly posted to the wrong period, account, or company code. Keep correction paths in mind while you work, because reversal documents, reset clearings, and reposted corrections preserve audit history far better than silent edits, and graders in practice systems inspect document chains and run logs rather than final balances alone when judging whether a task was performed properly.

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
          "outcome": "post",
          "verdict": "avoid",
          "explain": "Locking does not transfer a proposal and can obstruct close corrections."
        },
        {
          "label": "Inspect proposal status and its posting result for a generated FI document.",
          "outcome": "post",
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
          "outcome": "done",
          "verdict": "avoid",
          "explain": "Direct balance alteration bypasses the valuation document trail."
        },
        {
          "label": "Complete the approved transfer step, then reconcile the posted result before locking.",
          "outcome": "done",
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
