---
id: cts4fi-l-3.1d
exam: cts4fi
exam_version: "official SAP Learning certification page read 2026-12-11 (system based assessment)"
objective_ids: [s4fi-3.1]
lang: en
title: "Vendor reconciliation accounts and special G/L transactions"
summary: "Understand reconciliation accounts, special general ledger transactions for payables, and subledger integrity."
origin: ai-draft
sources:
  - url: https://learning.sap.com/courses/customizing-core-settings-in-financial-accounting-in-sap-s4hana/performing-open-item-clearing
    title: "Performing Open Item Clearing (SAP Learning)"
    checked: 2026-12-11
    expect: ["A transaction is cleared when a clearing posting is carried out", "Execute account clearing"]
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
Finance asks why vendor balances in the general ledger exceed the sum of open vendor items and why down payments appear separately. The consultant explains reconciliation accounts posting automatically from subledgers, and special G/L indicators routing down payments and bills of exchange to dedicated accounts. Subledger integrity is AP architecture knowledge graders inspect.
:::

:::predict Vendor items total 482,300.00, but the ordinary reconciliation view shows 476,900.00. A 5,400.00 down payment appears separately. What should be checked before correction?

Align company code, ledger, currency, key date, and report scope, then verify the special G/L down payment. Correct only if ordinary subledger items still fail to reconcile.
:::

## What you need to know

### Reconciliation accounts aggregate subledger postings

Vendor postings to reconciliation accounts update both the vendor subledger and the G/L reconciliation account automatically. Direct postings to reconciliation accounts are prohibited to protect subledger to G/L agreement. Accounts payable balances in financial statements come from reconciliation accounts summarising millions of vendor documents. The consultant verifies no manual postings exist on reconciliation accounts in the practice system. Reconciliation integrity is why AP balances can be trusted at close.

Reconciliation accounts accept only subledger driven postings.

### Special G/L indicators segregate transaction types

Special general ledger transactions use separate accounts for down payments received or made, bills of exchange, and security deposits. Indicator keys route postings to configured accounts per transaction class and company code. Down payments to vendors post to special accounts rather than the main reconciliation account, keeping operating payables pure. The consultant posts a vendor down payment and traces it to the special account. Statement presentation then classifies advances separately from trade payables correctly.

Special indicators route sensitive flows to dedicated accounts.

### Application view displays payables without reconciliation noise

Application level displays determine payables or receivables from reconciliation account balances and special G/L configurations. Standardisation in S/4HANA simplifies vendor and customer postings into unified business partner flows while preserving reconciliation logic. The consultant displays AP balances through application views matching finance reporting expectations. Understanding both accounts view and application view prevents false discrepancies during close reconciliations when special items sit outside main accounts.

Two views explain two balance questions. Know which finance means.

### Subledger integrity checks close the loop

Reconciliation runs compare subledger balances to G/L reconciliation accounts, investigating differences from manual interference or migration faults. Integrity discipline is why direct reconciliation postings are blocked. The consultant runs balance displays per vendor and per reconciliation account after scenario postings to confirm agreement. Breaks here stop closes until resolved. AP architecture teaching culminates in trusting balances because structure enforces agreement continuously.

Agreement between subledger and G/L is structural, not reconciled monthly by hope.

The vendor subledger total is 482,300.00, while a general ledger reconciliation view displays 476,900.00. The difference is 5,400.00, and the special G/L report shows a down payment for that amount. The accountant first identifies which reports include special G/L transactions and whether both views use the same company code, ledger, currency, and key date. The down payment can be presented separately from ordinary trade payables without indicating a broken reconciliation account. The accountant checks the relevant special G/L indicator and its reconciliation account determination, then compares the subledger detail with the corresponding G/L balance. A test account in the training client can demonstrate that ordinary vendor items and down payments follow separate display paths. If the two reports still disagree after applying the same selection criteria, the accountant reviews the reconciliation account mapping and posting documents rather than making a direct journal entry to force totals together. The final evidence includes report variants, date and currency selections, the special G/L item, and the account determination used. This case illustrates why a report total must be interpreted before a correction is proposed. A separate application view may intentionally exclude special transactions to make ordinary open payables easier to manage. The useful question is not only whether numbers differ, but whether each view is designed to include the same population of items.

The reconciliation review uses one key date and currency for both reports so a timing difference is not confused with special G/L presentation. The accountant exports ordinary vendor open items, special G/L down payments, and G/L line items for the same company code. Each amount is traced to its posted document and reconciliation account. A test down payment in the training client demonstrates how the indicator routes the item, but the live total is never adjusted by directly posting to the reconciliation account. If an item appears in the subledger but not the expected G/L account, inspect the account determination tied to its indicator and document. Once the populations reconcile by design, document which view supports payment planning and which supports balance reconciliation.

## How it works in practice

Trace subledger postings into reconciliation and special G/L accounts.

1. Post a vendor invoice and display vendor plus reconciliation account balances.
2. Post a vendor down payment with special G/L indicator.
3. Display payables in accounts view and application view.
4. Confirm direct posting to reconciliation account is refused.
5. Reconcile vendor subledger totals to G/L reconciliation balances.

```bash
Vendor account display: open and cleared items balance to vendor total
Reconciliation account display: G/L balance equals subledger sum
Down payment posting: special indicator routes to advances account
Balance display transactions show accounts view versus application view
```

Vendor displays prove subledger item integrity while reconciliation account displays prove G/L agreement. Special G/L routing diverts down payments away from operating payables visibly. Refused direct postings demonstrate protective configuration. Paired balance views close the integrity loop finance depends on at period end.

| Account kind | Posting source | Statement role |
|---|---|---|
| Reconciliation account | Subledger documents only | Trade payables total |
| Special G/L account | Indicated transaction classes | Advances and security presented separately |
| Regular G/L account | Direct postings allowed | Expenses and other balances |
| Vendor subledger | Partner documents | Item level truth |

:::warning Common pitfalls
- **Direct postings to reconciliation accounts.** System rightly refuses. Enter through subledgers.
- **Special items mistaken for discrepancies.** Advances sit apart by design. Check indicators first.
- **Down payments in operating payables.** Statements misclassify. Route via special G/L.
- **Balances without item tracing.** Totals hide item faults. Display both levels.
- **Application view confusion at close.** Know which view finance requested. Clarify early.
:::

:::exam-lens Exam focus
- Explain reconciliation account integrity.
- Route special G/L transactions by indicator.
- Display payables in accounts and application views.
- Reconcile subledger balances to G/L accounts.
:::

## Summary

- The payables balance question comes first: read current cluster state before changing anything.
- **Reconciliation accounts aggregate subledger postings**: Vendor postings to reconciliation accounts update both the vendor subledger and the G/L reconciliation account automatically.
- **Special G/L indicators segregate transaction types**: Special general ledger transactions use separate accounts for down payments received or made, bills of exchange, and security deposits.
- **Application view displays payables without reconciliation noise**: Application level displays determine payables or receivables from reconciliation account balances and special G/L configurations.
- **Subledger integrity checks close the loop**: Reconciliation runs compare subledger balances to G/L reconciliation accounts, investigating differences from manual interference or migration faults.
- Prove posted state with displayed documents and balances, not entry success alone.
