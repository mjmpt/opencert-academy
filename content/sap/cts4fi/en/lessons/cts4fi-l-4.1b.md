---
id: cts4fi-l-4.1b
exam: cts4fi
exam_version: "official SAP Learning certification page read 2026-12-11 (system based assessment)"
objective_ids: [s4fi-4.1]
lang: en
title: "Running valuation: proposal, review, and transfer to the general ledger"
summary: "Execute periodic valuation runs, review proposals, transfer adjustments to the general ledger, and handle reversals."
origin: ai-draft
sources:
  - url: https://learning.sap.com/courses/configuring-the-financial-closing-in-sap-s-4hana/managing-value-adjustments
    title: "Managing Value Adjustments (SAP Learning)"
    checked: 2026-12-11
    expect: ["flat-rate individual value adjustments for overdue receivables", "valuation run produces a valuation proposal"]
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
Overdue customers accumulated through the quarter and the valuation run is due before close. The consultant executes the run, reviews the proposal line by line against aging reports, adjusts knowingly, then transfers postings to the general ledger. Proposal review between calculation and posting is the control examiners probe.
:::

:::predict A valuation run shows 42 proposed items and no ledger document. What evidence separates a pending proposal from a failed transfer?
Inspect proposal status, transfer action, and run log. A transferred run leads to an accounting document; an untransferred proposal is only a calculation, while a failed transfer records an error.
:::

## What you need to know

### Valuation runs calculate adjustment proposals periodically

To calculate bad debt expense postings for overdue items, carry out periodical valuation runs. The run reads open customer items, applies key percentages by overdue age at key date, and produces a valuation proposal. Proposal lines show customer, item, age, rate, and adjustment amount. The consultant runs the proposal in test mode first during the quarter close rehearsal. Calculation without transfer changes nothing in the ledger, a two step design protecting review integrity.

Runs propose. Transfers post. Never confuse the steps.

### Review adjusts proposals before transfer authority

The valuation run produces a proposal that can be changed manually if desired. Reviewers remove paid items, correct disputes under negotiation, and add knowledge the aging algorithm cannot see. The consultant documents manual changes with reasons in the close file. Unreviewed transfer of algorithmic output is how settled disputes become allowance errors. Human review between machine calculation and ledger posting is the professional control the process builds in deliberately.

Manual changes with reasons belong in the close file.

### Transfer posts adjustment and automatic reversal documents

If the proposal is agreed, transfer the valuation to the general ledger to generate the posting. The system posts the adjustment for the relevant key date and the reversal posting one day after the key date. Automatic next day reversal keeps balance sheet valuation point in time correct without manual cleanup. The consultant verifies both documents in the general ledger after transfer. Reversal dating discipline prevents allowances lingering into the next period unintentionally.

Adjustment posts at key date. Reversal posts next day automatically.

### Reversed and repeated runs maintain valuation currency

Each period the previous adjustment reverses, then a fresh run recalculates current overdue exposure. Paid customers fall out of proposals naturally as items clear. The consultant compares period proposals showing allowance evolution for auditors. Valuation currency discipline keeps allowances reflecting todays aging rather than accumulated history. Doubtful accounts valuation displays review valuated open items supporting audit sampling.

Reverse old, run fresh. Allowances track current aging.

Verification means reading the posted result back through a second view rather than remembering the transaction you entered. For the quarterly valuation run, display the document or balance with a read-only Fiori app or report, then check the fields that grade the task: company code, document type, posting date in the correct period, amounts on the right accounts, and cleared status where clearing applies. Watch the knock-on effects too: a payment run that posts documents but leaves exceptions unexplained, a valuation run whose proposal was never transferred, or an asset acquisition capitalised in the wrong area all pass the initial entry while failing the accounting outcome. Record the document numbers, run identifiers, and displayed balances with dates in the ticket, because on a system based assessment the posted state inside the practice system is the only evidence that counts, and behaviour after your posting is what the grader inspects. Treat the quarterly valuation run as a convergence problem rather than a single transaction: related master data, account determination, document types, and period settings must agree before postings land correctly, and when two views disagree the posted journal truth wins over configuration intentions. Build second-source checks matched to the object type. Company code setup proves itself through assigned chart of accounts and fiscal year variant displays. Document types prove themselves through number ranges and allowed account types. Payment runs prove themselves through proposal contents, exception lists, and cleared items. Asset postings prove themselves through asset master records, depreciation areas, and posted documents. When sources disagree, fix the source layer feeding the mistaken view rather than editing posted results by hand. Record outputs with timestamps, enrol a peer to reproduce your checks without your narration, and only then declare completion. That discipline converts lucky postings into defensible accounting, and under assessment time pressure it also stops the most expensive failure mode of all: moving to the next task while the previous one quietly posted to the wrong period, account, or company code. Keep correction paths in mind while you work, because reversal documents, reset clearings, and reposted corrections preserve audit history far better than silent edits, and graders in practice systems inspect document chains and run logs rather than final balances alone when judging whether a task was performed properly.

## How it works in practice

Run, review, and transfer a quarterly receivables valuation.

1. Execute the valuation run for the quarter key date in proposal mode.
2. Review proposal lines against the open item aging report.
3. Adjust disputed items manually with documented reasons.
4. Transfer the agreed valuation to the general ledger.
5. Verify adjustment and next day reversal documents posted.

```bash
Valuation run: SAPF107V style execution with key date and company code selection
Proposal display: customer, overdue days, rate, adjustment amount per item
Transfer: postings generated to general ledger with automatic reversal date
Review app: Doubtful Accounts Valuation shows valuated open items
```

Run execution reads open items against key age bands producing the proposal. Review compares proposal lines to aging evidence before transfer authority is exercised. Transfer generates adjustment postings with automatic reversal one day after key date. Doubtful accounts displays verify valuated items remain traceable for audit. Each step leaves documents as evidence rather than verbal assurance.

| Step | Produces | Control point |
|---|---|---|
| Valuation run | Proposal lines by age and rate | Parameters and key date correct |
| Review | Changed proposal with reasons | Disputes handled knowingly |
| Transfer | Adjustment plus reversal documents | Agreement before posting |
| Next period | Reversal then fresh run | Allowance currency |

:::warning Common pitfalls
- **Transferring unreviewed proposals.** Algorithm blindness becomes ledger error. Review first.
- **Key date errors.** Aging calculated at wrong dates distorts rates. Verify key dates.
- **Manual changes without reasons.** Auditors reopen judgement later. Document everything.
- **Missing reversal verification.** Allowances linger wrongly. Display both documents.
- **Running without clearing stale items.** Paid items inflate proposals. Clear before runs.
:::

:::exam-lens Exam focus
- Execute periodical valuation runs for overdue receivables.
- Review and adjust valuation proposals with reasons.
- Transfer valuations to the general ledger with reversals.
- Maintain period to period valuation currency.
:::

## Summary

- The quarterly valuation run comes first: read current cluster state before changing anything.
- **Valuation runs calculate adjustment proposals periodically**: To calculate bad debt expense postings for overdue items, carry out periodical valuation runs.
- **Review adjusts proposals before transfer authority**: The valuation run produces a proposal that can be changed manually if desired.
- **Transfer posts adjustment and automatic reversal documents**: If the proposal is agreed, transfer the valuation to the general ledger to generate the posting.
- **Reversed and repeated runs maintain valuation currency**: Each period the previous adjustment reverses, then a fresh run recalculates current overdue exposure.
- Prove posted state with displayed documents and balances, not entry success alone.
