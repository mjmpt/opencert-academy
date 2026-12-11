---
id: cts4fi-l-2.1
exam: cts4fi
exam_version: "official SAP Learning certification page read 2026-12-11 (system based assessment)"
objective_ids: [s4fi-2.1]
lang: en
title: "Creating document types with number ranges"
summary: "Define document types at client level with number ranges, account types allowed, and header controls."
origin: ai-draft
sources:
  - url: https://learning.sap.com/courses/customizing-financial-document-control/explaining-document-types-in-financial-accounting
    title: "Explaining Document Types in FI (SAP Learning)"
    checked: 2026-12-11
    expect: ["document number range defines", "configured at the company code level"]
  - url: https://learning.sap.com/courses/customizing-core-settings-in-financial-accounting-in-sap-s4hana/configuring-the-header-and-line-items-of-financial-accounting-fi-documents
    title: "Configuring Header and Line Items of FI Documents (SAP Learning)"
    checked: 2026-12-11
    expect: ["Document type controls the document header", "maximum of 999 line items"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

The travel expense team needs its own supplier invoice document type so expense postings separate from standard vendor invoices in reporting. The consultant creates the type, assigns a number range interval per company code, restricts allowed account types, and tests posting. Document type creation carries the second heaviest C_TS4FI topic weight.

## What you need to know

### Document types are client level definitions

Document types are defined at the client level and are therefore valid for all company codes. The type controls the document header and differentiates business transactions: vendor invoices, customer invoices, payments, credit memos, and expense variants. Standard delivered types can be changed or copied before creating custom ones. The consultant copies a standard vendor type as the template for the expense variant. Client level means one definition serves every company code inheriting type behaviour uniformly.

Define once at client level. Company codes inherit type behaviour.

### Number ranges are assigned per company code

Each document type must have a number range assigned, maintained at company code level. Intervals must not overlap across document types within a company code, since numbers identify documents uniquely per code, year, and type context. Internal assignment lets the system propose numbers, external assignment transfers numbers from interfaces. The consultant creates a dedicated interval for the expense type in the new company code and tests number proposal at posting. Overlapping intervals are configuration errors that corrupt document identity silently.

Intervals per code must never overlap. Identity depends on it.

### Account types allowed restrict posting combinations

Document type properties list allowed account types: assets, customers, vendors, materials, and G/L accounts. A vendor invoice type allowing vendor and G/L postings prevents customer lines sneaking into payables documents. The expense type allows vendor and G/L only. Restrictions fail fast at entry with clear messages instead of producing malformed documents. Account type discipline is the type level guardrail complements to line item editing controls taught with document structure next.

Allowed account types fail fast on wrong line combinations.

### Header fields can be made required by type

Control data selects whether reference number and document header text are required during entry for the type. Requiring the supplier invoice number in the header enforces audit traceability from payment back to source invoice. The consultant flags reference required for vendor expense postings. Required field choices propagate to every Fiori entry screen using the type. Type design therefore encodes documentation discipline declaratively instead of relying on poster memory.

Required header fields encode traceability discipline by type.

Verification means reading the posted result back through a second view rather than remembering the transaction you entered. For the expense invoice separation request, display the document or balance with a read-only Fiori app or report, then check the fields that grade the task: company code, document type, posting date in the correct period, amounts on the right accounts, and cleared status where clearing applies. Watch the knock-on effects too: a payment run that posts documents but leaves exceptions unexplained, a valuation run whose proposal was never transferred, or an asset acquisition capitalised in the wrong area all pass the initial entry while failing the accounting outcome. Record the document numbers, run identifiers, and displayed balances with dates in the ticket, because on a system based assessment the posted state inside the practice system is the only evidence that counts, and behaviour after your posting is what the grader inspects. Treat the expense invoice separation request as a convergence problem rather than a single transaction: related master data, account determination, document types, and period settings must agree before postings land correctly, and when two views disagree the posted journal truth wins over configuration intentions. Build second-source checks matched to the object type. Company code setup proves itself through assigned chart of accounts and fiscal year variant displays. Document types prove themselves through number ranges and allowed account types. Payment runs prove themselves through proposal contents, exception lists, and cleared items. Asset postings prove themselves through asset master records, depreciation areas, and posted documents. When sources disagree, fix the source layer feeding the mistaken view rather than editing posted results by hand. Record outputs with timestamps, enrol a peer to reproduce your checks without your narration, and only then declare completion. That discipline converts lucky postings into defensible accounting, and under assessment time pressure it also stops the most expensive failure mode of all: moving to the next task while the previous one quietly posted to the wrong period, account, or company code. Keep correction paths in mind while you work, because reversal documents, reset clearings, and reposted corrections preserve audit history far better than silent edits, and graders in practice systems inspect document chains and run logs rather than final balances alone when judging whether a task was performed properly.

## How it works in practice

Create a travel expense vendor document type with its own number range.

1. Copy a standard vendor invoice document type as the template.
2. Restrict allowed account types to vendor and G/L accounts.
3. Require the reference number header field for traceability.
4. Assign a company code number range interval without overlaps.
5. Post a test expense invoice and display the assigned document number.

```bash
SPRO: Financial Accounting > Financial Accounting Global Settings > Document > Document Types
Create: Header control, account types allowed, control data sections
Number ranges: maintain per company code for the type
Test: FB60 vendor invoice posting proposes numbers from the new interval
```

Document type maintenance in customising writes client level definitions copied from standard types for stability. Number range maintenance at company code level supplies identity intervals unique per code. Account type restrictions and required header fields shape entry behaviour immediately. The test posting proves number proposal and validation together in the integrated chain.

| Property | Level | Failure when wrong |
|---|---|---|
| Document type | Client | Types missing in new codes |
| Number range interval | Company code | Overlaps corrupt identity |
| Account types allowed | Client type definition | Malformed line combinations post |
| Required header fields | Client type definition | Source references lost |

## Common pitfalls

- **Defining types per company code.** Types are client level. Define once, inherit everywhere.
- **Overlapping number intervals.** Document identity collides. Partition intervals carefully.
- **Allowing every account type.** Malformed documents post. Restrict to business purpose.
- **Skipping required reference discipline.** Audit trails break at payment time. Require headers.
- **No test posting after creation.** Number proposal failures hide. Post and display.

## Exam focus

- Create document types at client level.
- Assign non-overlapping number ranges per company code.
- Restrict allowed account types by business purpose.
- Require header fields for traceability where needed.

## Summary

- The expense invoice separation request comes first: read current cluster state before changing anything.
- **Document types are client level definitions**: Document types are defined at the client level and are therefore valid for all company codes.
- **Number ranges are assigned per company code**: Each document type must have a number range assigned, maintained at company code level.
- **Account types allowed restrict posting combinations**: Document type properties list allowed account types: assets, customers, vendors, materials, and G/L accounts.
- **Header fields can be made required by type**: Control data selects whether reference number and document header text are required during entry for the type.
- Prove posted state with displayed documents and balances, not entry success alone.
