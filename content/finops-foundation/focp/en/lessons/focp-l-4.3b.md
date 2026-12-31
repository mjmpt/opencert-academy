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
  expert: { by: "Codex technical AI", date: "2026-12-31" }
  second: { by: "Codex editorial AI", date: "2026-12-31" }
status: published
---

:::brief Meridian Freight and the spreadsheet nobody opened

Meridian Freight runs eleven pre-production environments for a freight booking platform. The FinOps analyst built a careful report showing each environment, its hourly cost, and the hours with no traffic, then sent it to the platform lead with a note asking for start and stop schedules. Four weeks later nothing had changed. The platform lead replied that the environments were needed for demos, that one of them backed a shared test database, and that the report did not say which change to make first. In the same month the engineering director asked why the optimisation programme had produced savings on paper that never reached the bill.

:::

## Scheduling is the first lever and the easiest to refuse

The FinOps Foundation's framework is unusually blunt about where to start: pre-production resources are the biggest targets and should always require scheduled start/stop at launch when feasible. Two words carry the instruction. Pre-production comes first because nothing in a development or test environment needs to run at three in the morning. At launch matters because a schedule added six months later is a negotiation, while a schedule created with the environment is a default.

The benefit is stated in the same place: scheduling the time when an environment or resource runs saves both cost and environmental impact. That second half is worth keeping in the conversation. A scheduling recommendation framed only as a saving invites the reply that the saving is small. Framed as a saving and an emissions reduction, it lines up with the sustainability commitments many engineering leaders already report on.

A batch job with a deadline but no fixed start time gives the scheduler another choice. Compare the price and the carbon intensity of electricity in each feasible window. A later start can help if the job still has time to finish and retry before downstream reports are due.

What scheduling does not do is resize anything. A scheduled environment that is oversized for its working hours is still oversized. That is why the sequence matters: schedule first to remove the hours nobody uses, then look at size for the hours that remain.

A worked extract makes the size of the prize visible before anyone opens a ticket:

```csv
environment,hourly_cost,hours_per_week,scheduled_off_hours_per_week,proposed_window
booking-dev-01,2.10,168,108,Mon-Fri 07:00-19:00
booking-test-02,3.40,168,108,Mon-Fri 07:00-19:00
shared-test-db,1.80,168,72,Mon-Sat 07:00-23:00
```

```
weekly_saving = hourly_cost * scheduled_off_hours_per_week
```

For booking-dev-01 the proposed window covers 12 hours on each of five days. That leaves 168 minus 60, or 108 hours switched off. At an avoidable hourly cost of 2.10 the weekly saving would be 226.80 before exceptions. The database runs 16 hours on each of six days, leaving 72 hours off. Storage and fixed commitments may still incur charges.

## Scaling and the cost curve it creates

Plot demand over a day or a month for expensive or critical workloads. A recurring peak followed by a quiet period is a reason to investigate dynamic scaling. Check whether the resource can grow quickly enough for the peak and shrink again when demand falls.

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

Engineers usually implement the changes. They develop guidelines with FinOps, product owners and other affected teams. Share the highest-priority recommendations first, then agree on an owner and a realistic date for each change alongside existing work.

Meridian's report failed that step in three ways. It did not rank the eleven environments. It did not say what to change. It did not name a timeline or an owner. A useful recommendation has all three, and the framework points at the same components when it describes what a usage optimization strategy should contain: which types of resources and usage areas should be prioritized, thresholds for taking action so that time is not wasted on trivial improvements, target KPIs, and guidelines for making tradeoffs.

Thresholds are the part teams skip and later regret. Without a floor, a report produces dozens of rows worth a few units each and the engineering lead concludes the programme is noise. Set the floor, publish it, and let the small items fall below it until they are automated away.

Engineering leaders decide how often teams revisit workload efficiency. FinOps can support that decision by showing the cost of waiting. For example, estimate how much an oversized resource will cost if the team waits until next quarter to resize it.

:::exam-lens Who acts, and what counts as a recommendation

This objective tests the division of labour. Usage optimization is primarily done by engineering, with FinOps forming the strategy, producing the analysis, and agreeing timelines. An answer that says FinOps implements rightsizing, or that engineering owns the strategy and FinOps owns the changes, is wrong.

A list of resources below 50 percent utilization has a technical threshold. It still lacks a minimum benefit that would justify the engineering effort. Add the expected saving, a check of peak demand, the person responsible and a date agreed with the owner.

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
