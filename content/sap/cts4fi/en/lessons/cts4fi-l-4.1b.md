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

A valuation run lists 42 proposed items, but the ledger has no adjustment document. The operator first identifies the run key, company code, key date, and status of the proposal. A proposal is a calculated candidate, not proof that the valuation was transferred. The reviewer opens the item list and checks a sample of customer balances against the open-item display, including the dates used for overdue age and the assigned valuation key. Two entries have disputed baseline dates, so the reviewer records them for clarification and leaves the other items unchanged. After the business owner confirms the dates, the proposal is recalculated and reviewed again. The operator then executes the transfer step and inspects the resulting adjustment document plus the automatic reversal document, where configured. The document headers, amounts, posting date, and reversal date are compared with the run parameters. If the run still shows a proposal without a ledger document, the investigation stays at proposal status and transfer logs; an adjustment should not be inferred from the item count. If a document exists but the expected items are absent, compare the selected run scope and the proposal's reviewed items. The close ticket links the run ID, proposal list, reviewer decisions, transfer result, and generated documents. This distinction prevents a preview list from being reported as a posted valuation and makes repeated runs traceable.

The reviewer also checks that the key date and valuation area match the close calendar. A run for the wrong key date can produce a plausible count while valuing a different reporting cutoff. Export the proposal with run identifier, selected company codes, and status, and tie a sample back to customer items. The transfer operator should not be the person who approved disputed inputs when separation of duties is required. After transfer, inspect the ledger display for adjustment and reversal timing, and review the next period to confirm the reversal did not remain unexpectedly open. These checks make the run record a close artifact another accountant can reproduce. They distinguish a valid proposal awaiting approval from a transfer that failed after approval.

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
