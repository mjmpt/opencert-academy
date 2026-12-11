---
id: cts4fi-l-2.1c
exam: cts4fi
exam_version: "official SAP Learning certification page read 2026-12-11 (system based assessment)"
objective_ids: [s4fi-2.1]
lang: en
title: "FI document structure: header, line items, and posting keys"
summary: "Understand document header and line item structure, posting keys, and document splitting classification."
origin: ai-draft
sources:
  - url: https://learning.sap.com/courses/customizing-core-settings-in-financial-accounting-in-sap-s4hana/configuring-the-header-and-line-items-of-financial-accounting-fi-documents
    title: "Configuring Header and Line Items of FI Documents (SAP Learning)"
    checked: 2026-12-11
    expect: ["Document type controls the document header", "maximum of 999 line items"]
  - url: https://learning.sap.com/courses/customizing-financial-document-control/explaining-document-types-in-financial-accounting
    title: "Explaining Document Types in FI (SAP Learning)"
    checked: 2026-12-11
    expect: ["document number range defines", "configured at the company code level"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A poster wonders why one vendor invoice splits into several accounting documents and why posting keys refuse wrong account combinations. The consultant explains document principle: header plus up to 999 line items, posting keys controlling account type and debit credit behaviour, and document splitting classifying types for parallel ledger reporting. Structure knowledge underpins every posting task in the exam.

## What you need to know

### Documents are complete units with header and lines

SAP S/4HANA follows the document principle: a document is saved for every business transaction posting and remains a complete unit until archived. Every document carries a header with document number, company code, fiscal year, posting date, and document type, plus line items between two and a maximum of 999. Header data applies to the whole document, line data to individual accounts. This structure is why FI balances always trace to documents rather than anonymous journal totals. The consultant uses header discipline when designing entry screens and reports for the exam practice system.

Header for document facts. Lines for account facts. Always both.

### Posting keys control line behaviour

Two control keys govern documents: document type in the header and posting key in each line item. Posting keys determine account type, debit or credit posting indicator handling, and required entry fields per line. Vendor invoice lines use vendor posting keys for the payable line and G/L keys for expense lines. Wrong keys fail validation or misclassify accounts immediately. The consultant reviews keys in test postings after type creation to confirm account types allowed and keys agree harmoniously.

Posting keys pick account kinds per line. Header type picks the document family.

### Document splitting classification feeds parallel ledgers

Each document type is classified for document splitting with a transaction type and variant, delivered examples include Vendor Invoice 0300, Customer Invoice 0200, and Payments 1000. Classification ensures documents split correctly across ledger and accounting principle views required by parallel accounting. Creating a new document type updates the classification table automatically, and the consultant assigns transaction and variant deliberately. Unclassified or misclassified types corrupt parallel ledger distributions that finance later reconciles painfully.

Classification at type creation protects parallel reporting later.

### Field status and entry variants shape poster experience

Line item field status, governed by posting key and account type, decides which fields appear required, optional, or suppressed during entry. Entry variants and templates accelerate repetitive posters without changing validation outcomes. The consultant verifies the expense entry screen shows account assignment and reference fields sensibly for travel posters. Field status mistakes create either cluttered screens that invite errors or missing fields that block legitimate postings. Screen design is configuration, reviewed in practice postings.

Field status decides what posters see. Review real entry screens.

Verification means reading the posted result back through a second view rather than remembering the transaction you entered. For the splitting vendor invoice, display the document or balance with a read-only Fiori app or report, then check the fields that grade the task: company code, document type, posting date in the correct period, amounts on the right accounts, and cleared status where clearing applies. Watch the knock-on effects too: a payment run that posts documents but leaves exceptions unexplained, a valuation run whose proposal was never transferred, or an asset acquisition capitalised in the wrong area all pass the initial entry while failing the accounting outcome. Record the document numbers, run identifiers, and displayed balances with dates in the ticket, because on a system based assessment the posted state inside the practice system is the only evidence that counts, and behaviour after your posting is what the grader inspects. Treat the splitting vendor invoice as a convergence problem rather than a single transaction: related master data, account determination, document types, and period settings must agree before postings land correctly, and when two views disagree the posted journal truth wins over configuration intentions. Build second-source checks matched to the object type. Company code setup proves itself through assigned chart of accounts and fiscal year variant displays. Document types prove themselves through number ranges and allowed account types. Payment runs prove themselves through proposal contents, exception lists, and cleared items. Asset postings prove themselves through asset master records, depreciation areas, and posted documents. When sources disagree, fix the source layer feeding the mistaken view rather than editing posted results by hand. Record outputs with timestamps, enrol a peer to reproduce your checks without your narration, and only then declare completion. That discipline converts lucky postings into defensible accounting, and under assessment time pressure it also stops the most expensive failure mode of all: moving to the next task while the previous one quietly posted to the wrong period, account, or company code. Keep correction paths in mind while you work, because reversal documents, reset clearings, and reposted corrections preserve audit history far better than silent edits, and graders in practice systems inspect document chains and run logs rather than final balances alone when judging whether a task was performed properly.

## How it works in practice

Verify document structure behaviour with test postings across types.

1. Post a vendor invoice and inspect header plus line item structure.
2. Confirm posting keys enforce vendor versus G/L account types per line.
3. Check document splitting classification for the new expense type.
4. Review entry screen field status for the expense posting channel.
5. Display the posted document and trace header to lines.

```bash
FB60 vendor invoice: header type RE style with vendor and expense lines
Display document: document number, company code, fiscal year identity fields
Classification table: Assign FI document type for document splitting shows Vendor Invoice 0300 Standard variant
```

Document display proves the identity triple of number, company code, and fiscal year on the header. Line items show posting keys driving account type behaviour per line. Splitting classification table confirms the new type carries transaction and variant assignments before parallel postings rely on it. Entry screen review completes structure verification from poster perspective.

| Element | Governs | Exam behaviour |
|---|---|---|
| Document header | Type, dates, currency facts | Applies to whole document |
| Line items | Account, amount, posting key | Debit credit per line |
| Posting key | Account type and fields | Validation at entry |
| Splitting classification | Ledger distribution | Parallel reporting split |

## Common pitfalls

- **Treating documents as journal rows.** Headers carry document facts. Read both levels.
- **Keys mismatched to account types.** Validation chaos follows. Align keys with accounts.
- **Ignoring splitting classification.** Parallel ledgers distort silently. Classify every new type.
- **999 line surprises.** Large imports split documents by design. Plan batch sizes.
- **Unreviewed entry screens.** Posters fight field status daily. Test real entry flows.

## Exam focus

- Explain header and line item document structure.
- Use posting keys to control line account types.
- Classify document types for document splitting.
- Review entry field status in test postings.

## Summary

- The splitting vendor invoice comes first: read current cluster state before changing anything.
- **Documents are complete units with header and lines**: SAP S/4HANA follows the document principle: a document is saved for every business transaction posting and remains a complete unit until archived.
- **Posting keys control line behaviour**: Two control keys govern documents: document type in the header and posting key in each line item.
- **Document splitting classification feeds parallel ledgers**: Each document type is classified for document splitting with a transaction type and variant, delivered examples include Vendor Invoice 0300, Customer Invoice 0200, and Payments 1000.
- **Field status and entry variants shape poster experience**: Line item field status, governed by posting key and account type, decides which fields appear required, optional, or suppressed during entry.
- Prove posted state with displayed documents and balances, not entry success alone.
