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

## Scenario

A misposted vendor invoice must be reversed cleanly, and the reversal lands with the wrong type and discount handling. The consultant reviews reversal type assignment, net document behaviour for vendor invoices, negative posting allowance, and customer vendor checks in type properties. Control data separates careful implementations from copy paste defaults.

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

Verification means reading the posted result back through a second view rather than remembering the transaction you entered. For the misposted expense reversal, display the document or balance with a read-only Fiori app or report, then check the fields that grade the task: company code, document type, posting date in the correct period, amounts on the right accounts, and cleared status where clearing applies. Watch the knock-on effects too: a payment run that posts documents but leaves exceptions unexplained, a valuation run whose proposal was never transferred, or an asset acquisition capitalised in the wrong area all pass the initial entry while failing the accounting outcome. Record the document numbers, run identifiers, and displayed balances with dates in the ticket, because on a system based assessment the posted state inside the practice system is the only evidence that counts, and behaviour after your posting is what the grader inspects. Treat the misposted expense reversal as a convergence problem rather than a single transaction: related master data, account determination, document types, and period settings must agree before postings land correctly, and when two views disagree the posted journal truth wins over configuration intentions. Build second-source checks matched to the object type. Company code setup proves itself through assigned chart of accounts and fiscal year variant displays. Document types prove themselves through number ranges and allowed account types. Payment runs prove themselves through proposal contents, exception lists, and cleared items. Asset postings prove themselves through asset master records, depreciation areas, and posted documents. When sources disagree, fix the source layer feeding the mistaken view rather than editing posted results by hand. Record outputs with timestamps, enrol a peer to reproduce your checks without your narration, and only then declare completion. That discipline converts lucky postings into defensible accounting, and under assessment time pressure it also stops the most expensive failure mode of all: moving to the next task while the previous one quietly posted to the wrong period, account, or company code. Keep correction paths in mind while you work, because reversal documents, reset clearings, and reposted corrections preserve audit history far better than silent edits, and graders in practice systems inspect document chains and run logs rather than final balances alone when judging whether a task was performed properly.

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

## Common pitfalls

- **Default reversal types everywhere.** Corrections hide inside business volume. Assign dedicated types.
- **Net handling copied blindly.** Discount timing changes balances. Match policy per type.
- **Party checks disabled casually.** Mixed party documents slip through. Enable where integrity matters.
- **Negative postings left open.** Manual entry errors invert amounts. Restrict by channel.
- **Flags without test reversals.** Behaviour surprises at correction time. Reverse test documents.

## Exam focus

- Assign reversal document types deliberately.
- Choose net or gross discount handling per policy.
- Enable customer vendor checks where needed.
- Test reversal behaviour after control changes.

## Summary

- The misposted expense reversal comes first: read current cluster state before changing anything.
- **Reversal document type governs undo postings**: The reverse document type field names the type proposed when a document of this type is reversed.
- **Net document type deducts cash discounts automatically**: Selecting the net document type indicator, valid for vendor invoices, reduces the amount due by the cash discount amount from payment terms.
- **Customer vendor check limits mixed party documents**: The cust/vend check restricts a document to one customer or one vendor across lines, allowing multiple lines for the same party.
- **Negative postings and intercompany flags complete controls**: Negative postings permitted allows line items entered as negative values, a technique some interfaces and reversals rely on.
- Prove posted state with displayed documents and balances, not entry success alone.
