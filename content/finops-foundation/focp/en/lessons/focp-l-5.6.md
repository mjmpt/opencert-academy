---
id: focp-l-5.6
exam: focp
exam_version: "FinOps Framework 2026"
objective_ids: [focp-5.6]
lang: en
title: "From Invoice Line to Journal Entry"
summary: "How a FinOps practice reconciles provider invoices and turns them into showback or chargeback reporting that finance can post, including the true-up habits that keep the ledger honest."
origin: ai-draft
sources:
  - url: https://www.finops.org/framework/capabilities/invoicing-chargeback/
    title: "Invoicing & Chargeback (FinOps Foundation)"
    checked: 2026-12-31
    expect:
      - "developing specific reporting, service provider invoice reconciliation workflows and chargeback models"
      - "the primary difference between showback and chargeback is the formality"
      - "showback is always required in any finops practice"
      - "general ledger recharge rate"
  - url: https://www.finops.org/framework/domains/
    title: "FinOps Domains (FinOps Foundation)"
    checked: 2026-12-31
    expect:
      - "domains are the outcomes of a finops practice"
review:
  expert: { by: "Codex technical AI", date: "2026-12-31" }
  second: { by: "Codex editorial AI", date: "2026-12-31" }
status: published
---

:::brief The invoice that arrives after the close
Northwind Logistics closes November on the fourth working day of December. The controller books a net estimate of 310,000 USD for three cost centers. The provider invoice arrives on December 9. Two allocations differ from the estimates, but nobody posts a correction. In January a budget owner asks why the November amount still looks provisional. The FinOps lead needs to explain the timing gap and show accounting exactly which entries remain open.
:::

## Two jobs, one capability

Invoicing and chargeback brings Finance and FinOps together to reconcile provider bills, design reports and decide how expenses should reach budgets. Product owners and engineers explain who used each service. Finance specifies the accounting entries and evidence needed to close the period.

The framework splits the work into two halves. Managing invoices is the operational side: purchase orders with providers, understanding each provider's invoicing format and procedures, and defining reconciliation procedures and policy. Managing chargeback is the finance side: defining how finance and accounting make decisions, integrating chargeback reporting into internal budget owners, processing the accounting close with accounting personas, and handling adjustments and corrections in accounting systems.

Invoice management follows the provider's calendar. Chargeback follows the close calendar. When the two disagree, the practice needs a written rule for what happens in between.

## Why reconciliation is hard

The framework names three sources of difficulty, and all three appear at Northwind.

- Timing. The framework gives a typical invoice delay of 3 to 12 days after month end. Usage records can arrive throughout the month or even after it closes. If Finance closes sooner, estimate the missing amounts at the required level of detail and reconcile them when the invoice arrives.
- Data accuracy and alignment. Technology invoices present summarized information detailed to a sub-account level, which can be hard to map to cost centers. Tags and shared cost splits are hard to validate against a summary. The impact of commitment discounts, including negotiated discounts, commitment discounts, savings plans and reserved instances, may not be included on the invoice the way the organization wants to see it.
- Volume. A large organization can receive numerous invoices across several providers and vendors, including separate invoices for prepaid commitments, usage, marketplace subscriptions and credit memos.

The framework adds a design point that answers most of these problems. This capability has strong ties to data ingestion, allocation, and reporting and analytics, including the recommended use of FOCUS terminology throughout the organization, which produces the integrated datasets that support both showback for all personas and reconciliation and chargeback reporting.

## Showback, chargeback, and the file finance can post

Follow the amount to its destination. If a team sees its share on a dashboard, that is showback. If Finance applies the amount to the team's official budget through the accounting process, that is chargeback. Both can start with the same allocation data. The posting and its consequences for the budget distinguish them.

| | Showback | Chargeback |
| --- | --- | --- |
| What it does | Shows a group the cost of the scope it is responsible for | Sends expenses to official accounting budgets or finance systems |
| Granularity | Any level the group needs | Must match cost centers, general ledger codes and the close calendar |
| Who depends on it | Every persona that receives cost reporting | Finance and accounting, plus each profit and loss owner |
| Is it required | Showback is always required in any FinOps practice | Chargeback is not always required in every organization |
| Maturity signal | None on its own | None on its own; neither type of reporting should be considered more mature than the other |

Consider a service already billed to its only cost center. An additional monthly chargeback process may add reconciliation work without changing who pays. Ask Finance whether the existing posting satisfies accounting requirements. Detailed showback can still help engineers understand which workloads account for the bill.

```oca-lab
{
  "id": "focp-l-5.6-showback-or-chargeback",
  "type": "branch",
  "title": "Decide how to report a shared platform team",
  "prompt": "Northwind's platform team runs clusters consumed by four product teams. Finance has no policy for internal recharge. Pick the reporting approach.",
  "trademark": "Browser simulation based on FinOps Foundation framework pages (CC BY 4.0). FinOps is a trademark of the FinOps Foundation. OpenCert Academy is not affiliated with the FinOps Foundation.",
  "start": "start",
  "nodes": {
    "start": {
      "prompt": "Costs land in one cost center and are shared across four product teams. What do you build first?",
      "choices": [
        {
          "label": "A chargeback file that posts each product team's share into the general ledger",
          "verdict": "avoid",
          "outcome": "Finance rejects the file: no policy, no agreed split",
          "explain": "Chargeback posts to official budgets and requires agreement with finance on granularity, cost centers and close timing. Those decisions do not exist yet."
        },
        {
          "label": "A showback report that gives each product team its share of the platform cost",
          "next": "second",
          "verdict": "best",
          "outcome": "Four teams see their share before anyone books a journal",
          "explain": "Showback is always required and can be shown at any granularity. It builds the shared understanding that a later chargeback would depend on."
        }
      ]
    },
    "second": {
      "prompt": "The showback report is running. How do you handle the shared discount Northwind receives on committed use?",
      "choices": [
        {
          "label": "Charge the whole commitment to the account that bought it",
          "verdict": "avoid",
          "outcome": "One team looks expensive, the others look subsidized",
          "explain": "The framework describes commitment purchases made in a specific sub-account being charged to the account owner rather than by consumption as a crawl-level practice."
        },
        {
          "label": "Split the discount by each team's consumption and show the split as its own line",
          "verdict": "best",
          "outcome": "Teams see the rate benefit and the usage separately",
          "explain": "Allocating commitment based discounts by consumption, and showing them as a distinct component, is the direction the framework describes as the practice matures."
        }
      ]
    }
  }
}
```

The output of this capability is a chargeback file containing metadata and data, in the predetermined currency, aligned to the organization's general ledger for financial system ingestion. That sentence is a specification. Currency, cost center, general ledger code and period all have to be present, and the file has to arrive before the close, not after it.

The November reconciliation below shows the estimate booked at close and the entries proposed for January. The file uses USD and ledger account 6100. Gross cost less the allocated discount gives the final chargeback. Subtract the booked estimate to obtain the signed true-up. Only that difference is still to be posted.

```csv
cost_center,period,currency,gl_code,gross_cost,commitment_discount,booked_estimate,true_up,chargeback_amount
CC-4100,2026-11,USD,6100,182000,-14000,168000,0,168000
CC-4210,2026-11,USD,6100,96400,-7300,87900,1200,89100
CC-4310,2026-11,USD,6100,41000,-3100,54100,-16200,37900
```

CC-4210 needs an increase of 1,200 and CC-4310 a reduction of 16,200. The net correction is −15,000. Applying that to the 310,000 estimate leaves 295,000. Check it independently against gross cost of 319,400 less discounts of 24,400. Both routes give the same total.

The framework also gives a named indicator for exactly this check. The general ledger recharge rate measures total cloud spend in the cloud management tool against the amount charged in the general ledger, as a journal, for the month. In the framework's example, a provider spend of 1,000,000 recorded in the general ledger as 1,000,000 gives a recharge rate of 100 percent. The same indicator per cost center compares one cost center's spend with what was journaled for it; the framework's example shows 180,000 recorded against 200,000 of spend, a rate of 90 percent. That 90 percent is the number to bring to the meeting with accounting, because it names the gap instead of describing it.

Other indicators the framework lists for this capability are chargeback processing time, the percentage of invoices paid on time, the percentage accuracy of chargebacks measured as charges landing on the correct cost center, and the variance between chargeback estimates and actuals.

## Where a practice sits on the ladder

The maturity descriptions for this capability are concrete enough to diagnose a practice quickly.

Crawl looks like estimated chargeback with material variance, ledger estimates made with incomplete data and no true-up entries, shared costs such as enterprise support held centrally because there is no strategy, commitment purchases charged to the account owner, reconciliation done at a macro level, invoice payment and chargeback happening days or weeks apart because both are manual, and a flat cost center hierarchy assigned only to leadership.

Walk looks like estimates with true-up entries, an initial strategy for charging shared costs, most commitment purchases charged by consumption, centralized tooling with a manual edit before the file reaches finance, invoice payment and chargeback inside the same close process, invoices manually validated for credits, discount rate and one-off charges, an expanded cost center hierarchy, and currency conversion factored into the file each month.

Run looks like teams understanding both their direct and allocated shared cost, all commitment purchases charged by consumption, chargeback integrated automatically into finance tooling, reconciliation and chargeback happening simultaneously, finance self-sufficient without the FinOps team, estimates close enough that extra entries are rarely needed, and currency conversion automated and visible as its own line.

:::warning Estimates without a true-up are a quiet error
The crawl description contains the trap in one sentence: ledger estimates with incomplete data are made without additional true-up entries once data is complete. It is quiet because the estimate is small relative to the organization, so nothing fails an audit and nobody complains for a quarter. The fix is procedural rather than technical. Agree with accounting, before the first close, who books the estimate, what basis it uses, when the true-up is posted and who signs it. Two related traps: charging a commitment purchase to the account that bought it hides the rate benefit from the teams that consumed it, and a currency conversion buried in a single total cannot be separated later.
:::

:::exam-lens What the objective tests
Practice with questions that contrast showback with chargeback, ask what the chargeback file must contain, or ask which reconciliation difficulty a described situation illustrates. Hold these distinctions. The primary difference between showback and chargeback is the formality of posting to official budgets, not the granularity and not the maturity. Showback is always required; chargeback depends on organizational accounting policy. Invoice timing is monthly, generally three to twelve days after month end, while usage data arrives continuously, which is why estimates and true-ups exist. Commitment discounts may not appear on the invoice the way the organization wants. The chargeback file is aligned to the general ledger, in a predetermined currency. Confusions to avoid: treating chargeback as the more advanced option, assuming a chargeback file is the same as a showback report, and assuming the FinOps team owns the journal entry. Finance and accounting own the accounting system; the FinOps team supplies validated data and reconciliation.
:::

:::predict Northwind's close is on day four and the provider invoice arrives on day nine. Accounting wants to wait for the invoice before booking anything. What should the FinOps team recommend?
Book an estimate at close on an agreed basis, with a documented true-up entry once the invoice and usage data are validated, and track the variance between estimate and actuals as a chargeback indicator.
:::

## Back to the January meeting

The FinOps lead brings three things to the meeting with accounting. A one-page reconciliation calendar showing the close date, the invoice arrival window and the true-up window. The November chargeback file with the true-up column and a recharge rate per cost center that explains the 310,000 estimate against the final invoice. A proposal that the shared platform cost stays in showback until finance and the FinOps team agree on a split method, at which point chargeback can be built on the same rows. Accounting agrees to a standing fifteen-minute reconciliation slot inside the close. The November correction is posted, and the budget owner gets an answer that references a journal entry.
