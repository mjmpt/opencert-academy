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

An AP clerk pays a supplier 9,840.00 against an invoice for 10,000.00 and reports that the remaining 160.00 may be a discount. The clearing display shows the invoice and payment linked, but the residual item remains open. The analyst starts with payment terms and the document date, then compares the actual payment date with the discount window. A difference equal to the allowed discount supports a discount interpretation, but the payment amount alone does not establish that the discount was authorized. The analyst reviews the payment advice, bank statement, and configured tolerances. If the terms permit the reduction and the payment is within the window, the remaining balance may be processed according to the agreed clearing method. If not, the difference must be treated under the approved tolerance or reason-code process rather than silently written off. The test record includes the original invoice, incoming payment document, clearing document, and any residual or difference posting. When a clearing was applied incorrectly, the reset clearing function restores the items for correction; it does not erase the original payment. The analyst then reapplies the payment with the correct reference and checks that the invoice and payment statuses match the intended result. This evidence trail distinguishes a permitted discount from an unresolved short payment and protects the supplier account from an unsupported balance adjustment.

Before posting a difference, the analyst also confirms whether the payment reference identifies one invoice or several open items. A supplier may send one payment for multiple invoices, and an unapplied remainder can result from an incomplete selection rather than a discount. Review every selected item, not just the largest invoice. Retain the bank statement line and remittance advice with the payment document. If an amount is within configured tolerances, record its reason and permitted treatment; if it exceeds tolerance, route it for approval. Repeat the test with the same references in a controlled client, then display the vendor balance again. This second check proves which items were reopened or cleared and that no unrelated open item was consumed.

 The payment reason code and clearing reference are retained with the evidence so a later reviewer can distinguish a commercial deduction from an arithmetic remainder. The approval is tied to the exact document and amount, not the supplier account generally.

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
