---
id: focp-l-4.3b
exam: focp
exam_version: "FinOps Framework 2026"
objective_ids: [focp-4.3]
lang: en
title: "Scheduling, autoscaling, and the ask that engineers accept"
summary: "Turn usage optimization into scheduled environments, scaling policies and a working relationship with engineering, with thresholds and timelines that survive contact with a sprint plan."
origin: ai-draft
sources:
  - url: https://www.finops.org/framework/capabilities/usage-optimization/
    title: "Usage Optimization (FinOps Foundation)"
    checked: 2026-12-31
    expect:
      - "pre-production resources are the biggest targets"
      - "scheduling the time when an environment or resource runs saves both cost and environmental impact"
      - "this work is primarily done by engineering"
      - "share recommendations with engineering and other relevant personas"
  - url: https://www.finops.org/framework/capabilities/sustainability/
    title: "Sustainability (FinOps Foundation)"
    checked: 2026-12-31
    expect:
      - "right-size workloads to match actual demand, rationalize unused saas licenses"
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Meridian Freight and the spreadsheet nobody opened

Meridian Freight runs eleven pre-production environments for a freight booking platform. The FinOps analyst built a careful report showing each environment, its hourly cost, and the hours with no traffic, then sent it to the platform lead with a note asking for start and stop schedules. Four weeks later nothing had changed. The platform lead replied that the environments were needed for demos, that one of them backed a shared test database, and that the report did not say which change to make first. In the same month the engineering director asked why the optimisation programme had produced savings on paper that never reached the bill.

:::

## Scheduling is the first lever and the easiest to refuse

The FinOps Foundation's framework is unusually blunt about where to start: pre-production resources are the biggest targets and should always require scheduled start/stop at launch when feasible. Two words carry the instruction. Pre-production comes first because nothing in a development or test environment needs to run at three in the morning. At launch matters because a schedule added six months later is a negotiation, while a schedule created with the environment is a default.

The benefit is stated in the same place: scheduling the time when an environment or resource runs saves both cost and environmental impact. That second half is worth keeping in the conversation. A scheduling recommendation framed only as a saving invites the reply that the saving is small. Framed as a saving and an emissions reduction, it lines up with the sustainability commitments many engineering leaders already report on.

Scheduling also applies to work that is not an environment. The framework describes temporal shifting for processes not bound to run at a specific time, which can be scheduled to run at times that optimize cost and/or carbon impact, such as when lower-price compute or lower-carbon intensity electricity is available. A nightly reconciliation job, a model retraining run, a report generation step: none of these care whether they start at 02:00 or 05:00, and the difference is a rate or an emissions factor rather than an architecture change.

What scheduling does not do is resize anything. A scheduled environment that is oversized for its working hours is still oversized. That is why the sequence matters: schedule first to remove the hours nobody uses, then look at size for the hours that remain.

A worked extract makes the size of the prize visible before anyone opens a ticket:

```csv
environment,hourly_cost,hours_per_week,idle_hours_per_week,proposed_window
booking-dev-01,2.10,168,140,Mon-Fri 07:00-19:00
booking-test-02,3.40,168,140,Mon-Fri 07:00-19:00
shared-test-db,1.80,168,96,Mon-Sat 07:00-23:00
```

```
weekly_saving = hourly_cost * idle_hours_per_week
```

For booking-dev-01 that is 2.10 times 140, or 294 a week before any exception window. Three rows like that are enough to justify the conversation, and they are specific enough for an environment owner to check in a minute.

## Scaling and the cost curve it creates

Scaling is the lever for resources that have the ability to scale up or down depending on variable usage needs throughout the day or month. The framework's guidance on finding it is a data instruction: identifying high cost or high impact usage patterns with cyclical characteristics can highlight opportunities where dynamic scaling could be introduced. Look for the cycle first, then for the resource.

Fully elastic services need a different treatment. The framework lists serverless executions, AI tokens, and other execution units as resources which are fully elastic, and says that workload management for these means identifying ways in which the executions are triggered and managing executions that are less valuable. There is no schedule to add to a function that fires on an event. The lever is the trigger: a retry loop with no backoff, a polling interval set to seconds when minutes would do, a token budget with no ceiling.

| Lever | Who acts | Lead time | What done looks like |
|---|---|---|---|
| Scheduled start and stop | Platform or environment owner | Days | A schedule in place, exceptions named, no manual overrides |
| Autoscaling policy | Application team | Weeks | Policy tracks the right metric and has been tested at peak |
| Temporal shift of batch work | Data or batch owner | Days | Job start window documented with downstream dependencies |
| Rightsizing | Application team with FinOps analysis | Weeks to a quarter | New size running, peak load validated, rollback recorded |
| Architectural change | Engineering and architecture | Quarters | Options compared at design time, cost per unit measured after |
| Trigger or token ceiling change | Application team | Days | Invocation volume and cost per thousand executions tracked |

Read the lead time column before you write the recommendation. A scheduling change can land in a week. A rightsizing needs a window and a validation. An architectural change is a project. Recommendations that ignore lead time get filed with the ones that were never realistic.

## Recommendations that engineering will actually take

The framework is clear about who does this work: this work is primarily done by engineering, using guidelines and strategies formed collaboratively with FinOps, product, and other relevant personas. That sentence should change how a FinOps team writes. You are not issuing findings to a supplier. You are producing a prioritized list for people who have another job, and the framework describes the collaboration step explicitly: share recommendations with engineering and other relevant personas, and collaborate to agree on realistic timelines and accountability for action.

Meridian's report failed that step in three ways. It did not rank the eleven environments. It did not say what to change. It did not name a timeline or an owner. A useful recommendation has all three, and the framework points at the same components when it describes what a usage optimization strategy should contain: which types of resources and usage areas should be prioritized, thresholds for taking action so that time is not wasted on trivial improvements, target KPIs, and guidelines for making tradeoffs.

Thresholds are the part teams skip and later regret. Without a floor, a report produces dozens of rows worth a few units each and the engineering lead concludes the programme is noise. Set the floor, publish it, and let the small items fall below it until they are automated away.

Engineering leadership is the other half. The framework states that engineering leadership is critical to establishing the cadence and highlighting the need to maintain optimization of workloads at the appropriate level. A FinOps team cannot set that cadence from outside the engineering org chart. What it can do is give the engineering director a number that makes the cadence worth their attention.

:::exam-lens Who acts, and what counts as a recommendation

This objective tests the division of labour. Usage optimization is primarily done by engineering, with FinOps forming the strategy, producing the analysis, and agreeing timelines. An answer that says FinOps implements rightsizing, or that engineering owns the strategy and FinOps owns the changes, is wrong.

It also tests what makes a recommendation usable. The framework asks for realistic timelines and accountability agreed with engineering, and for thresholds that stop time being wasted on trivial improvements. An answer that says to send a ranked list of every resource below fifty percent utilization is wrong on both counts: it has no threshold and no agreed timeline.

:::

:::warning The savings number that never reaches the bill

Meridian's programme reported savings on paper because the report valued every idle hour at the list rate and counted the same hours twice, once as a scheduling opportunity and once as a rightsizing opportunity. The framework warns about this directly in its treatment of rate optimization, where recommendations to purchase commitments may conflict with recommendations to change the type or size of a resource, and a team may double count potential cost avoidance. The same discipline applies inside usage optimization: one change, one saving. Report savings only after the change is implemented and the invoice shows it, and keep the forecast saving in a separate column from the realized saving.

:::

:::predict A team proposes autoscaling for a service whose traffic is flat through the working day and zero at weekends. What is the better lever, and why?
Scheduling, not autoscaling. Autoscaling responds to variable demand within the hours the service runs, and this service has no variation inside those hours. What it has is a long period of no demand at all, which is what scheduled start and stop is for. The framework's scaling guidance points at usage patterns with cyclical characteristics inside the running period; a weekend shutdown is a scheduling decision. Autoscaling would also keep a minimum capacity alive through the weekend, which is the cost the team is trying to remove.

:::

## What Meridian changed in the ask

Meridian rewrote the report as a three-row recommendation with a floor. Environments with a forecast saving above the published threshold were listed with an owner, a proposed schedule, and a date. The shared test database was pulled out into its own row with the dependency written down, because a schedule that breaks another team's test suite will be reverted within a day. The demo requirement became a named exception window rather than a reason to leave everything running.

Two of the three schedules landed in the first month. The third waited for a release window, which was fine, because the timeline had been agreed rather than assumed. The engineering director got a single number for the quarter and a list of what was still open. The next request from the platform team was for the tooling to set schedules at environment creation, which is the outcome the framework describes when it says engineering takes on primary responsibility for its usage over time.
