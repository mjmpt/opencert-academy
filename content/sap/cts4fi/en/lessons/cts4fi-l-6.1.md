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

For the closed-account payments, inspect the payment proposal before changing the bank ranking. Identify the paying company code, payment method, currency, and house bank account selected for each payment. Compare the chosen account with the current house-bank master data and confirm whether it is inactive or merely ranked ahead of the operating account. A bank relationship can contain multiple accounts, so a correct house-bank name does not prove that the payment will use the intended currency account. The selected account in the proposal is the operational evidence that determination used the configuration.

Review the account number or IBAN handling, currency, payment methods, and outgoing subaccount for the active account. Then check bank determination for the paying company code and relevant payment method and currency. Rank the live account first and exclude the closed account according to the supported configuration. Do not delete historical bank data simply because an account is no longer used; retain the audit history and make sure inactive accounts are not candidates for new proposals. If a proposal still selects a closed account, compare the configured rank and selection criteria with the exact proposal entry before adjusting other accounts.

Recipient data is another independent input. A vendor with a stale or missing IBAN can produce an exception even when the company's house bank is correct. Validate a small set of key vendor records using the approved master-data source and confirm that the bank data is valid for the payment method. After configuration is adjusted, create a proposal and inspect the chosen bank and subaccount for representative euro and dollar items. The verification should show the paying company, currency, method, selected house bank account, and any exceptions. Only then proceed under the normal run controls. Preserve the prior proposal and configuration values in the change record so treasury can identify whether the issue was account status, ranking, currency, or recipient master data.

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
