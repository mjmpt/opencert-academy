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

:::brief Scenario
Vendor invoices arrive through purchasing, portals, and email. Some need verification before payment release, others are duplicates. The AP accountant posts invoices against purchase orders where integrated, parks uncertain items, and understands payment blocks that later guard the payment run. AP processes carry the heaviest C_TS4FI weight because daily volume concentrates here.
:::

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

:::predict AP reports that invoice 510083 is absent from the payment proposal. The invoice display shows a posted open vendor item with payment block A; the parked-document list is empty, and the due date is within the run selection. Which fact resolves the competing explanations?

The posted open item and payment block A resolve it. Parking is ruled out because the parked list is empty and the item has posted status. The due date is in scope, so investigate the block reason and authorized release process before rerunning proposal selection.
:::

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

### Worked example: keep a quantity variance under review

A supplier invoice arrives for network switches, but the goods receipt contains fewer units than the invoice. The AP accountant compares the purchase order, receipt, invoice lines, vendor, tax code, and payment terms. The quantity difference has not been approved, so the accountant enters the available invoice data and parks the document for review instead of creating a payable. The parked-document display confirms that the work is saved. The vendor open-item display shows no posted liability from this parked entry.

Purchasing later confirms the missing delivery and approves the invoice amount. The accountant reopens the parked record, reviews the expense or GR/IR proposal and tax code, and posts it. The resulting open vendor item is checked for amount, due date, and discount terms. If invoice verification adds a payment block, that is documented as a separate payment-stage control; it does not change the document's posted status into a parked status. The incident record links the purchase order, receipt evidence, parked record, posted invoice, and reviewer. This lifecycle separates entry completeness, posting authorization, and payment readiness. If the receipt remains disputed, the parked record stays available for follow-up and does not create an open payable. The accountant avoids using a block as a substitute for parking because the two states have different balance effects and different downstream evidence.
:::warning Common pitfalls
- **Posting disputed invoices live.** Park until evidence completes. Protect balances.
- **Overriding blocks reflexively.** Blocks signal verification issues. Investigate causes.
- **Ignoring tax proposals.** Corrections cost more than care. Verify codes at entry.
- **Trusting PO proposals blindly.** Quantities and prices still need checks. Review lines.
- **Losing parked work.** Parked documents are retrievable records. Track them actively.
:::

:::exam-lens Exam focus
- Post vendor invoices integrated and manual.
- Park documents awaiting verification.
- Apply and release payment blocks with reasons.
- Verify tax and terms data at entry.
:::

### Preserve a discriminating evidence trail

Payment proposal diagnosis begins with item status and selection evidence. A posted open vendor item can be excluded by a payment block, a due-date rule, payment method data, or run parameters. Here the block is visible, so first inspect its documented reason and ownership. Do not remove it merely to make the item appear. If the block is valid, retain the exception and inform the responsible reviewer. If it is stale and release is authorized, record the release, rebuild the proposal, and confirm the invoice appears with the expected amount and terms. A parked item would have no posted open-item record, which is why the display and parked list resolve that alternative.

## Summary

- The disputed duplicate invoice comes first: read current cluster state before changing anything.
- **Vendor invoices create payables from business events**: Posting a vendor invoice credits the vendor reconciliation account and debits expense, asset, or GR/IR accounts per line configuration.
- **Parking holds uncertain documents safely**: Parked documents store complete entry data without posting effects, allowing review and completion later.
- **Payment blocks protect invoices from premature payment**: Invoices can carry payment blocks from manual entry, invoice verification issues, or master record settings.
- **Tax and terms data ride on every invoice**: Tax codes on lines determine tax postings through account determination, while payment terms stamps from vendor master propose due dates and discount windows.
- Prove posted state with displayed documents and balances, not entry success alone.
