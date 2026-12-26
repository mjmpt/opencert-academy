---
id: cts4fi-l-6.1
exam: cts4fi
exam_version: "official SAP Learning certification page read 2026-12-11 (system based assessment)"
objective_ids: [s4fi-6.1]
lang: en
title: "House banks and bank determination for payments"
summary: "Create house banks with bank accounts and configure bank determination ranking for payment methods."
origin: ai-draft
sources:
  - url: https://learning.sap.com/courses/configuring-additional-settings-in-financial-accounting-in-sap-s-4hana/configuring-the-payment-program
    title: "Configuring the Payment Program (SAP Learning)"
    checked: 2026-12-11
    expect: ["Sending company codes", "tolerance days"]
  - url: https://learning.sap.com/courses/configuring-additional-settings-in-financial-accounting-in-sap-s-4hana/executing-a-payment-run
    title: "Executing a Payment Run (SAP Learning)"
    checked: 2026-12-11
    expect: ["payment documents are created", "open items are cleared"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
Payments keep selecting a closed bank account while the active operating account sits unused. The consultant creates house banks representing the company bank relationships, maintains accounts with currencies and subaccounts, and ranks bank determination so payment runs choose live accounts. House bank setup is foundational payment run configuration.
:::

## What you need to know

### House banks model company bank relationships

A house bank represents the bank relationship of a company code, holding one or more bank accounts per currency and payment method. House bank master data links bank country, account numbers, control keys, and cheque or transfer parameters. The consultant creates operating house banks for euro and dollar accounts mirroring treasury reality. Payment programs reference house banks during proposal creation to assign payment origins. House bank accuracy determines whether payment media land in real accounts or fictional ones.

House banks are company to bank relationships in data form.

### Bank accounts carry currency and subaccount structure

Each house bank account specifies currency, account number or IBAN handling per country, and optional subaccounts separating incoming and outgoing flows for reconciliation. Subaccounts let bank statement reconciliation match payment origins precisely against G/L bank subaccounts. The consultant maintains subaccounts for outgoing transfers matching the treasury chart. Account closure discipline inactivates dead accounts so determination never selects them. Bank master data hygiene is payment accuracy hygiene.

Subaccounts separate flow origins for reconciliation clarity.

### Bank determination ranks accounts per payment method

Bank determination settings rank house bank accounts per paying company code, payment method, and currency. The payment program sorts candidate banks by rank and optimisation criteria such as same clearing system or postal area. The consultant ranks the active operating account first and closed accounts excluded entirely. Determination proof happens inside payment proposals displaying chosen banks per payment. Ranking errors pay vendors from wrong entities or dead accounts with embarrassing regularity when neglected.

Ranking decides payment origins before proposals calculate.

### Vendor and customer bank data complete both directions

Paying vendors requires recipient bank details from vendor masters, while collecting from customers uses house bank incoming accounts. Payment method supplements in partner masters influence grouping and sorting of payments. The consultant verifies key vendors carry current IBAN data before the first live run. Master data stale banks fail payment media creation with errors proposals surface as exceptions. Configuration and master data together determine run success.

Recipient bank data in masters is half the payment path.

Verification means reading the posted result back through a second view rather than remembering the transaction you entered. For the closed account payments, display the document or balance with a read-only Fiori app or report, then check the fields that grade the task: company code, document type, posting date in the correct period, amounts on the right accounts, and cleared status where clearing applies. Watch the knock-on effects too: a payment run that posts documents but leaves exceptions unexplained, a valuation run whose proposal was never transferred, or an asset acquisition capitalised in the wrong area all pass the initial entry while failing the accounting outcome. Record the document numbers, run identifiers, and displayed balances with dates in the ticket, because on a system based assessment the posted state inside the practice system is the only evidence that counts, and behaviour after your posting is what the grader inspects. Treat the closed account payments as a convergence problem rather than a single transaction: related master data, account determination, document types, and period settings must agree before postings land correctly, and when two views disagree the posted journal truth wins over configuration intentions. Build second-source checks matched to the object type. Company code setup proves itself through assigned chart of accounts and fiscal year variant displays. Document types prove themselves through number ranges and allowed account types. Payment runs prove themselves through proposal contents, exception lists, and cleared items. Asset postings prove themselves through asset master records, depreciation areas, and posted documents. When sources disagree, fix the source layer feeding the mistaken view rather than editing posted results by hand. Record outputs with timestamps, enrol a peer to reproduce your checks without your narration, and only then declare completion. That discipline converts lucky postings into defensible accounting, and under assessment time pressure it also stops the most expensive failure mode of all: moving to the next task while the previous one quietly posted to the wrong period, account, or company code. Keep correction paths in mind while you work, because reversal documents, reset clearings, and reposted corrections preserve audit history far better than silent edits, and graders in practice systems inspect document chains and run logs rather than final balances alone when judging whether a task was performed properly.

## How it works in practice

Create house banks and prove determination selects the active account.

1. Create house banks for euro and dollar operating accounts.
2. Maintain bank accounts with currencies and outgoing subaccounts.
3. Rank accounts in bank determination per payment method.
4. Verify key vendor master bank details are current.
5. Display determination settings and inactive account exclusions.

```bash
House bank creation in FI01 style banking configuration per company code
Bank accounts: currency, account identification, subaccounts for outgoing payments
Bank determination: rank accounts by company code, payment method, currency
Vendor master bank details feed payment recipient data in proposals
```

House bank records model real bank relationships with currency specific accounts. Subaccount structure mirrors G/L bank account separation used in reconciliation. Determination ranking tables order candidates the payment program evaluates by method and currency. Vendor bank masters complete recipient data proposals require before payment media creation succeeds.

| Element | Decides | Stale data symptom |
|---|---|---|
| House bank | Bank relationship identity | Payments reference wrong bank |
| Bank account | Currency origin account | Dead account selected |
| Determination rank | Preference order | Wrong entity pays |
| Vendor bank details | Recipient destination | Media creation exceptions |

:::warning Common pitfalls
- **Closed accounts left active.** Determination pays from ghosts. Inactivate promptly.
- **Subaccounts ignored.** Reconciliation origins blur. Mirror GL structure.
- **Determination ranks untested.** Proposals reveal choices late. Display rankings.
- **Vendor IBANs stale.** Media creation fails per item. Audit masters before runs.
- **House banks per department chaos.** Relationships are company level. Model centrally.
:::

:::exam-lens Exam focus
- Create house banks and bank accounts per company code.
- Maintain subaccounts for payment flow separation.
- Rank bank determination by method and currency.
- Keep partner bank master data current.
:::


House bank diagnosis should follow the decision path that feeds the proposal. First establish which paying company code and payment method the run is using. Then compare eligible house banks by currency, account availability, ranking, and configured amount limits. A low ranking is one explanation for a surprising choice, but stale account eligibility or a company code mismatch can produce the same visible symptom. Review the bank account itself and the payment method assignment before adjusting priorities. A controlled proposal with one known vendor and one currency is useful because it reduces unrelated variables. Record the selected bank and account from proposal detail, not just the configuration screen. If the proposal still chooses a closed account, retain its log and trace the exact determination path. This avoids masking a master-data defect with a priority change that may redirect unrelated payment methods.

:::predict A payment proposal chooses the EUR account at house bank HB01 although treasury confirms that account was closed last month; what should the administrator verify before changing the bank ranking?
Check the company code and payment method determination entries for HB01, currency, available amount, and validity, then confirm the current account assignment and status in the bank account master. Correct the obsolete eligible account mapping first, rerun the proposal, and verify the selected house bank and account in the proposal log. A ranking change alone could hide stale master data.
:::

## Summary

- The closed account payments comes first: read current cluster state before changing anything.
- **House banks model company bank relationships**: A house bank represents the bank relationship of a company code, holding one or more bank accounts per currency and payment method.
- **Bank accounts carry currency and subaccount structure**: Each house bank account specifies currency, account number or IBAN handling per country, and optional subaccounts separating incoming and outgoing flows for reconciliation.
- **Bank determination ranks accounts per payment method**: Bank determination settings rank house bank accounts per paying company code, payment method, and currency.
- **Vendor and customer bank data complete both directions**: Paying vendors requires recipient bank details from vendor masters, while collecting from customers uses house bank incoming accounts.
- Prove posted state with displayed documents and balances, not entry success alone.
