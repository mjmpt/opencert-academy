---
id: focp-l-1.4
exam: focp
exam_version: "FinOps Framework 2026"
objective_ids: [focp-1.4]
lang: en
title: "Inform, optimize, operate: the loop that never closes"
summary: "Walks through the three FinOps phases, the activities each one contains, and how to keep a practice cycling instead of producing dashboards nobody acts on."
origin: ai-draft
sources:
  - url: https://www.finops.org/framework/phases/
    title: "FinOps Phases (FinOps Foundation)"
    checked: 2026-12-31
    expect:
      - "finops is performed by working iteratively on the framework capabilities through three phases"
      - "finops practitioners cycle through the inform, optimize, and operate phases rapidly"
      - "usage optimization requires collaboration with engineering teams primarily"
      - "rate optimization options require collaboration with procurement and leadership"
  - url: https://www.finops.org/framework/
    title: "FinOps Framework (FinOps Foundation)"
    checked: 2026-12-31
    expect:
      - "understand more about each phase and how to get started"
      - "the framework is flexible and non-prescriptive"
review:
  expert: { by: "Codex technical AI", date: "2026-12-31" }
  second: { by: "Codex editorial AI", date: "2026-12-31" }
status: published
---

:::brief A dashboard with forty-two views and no decisions

Harborline Logistics has run a monthly technology cost review for a year. The analyst who owns it has built forty-two views across compute, storage, network, and two SaaS contracts. The meeting opens each month with the total, walks through the views, and ends with the same action: investigate next month. In twelve months the review has produced one change, a deleted test database. The chief financial officer has started calling it the museum. The problem is not the data. The problem is that nothing in the review moves from a view to a decision to a change.

:::

## Three phases on a loop, not a project plan

A team can work through Inform, Optimize and Operate several times while fixing a single service. Someone establishes what happened, someone compares possible changes and an owner puts the chosen option into effect. These cycles can overlap. While one engineer checks yesterday's usage, another may already be rolling out a change agreed last week. Each capability can move at the pace its decisions require.

Two consequences follow for Harborline. First, the phases are not a project with a start and an end. A team that finishes a "cost optimization project" and returns to monthly reporting has stopped doing FinOps. Second, quick action on a regular cadence helps teams avoid analysis paralysis, and it reinforces the practice of starting small and growing the size and scope of the team's actions as experience and momentum build. The goal is to continuously develop strategies and refine workflows, measure the results, make incremental improvements, and build muscle memory so each cycle takes less time than the last.

| Phase | Question it answers | Example activities | What you can show afterwards |
|---|---|---|---|
| Inform | What is happening, to whom, and what does it cost per unit | Data ingestion, allocation, reporting and analytics, forecasting, unit economics | A view by owner, a unit metric, a forecast range |
| Optimize | Which options would improve value, and in what order | Rightsizing, architecture changes, workload management, waste elimination, rate and commitment planning, license rationalization | A ranked option list with owners and expected impact |
| Operate | What actually changed, and did it hold | Implementing changes, enabling teams, adjusting process, maturing capabilities | A change log, a measured result, a refreshed forecast |

### Inform: build a view someone can act on

In the inform phase, examine technology cost, usage, and efficiency data. The activities named by the framework are data ingestion, allocation, reporting and analytics, forecasting, and unit economics. Together they provide the information to assess budgeting, forecast trends, analyze KPIs, benchmark, and report on metrics that reveal the business value of the current technology state.

Accurate allocation of spend and usage across any technology category enables accurate reporting. That sentence explains why Harborline's museum is not fixed by adding views. If nine percent of spend is untagged, every view is wrong by an unknown amount in an unknown place. The inform phase is where you close that gap, and where you build the unit metric that makes a number arguable.

Inform also supplies the benchmarks. Benchmarking against others or between teams provides organizations with metrics to understand how effectively they are operating. Comparing two depots on cost per shipment is an inform activity that creates an argument worth having.

Return to Inform after making a change. Cloud capacity, SaaS usage and AI demand can shift quickly, and discounts may apply differently once the mix changes. Compare the observed bill and service results with the prediction before deciding what to do next.

### Optimize: a list of options, ranked

In the optimize phase, FinOps activities involve identifying opportunities to improve efficiency and value using the view gathered in the inform phase. Each technology category offers different options. For cloud, the framework names rightsizing underutilized resources, taking advantage of modern architectures, managing workloads, and automating the elimination of waste from unused resources. For SaaS and licenses, it names changes to vendor contracts, rationalizing to eliminate the use of multiple vendors in a category, and removing licenses from those not using them.

There are two ways to approach optimization. Can Engineering deliver the required result with fewer resources? That is a usage decision. Could the organization secure a better price for what it still needs? That is a rate decision. Involve Procurement and leadership when comparing contract terms. The person who can resize a cluster may have no authority to sign a purchase.

Optimization options may compete. One proposal wants a capacity reservation for a growing service, another wants to move the same service to a cheaper architecture next quarter. Having a collaborative process and a well-defined set of criteria based on the organization's goals lets the FinOps team prioritize the options that are most valuable, while maintaining a backlog of the others for future cycles. The output of this phase is a documented list of options, not a slide of concerns.

### Operate: make the change and keep it

Operate starts when an owner acts on an option the team selected. Suppose Engineering agrees to stop an idle cluster after the last nightly job. The engineer adds a schedule, keeps a way to restore service and checks the next morning's run. Finance can now compare the cost per completed job with the baseline. The business owner checks that the reports still arrive on time. Even a small change gives all three teams evidence for their next decision.

The framework widens the definition of operate beyond usage and rate adjustments. Some actions mature the activities in one or more capabilities, implement a capability that did not exist, or evolve FinOps operations for the organization. Stopping idle clusters is operate. So is agreeing a new tagging standard with the platform team, or moving the review to a weekly cadence.

Operate is also where the loop closes. Keep in mind the goal to iteratively enact optimization strategies and refine workflows, which involves looping back to the inform and optimize phases continuously.

## Three weeks of a working loop

Here is the same company after the review was rebuilt as a weekly cycle with three phases and a shared log. Each row is a real artifact with a date and a name attached.

```text
week  phase     activity                                                      artifact
1     inform    join billing export to team tags, flag 9 percent untagged      allocation gap report
1     inform    publish cost per shipment for the three busiest lanes         unit metric sheet
2     optimize  list 14 idle development clusters with owner and monthly cost option list
2     optimize  confirm 62 percent coverage against a 12 month forecast      coverage plan
3     operate   stop 6 clusters and schedule the rest outside peak hours     change log with dates
3     inform    confirm the saving in the next export and reset the forecast  variance note
```

Three things changed. The inform work produced two artifacts rather than forty-two views. The optimize work produced a ranked list with names against it. The operate work produced a change log that the next inform cycle could check. The museum became a schedule.

## Choosing the next move

Harborline now has a two-week window before the quarterly review and one analyst. Decide the next step.

```oca-lab
{
  "id": "focp-l-1.4-phase-choice",
  "type": "branch",
  "title": "Choose the next phase action for a weekly cycle",
  "prompt": "Nine percent of spend is untagged and cost per shipment is up 12 percent on three lanes, with two weeks until the quarterly review.",
  "trademark": "Browser simulation based on FinOps Foundation framework pages (CC BY 4.0). FinOps is a trademark of the FinOps Foundation. OpenCert Academy is not affiliated with the FinOps Foundation.",
  "start": "start",
  "nodes": {
    "start": {
      "prompt": "The analyst has two weeks. What is the first move?",
      "choices": [
        {
          "label": "Allocate the untagged 9 percent to owners and publish cost per shipment for the three lanes",
          "next": "second",
          "verdict": "best",
          "outcome": "Every dollar has a name, and the three lanes have a number that can be argued.",
          "explain": "Inform work that produces an owner and a unit metric is what makes an optimize list possible. Without it, the options cannot be ranked."
        },
        {
          "label": "Build a forty view dashboard covering every service in the estate",
          "verdict": "avoid",
          "outcome": "The review gets more slides and still ends with investigate next month.",
          "explain": "More views are more inform work of the same kind. The bottleneck is not coverage, it is that no view names an owner or a decision."
        }
      ]
    },
    "second": {
      "prompt": "Two weeks later the lanes are allocated and a vendor offers 25 percent off for a two year commitment on the busiest lane. What happens next?",
      "choices": [
        {
          "label": "Sign the two year commitment while the discount is on the table",
          "verdict": "avoid",
          "outcome": "Coverage rises and the commitment may outlive the workload.",
          "explain": "A rate decision needs a usage forecast and a review against the other options. Signing before the option list exists turns optimize into an impulse purchase."
        },
        {
          "label": "Add the offer to the optimize backlog with a usage forecast, an owner, and a review date",
          "verdict": "best",
          "outcome": "The offer competes with the other options on criteria the organization agreed.",
          "explain": "Optimization options may compete. Recording the offer with evidence lets the team rank it against architecture changes and waste elimination, and keeps the decision auditable."
        }
      ]
    }
  }
}
```

:::exam-lens Phases as activities, not as a sequence of projects

Use the decision itself to identify the phase. In Inform, the team ingests and allocates spend, reports trends, forecasts demand and calculates unit costs. In Optimize, engineering compares usage options while procurement and leadership help evaluate commercial terms. In Operate, the authorized buyer signs the selected agreement and the team tracks its rollout. Returning to Inform shows whether it worked. Several teams can be at different points in this cycle at the same time. A team with reliable cost data can act while another investigates a tagging gap.

:::

:::predict A team lead says the practice should not start optimizing until allocation is 100 percent accurate. What do you answer?

Start now, and show the gap in every number. The phases run in parallel and the framework warns that quick action on a regular cadence helps teams avoid analysis paralysis. Allocation accuracy improves as a byproduct of acting, because each change tells you whether the tag structure was right. The one condition is honesty: if nine percent of spend is untagged, the report should say so, and the forecast should carry that uncertainty rather than hide it.

:::

:::warning A review that ends in investigation

The most expensive failure in this objective is a review cadence with no operate step. If every meeting ends with "investigate next month", the organization has automated the production of concern. Check each cycle for one thing: a dated change with a named owner. If a quarter passes without one, the problem is not the data model. It is that the meeting has no authority to change anything, and that is a governance conversation with leadership.

:::

## Back to Harborline

The quarterly review that followed the first weekly cycles had three slides: allocated spend with the remaining gap stated, a ranked option list with owners, and a change log with six clusters stopped and a measured saving. The chief financial officer stopped calling it the museum.

What changed was not the tooling. It was the loop. Inform produced a number someone could act on, optimize turned it into ranked options, operate made the change and recorded it, and the next inform cycle checked the result. That cycle, repeated at a cadence the organization can sustain, is the whole of the phase model.
