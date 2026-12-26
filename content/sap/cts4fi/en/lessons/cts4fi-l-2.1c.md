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

:::brief Scenario
A poster wonders why one vendor invoice splits into several accounting documents and why posting keys refuse wrong account combinations. The consultant explains document principle: header plus up to 999 line items, posting keys controlling account type and debit credit behaviour, and document splitting classifying types for parallel ledger reporting. Structure knowledge underpins every posting task in the exam.
:::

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

:::predict An invoice display shows header type ZI, three G/L lines, and one vendor line. A new line is rejected when an asset account is entered. The document type allows vendor and G/L accounts, and the posting key is valid for an asset account. What does the evidence indicate?

The document type account-type restriction is the leading explanation. A valid asset posting key does not override the header type control. Confirm the rejection message and type configuration, then decide whether the business process needs a different type rather than broadening ZI without approval.
:::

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

### Worked example: verify document splitting and entry fields

Travel posting type ZT is expected to report expenses by profit center. The consultant creates a sandbox document with two expense lines assigned to different profit centers, then inspects the document header and line items. The header records the document identity and posting date; each line carries its own account, amount, and posting key. The splitting classification for ZT is checked against the approved transaction type and variant before the resulting accounting documents are compared. A test document that balances does not by itself prove the intended parallel reporting split occurred.

The travel team also reports that a reference field is missing from its entry screen. The consultant checks field status for the posting key and G/L account, then checks the entry variant used by the team. If the field is suppressed by account or key configuration, changing only the screen variant cannot make it available. If it is optional at the field-status layer but absent from the team's variant, update the variant through review. A new test confirms the reference can be entered and appears in the displayed line item. The ticket captures the type, accounts, profit centers, variant, and resulting documents. This example treats accounting classification and poster experience as connected design issues but uses separate evidence for each, preventing a screen adjustment from hiding a document control problem.
:::warning Common pitfalls
- **Treating documents as journal rows.** Headers carry document facts. Read both levels.
- **Keys mismatched to account types.** Validation chaos follows. Align keys with accounts.
- **Ignoring splitting classification.** Parallel ledgers distort silently. Classify every new type.
- **999 line surprises.** Large imports split documents by design. Plan batch sizes.
- **Unreviewed entry screens.** Posters fight field status daily. Test real entry flows.
:::

:::exam-lens Exam focus
- Explain header and line item document structure.
- Use posting keys to control line account types.
- Classify document types for document splitting.
- Review entry field status in test postings.
:::

```oca-lab
{
  "id": "cts4fi-21c-type-guard",
  "title": "Diagnose an account type rejection",
  "type": "branch",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "Type ZI allows vendor and G/L accounts. A valid asset posting key is rejected on a new line. The error names an account type restriction. What is the first configuration comparison?",
      "choices": [
        {
          "label": "Compare ZI allowed account types with the approved process design, then determine whether this transaction belongs under another type.",
          "outcome": "The team identifies which account types ZI accepts.",
          "verdict": "best",
          "explain": "The error identifies a header type restriction. A posting key change cannot make an asset account an allowed type.",
          "next": "second"
        },
        {
          "label": "Replace the posting key with a different G/L key and retry.",
          "outcome": "The asset posting still faces the document type restriction.",
          "verdict": "avoid",
          "explain": "Replace the posting key with a different G/L key and retry. The error identifies a header type restriction. A posting key change cannot make an asset account an allowed type."
        }
      ]
    },
    "second": {
      "prompt": "The process owner confirms the transaction is an asset acquisition. What evidence closes the diagnosis?",
      "choices": [
        {
          "label": "Record the error, ZI restriction, approved asset process type, and a controlled test using that type.",
          "outcome": "The approved asset process has a reviewable test result.",
          "verdict": "best",
          "explain": "That removes a useful guardrail and broadens the type beyond its stated business purpose."
        },
        {
          "label": "Enable every account type on ZI so all posters can proceed.",
          "outcome": "Unrelated transactions can now use ZI.",
          "verdict": "avoid",
          "explain": "That removes a useful guardrail and broadens the type beyond its stated business purpose. Enable every account type on ZI so all posters can proceed."
        }
      ]
    }
  }
}
```

### Preserve a discriminating evidence trail

A safe test should use a representative transaction in a controlled environment and preserve the rejected attempt as evidence. Compare the account master type, posting key, document type allowed-account list, and exact error text. If the error explicitly identifies the document type restriction, do not weaken that restriction just to suppress the message. Choose a type designed for the transaction and verify the resulting header and lines. This preserves separation between vendor invoice processing and asset acquisition while still addressing the business request.

## Summary

- The splitting vendor invoice comes first: read current cluster state before changing anything.
- **Documents are complete units with header and lines**: SAP S/4HANA follows the document principle: a document is saved for every business transaction posting and remains a complete unit until archived.
- **Posting keys control line behaviour**: Two control keys govern documents: document type in the header and posting key in each line item.
- **Document splitting classification feeds parallel ledgers**: Each document type is classified for document splitting with a transaction type and variant, delivered examples include Vendor Invoice 0300, Customer Invoice 0200, and Payments 1000.
- **Field status and entry variants shape poster experience**: Line item field status, governed by posting key and account type, decides which fields appear required, optional, or suppressed during entry.
- Prove posted state with displayed documents and balances, not entry success alone.
