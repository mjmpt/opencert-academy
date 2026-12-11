---
id: cts4fi-l-3.1
exam: cts4fi
exam_version: "official SAP Learning certification page read 2026-12-11 (system based assessment)"
objective_ids: [s4fi-3.1]
lang: en
title: "Accounts payable: vendor invoice lifecycle"
summary: "Post vendor invoices with logistics integration awareness, parking, blocks, and payable account handling."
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

## Scenario

Vendor invoices arrive through purchasing, portals, and email. Some need verification before payment release, others are duplicates. The AP accountant posts invoices against purchase orders where integrated, parks uncertain items, and understands payment blocks that later guard the payment run. AP processes carry the heaviest C_TS4FI weight because daily volume concentrates here.

## What you need to know

### Vendor invoices create payables from business events

Posting a vendor invoice credits the vendor reconciliation account and debits expense, asset, or GR/IR accounts per line configuration. Integrated purchasing flows propose lines from purchase orders and goods receipts, requiring three way match awareness. Manual invoices enter through AP transactions with document type, vendor, terms, and tax data. The consultant posts a logistics integrated invoice in the practice system and inspects proposed lines before saving. Invoice origins differ while payable outcomes converge on open vendor items awaiting payment or clearing.

Every vendor invoice creates an open payable item on the reconciliation account.

### Parking holds uncertain documents safely

Parked documents store complete entry data without posting effects, allowing review and completion later. Parking suits invoices awaiting confirmations where entry work should not be repeated. Parked items hold no balances and block nothing until posted. The consultant parks a disputed invoice, completes verification evidence, then posts it from the parked record. Parking versus posting discipline prevents both lost entry work and premature payable recognition. Posting blocks on posted invoices are a different mechanism covered with payment terms.

Parked means entered but not posted. No balances move yet.

### Payment blocks protect invoices from premature payment

Invoices can carry payment blocks from manual entry, invoice verification issues, or master record settings. Blocked items exclude from payment proposals until authorised release. The AP accountant respects blocks as control signals, investigating causes instead of overriding reflexively. The scenario duplicate suspected invoice stays blocked while purchasing clarifies delivery. Block governance connects AP posting to payment run safety examined in the house bank lessons.

Blocks are investigation queues, not clerical annoyances.

### Tax and terms data ride on every invoice

Tax codes on lines determine tax postings through account determination, while payment terms stamps from vendor master propose due dates and discount windows. The consultant verifies tax code proposals against invoice jurisdiction before posting. Wrong tax data creates correction documents far more expensive than careful entry. AP competence blends document accuracy with downstream payment and reporting consequences. Exam system tasks seed tax and terms traps routinely.

Tax codes and terms are posting decisions, not decoration.

Verification means reading the posted result back through a second view rather than remembering the transaction you entered. For the disputed duplicate invoice, display the document or balance with a read-only Fiori app or report, then check the fields that grade the task: company code, document type, posting date in the correct period, amounts on the right accounts, and cleared status where clearing applies. Watch the knock-on effects too: a payment run that posts documents but leaves exceptions unexplained, a valuation run whose proposal was never transferred, or an asset acquisition capitalised in the wrong area all pass the initial entry while failing the accounting outcome. Record the document numbers, run identifiers, and displayed balances with dates in the ticket, because on a system based assessment the posted state inside the practice system is the only evidence that counts, and behaviour after your posting is what the grader inspects. Treat the disputed duplicate invoice as a convergence problem rather than a single transaction: related master data, account determination, document types, and period settings must agree before postings land correctly, and when two views disagree the posted journal truth wins over configuration intentions. Build second-source checks matched to the object type. Company code setup proves itself through assigned chart of accounts and fiscal year variant displays. Document types prove themselves through number ranges and allowed account types. Payment runs prove themselves through proposal contents, exception lists, and cleared items. Asset postings prove themselves through asset master records, depreciation areas, and posted documents. When sources disagree, fix the source layer feeding the mistaken view rather than editing posted results by hand. Record outputs with timestamps, enrol a peer to reproduce your checks without your narration, and only then declare completion. That discipline converts lucky postings into defensible accounting, and under assessment time pressure it also stops the most expensive failure mode of all: moving to the next task while the previous one quietly posted to the wrong period, account, or company code. Keep correction paths in mind while you work, because reversal documents, reset clearings, and reposted corrections preserve audit history far better than silent edits, and graders in practice systems inspect document chains and run logs rather than final balances alone when judging whether a task was performed properly.

## How it works in practice

Post, park, block, and release a vendor invoice through its lifecycle.

1. Post a PO integrated vendor invoice and inspect proposed lines.
2. Park a disputed invoice awaiting delivery confirmation.
3. Post the parked invoice after verification completes.
4. Block a duplicate suspected invoice and record the reason.
5. Release the block after purchasing clarification and display the open item.

```bash
FB60 Post vendor invoice with PO reference and proposed lines
Park: enter document then Park instead of Post
Display vendor open items: reconciliation account shows open invoice items
Block maintenance: payment block field on the posted item
```

Integrated posting proves proposal discipline from purchasing data. Parking demonstrates entered but unposted storage. Vendor open item display shows posted invoices as payable items on the reconciliation account. Block fields on items connect posting decisions to payment run exclusions examined later. Each state verifies through display rather than memory of entry clicks.

| State | Balance effect | Next step |
|---|---|---|
| Parked | None, entry stored | Complete and post after review |
| Posted open | Payable item exists | Pay, clear, or block |
| Payment blocked | Open but excluded from payment | Investigate and release |
| Cleared | Closed by payment clearing document | Archive in history |

## Common pitfalls

- **Posting disputed invoices live.** Park until evidence completes. Protect balances.
- **Overriding blocks reflexively.** Blocks signal verification issues. Investigate causes.
- **Ignoring tax proposals.** Corrections cost more than care. Verify codes at entry.
- **Trusting PO proposals blindly.** Quantities and prices still need checks. Review lines.
- **Losing parked work.** Parked documents are retrievable records. Track them actively.

## Exam focus

- Post vendor invoices integrated and manual.
- Park documents awaiting verification.
- Apply and release payment blocks with reasons.
- Verify tax and terms data at entry.

## Summary

- The disputed duplicate invoice comes first: read current cluster state before changing anything.
- **Vendor invoices create payables from business events**: Posting a vendor invoice credits the vendor reconciliation account and debits expense, asset, or GR/IR accounts per line configuration.
- **Parking holds uncertain documents safely**: Parked documents store complete entry data without posting effects, allowing review and completion later.
- **Payment blocks protect invoices from premature payment**: Invoices can carry payment blocks from manual entry, invoice verification issues, or master record settings.
- **Tax and terms data ride on every invoice**: Tax codes on lines determine tax postings through account determination, while payment terms stamps from vendor master propose due dates and discount windows.
- Prove posted state with displayed documents and balances, not entry success alone.
