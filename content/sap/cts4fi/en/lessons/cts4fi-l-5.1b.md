---
id: cts4fi-l-5.1b
exam: cts4fi
exam_version: "official SAP Learning certification page read 2026-12-11 (system based assessment)"
objective_ids: [s4fi-5.1]
lang: en
title: "Incoming payments, clearing, and dunning readiness"
summary: "Clear customer payments including partial, residual, and difference handling, and prepare dunning data."
origin: ai-draft
sources:
  - url: https://learning.sap.com/courses/customizing-core-settings-in-financial-accounting-in-sap-s4hana/performing-open-item-clearing
    title: "Performing Open Item Clearing (SAP Learning)"
    checked: 2026-12-11
    expect: ["A transaction is cleared when a clearing posting is carried out", "Execute account clearing"]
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
A customer pays one invoice fully, short pays another deducting damages, and leaves a third overdue into dunning territory. The AR accountant clears each pattern correctly so balances support collection actions and valuation runs. Incoming payment clearing is where AR accuracy becomes cash reality.
:::

## What you need to know

### Incoming payments clear selected customer items

Post with clearing enters receipt and clears nominated customer invoices in one action for routine receipts. Account clearing offsets existing payment documents against open items for researched allocations. The consultant clears the fully paid invoice and watches its item close with clearing document reference. Correct allocation keeps customer balances and ageing truthful for every later process. Misallocations poison dunning and valuation runs downstream.

Allocate receipts to the exact invoices they settle.

### Partial and residual payments keep remainders visible

Short payments leave residual open items when accountants choose to keep remainders collectible, or difference documents when deductions are accepted finally. Residual items stay open for follow up collection while the paid portion closes. The consultant posts the damages deduction as a difference with reason and leaves any disputed remainder open. Choice between residual and difference encodes collection intent accounting readers must understand at a glance.

Residuals stay collectible. Differences close accepted deductions.

### Payment differences mirror payable tolerance logic

Underpayments, bank charges, and exchange differences at clearing follow tolerance evaluation similar to AP differences. Within tolerance automation or guided posting resolves differences to configured accounts. Beyond tolerance, manual difference documents with reasons protect floor truth. The consultant documents the damages deduction reason code attached to the clearing. Difference governance is identical discipline on both ledgers by design.

Tolerances govern automatic difference postings on both sides.

### Dunning readiness starts with clean open items

Dunning programmes read overdue open items, customer dunning data, and charge configurations to issue payment reminders escalating over levels. Dirty clearings and disputed items without clarification stall dunning credibility. The consultant prepares the overdue customer for dunning by ensuring items are genuinely overdue, undisputed, and correctly addressed. Valuation adjustments and dunning run in parallel conversations with the same customers from different risk angles.

Dunning trusts clean ageing. Prepare items before programmes run it.

Verification means reading the posted result back through a second view rather than remembering the transaction you entered. For the short paid customer, display the document or balance with a read-only Fiori app or report, then check the fields that grade the task: company code, document type, posting date in the correct period, amounts on the right accounts, and cleared status where clearing applies. Watch the knock-on effects too: a payment run that posts documents but leaves exceptions unexplained, a valuation run whose proposal was never transferred, or an asset acquisition capitalised in the wrong area all pass the initial entry while failing the accounting outcome. Record the document numbers, run identifiers, and displayed balances with dates in the ticket, because on a system based assessment the posted state inside the practice system is the only evidence that counts, and behaviour after your posting is what the grader inspects. Treat the short paid customer as a convergence problem rather than a single transaction: related master data, account determination, document types, and period settings must agree before postings land correctly, and when two views disagree the posted journal truth wins over configuration intentions. Build second-source checks matched to the object type. Company code setup proves itself through assigned chart of accounts and fiscal year variant displays. Document types prove themselves through number ranges and allowed account types. Payment runs prove themselves through proposal contents, exception lists, and cleared items. Asset postings prove themselves through asset master records, depreciation areas, and posted documents. When sources disagree, fix the source layer feeding the mistaken view rather than editing posted results by hand. Record outputs with timestamps, enrol a peer to reproduce your checks without your narration, and only then declare completion. That discipline converts lucky postings into defensible accounting, and under assessment time pressure it also stops the most expensive failure mode of all: moving to the next task while the previous one quietly posted to the wrong period, account, or company code. Keep correction paths in mind while you work, because reversal documents, reset clearings, and reposted corrections preserve audit history far better than silent edits, and graders in practice systems inspect document chains and run logs rather than final balances alone when judging whether a task was performed properly.

## How it works in practice

Clear three customer payment patterns and ready one account for dunning.

1. Clear a fully paid invoice by post with clearing.
2. Post a short payment with deduction difference and reason.
3. Leave a disputed remainder as residual open item.
4. Display ageing and confirm the overdue item stands alone.
5. Verify customer balance reflects closed, residual, and open items correctly.

```bash
F-28 incoming payment with clearing selection of customer invoices
Short payment: difference document with damage deduction reason code
Residual item: remainder stays open with original due date
Ageing display: overdue item isolated for dunning preparation
```

Post with clearing closes fully paid invoices in the receipt flow. Difference postings recognise accepted deductions with reason codes instead of corrupting customer balances. Residual remainders remain visible open items preserving collection rights. Ageing display isolates genuinely overdue items so dunning and valuation processes read clean inputs.

| Pattern | Remainder state | Follow up |
|---|---|---|
| Full payment | Closed | None needed |
| Short payment accepted | Difference document | Reason code archived |
| Residual disputed | Open remainder | Collection follow up |
| Overdue undisputed | Open ageing item | Dunning programme input |

:::warning Common pitfalls
- **Allocating receipts to wrong invoices.** Ageing and dunning corrupt. Select deliberately.
- **Differences forced into balances.** Customer truth breaks. Post differences explicitly.
- **Residuals without follow up owners.** Collectables age forgotten. Assign actions.
- **Dunning dirty items.** False reminders damage credibility. Clarify disputes first.
- **Payments without clearing references.** Items stay open wrongly. Link documents always.
:::

:::exam-lens Exam focus
- Clear incoming payments by post with clearing and account clearing.
- Handle partial, residual, and difference settlements.
- Apply reason codes to accepted deductions.
- Prepare clean ageing inputs for dunning and valuation.
:::


For the receipt case, reconcile three records before choosing a treatment: the bank amount, the remittance advice, and the customer open-item list. A bank credit proves cash arrived, but it does not identify which invoice the customer intended to settle. If the advice names two invoices and one disputed delivery, preserve that allocation evidence with the clearing reference. A residual item keeps the unresolved claim visible for collection follow-up. A difference posting is appropriate only when the deduction is accepted under policy and its reason is recorded. Do not let a tolerance setting silently decide a commercial dispute. After posting, compare the cleared amount and residual amount with the original receivable, then confirm ageing uses the remaining item as intended. This review separates a genuine short payment from a bank fee or an unapplied receipt, which can look similar in a total balance but require different follow-up.

:::predict The customer receipt is 9,700, the selected invoice is 10,000, the customer claims a 300 delivery dispute, and a second invoice for 4,200 is fully settled; which clearing treatment preserves both the accepted deduction and the disputed balance?
Record the fully paid invoice as cleared. For the 300 dispute, retain a residual open item with a documented collection owner until the claim is resolved, rather than posting an accepted difference without evidence. Verify both invoice references and the remaining customer balance in the item display.
:::

## Summary

- The short paid customer comes first: read current cluster state before changing anything.
- **Incoming payments clear selected customer items**: Post with clearing enters receipt and clears nominated customer invoices in one action for routine receipts.
- **Partial and residual payments keep remainders visible**: Short payments leave residual open items when accountants choose to keep remainders collectible, or difference documents when deductions are accepted finally.
- **Payment differences mirror payable tolerance logic**: Underpayments, bank charges, and exchange differences at clearing follow tolerance evaluation similar to AP differences.
- **Dunning readiness starts with clean open items**: Dunning programmes read overdue open items, customer dunning data, and charge configurations to issue payment reminders escalating over levels.
- Prove posted state with displayed documents and balances, not entry success alone.
