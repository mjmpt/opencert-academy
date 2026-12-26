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

Verification means reading the posted result back through a second view rather than remembering the transaction you entered. For the year end doubtful receivables, display the document or balance with a read-only Fiori app or report, then check the fields that grade the task: company code, document type, posting date in the correct period, amounts on the right accounts, and cleared status where clearing applies. Watch the knock-on effects too: a payment run that posts documents but leaves exceptions unexplained, a valuation run whose proposal was never transferred, or an asset acquisition capitalised in the wrong area all pass the initial entry while failing the accounting outcome. Record the document numbers, run identifiers, and displayed balances with dates in the ticket, because on a system based assessment the posted state inside the practice system is the only evidence that counts, and behaviour after your posting is what the grader inspects. Treat the year end doubtful receivables as a convergence problem rather than a single transaction: related master data, account determination, document types, and period settings must agree before postings land correctly, and when two views disagree the posted journal truth wins over configuration intentions. Build second-source checks matched to the object type. Company code setup proves itself through assigned chart of accounts and fiscal year variant displays. Document types prove themselves through number ranges and allowed account types. Payment runs prove themselves through proposal contents, exception lists, and cleared items. Asset postings prove themselves through asset master records, depreciation areas, and posted documents. When sources disagree, fix the source layer feeding the mistaken view rather than editing posted results by hand. Record outputs with timestamps, enrol a peer to reproduce your checks without your narration, and only then declare completion. That discipline converts lucky postings into defensible accounting, and under assessment time pressure it also stops the most expensive failure mode of all: moving to the next task while the previous one quietly posted to the wrong period, account, or company code. Keep correction paths in mind while you work, because reversal documents, reset clearings, and reposted corrections preserve audit history far better than silent edits, and graders in practice systems inspect document chains and run logs rather than final balances alone when judging whether a task was performed properly.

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
