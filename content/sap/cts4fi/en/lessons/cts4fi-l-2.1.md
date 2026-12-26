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

:::brief Scenario
The travel expense team needs its own supplier invoice document type so expense postings separate from standard vendor invoices in reporting. The consultant creates the type, assigns a number range interval per company code, restricts allowed account types, and tests posting. Document type creation carries the second heaviest C_TS4FI topic weight.
:::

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

:::predict A test invoice for company code F240 receives document number 190004812, although the ticket expects the new type ZV and its reserved interval 19. What evidence separates a missing type assignment from a number range interval issue?

Display the saved document header to establish the actual type, company code, year, and number. Then inspect ZV definition and the interval assignment for F240. A standard type in the header points to entry selection or type availability; ZV in the header with an unexpected number points to interval assignment or buffering. Do not infer the cause from the number alone.
:::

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

### Worked example: follow the document type to its number interval

A travel expense document is expected to use type ZT, but the saved test header displays SA. The accountant reports that the number came from the general interval. The consultant first checks the transaction input and saved header because the displayed type is the direct evidence of what was posted. The consultant then verifies that ZT is defined at client level, allows the intended G/L account types, and has an interval assigned for company code F241 and the relevant fiscal year. These are separate checks: a correct interval does not prove that the entry used ZT, and a correct type does not prove its interval is available.

In the sandbox, the team enters a small test using ZT and displays the saved header. The document type, company code, fiscal year, and number are recorded together. If the header still shows SA, the entry default or selection must be corrected. If it shows ZT but the number is outside the reserved range, inspect interval assignment and current number status. The team does not reassign the live interval until the ownership and non-overlap checks are complete. A second reviewer confirms the test in the document display. This evidence-based split avoids solving a selection error by changing number range configuration, which could affect unrelated postings.
:::warning Common pitfalls
- **Defining types per company code.** Types are client level. Define once, inherit everywhere.
- **Overlapping number intervals.** Document identity collides. Partition intervals carefully.
- **Allowing every account type.** Malformed documents post. Restrict to business purpose.
- **Skipping required reference discipline.** Audit trails break at payment time. Require headers.
- **No test posting after creation.** Number proposal failures hide. Post and display.
:::

:::exam-lens Exam focus
- Create document types at client level.
- Assign non-overlapping number ranges per company code.
- Restrict allowed account types by business purpose.
- Require header fields for traceability where needed.
:::

```oca-lab
{
  "id": "cts4fi-21-document-type",
  "title": "Separate document type from number range",
  "type": "branch",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "A test invoice saved with type KR and number 19000821. The change ticket expected ZV and interval 19. The type display shows ZV is defined, but no test yet confirms the company code interval. What should you inspect first?",
      "choices": [
        {
          "label": "Display the saved document header and compare type, company code, and fiscal year with ZV and the interval assignment for that company code.",
          "outcome": "The saved document is tied to its actual interval.",
          "verdict": "best",
          "explain": "A number prefix alone cannot prove which type was used. Establish header identity and interval assignment before changing configuration.",
          "next": "second"
        },
        {
          "label": "Change the number range until the next test number begins with 19.",
          "outcome": "Future postings may now use an unintended range.",
          "verdict": "avoid",
          "explain": "Change the number range until the next test number begins with 19. A number prefix alone cannot prove which type was used. Establish header identity and interval assignment before changing configuration."
        }
      ]
    },
    "second": {
      "prompt": "The saved header confirms ZV, but its number came from an unexpected interval. What is the next check?",
      "choices": [
        {
          "label": "Inspect the ZV interval assignment for that company code and the interval status, then test in the approved environment.",
          "outcome": "The controlled test checks the assigned interval.",
          "verdict": "best",
          "explain": "Posted document identity must remain auditable. Manual reuse does not correct interval configuration."
        },
        {
          "label": "Delete the test document and reuse its number manually.",
          "outcome": "Manual reuse puts document numbering at risk.",
          "verdict": "avoid",
          "explain": "Posted document identity must remain auditable. Manual reuse does not correct interval configuration. Delete the test document and reuse its number manually."
        }
      ]
    }
  }
}
```

### Preserve a discriminating evidence trail

Number range evidence has limits. A number may be buffered, and its visible prefix alone does not establish which configuration row supplied it. The document header identifies the type actually used, while the company code and fiscal year establish the relevant scope. The assigned interval and its current status then explain whether the expected range is available. Preserve the test document number in the ticket and avoid manual renumbering. If the type itself is wrong, correct the entry selection or type availability; if the header is right and the interval is wrong, correct the range assignment through change control.

## Summary

- The expense invoice separation request comes first: read current cluster state before changing anything.
- **Document types are client level definitions**: Document types are defined at the client level and are therefore valid for all company codes.
- **Number ranges are assigned per company code**: Each document type must have a number range assigned, maintained at company code level.
- **Account types allowed restrict posting combinations**: Document type properties list allowed account types: assets, customers, vendors, materials, and G/L accounts.
- **Header fields can be made required by type**: Control data selects whether reference number and document header text are required during entry for the type.
- Prove posted state with displayed documents and balances, not entry success alone.
