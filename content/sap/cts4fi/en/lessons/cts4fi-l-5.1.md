---
id: cts4fi-l-5.1
exam: cts4fi
exam_version: "official SAP Learning certification page read 2026-12-11 (system based assessment)"
objective_ids: [s4fi-5.1]
lang: en
title: "Accounts receivable: customer invoicing and open items"
summary: "Post customer invoices through billing integration and manual entry, and manage customer open items."
origin: ai-draft
sources:
  - url: https://learning.sap.com/courses/customizing-core-settings-in-financial-accounting-in-sap-s4hana/configuring-the-header-and-line-items-of-financial-accounting-fi-documents
    title: "Configuring Header and Line Items of FI Documents (SAP Learning)"
    checked: 2026-12-11
    expect: ["Document type controls the document header", "maximum of 999 line items"]
  - url: https://learning.sap.com/courses/customizing-core-settings-in-financial-accounting-in-sap-s4hana/performing-open-item-clearing
    title: "Performing Open Item Clearing (SAP Learning)"
    checked: 2026-12-11
    expect: ["A transaction is cleared when a clearing posting is carried out", "Execute account clearing"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
Sales invoices flow from billing while the AR accountant also posts manual debit memos. Customers dispute two invoices and payment behaviour varies. The consultant posts customer invoices accurately, traces open items, and understands reconciliation from the customer side. AR processes mirror AP mechanics with customer specific consequences for credit and collections.
:::

:::predict An invoice, credit memo, payment, and unrelated debit memo share a customer account. What document relationships establish which items may be cleared?

Compare customer, company code, references, amounts, delivery evidence, and clearing relationships. A coincidental net amount does not support clearing.
:::

## What you need to know

### Customer invoices create receivable open items

Posting a customer invoice debits the customer reconciliation account and credits revenue, tax, and related lines per integration configuration. Billing integration from sales processes proposes most invoice lines automatically, while manual customer invoices enter through AR transactions for memos and corrections. The consultant posts a manual service invoice and inspects tax and revenue lines before saving. Every customer invoice becomes an open item driving payment expectations, credit exposure, and dunning ageing.

Invoices birth receivables on reconciliation accounts.

### Customer master data shapes invoice behaviour

Payment terms, tolerance groups, reconciliation account assignment, and dunning data live on customer master records. Terms stamp due dates exactly as vendor terms do on the payable side. The consultant verifies a new customer record carries terms and reconciliation assignment before first invoicing. Master data gaps surface as wrong terms, blocked postings, or dunning failures. AR setup discipline mirrors AP vendor discipline taught earlier, with credit consequences added.

Customer masters carry terms and dunning instructions.

### Open item management reveals payment reality

Customer open item lists age receivables from due dates, distinguishing current from overdue exposure feeding value adjustments. Partial payments leave remainders open with clearing references. The consultant reviews the ageing list feeding the valuation lessons and identifies dispute items for clarification. Open item hygiene is collections infrastructure: nobody chases what reports hide. Exam tasks navigate open items to verify invoice and payment states precisely.

Aging lists convert invoices into collection priorities.

### Credit memos and returns correct customer balances

Credit memos for returns and price corrections post as negative receivables clearing original items through clearing relationships. The consultant posts a return credit memo linked to the original invoice for audit clarity. Corrections as new documents preserve history better than edits. Credit memo discipline connects AR to sales returns processes while keeping customer balances truthful. Unlinked corrections become dispute fuel at payment time.

Corrections post as linked credit documents, never edits.

A customer account contains an invoice for 12,400.00, a credit memo for 900.00, a payment for 11,500.00, and a debit memo for 300.00. The clerk wants to clear all four items because the invoice and payment appear to net after the credit memo. Before clearing, the accountant checks document relationships, references, company code, currency, and posting dates. The credit memo refers to the invoice, while the payment advice identifies the invoice and credit memo as the intended settlement. The debit memo has a different reference and concerns a separate service charge. It must not be pulled into the same clearing set merely because it belongs to the same customer. The open-item display shows the invoice and credit memo as eligible, and the payment amount covers their net balance. The accountant simulates clearing and checks the proposed residual and any difference posting. If the simulation leaves the debit memo open, that may be the correct result. The posted clearing document then links the selected items, and a fresh open-item display confirms their statuses. If the payment lacks a reliable reference, the accountant researches the remittance details before matching it. This example demonstrates that account identity alone is insufficient to determine which items belong together. References, amounts, currencies, and business purpose establish the clearing group, while the resulting clearing document proves what was actually closed.

The accountant also checks whether the credit memo is an invoice-related correction or an independent claim before including it in a clearing group. A linked credit memo can reduce the amount due against its referenced invoice, but an unrelated debit memo may remain outstanding even when it belongs to the same customer. Compare the clearing screen's proposed balance with remittance advice and document references. If the proposal produces a residual, record the reason and route it under tolerance policy; do not force the balance to zero with an unexplained difference. After posting, refresh the customer line-item display to confirm the expected items show a clearing document and the unrelated item remains open. This provides a second evidence source beyond entry-screen arithmetic and supports later dispute resolution.

## How it works in practice

Post customer invoices and manage their open item lifecycle.

1. Post a billing integrated customer invoice and inspect lines.
2. Post a manual service invoice through AR entry.
3. Display customer open items sorted into an ageing view.
4. Post a credit memo linked to a returned delivery invoice.
5. Verify customer balance equals open items net of credit memos.

```bash
FB70 customer invoice entry with revenue and tax lines
Customer display: open items list with due dates and ageing buckets
Credit memo posting: negative receivable linked to original invoice
Balance proof: customer account balance equals open items sum
```

Integrated posting shows billing proposed lines requiring review before save. Manual entry demonstrates AR transaction handling for non billing invoices. Open item ageing converts posted invoices into collection views feeding valuation. Credit memo linkage preserves correction history. Balance proof ties customer account totals to item sums, the subledger integrity check from AP lessons mirrored.

| Invoice source | Line proposal | Accountant duty |
|---|---|---|
| Billing integration | Sales process proposes lines | Review and release |
| Manual AR entry | Accountant keys lines | Accuracy fully owned |
| Credit memo | Negative receivable document | Link to original business |
| Open item list | Ageing by due date | Collections prioritisation |

:::warning Common pitfalls
- **Unreviewed billing proposals.** Interface errors become receivables. Inspect lines.
- **Customer masters incomplete.** Terms and dunning fail downstream. Complete setup first.
- **Corrections as edits.** History breaks. Post linked credit memos.
- **Ageing lists never reviewed.** Overdue exposure hides. Work ageing weekly.
- **Credit exposure ignored at invoicing.** Receivables grow beyond limits. Check credit data.
:::

:::exam-lens Exam focus
- Post customer invoices integrated and manual.
- Maintain customer master terms and assignments.
- Manage open items through ageing views.
- Post linked credit memos for corrections.
:::

## Summary

- The disputed customer invoice comes first: read current cluster state before changing anything.
- **Customer invoices create receivable open items**: Posting a customer invoice debits the customer reconciliation account and credits revenue, tax, and related lines per integration configuration.
- **Customer master data shapes invoice behaviour**: Payment terms, tolerance groups, reconciliation account assignment, and dunning data live on customer master records.
- **Open item management reveals payment reality**: Customer open item lists age receivables from due dates, distinguishing current from overdue exposure feeding value adjustments.
- **Credit memos and returns correct customer balances**: Credit memos for returns and price corrections post as negative receivables clearing original items through clearing relationships.
- Prove posted state with displayed documents and balances, not entry success alone.
