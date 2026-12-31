---
id: focp-l-2.2b
exam: focp
exam_version: "FinOps Framework 2026"
objective_ids: [focp-2.2]
lang: en
title: "Splitting the platform bill: four methods and the chargeback readiness test"
summary: "How proportional, even, fixed and usage based splits differ, how to choose one per shared item, and what must be true before a shared cost becomes an official chargeback."
origin: ai-draft
sources:
  - url: https://www.finops.org/framework/capabilities/allocation/
    title: "Allocation (FinOps Foundation)"
    checked: 2026-12-31
    expect:
      - "allocation of shared costs can be performed in a variety of ways including fixed allocations"
      - "shared costs are split using an appropriate distribution model"
  - url: https://www.finops.org/framework/capabilities/invoicing-chargeback/
    title: "Invoicing and Chargeback (FinOps Foundation)"
    checked: 2026-12-31
    expect:
      - "the primary difference between showback and chargeback is the formality"
      - "showback is always required in any finops practice, but chargeback is dependent on organizational accounting policies"
review:
  expert: { by: "Codex technical AI", date: "2026-12-31" }
  second: { by: "Codex editorial AI", date: "2026-12-31" }
status: published
---

:::brief The platform team wants its money back
Northwind Logistics runs one Kubernetes platform for all three business units, plus a central networking account and a support plan. The platform alone costs 96,000 a month. The technology cost center records networking and support separately. The platform team has asked Finance to recover the cost from the units that use it. Finance has two questions the FinOps lead cannot answer from the current report: which method was used to arrive at each unit's share, and whether the numbers are stable enough to post to the general ledger.
:::

## What counts as a shared cost

Shared costs are the lines that benefit more than one target and cannot be attributed by a single account or tag. The framework gives three common examples: "support costs that benefit all users, centralized networking services, or shared environments", which covers platforms and containers. A shared cost is not a failure of allocation. It is a normal feature of any estate large enough to have a platform team.

The framework is honest about the difficulty. Allocation and reporting of shared costs can be complex, and many early practices adopt an informed ignore approach, where a business decision is explicitly made to budget for the shared item centrally rather than allocate it from each cost center. That is a legitimate choice, and it is worth naming as a choice rather than letting it look like an oversight. The framework also notes that "most organizations use a mix of strategies", with some shared items allocated to cost centers and others funded centrally.

What you cannot skip is the decision record. The framework's shared cost strategy work asks the practice to define the need to share subsets of cost, "define mechanisms to share costs for each shared cost item", and document the apportionment and its impact on allocation targets. A shared item with no documented method will be re-litigated every quarter.

## Four ways to split it

The framework lists the options without ranking them: "allocation of shared costs can be performed in a variety of ways including fixed allocations", proportional splits, or proxy metrics that produce a variable proportion. The maturity descriptions add even-split to the list, so the working set is four methods.

| Method | Basis of the split | Fits when | Argument it invites |
|---|---|---|---|
| Proportional | each target's share of a driver such as direct spend | the driver is available, agreed, and already reported | a large unit says it is subsidising the platform |
| Even split | equal shares across all targets | targets are genuinely similar and no driver is defensible | a small unit says it pays for capacity it does not use |
| Fixed | pre-agreed amounts or percentages | the platform cost is stable or contracted for the period | the number drifts as usage grows |
| Usage based | a measured proxy such as pods, CPU hours, or tickets | usage data exists at resource level | it needs metering and ingestion work first |

The choice is per item, not per company. The framework says to "choose for each shared cost what kind of allocation policy generates the best value for the organization". A support plan might be split proportionally by spend, a container platform by measured consumption, and a fixed network circuit by an even split. Recording the method beside the item is what makes the report defensible.

Two properties are worth testing before you commit. Proportional splits track the driver, so they move when the business moves and they are easy to explain to a CFO. Usage based splits track consumption, so they move when engineering behavior moves, which is the behavior you are trying to influence. A method that nobody can reproduce from the source data is worse than a crude method everyone accepts.

:::predict A unit asks why its share went up while its own spend went down
Question: the proportional split allocated more to Retail this month even though Retail's direct spend fell by 4 percent. Is the split wrong?
Answer: not necessarily. Under a proportional split the share depends on the unit's spend relative to the total, so a unit whose spend falls more slowly than everyone else's sees its percentage rise. The shared cost total may also have grown. Check the driver and the shared total before you change the method.
:::

## Worked example: 96,000 across three units

Northwind's shared platform cost for the month is 96,000. Direct cloud spend by unit is 240,000 for Retail, 400,000 for Logistics, and 560,000 for Wholesale, a total of 1,200,000. Under a proportional split by spend:

| Unit | Direct spend | Share | Allocated share |
|---|---|---|---|
| Retail | 240,000 | 20.0 percent | 19,200 |
| Logistics | 400,000 | 33.3 percent | 32,000 |
| Wholesale | 560,000 | 46.7 percent | 44,800 |
| Total | 1,200,000 | 100 percent | 96,000 |

The arithmetic is the same pattern the framework publishes for its apportionment validation measure, which divides each target's driver by the total driver and multiplies by the shared cost. The validation check is simple: "total apportionment of shared costs / total shared costs" should equal one. If your three shares sum to 95,900 or 96,300, you have a rounding problem or a missing target, and you find it before Finance does.

Now change the method on the same numbers. An even split gives 32,000 per unit. A fixed agreement might set 25,000, 30,000, and 41,000 for the year. A usage based split might read pod counts of 18,000, 9,000, and 3,000 from the metering data and produce 57,600, 28,800, and 9,600. Four defensible answers to the same question, which is why the method has to be written down before anyone sees a number.

:::exam-lens Method selection and the maturity traps
Consider a scenario that describes a cost and a data constraint, then asks for the appropriate method. Three traps. First, choosing a usage based split when the usage data does not exist at the needed granularity; the framework ties this method to metering and ingestion work, so it is a project, not a switch. Second, treating chargeback as the goal of allocation; the framework says neither showback nor chargeback is more mature than the other, and chargeback is not always required. Third, assuming proportional splits spread discounts the way the framework expects. The walk maturity description states that discounts are spread proportionally across all teams, and the advanced stage adds that shared cost recovery reflects commercial discounts and commitment based discounts. If a question mentions recovering a discount, the answer involves proportionality and the cost basis, not an even split.
:::

## Showback first, chargeback when the books are ready

The framework draws the line between the two precisely: "the primary difference between showback and chargeback is the formality" of sending expenses to official accounting budgets. Showback reports a cost to the group responsible for it, at any granularity. Chargeback posts it.

The framework explains the distinction: "showback is always required in any finops practice, but chargeback is dependent on organizational accounting policies". And chargeback is not always required: when technology costs sit in a single or easily allocated set of cost centers, the additional burden of official chargeback reporting may not be warranted.

That means the readiness question is not about maturity. It is about whether the numbers can survive an accounting process. Chargeback depends on decisions made in cost allocation, since the tagging and allocation strategy determines what granularity of ownership you can establish. Provider invoices also present summarized information, often only to sub account level. Reconciliation is therefore a prerequisite, not a refinement.

A readiness test that reflects those dependencies:

1. Coverage: the majority of spend is allocated directly, and shared items are identified and labeled.
2. Method: each shared item has a documented split method, an owner, and a review date.
3. Reconciliation: the normalized total ties to the provider invoice within a stated tolerance.
4. Basis: Finance has agreed whether the chargeback uses billed or amortized cost, and the same basis is used every month.
5. Corrections: there is a process for restatements after the accounting period closes, since invoices can arrive days after month end and usage data can arrive later.
6. Communication: each unit has seen its share in a showback report before the first chargeback lands.

Point four deserves emphasis. A chargeback built on the cash view charges one unit for a commitment purchase that benefits three, and the argument that follows is not about the split method. A chargeback built on the amortized view has to be labeled as such, because it will not match the invoice line the unit's finance partner can see. Pick one, label it, and keep it stable.

:::warning The retroactive restatement
Provider invoices commonly arrive several days after the month ends, and usage data can land after that. If you post a chargeback on estimated data and then correct it a week later, you have moved money between cost centers after their books closed, which is the kind of event that gets a FinOps practice banned from the ledger. Agree the estimate process, the tolerance, and the correction window with Finance in writing before the first posting, and show the estimated share as estimated in the showback report that precedes it.
:::

The lab below puts the decision in the room. Work through it before you read the closing section.

```oca-lab
{
  "id": "focp-l-2.2b-shared-cost-method",
  "type": "branch",
  "title": "Choose a split method for a shared platform cost",
  "prompt": "Northwind must allocate 96,000 a month of shared platform cost across three business units and prepare for a chargeback decision.",
  "trademark": "Browser simulation based on FinOps Foundation framework pages (CC BY 4.0). FinOps is a trademark of the FinOps Foundation. OpenCert Academy is not affiliated with the FinOps Foundation.",
  "start": "start",
  "nodes": {
    "start": {
      "prompt": "Direct spend by unit is available and already reported monthly, but there is no metered pod level usage data yet. Which split method do you propose for this item?",
      "choices": [
        {
          "label": "Proportional to each unit's direct spend",
          "next": "second",
          "verdict": "best",
          "outcome": "A defensible split that Finance can reproduce from the existing report",
          "explain": "The framework lists proportional splits among the supported methods, the driver is already reported, and the arithmetic can be validated by checking that total apportionment equals total shared cost."
        },
        {
          "label": "Usage based on measured pod consumption",
          "verdict": "avoid",
          "outcome": "Blocked on a metering project",
          "explain": "The framework ties usage or proxy metric splits to metering and ingestion work. Without resource level usage data the split cannot be produced, let alone defended."
        },
        {
          "label": "Even split across the three units",
          "verdict": "avoid",
          "outcome": "A small unit pays for capacity it does not use",
          "explain": "An even split is defensible only when the targets are genuinely similar and no driver exists. Here a trusted driver exists, so an even split transfers cost away from the largest consumer."
        }
      ]
    },
    "second": {
      "prompt": "Leadership now wants official chargeback next quarter. The normalized total still differs from the provider invoice by about 2 percent and the basis has not been agreed with Finance. What do you do first?",
      "choices": [
        {
          "label": "Stay on showback, agree the cost basis, and reconcile to the invoice",
          "next": "third",
          "verdict": "best",
          "outcome": "A chargeback that survives the ledger",
          "explain": "Showback is always required and chargeback depends on accounting policy and on cost allocation decisions. Reconciling to the invoice and agreeing billed versus amortized cost are the prerequisites the framework names."
        },
        {
          "label": "Post the chargeback now and true up the differences next month",
          "verdict": "avoid",
          "outcome": "Money moves between cost centers after their books close",
          "explain": "Provider invoices arrive days after month end and usage data can arrive later. Posting an unreconciled estimate creates corrections after close, which is what the invoicing and chargeback capability warns about."
        }
      ]
    },
    "third": {
      "prompt": "Two months later the reconciliation holds and Finance has signed the basis. What still has to be true before the first chargeback is posted?",
      "choices": [
        {
          "label": "The split method has been replaced with the most granular one available",
          "verdict": "avoid",
          "outcome": "A defensible split is swapped for one nobody has agreed",
          "explain": "The framework asks for the allocation policy that generates the best value for the organization, chosen per shared item. Granularity is not a goal by itself, and changing method at posting time breaks comparability."
        },
        {
          "label": "Each unit has seen its share in showback, and the chargeback states its cost basis",
          "verdict": "best",
          "outcome": "The first posting matches expectations and the ledger line is explained",
          "explain": "Showback at any granularity is the rehearsal for chargeback. Labelling the basis matters because an amortized chargeback will not match the invoice line a unit's finance partner can see."
        }
      ]
    }
  }
}
```

## What Northwind does

Northwind splits the container platform proportionally by direct spend for the first two quarters and documents the method, the owner, and the review date. It starts a metering project so a usage based split becomes possible later. The networking account gets an even split, because the circuit is the same size for every unit. The support plan stays centrally funded and is recorded as an informed ignore decision, which is a decision rather than a gap.

Chargeback waits. The showback report goes out monthly with the basis and the method on the page, and the reconciliation against the invoice becomes a standing item. When the reconciliation holds for two consecutive months and Finance has signed the basis, Northwind posts its first chargeback. That is the same split, at the same numbers, with a different level of formality.
