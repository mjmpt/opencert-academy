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
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief The invoice that arrives after the close
Northwind Logistics closes its books on the fourth working day of the month. The cloud provider invoice for November arrives on day nine. In November the controller books an estimate of 310,000 for the cloud cost centers and tells the FinOps lead she will correct it when the invoice lands. The invoice lands, the correction is never booked, and two cost centers carry the November estimate into December. In January a budget owner asks why her number has not moved in three months. The FinOps lead has one meeting with accounting to explain what the chargeback file is for and why the timing gap exists.
:::

## Two jobs, one capability

Invoicing and chargeback covers developing specific reporting, service provider invoice reconciliation workflows and chargeback models, in direct collaboration with finance personas, with input from product and engineering personas. The output is technology cost data and reporting that fits specific budgets and accounting requirements.

The framework splits the work into two halves. Managing invoices is the operational side: purchase orders with providers, understanding each provider's invoicing format and procedures, and defining reconciliation procedures and policy. Managing chargeback is the finance side: defining how finance and accounting make decisions, integrating chargeback reporting into internal budget owners, processing the accounting close with accounting personas, and handling adjustments and corrections in accounting systems.

Invoice management follows the provider's calendar. Chargeback follows the close calendar. When the two disagree, the practice needs a written rule for what happens in between.

## Why reconciliation is hard

The framework names three sources of difficulty, and all three appear at Northwind.

- Timing. Invoices are received monthly between 3 and 12 days after the end of the previous month in most cases. Usage data, by contrast, is delivered continuously through the month, and consumption data can arrive after the month ends. A close that happens shortly after period end may have to use incomplete data and make estimates for total spend and for individual line items, with proper processes to reconcile with journal entries once data and invoicing are complete.
- Data accuracy and alignment. Technology invoices present summarized information detailed to a sub-account level, which can be hard to map to cost centers. Tags and shared cost splits are hard to validate against a summary. The impact of commitment discounts, including negotiated discounts, commitment discounts, savings plans and reserved instances, may not be included on the invoice the way the organization wants to see it.
- Volume. A large organization can receive numerous invoices across several providers and vendors, including separate invoices for prepaid commitments, usage, marketplace subscriptions and credit memos.

The framework adds a design point that answers most of these problems. This capability has strong ties to data ingestion, allocation, and reporting and analytics, including the recommended use of FOCUS terminology throughout the organization, which produces the integrated datasets that support both showback for all personas and reconciliation and chargeback reporting.

## Showback, chargeback, and the file finance can post

This is the distinction exam questions return to. The primary difference between showback and chargeback is the formality of sending expenses to official accounting budgets. Showback reporting can be used at any granularity to show any group, large or small, the costs of the scope it is responsible for. Chargeback posts the charge into the organization's budget or accounting system.

| | Showback | Chargeback |
| --- | --- | --- |
| What it does | Shows a group the cost of the scope it is responsible for | Sends expenses to official accounting budgets or finance systems |
| Granularity | Any level the group needs | Must match cost centers, general ledger codes and the close calendar |
| Who depends on it | Every persona that receives cost reporting | Finance and accounting, plus each profit and loss owner |
| Is it required | Showback is always required in any FinOps practice | Chargeback is not always required in every organization |
| Maturity signal | None on its own | None on its own; neither type of reporting should be considered more mature than the other |

The framework is explicit that chargeback is not always required. When technology costs are allocated to a single, or easily allocated set of cost centers, the additional cost and burden of creating official chargeback reporting may be unwarranted. It also notes that some actions in this capability depend on decisions made in the cost allocation capability: the tagging and allocation strategy determines how much ownership granularity you can establish, and how shared organizational costs will be identified. If shared costs cannot be identified in allocation, chargeback of those costs is limited to certain types, such as enterprise support charges and commitment based discounts.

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
        { "label": "A chargeback file that posts each product team's share into the general ledger", "next": "second", "verdict": "avoid", "outcome": "Finance rejects the file: no policy, no agreed split", "explain": "Chargeback posts to official budgets and requires agreement with finance on granularity, cost centers and close timing. Those decisions do not exist yet." },
        { "label": "A showback report that gives each product team its share of the platform cost", "next": "second", "verdict": "best", "outcome": "Four teams see their share before anyone books a journal", "explain": "Showback is always required and can be shown at any granularity. It builds the shared understanding that a later chargeback would depend on." }
      ]
    },
    "second": {
      "prompt": "The showback report is running. How do you handle the shared discount Northwind receives on committed use?",
      "choices": [
        { "label": "Charge the whole commitment to the account that bought it", "verdict": "avoid", "outcome": "One team looks expensive, the others look subsidized", "explain": "The framework describes commitment purchases made in a specific sub-account being charged to the account owner rather than by consumption as a crawl-level practice." },
        { "label": "Split the discount by each team's consumption and show the split as its own line", "verdict": "best", "outcome": "Teams see the rate benefit and the usage separately", "explain": "Allocating commitment based discounts by consumption, and showing them as a distinct component, is the direction the framework describes as the practice matures." }
      ]
    }
  }
}
```

The output of this capability is a chargeback file containing metadata and data, in the predetermined currency, aligned to the organization's general ledger for financial system ingestion. That sentence is a specification. Currency, cost center, general ledger code and period all have to be present, and the file has to arrive before the close, not after it.

Here is a small example of what Northwind's November file looks like once the allocation model is in place. Each row is one cost center, with the commitment discount allocated by consumption and a true-up column for the difference between the estimate booked at close and the final invoice.

```csv
cost_center,period,invoice_total,commitment_discount,true_up,chargeback_amount
CC-4100,2026-11,182000,-14000,0,168000
CC-4210,2026-11,96400,-7300,1200,90300
CC-4310,2026-11,41000,-3100,-1200,36700
```

The November estimate was booked on day four with the invoice missing, so CC-4210 and CC-4310 received a true-up entry in December once the invoice was validated. The file now reconciles, and the total of the chargeback amounts ties back to the invoice plus the discount treatment finance agreed.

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
Expect questions that contrast showback with chargeback, ask what the chargeback file must contain, or ask which reconciliation difficulty a described situation illustrates. Hold these distinctions. The primary difference between showback and chargeback is the formality of posting to official budgets, not the granularity and not the maturity. Showback is always required; chargeback depends on organizational accounting policy. Invoice timing is monthly, generally three to twelve days after month end, while usage data arrives continuously, which is why estimates and true-ups exist. Commitment discounts may not appear on the invoice the way the organization wants. The chargeback file is aligned to the general ledger, in a predetermined currency. Confusions to avoid: treating chargeback as the more advanced option, assuming a chargeback file is the same as a showback report, and assuming the FinOps team owns the journal entry. Finance and accounting own the accounting system; the FinOps team supplies validated data and reconciliation.
:::

:::predict Northwind's close is on day four and the provider invoice arrives on day nine. Accounting wants to wait for the invoice before booking anything. What should the FinOps team recommend?
Book an estimate at close on an agreed basis, with a documented true-up entry once the invoice and usage data are validated, and track the variance between estimate and actuals as a chargeback indicator.
:::

## Back to the January meeting

The FinOps lead brings three things to the meeting with accounting. A one-page reconciliation calendar showing the close date, the invoice arrival window and the true-up window. The November chargeback file with the true-up column and a recharge rate per cost center that explains the 310,000 estimate against the final invoice. A proposal that the shared platform cost stays in showback until finance and the FinOps team agree on a split method, at which point chargeback can be built on the same rows. Accounting agrees to a standing fifteen-minute reconciliation slot inside the close. The November correction is posted, and the budget owner gets an answer that references a journal entry.
