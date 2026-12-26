---
id: cts4fi-l-3.1c
exam: cts4fi
exam_version: "official SAP Learning certification page read 2026-12-11 (system based assessment)"
objective_ids: [s4fi-3.1]
lang: en
title: "Clearing payables and handling payment differences"
summary: "Clear vendor open items through account clearing and post-with-clearing, and resolve payment differences within tolerances."
origin: ai-draft
sources:
  - url: https://learning.sap.com/courses/customizing-core-settings-in-financial-accounting-in-sap-s4hana/performing-open-item-clearing
    title: "Performing Open Item Clearing (SAP Learning)"
    checked: 2026-12-11
    expect: ["A transaction is cleared when a clearing posting is carried out", "Execute account clearing"]
  - url: https://learning.sap.com/courses/customizing-core-settings-in-financial-accounting-in-sap-s4hana/configuring-payment-terms-and-cash-discounts
    title: "Configuring Payment Terms and Cash Discounts (SAP Learning)"
    checked: 2026-12-11
    expect: ["Terms of payment are conditions agreed upon by business partners", "Cash discount offered for payment of the invoice within a certain period"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
Payments arrive with short payments, bank charges netted off, and duplicate payment references. Clearing must match invoices to payments while parking differences as residual items or difference documents within tolerance limits. The AP accountant clears open items methodically so vendor balances tell the truth. Clearing competence closes the AP lifecycle.
:::

:::predict A 10,000.00 invoice has a 9,840.00 payment and 160.00 still open. Which records distinguish an allowed discount from a short payment?
Inspect invoice terms, payment date, clearing document, difference posting, and remaining vendor item. A supported discount matches terms and date; a residual remains subject to investigation.
:::

## What you need to know

### Clearing closes items by zeroing balances

Open items such as unpaid invoices are incomplete transactions. A transaction is cleared when a clearing posting is carried out for an item or group so the resulting balance of the items is zero. Account clearing offsets selected open items against a payment document. Post with clearing enters payment and clears in one flow. The consultant clears the scenario vendor invoices against the bank payment and inspects zero balances per item. Uncleared stragglers distort ageing reports immediately.

Cleared means the item group balance reached zero through clearing documents.

### Two clearing entry patterns cover most work

Account clearing in the vendor account view selects open items to offset with an already posted payment. Post with clearing creates the clearing document directly from payment entry. Manual clearing suits researched exceptions, mass clearing suits volume runs. The consultant uses account clearing for the short payment exception and post with clearing for routine receipts. Pattern choice follows whether payment documents already exist or are being created in the flow.

Existing payment documents clear by account. New payments clear while posting.

### Payment differences resolve within tolerances

Short payments, deductions, and exchange differences arise at clearing. The system considers difference groupings and requires differences within tolerance limits for automatic handling. Exceeding tolerances forces manual difference documents or residual items with reason codes. The consultant posts the bank charge difference to its expense account with a reason instead of forcing the vendor balance. Tolerance governance decides which differences automation may absorb silently versus accountant attention.

Tolerances bound automatic difference handling. Exceptions need documents.

### Resetting clearing restores items for correction

Wrong clearings reverse through reset clearing, reopening items for correct allocation. Reset preserves audit trail through reversal documents rather than deleting history. The consultant resets a misallocated payment and re clears correctly with evidence in both documents. Clearing literacy includes undo behaviour because high volume guarantees occasional misallocations. Vendor balance displays after reset prove items reopened before reclearing begins.

Reset clearing reopens items auditable. History survives corrections.

Verification means reading the posted result back through a second view rather than remembering the transaction you entered. For the short payment mystery, display the document or balance with a read-only Fiori app or report, then check the fields that grade the task: company code, document type, posting date in the correct period, amounts on the right accounts, and cleared status where clearing applies. Watch the knock-on effects too: a payment run that posts documents but leaves exceptions unexplained, a valuation run whose proposal was never transferred, or an asset acquisition capitalised in the wrong area all pass the initial entry while failing the accounting outcome. Record the document numbers, run identifiers, and displayed balances with dates in the ticket, because on a system based assessment the posted state inside the practice system is the only evidence that counts, and behaviour after your posting is what the grader inspects. Treat the short payment mystery as a convergence problem rather than a single transaction: related master data, account determination, document types, and period settings must agree before postings land correctly, and when two views disagree the posted journal truth wins over configuration intentions. Build second-source checks matched to the object type. Company code setup proves itself through assigned chart of accounts and fiscal year variant displays. Document types prove themselves through number ranges and allowed account types. Payment runs prove themselves through proposal contents, exception lists, and cleared items. Asset postings prove themselves through asset master records, depreciation areas, and posted documents. When sources disagree, fix the source layer feeding the mistaken view rather than editing posted results by hand. Record outputs with timestamps, enrol a peer to reproduce your checks without your narration, and only then declare completion. That discipline converts lucky postings into defensible accounting, and under assessment time pressure it also stops the most expensive failure mode of all: moving to the next task while the previous one quietly posted to the wrong period, account, or company code. Keep correction paths in mind while you work, because reversal documents, reset clearings, and reposted corrections preserve audit history far better than silent edits, and graders in practice systems inspect document chains and run logs rather than final balances alone when judging whether a task was performed properly.

## How it works in practice

Clear vendor items against payments and resolve a short payment difference.

1. Display vendor open items and select matching invoices.
2. Clear items against the payment document by account clearing.
3. Handle the short payment as a difference posting with reason.
4. Reset a deliberately misallocated clearing and redo it correctly.
5. Verify vendor balance zeroed for cleared items with history intact.

```bash
F-44 or account clearing: select open items, enter payment document
Post with clearing: F-53 outgoing payment clears selected invoices
Display vendor balance: cleared items show clearing document references
Reset clearing: reverse allocation and items reopen
```

Account clearing offsets existing payment documents against selected open items until balances zero. Post with clearing merges payment entry and allocation for routine flows. Difference postings attach expense accounts and reasons to short amounts instead of corrupting vendor balances. Reset clearing demonstrates auditable correction by reopening items through reversal documents.

| Pattern | Payment exists first | Best for |
|---|---|---|
| Account clearing | Yes | Researched exceptions |
| Post with clearing | Created in flow | Routine payments |
| Difference posting | Short amount present | Charges and deductions |
| Reset clearing | Wrong allocation made | Auditable correction |

:::warning Common pitfalls
- **Force clearing unbalanced items.** Differences hide in vendor balances. Post them explicitly.
- **Ignoring tolerance excess.** Automation limits exist for protection. Handle exceptions manually.
- **Deleting wrong clearings.** History must survive. Reset through reversals.
- **Clearing without item selection proof.** Wrong invoices close. Verify selections.
- **Residual items without reasons.** Auditors reopen mysteries later. Document deductions.
:::

:::exam-lens Exam focus
- Clear open items by account clearing and post with clearing.
- Post payment differences within tolerance rules.
- Reset clearings for auditable corrections.
- Verify vendor balances reach true zero states.
:::

```oca-lab
{
  "id": "sapcts4fi-3-1c-branch",
  "type": "branch",
  "title": "Investigate a short payment",
  "start": "review",
  "nodes": {
    "review": {
      "prompt": "A 10,000.00 invoice has a 9,840.00 payment and 160.00 still open. Which records distinguish an allowed discount from a short payment?",
      "choices": [
        {
          "label": "Write off 160.00 because it is small.",
          "verdict": "avoid",
          "outcome": "The open amount has been classified before checking eligibility.",
          "explain": "A small difference still needs support and approved treatment."
        },
        {
          "label": "Compare payment date and terms, then inspect clearing and residual status.",
          "verdict": "best",
          "outcome": "The reviewer can compare the actual payment date with the discount window.",
          "explain": "Terms and the clearing record establish entitlement and settlement.",
          "next": "resolve"
        }
      ]
    },
    "resolve": {
      "prompt": "The customer paid after the discount deadline. No exception is approved. How should the analyst handle the outstanding 160.00?",
      "choices": [
        {
          "label": "Keep it open for follow-up and link the invoice, payment date and terms.",
          "verdict": "best",
          "outcome": "Collections can trace the remaining balance.",
          "explain": "The late payment does not establish entitlement to a discount. Any adjustment needs its own authority."
        },
        {
          "label": "Clear the difference as a discount because the payment was close to the total.",
          "verdict": "avoid",
          "outcome": "The customer balance is reduced without supporting terms.",
          "explain": "The size of the difference does not extend the discount window."
        }
      ]
    }
  }
}
```

## Summary

- The short payment mystery comes first: read current cluster state before changing anything.
- **Clearing closes items by zeroing balances**: Open items such as unpaid invoices are incomplete transactions.
- **Two clearing entry patterns cover most work**: Account clearing in the vendor account view selects open items to offset with an already posted payment.
- **Payment differences resolve within tolerances**: Short payments, deductions, and exchange differences arise at clearing.
- **Resetting clearing restores items for correction**: Wrong clearings reverse through reset clearing, reopening items for correct allocation.
- Prove posted state with displayed documents and balances, not entry success alone.
