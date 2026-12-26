---
id: cts4fi-l-2.1b
exam: cts4fi
exam_version: "official SAP Learning certification page read 2026-12-11 (system based assessment)"
objective_ids: [s4fi-2.1]
lang: en
title: "Document type controls: reversals, net documents, and checks"
summary: "Configure reversal document types, net document handling, customer vendor checks, and negative posting rules."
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
A misposted vendor invoice must be reversed cleanly, and the reversal lands with the wrong type and discount handling. The consultant reviews reversal type assignment, net document behaviour for vendor invoices, negative posting allowance, and customer vendor checks in type properties. Control data separates careful implementations from copy paste defaults.
:::

## What you need to know

### Reversal document type governs undo postings

The reverse document type field names the type proposed when a document of this type is reversed. Without explicit assignment, the system reuses the posted document type for reversal. Dedicated reversal types let reporting distinguish original business from correction activity. The consultant sets the expense reversal type so corrections report separately from live expense volume. Reversal design preserves audit clarity: every correction remains traceable as correction rather than masquerading as new business.

Reversal types keep corrections visibly corrections in reporting.

### Net document type deducts cash discounts automatically

Selecting the net document type indicator, valid for vendor invoices, reduces the amount due by the cash discount amount from payment terms. Gross posting instead carries discount at payment clearing time. The choice changes payable balances and discount accounts behaviour. The consultant confirms the expense type uses gross handling because expenses settle through employee channels differently. Net versus gross is an accounting policy encoded per type, with balance sheet consequences examiners probe.

Net types deduct discount at invoice time. Gross types handle it at payment.

### Customer vendor check limits mixed party documents

The cust/vend check restricts a document to one customer or one vendor across lines, allowing multiple lines for the same party. The consultant enables it on the expense type so mixed payees cannot post accidentally. Intercompany posting and trading partner flags beside it control cross company scenarios. Control flags collectively encode document integrity rules the entry screens enforce in real time. Type level checks outperform procedure documents because the system refuses bad shapes immediately.

Party checks refuse mixed party documents at entry time.

### Negative postings and intercompany flags complete controls

Negative postings permitted allows line items entered as negative values, a technique some interfaces and reversals rely on. Inter-company postings permit cross company code documents where business processes demand them. Enter trading partner requires the trading partner field during entry for consolidation clarity. The consultant leaves negative postings off for manual expense entry while enabling trading partner entry for group reporting. Flag combinations per type reflect processing channels that will use the type.

Control flags follow processing channel design, not habit.

:::predict A vendor invoice was reversed with the original document type and the correction report counts it as ordinary invoice volume. The reversal document is visible, the original type has a blank reverse-type field, and net document is not selected. Which control explains the reporting result?

The blank reverse document type explains why reversal reused the original type. Net document handling affects discount timing and does not select the reversal type. Verify the displayed reversal header, then review the type control and test the proposed correction type in a nonproduction case.
:::

## How it works in practice

Tune control data on the expense document type for clean reversals.

1. Set the dedicated reversal document type for expense corrections.
2. Confirm gross discount handling matches expense settlement policy.
3. Enable the customer vendor check for single payee documents.
4. Review negative posting and trading partner flags against channel needs.
5. Post and reverse a test document to observe type behaviour.

```bash
Document type display: Properties and Control data sections side by side
Reverse test document: FB08 or Fiori reverse action proposes the reversal type
Check: Reversal document header shows new type and negative signs handled by system
```

Reverse type assignment appears in type properties and drives proposal behaviour at reversal time. Net indicator absence keeps expense payables gross until settlement. Party check refusal can be demonstrated with a mixed party test entry. The reversal transaction proves control data behaviour end to end rather than by reading flags alone.

| Flag | Behaviour | Choose when |
|---|---|---|
| Reverse document type | Proposed type on reversal | Corrections need separate reporting |
| Net document type | Discount deducted at invoice | Vendor discount policy at posting |
| Cust/vend check | One party per document | Payee integrity matters |
| Negative postings | Negative line entry allowed | Interface posting patterns |

### Worked example: exercise reversal controls with separate cases

The AP team needs a distinct document type for reversing a travel supplier invoice, while its discount policy recognizes cash discounts at payment. In a sandbox, the consultant posts a small vendor invoice with the intended type and checks the reverse-type field before using the reversal transaction. The reversal is performed once, and both headers are displayed to confirm the proposed type and reference link. The original remains available as part of the document chain. The consultant records the reversal type and posting dates instead of inferring correct behavior from a changed vendor balance alone.

A different test checks net handling. The invoice is expected to remain gross at posting, so the consultant confirms the net document indicator is not selected and verifies the payment terms retain the discount window. A mixed-party test attempts to place a customer and vendor on one document while the customer/vendor check is active; the system rejects the second party. Finally, negative posting permission is reviewed against the interface requirement because a manual user's needs may differ from an integration channel. Each flag is evaluated with its own test and expected evidence. A successful reversal does not prove discount behavior or mixed-party restrictions. This separation makes the control review useful to AP operations and prevents a collection of document-type settings from being treated as one undifferentiated switch.
:::warning Common pitfalls
- **Default reversal types everywhere.** Corrections hide inside business volume. Assign dedicated types.
- **Net handling copied blindly.** Discount timing changes balances. Match policy per type.
- **Party checks disabled casually.** Mixed party documents slip through. Enable where integrity matters.
- **Negative postings left open.** Manual entry errors invert amounts. Restrict by channel.
- **Flags without test reversals.** Behaviour surprises at correction time. Reverse test documents.
:::

:::exam-lens Exam focus
- Assign reversal document types deliberately.
- Choose net or gross discount handling per policy.
- Enable customer vendor checks where needed.
- Test reversal behaviour after control changes.
:::

### Preserve a discriminating evidence trail

A clean reversal review compares the original and reversal headers, their posting dates, document types, and linked references. If the original is reversed but the report groups both under one type, the reporting symptom can arise from type reuse rather than a failed reversal. If no reversal document exists, investigate whether the reversal action completed and whether a period or authorization blocked it. Net handling is a separate question: inspect payment terms and invoice balance behavior before drawing a conclusion about discount treatment. Each hypothesis has a different record to prove it.

## Summary

- The misposted expense reversal comes first: read current cluster state before changing anything.
- **Reversal document type governs undo postings**: The reverse document type field names the type proposed when a document of this type is reversed.
- **Net document type deducts cash discounts automatically**: Selecting the net document type indicator, valid for vendor invoices, reduces the amount due by the cash discount amount from payment terms.
- **Customer vendor check limits mixed party documents**: The cust/vend check restricts a document to one customer or one vendor across lines, allowing multiple lines for the same party.
- **Negative postings and intercompany flags complete controls**: Negative postings permitted allows line items entered as negative values, a technique some interfaces and reversals rely on.
- Prove posted state with displayed documents and balances, not entry success alone.
