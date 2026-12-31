---
id: focp-l-3.5
exam: focp
exam_version: "FinOps Framework 2026"
objective_ids: [focp-3.5]
lang: en
title: "What one order costs to serve"
summary: "Unit economics ties technology spend to the value it creates. This lesson covers the two families of unit metric, how to choose a denominator, and the arithmetic behind cost per call, cost per order and cost per million tokens."
origin: ai-draft
sources:
  - url: https://www.finops.org/framework/capabilities/unit-economics/
    title: "Unit Economics (FinOps Foundation)"
    checked: 2026-12-31
    expect:
      - "unit economics brings together what an organization spends on technology and the value that technology spending creates"
      - "unit metrics can generally be sorted into two broad categories"
      - "the most actionable view is a trend over time within a defined finops scope"
      - "cost per api call = total api costs / number of api calls"
  - url: https://www.finops.org/framework/domains/
    title: "FinOps Domains (FinOps Foundation)"
    checked: 2026-12-31
    expect:
      - "connect the usage and cost data with the business value it creates"
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief The question after the board meeting
Northwind Retail's finance director has the cloud invoice in one hand and the order volume report in the other. The invoice rose nine percent last quarter and the order count rose eleven. She asks a question that has no answer in either document: what does one order cost us to serve? The platform team can quote cost per virtual CPU and cost per gigabyte stored. Nobody can connect those numbers to the 320,000 orders the platform processed last month.
:::

## What unit economics ties together

The FinOps Foundation describes the capability in one sentence: "unit economics brings together what an organization spends on technology and the value that technology spending creates". The framework adds the reason it matters: without a way to relate costs to benefits received, it is difficult to understand whether spending is appropriate.

Unit economic metrics can be defined for many aspects of technology usage. They may track technology cost by revenue, per million authorized users, per transaction, per customer or per case resolved, depending on the goals of the organization or the product. They can also be defined for technical aspects such as cost per service request, cost per workload, cost per seat used, cost per virtual machine, cost per gigabyte stored or cost per token.

Two pieces of the framework's framing are worth internalizing. The first is the marginal view. Unit economics is often discussed in terms of marginal cost and, where feasible, marginal revenue, and comparing the two can highlight break-even points and profitability dynamics. Where revenue attribution is difficult, outcome value proxies are used, such as demand, throughput, customer experience, risk reduction or service levels. A hospital cannot easily attribute revenue to a scheduling service, but it can count appointments booked.

The second is the scope of comparison. The framework observes that many organizations find the most actionable view is a trend over time within a defined FinOps scope, rather than forcing broad comparability across unrelated business objectives, products or services. A cost per order for one product over six quarters tells you something. A cost per order compared across a retail bank and a hospital tells you almost nothing.

## Two families of unit metric

The framework sorts unit metrics into two broad categories, and the sort matters because the two kinds are used by different people for different decisions.

| Family | Examples from the framework | Who acts on it | What it is good at |
|---|---|---|---|
| Resource efficiency unit metrics | Cost per gigabyte stored, cost per gigabyte transferred, cost per virtual CPU, cost per seat used, cost per token | Engineers | Controllable signals inside the engineering domain; demonstrating design and operational improvement |
| Business unit metrics | Cost per tenant, cost per transaction, cost to serve, cost per case resolved | Product owners and leadership | Broader organizational context; explicit tradeoffs across cost, speed, quality and risk |

The framework's guidance on the two is not symmetrical. Engineers can more easily implement resource efficiency unit metrics because they are controllable signals within their domain. Implementing business unit metrics provides broader organizational context and is often an indicator of higher maturity. A practice at crawl maturity typically starts with the technical family, because the data is already in the billing file and the denominator is a resource count. The business family requires outcome data from systems the FinOps team does not own.

For organizations adopting generative AI, the framework describes a typical path. Early unit economics often starts with cost per token and expands toward outcome-oriented measures such as cost per assist, cost per agent action or cost per case deflected, so decision makers understand what the token was used for and what value it generated.

## Choosing the denominator

The framework's functional activities put the sequence in a useful order: define and document the goals the organization is trying to achieve, define the metrics that will drive the decisions, behaviors or outcomes needed, and then define the measurements that are appropriate to evaluate technology use and cost. In other words, pick the goal first and the denominator second.

Three tests help in practice.

- **Does the denominator move with the cost?** A denominator that is fixed while cost varies, such as a count of offices, produces a metric that only measures cost. That can be useful, but it is not unit economics.
- **Will the consumer of the number act on it?** A product owner can change packaging or pricing in response to cost per transaction. An engineer can change storage tiering in response to cost per gigabyte. A number nobody can act on becomes a dashboard ornament.
- **Can the denominator be measured consistently?** The framework asks for a common repository of usage and billing data, and points to FOCUS as a standardized billing and usage schema that can simplify normalization of cost datasets and the terminology used in unit economics reporting. If the order count comes from a report that changes definition each quarter, the trend is noise.

The framework also asks teams to distinguish resource efficiency unit metrics from business unit metrics and to clarify how they relate. That clarification is the bridge the exam likes: cost per gigabyte stored falls because of tiering, and cost per order falls because of that plus the change in storage per order. Both are true, and only one is actionable by a specific team.

:::warning A denominator that hides the demand shift
A cost per order that improves while total spend rises is a legitimate outcome if order volume grew faster than cost. It is a problem if the denominator was restated, for example by excluding refunded orders or by moving a channel out of the count. The framework treats documentation of metric definitions, assumptions and cost inclusions as part of the practitioner's role for exactly this reason. Before celebrating an improving unit cost, confirm the denominator is measured the same way it was last quarter.
:::

## Worked arithmetic

Three calculations, all built on the same shape: a cost over a period divided by a volume over the same period.

**Cost per API call.** The framework's own example: total API costs of $1,200 over 240,000 calls gives $1,200 divided by 240,000, which is $0.005 per call. The formula is stated as cost per api call equals total api costs divided by number of api calls.

**Cost per order at Northwind.** The order service carries $14,400 of effective cost for the month and processed 320,000 orders.

```text
cost per order = $14,400 / 320,000
               = $0.045 per order
```

Two months later the same service costs $15,700 and processes 355,000 orders, so the unit cost is $0.0442 and the total rose by nine percent. The finance director's question now has an answer: spend went up, unit cost went slightly down, and the driver was volume. That is the reading the framework calls economies of scale rather than a runaway cost driver.

**Cost per million tokens.** An AI feature spends $1,350 on inference over a month and consumes 450 million tokens.

```text
cost per million tokens = $1,350 / 450
                        = $3.00 per million tokens
```

This is a resource efficiency metric. It tells the engineering team whether caching or prompt changes reduced the cost of a call. It does not tell the product owner whether the feature is worth running. For that, the denominator changes to assists or deflected cases, which is the step the framework describes for generative AI.

Unit costs can also expose underutilized services, prompt consolidation or architecture changes, and highlight cases where costs are outpacing delivered value. The framework is careful to note the converse: rising costs are not always negative if proportionally more business value is being delivered.

:::exam-lens Sorting the metric and reading the direction
Expect two kinds of stem. One gives a metric and asks which family it belongs to: cost per gigabyte stored and cost per token are resource efficiency metrics, cost per case resolved and cost to serve are business unit metrics. The other gives a cost, a volume and a period and asks for the unit cost, or gives two periods and asks what the trend means. Watch the units: a cost per million tokens answer must divide by millions, not by tokens. Also expect the framework's claim that business unit metrics are often an indicator of higher maturity.
:::

:::predict A team reports that cost per token fell from $4.10 to $3.00 per million while total inference spend rose by 60 percent. What should you check before calling it an improvement?
Check the volume. If token consumption grew faster than spend, the unit cost fell because of volume or because of rate and efficiency work, and total spend rose for a legitimate reason. Then check whether the token count is measured the same way, since a change in how cached or batched requests are counted can move the denominator without changing the workload. The unit cost is an efficiency signal, not a verdict on value.
:::

## From a number to a decision

The framework ends its definition section with a claim that is easy to skim past: unit costs are more than KPIs, because they can guide a cultural shift. It describes engineers becoming cost conscious architects, product teams building value driven features, and leadership steering technology investments toward outcomes aligned with business strategy. The measure is not only whether the dashboard exists. The framework's own success measures focus on the percentage of teams using unit economics in decision making and the percentage of priority areas where business unit metrics are stable enough to reduce repeated debate over definitions.

Back at Northwind, the answer to the finance director is a short table rather than a single figure: cost per order by month, the order volume behind it, and a note that the storage tiering change moved cost per gigabyte stored in the same period. She can now ask a better question, which is whether the eleven percent order growth is expected to continue and what the unit cost does at that volume. That is the shift the capability is trying to produce, from arguing about an invoice to discussing a trend.
