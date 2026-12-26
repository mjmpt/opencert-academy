---
id: cts4fi-l-4.1
exam: cts4fi
exam_version: "official SAP Learning certification page read 2026-12-11 (system based assessment)"
objective_ids: [s4fi-4.1]
lang: en
title: "Value adjustments for overdue receivables: flat-rate concept"
summary: "Explain flat-rate individual value adjustments, valuation keys, overdue age bands, and account determination."
origin: ai-draft
sources:
  - url: https://learning.sap.com/courses/configuring-the-financial-closing-in-sap-s-4hana/managing-value-adjustments
    title: "Managing Value Adjustments (SAP Learning)"
    checked: 2026-12-11
    expect: ["flat-rate individual value adjustments for overdue receivables", "valuation run produces a valuation proposal"]
  - url: https://learning.sap.com/certifications/sap-certified-associate-sap-s-4hana-for-financial-accounting
    title: "C_TS4FI certification (SAP Learning)"
    checked: 2026-12-11
    expect: ["Accounts Payable", "Create a House Bank"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
Year end approaches and finance expects doubtful receivables adjustments calculated from overdue ages, not guesses per customer. The consultant defines value adjustment keys with percentage rates per overdue period, assigns accounts, and prepares valuation runs. Value adjustment configuration is a distinct C_TS4FI topic because prudent receivables valuation is regulated reporting, not optional analytics.
:::

:::predict An item aged 74 days receives a higher valuation rate than expected. Which dates and customer settings establish whether the rate is correct?

Verify the open item due date and clearing state, calculate age at the run key date, and inspect the assigned valuation key and account determination.
:::

## What you need to know

### Flat-rate adjustments value overdue ages systematically

SAPF107V enables automatic flat-rate individual value adjustments for overdue receivables. Rates apply by overdue age bands stored in valuation keys: an example key adjusts ten percent at thirty days overdue, fifteen percent at sixty days, and higher beyond. The method values portfolios of receivables prudently without item by item legal judgement. The consultant builds the example key with age bands and rates from credit policy. Systematic aging replaces opinion based reserves with reproducible calculation evidence.

Age bands times percentages equal the adjustment proposal.

### Valuation keys live on customer company code data

In accounts receivable configuration the debit rate percentage and overdue period define the key. Assigning the key to customer master company code data enrols that customer in flat-rate runs. Only assigned customers enter proposals, making enrolment an explicit policy choice. The consultant assigns keys to unsecured customer segments and leaves secured segments unassigned. Key assignment discipline prevents valuating guaranteed receivables the business already covered through securities.

Assignment to customer data opts customers into valuation.

### Account determination routes expense and adjustment accounts

Configuration sets adjustment accounts and bad debt expense accounts for doubtful receivables in account determination. Valuation postings debit bad debt expense and credit the adjustment allowance account, reducing reported receivables net value. The consultant verifies chart specific account determination for the company code before first runs. Wrong accounts distort both profit and loss and balance sheet allowance presentation. Account determination errors surface in proposal documents immediately when reviewed.

Expense debit, allowance credit. Accounts come from determination tables.

### Specific adjustments remain available for known risks

Flat-rate valuation complements individual adjustments for known doubtful customers where loss expectations exceed age based rates. Insolvency news triggers specific valuation beyond programmed bands. The consultant distinguishes systematic flat-rate runs from judgmental single item adjustments in policy documentation. Exam focus stays on the flat-rate individual method named in SAP learning content. Knowing the boundary prevents applying portfolio rates to individually doomed receivables needing direct write-down decisions.

Portfolio rates for aging. Individual judgement for known failures.

A customer balance includes an invoice that is 74 days overdue, and the valuation proposal assigns a higher rate than the analyst expected. The analyst records the document date, baseline date, due date, key date, customer company-code data, and valuation key before changing any percentage. The age used by valuation may be calculated from a configured date, so comparing only the posting date can lead to the wrong explanation. In the display, the due date is 74 days before the key date. The customer company-code segment shows valuation key V2, which selects the approved age bands for this portfolio. The analyst compares the applicable band and rate with the documented policy, then checks the account determination for the expense and adjustment accounts that receive the valuation posting. A customer in another company code provides a useful control case because it may carry a different valuation key despite sharing the same customer number. If the date derivation is correct but the rate differs, inspect the key and its configuration. If the key is correct but the proposal uses an unexpected account, inspect account determination rather than changing the rate. The change record contains the original proposal, the relevant dates, customer setting, and approved policy reference. A controlled rerun confirms the proposal before transfer. This sequence separates aging inputs, customer-specific configuration, and posting destinations, each of which can produce a different symptom.

For another customer in the same portfolio, the key-date calculation produces 35 overdue days, placing the item in a lower valuation band. The analyst compares both customer company-code records and confirms the intended key, then checks each baseline and due date separately. This avoids applying one customer's rate to another item based only on the customer name. Run the proposal in test mode and capture the selected band, rate, and calculated adjustment. A reviewer verifies the result against the policy table before transfer. If a date correction changes the aging bucket, retain the original and corrected inputs with approval. If the bucket is right but the adjustment account is not, raise an account-determination issue rather than changing the aging rule. This comparison makes valuation logic reproducible across more than one age range.

## How it works in practice

Define valuation keys with age bands and assign them to customer segments.

1. Create a value adjustment key with thirty and sixty day bands.
2. Set debit percentages per overdue period from credit policy.
3. Maintain adjustment and bad debt expense account determination.
4. Assign the key to unsecured customer company code records.
5. Display key and determination settings as configuration evidence.

```bash
SAPF107V program performs flat-rate individual value adjustments for overdue receivables
Customising: define debit rate percentage and overdue period in adjustment key
Customer master company code data stores the value adjustment key
Account determination table holds adjustment and bad debt expense accounts
```

Program SAPF107V anchors the feature identity examiners expect. Key maintenance stores age period and percentage pairs used by valuation runs. Customer assignment at company code level scopes run participation. Account determination supplies posting accounts whose absence fails transfers later. Display proof closes configuration before any run executes.

| Element | Stores | Wrong setup symptom |
|---|---|---|
| Valuation key | Age bands and percentages | Proposals misvalue by age |
| Customer assignment | Run participation | Secured customers adjusted wrongly |
| Account determination | Expense and allowance accounts | Transfer postings fail or misstate |
| Valuation area | Run parameters scope | Wrong ledger scope runs |

:::warning Common pitfalls
- **Opinion based reserves.** Auditors reject irreproducible guesses. Band percentages by policy.
- **Keys assigned to secured customers.** Guaranteed receivables get adjusted. Scope assignments carefully.
- **Missing account determination.** Transfers fail at posting. Maintain before first run.
- **Flat rate for known insolvencies.** Specific losses need individual judgement. Know the boundary.
- **Key changes mid-year casually.** Comparability breaks. Govern rate changes formally.
:::

:::exam-lens Exam focus
- Define valuation keys with age band percentages.
- Assign keys to customer company code data.
- Maintain adjustment account determination.
- Distinguish flat-rate from individual adjustments.
:::

```oca-lab
{
  "id": "sapcts4fi-4-1-branch",
  "type": "branch",
  "title": "Reconcile an aging band",
  "start": "review",
  "nodes": {
    "review": {
      "prompt": "An item aged 74 days receives a higher valuation rate than expected. Which dates and customer settings establish whether the rate is correct?",
      "choices": [
        {
          "label": "Check dates and age only.",
          "verdict": "avoid",
          "outcome": "The customer-specific valuation rule remains unchecked.",
          "explain": "Dates establish age, but not the assigned rate."
        },
        {
          "label": "Check item dates, clearing, valuation key, and applicable band.",
          "verdict": "best",
          "outcome": "The review identifies the key date and rule actually applied.",
          "explain": "This separates a date error from a valid age-band result.",
          "next": "resolve"
        }
      ]
    },
    "resolve": {
      "prompt": "The approved rule applies 20 percent from day 61. The full eligible balance of 8,000 is 74 days old. What amount should the reviewer reconcile before considering prior adjustments?",
      "choices": [
        {
          "label": "Reconcile 1,600 and document the rule, key date and eligible amount.",
          "verdict": "best",
          "outcome": "The calculated target matches the applicable band.",
          "explain": "Multiplying 8,000 by 0.20 gives 1,600. Check prior entries before determining any additional posting."
        },
        {
          "label": "Use 800 because the prior month applied a 10 percent rate.",
          "verdict": "avoid",
          "outcome": "The review carries forward an obsolete band.",
          "explain": "The relevant age is 74 days at the current key date. The earlier rate does not govern this calculation."
        }
      ]
    }
  }
}
```

## Summary

- The year end doubtful receivables comes first: read current cluster state before changing anything.
- **Flat-rate adjustments value overdue ages systematically**: SAPF107V enables automatic flat-rate individual value adjustments for overdue receivables.
- **Valuation keys live on customer company code data**: In accounts receivable configuration the debit rate percentage and overdue period define the key.
- **Account determination routes expense and adjustment accounts**: Configuration sets adjustment accounts and bad debt expense accounts for doubtful receivables in account determination.
- **Specific adjustments remain available for known risks**: Flat-rate valuation complements individual adjustments for known doubtful customers where loss expectations exceed age based rates.
- Prove posted state with displayed documents and balances, not entry success alone.
