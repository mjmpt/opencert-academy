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

Verification means reading the posted result back through a second view rather than remembering the transaction you entered. For the disputed customer invoice, display the document or balance with a read-only Fiori app or report, then check the fields that grade the task: company code, document type, posting date in the correct period, amounts on the right accounts, and cleared status where clearing applies. Watch the knock-on effects too: a payment run that posts documents but leaves exceptions unexplained, a valuation run whose proposal was never transferred, or an asset acquisition capitalised in the wrong area all pass the initial entry while failing the accounting outcome. Record the document numbers, run identifiers, and displayed balances with dates in the ticket, because on a system based assessment the posted state inside the practice system is the only evidence that counts, and behaviour after your posting is what the grader inspects. Treat the disputed customer invoice as a convergence problem rather than a single transaction: related master data, account determination, document types, and period settings must agree before postings land correctly, and when two views disagree the posted journal truth wins over configuration intentions. Build second-source checks matched to the object type. Company code setup proves itself through assigned chart of accounts and fiscal year variant displays. Document types prove themselves through number ranges and allowed account types. Payment runs prove themselves through proposal contents, exception lists, and cleared items. Asset postings prove themselves through asset master records, depreciation areas, and posted documents. When sources disagree, fix the source layer feeding the mistaken view rather than editing posted results by hand. Record outputs with timestamps, enrol a peer to reproduce your checks without your narration, and only then declare completion. That discipline converts lucky postings into defensible accounting, and under assessment time pressure it also stops the most expensive failure mode of all: moving to the next task while the previous one quietly posted to the wrong period, account, or company code. Keep correction paths in mind while you work, because reversal documents, reset clearings, and reposted corrections preserve audit history far better than silent edits, and graders in practice systems inspect document chains and run logs rather than final balances alone when judging whether a task was performed properly.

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
