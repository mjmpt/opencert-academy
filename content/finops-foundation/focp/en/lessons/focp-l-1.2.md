---
id: focp-l-1.2
exam: focp
exam_version: "FinOps Framework 2026"
objective_ids: [focp-1.2]
lang: en
title: "Six principles that settle arguments about technology cost"
summary: "Explains the six FinOps principles, shows what each one commits an organization to, and works through a real disagreement where two principles appear to conflict."
origin: ai-draft
sources:
  - url: https://www.finops.org/framework/principles/
    title: "FinOps Principles (FinOps Foundation)"
    checked: 2026-12-31
    expect:
      - "these principles are in no particular order, and they are each important to finops success"
      - "accountability of usage and cost is pushed to the edge"
      - "rate, commitment, and discount optimization are best centralized"
      - "an increasing amount of every technology category is becoming consumption-based, granular, and more variable"
  - url: https://www.finops.org/framework/
    title: "FinOps Framework (FinOps Foundation)"
    checked: 2026-12-31
    expect:
      - "principles teams need to collaborate business value drives technology decisions"
      - "the framework is flexible and non-prescriptive"
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Two proposals in one steering meeting

Northwind Health runs a regional hospital group and a monthly technology cost review. This month finance proposes that all commitment purchases move into a central team, because three product teams bought overlapping coverage last quarter. The platform lead proposes the opposite: each product team should buy its own commitments, because only the team knows which workloads will survive the year. Both speakers quote the framework. Both quotes are accurate. The meeting needs a way to decide, not another round of opinions.

:::

## Principles as tie-breakers rather than a scorecard

The FinOps Foundation publishes six principles and states that they are in no particular order, that each is important to success, and that members should understand and practice all of them. That last point matters more than it looks. The principles are not a maturity ladder and not a menu. They are the reasoning you use when two reasonable people want different things.

Because the framework is flexible and non-prescriptive, the principles do not tell Northwind which team signs a contract. They tell the meeting what a good answer has to satisfy: faster decisions from the people closest to the work, financial accountability that survives contact with engineering, data that arrives in time to matter, and a purchasing model matched to the shape of the cost. Hold those four requirements in mind and the commitment argument becomes solvable.

## The six principles in the framework's own terms

### Teams need to collaborate

The framework asks finance, technology, product, and leadership to work together at the speed and granularity each area requires. Coordination runs from executives to engineers and across all personas so that everyone is aimed at the same strategic goals, and teams work together to improve for efficiency and innovation.

What it rules out: a finance team that emails a cost report to engineering once a month and calls that partnership. Collaboration means a shared forum where the people who spend and the people who pay look at the same numbers.

### Business value drives technology decisions

Unit economics and value-based metrics demonstrate business impact better than aggregate or categorized spend. The framework asks for conscious trade-off decisions among cost, quality, and speed, use of the strengths of each technology category, and differentiation through scopes that target specific business goals.

What it rules out: a target expressed only as a percentage reduction. A percentage target has no view on which product generates margin and which one merely consumes budget.

### Everyone takes ownership for their technology usage

Accountability for usage and cost is pushed to the edge, with engineers taking ownership of costs from architecture design through ongoing operations. Individual feature and product teams manage their own mix of technology usage against budgets they help control, decision-making about cost-effective architecture is decentralized, and technical teams treat cost as a first-class metric from the start of the software development lifecycle.

What it rules out: a central team that approves every instance size. Central approval slows the loop and removes the feedback that teaches a team to design for cost.

### FinOps data should be accessible, timely, and accurate

Cost data is processed and shared as soon as it becomes available, because fast feedback loops produce more efficient behavior and real-time visibility drives better utilization. Consistent visibility reaches all levels of the organization, forecasting and planning are created, monitored, and improved in real time, trending and variance analysis explain cost movements, internal benchmarking spreads good practice, and FOCUS and similar methods improve normalization across categories.

What it rules out: perfect data delivered too late. A quarterly reconciliation is accurate and nearly useless for a decision that has already been made.

### FinOps should be enabled centrally

A centralized FinOps function encourages, evangelizes, and enables best practices in a shared accountability model. Executive communication and alignment between business and technology strategy are better enabled through a central team, and rate, commitment, and discount optimization are best centralized to take advantage of economies of scale and to let engineers stay focused on optimizing usage.

What it rules out: assuming that central enablement means central control of usage. The principle covers rates and enablement, not the decision to run a workload.

### Take advantage of the variable cost model of the cloud

Each technology category entails cost models that have pros and cons for a business, and an increasing amount of every technology category is becoming consumption-based, granular, and more variable. The framework asks practitioners to use lessons learned in managing cloud in other categories, to weigh cost model alongside technical requirements, to embrace just-in-time prediction, planning, and purchasing of capacity where it reduces waste, to prefer agile iterative planning over static long-term planning, and to shift toward proactive architecture with continuous adjustment rather than infrequent reactive cleanups.

What it rules out: treating a long-term purchase as automatically better because the unit rate is lower. A commitment is a bet about the future shape of a workload.

## Reading the principles as a comparison

| Principle | The decision it settles | How you know the organization broke it |
|---|---|---|
| Teams need to collaborate | Who sits in the room when cost is reviewed | Engineering first hears about cost in a finance slide |
| Business value drives technology decisions | Which spend is worth keeping | The only target on the slide is a percentage cut |
| Everyone takes ownership for their technology usage | Who can change the resource | Large cost lines have no named accountable owner |
| FinOps data should be accessible, timely, and accurate | How fast a decision can react to cost | The newest cost data is the closed invoice |
| FinOps should be enabled centrally | Who negotiates rates and runs enablement | Every team negotiates its own discount with the same vendor |
| Take advantage of the variable cost model of the cloud | How capacity is bought and planned | Multi-year purchases for workloads with short expected lives |

## Working the Northwind argument

Northwind's two proposals each quote a principle correctly. The central buyer is right that rate, commitment, and discount optimization are best centralized, and the platform lead is right that the team consuming a resource should own the decision to use it. The framework does not ask you to pick one and silence the other. It asks you to separate the two decisions that were bundled into one sentence.

```yaml
decision: who buys commitment coverage for compute
proposal_a: central finance team buys all commitments
proposal_b: each product team buys its own commitments
principles_in_play: [FinOps should be enabled centrally, Everyone takes ownership for their technology usage]
resolution: central purchase against an aggregated forecast, with team approval for workloads scheduled for retirement
evidence_needed:
  forecast_12_months: usage forecast per product team
  retirement_list: workloads with a migration or retirement date
  coverage_calendar: current coverage and expiry dates
check: engineers stay focused on usage, and no team is locked into coverage for a service it plans to leave
```

The resolution works because it splits the purchase from the usage decision. The central team aggregates forecasts and negotiates, which captures the economies of scale the framework describes. Each product team still owns its usage and can veto coverage for a workload it intends to retire. When a team later right-sizes its fleet, the central team adjusts the next purchase rather than defending a commitment the team never wanted.

The same pattern resolves most principle arguments you will meet. Ask which decision each person is really defending, then find the principle that covers that decision. Ownership at the edge answers questions about usage. Central enablement answers questions about rates, discounts, and shared practice. When two people cite different principles, they are often describing two different decisions.

:::exam-lens Which principle applies, and which one does not

The objective tests whether you can match a situation to the principle that governs it. The most common confusion pairs ownership at the edge with central enablement, as if the framework had to choose. It does not: a central team negotiates rates and enables practice while engineers own usage. The second confusion concerns the variable cost model. That principle is not a claim that cloud is always cheaper, and it is not limited to cloud; it asks you to match the purchasing and planning approach to the shape of the cost. A third confusion treats accessible data as a demand to share everything with everyone. The principle asks for data that is timely, accurate, and normalized, reaching every level of the organization in a form each level can use.

:::

:::predict A team proposes a three-year commitment for a service it plans to migrate off in nine months because the unit rate is 40 percent lower. Which principle is at risk, and what would you ask before signing?

The principle at risk is taking advantage of the variable cost model, read together with business value. The discount is real, and the commitment converts a variable cost into a fixed obligation for a service the team has already decided to leave. Before signing, ask for the migration date, the exit cost, and whether the commitment can be exchanged or resold. If the answer is that the team cannot exit cleanly, the cheaper unit rate is a price paid for a stranded asset.

:::

:::warning Principles used as slogans to end a meeting

The principles are easy to quote and hard to practice. "Everyone takes ownership" has been used by finance teams to withdraw their analysts and leave engineers holding an invoice with no context. "Enabled centrally" has been used to move every decision into a headquarters team that no longer sees the workload. If a principle is being used to remove a voice from the conversation, check it against the other five. The framework asks organizations to practice all of them, and a reading that deletes collaboration or ownership is a misreading.

:::

## What Northwind decided

Northwind adopted the split: one central purchasing calendar, an aggregated twelve-month forecast, and a veto list of workloads with retirement dates. The next quarter, coverage rose without a single team committing to a service it was about to retire.

The meeting changed because the argument changed shape. Instead of asking which team was right, the practitioners asked which decision each proposal addressed, then applied the principle that covers it. That habit is what the objective means by understanding the principles: not reciting six sentences, but using them to make a decision that survives the next quarter.
