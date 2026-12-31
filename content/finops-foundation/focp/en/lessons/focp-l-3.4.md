---
id: focp-l-3.4
exam: focp
exam_version: "FinOps Framework 2026"
objective_ids: [focp-3.4]
lang: en
title: "Benchmarks that change a decision, and avoidance you can defend"
summary: "How a curated set of KPIs becomes internal and external benchmarking, and how to separate cost avoidance, savings and cost reduction with a counterfactual that survives scrutiny."
origin: ai-draft
sources:
  - url: https://www.finops.org/framework/capabilities/kpis-benchmarking/
    title: "KPIs & Benchmarking (FinOps Foundation)"
    checked: 2026-12-31
    expect:
      - "benchmarking allows organizations to compare kpis for important aspects of technology value"
      - "external benchmarking should be performed carefully to protect pricing, usage, and other commercially sensitive information"
      - "cost avoidance is future expenditure prevented"
  - url: https://www.finops.org/framework/domains/
    title: "FinOps Domains (FinOps Foundation)"
    checked: 2026-12-31
    expect:
      - "perform benchmarking across teams, business units and with other organizations"
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Two questions in one meeting
A regional hospital's technology committee has a single agenda item: a peer hospital published a cost-per-bed figure that is lower than theirs, and the chief financial officer wants to know why. The infrastructure lead then adds a second question. His team cancelled a planned cluster expansion last quarter and wants to book the avoided spend as a saving. Neither question can be answered with the numbers on the slide. One needs a defined KPI measured the same way on both sides. The other needs a baseline that was written down before the decision.
:::

## KPIs first, benchmarks second

The FinOps Foundation defines the capability as using KPIs to evaluate optimization, performance and business value across technology categories and scopes, and against industry peers, to inform decision making. The dependency is stated directly: "well-defined kpis provide the foundation for meaningful benchmarking". Without a consistent definition, a comparison is two different numbers wearing the same label.

A workable set has four properties. It reflects the organization's priorities across cost, performance, efficiency and sustainability. It is curated and documented rather than scraped from every dashboard available. It is connected to organizational strategy and executive performance expectations. And it is meaningful to the personas who must act on it, which usually means one technical measure for the engineering team and one business measure for the product owner.

The framework also asks for a governance method to review and update KPIs and benchmarks over time, so they remain relevant as priorities change. A KPI that nobody has revisited since the migration finished is a museum piece.

:::warning The wrong denominator problem
The hospital's peer comparison fails before it starts if the two organizations define cost per bed differently: one includes the imaging platform and the electronic records licence, the other excludes both. The framework's emphasis on consistent definition is the practical warning. Before accepting an external benchmark, ask what is inside the numerator, what is inside the denominator, and which scopes and technology categories are covered. If the answers differ, you have a conversation topic, not a target.
:::

## Internal and external benchmarking

Benchmarking compares KPIs in two directions. Internal benchmarking compares different segments of the organization, or product and engineering teams against each other. External benchmarking compares the organization with other organizations using technology in similar ways.

| Dimension | Internal benchmarking | External benchmarking |
|---|---|---|
| Comparison set | Teams, products, business units, FinOps scopes inside the organization | Peer organizations, industry groups, analyst and community data |
| Data access | Full access to your own cost, usage and outcome data | Often aggregated, summary or informally shared |
| Main constraint | Consistent definitions and KPI standardization across teams | Protecting commercially sensitive pricing and usage information |
| How it starts | Clear definition of benchmarked KPIs, transparent goals, accurate reporting, supportive leadership | Trusted channels such as the FinOps Foundation community and peer groups |
| Typical maturity signal | Teams self-serve their own comparison data | Organization participates in and contributes to industry programs |

The framework is direct about the risk on the external side: external benchmarking should be performed carefully to protect pricing, usage and other commercially sensitive information, because many organizations are reluctant to share detailed information publicly. It points to the FinOps Foundation community, State of FinOps data, and aggregated or summary information from analysts and service providers as sources. It also advises that KPI and benchmarking work should be one component of a broader approach to assessing technology value, not the sole mechanism, and that perfect information is rarely available.

Internal programs can be strengthened with gamification or incentive programs that encourage and reward the desired behaviors. The framework treats that as a legitimate design choice, not a gimmick, because internal comparison changes behavior only when teams believe the numbers are fair and the goals are visible.

## Avoidance, savings and cost reduction

This is the part of the capability the exam tests hardest. The framework's own wording: "cost avoidance is future expenditure prevented, not a reduction from the existing run rate (that is cost savings)". A credible claim needs a documented counterfactual baseline, consistent demand and service assumptions, intervention evidence, a defined time horizon, and post-action validation. At crawl maturity, avoidance claims are asserted without a documented baseline or counterfactual. At walk, a baseline and counterfactual are documented before an intervention is credited with avoided cost. At run, baselines and counterfactuals are validated against post-action outcomes as a standard step, with variance feeding future estimating standards.

A small worked example makes the distinction concrete. A platform team had approval to add 40 virtual machines at $0.12 per hour for a planned expansion. The expansion was cancelled and the capacity need was met by rightsizing existing workloads instead.

```text
counterfactual spend prevented = 40 machines x $0.12 per hour x 24 hours x 90 days
                               = 40 x $0.12 x 2,160
                               = $10,368
```

That is avoidance, not savings, because the run rate never included those machines. The claim is only defensible if the approval, the unit rate and the 90-day horizon were recorded before the cancellation, and if the workload demand stayed the same. If the expansion was cancelled because the product was retired, the demand assumption fails and the claim collapses.

A savings claim looks different. A commitment purchase that cuts the rate on 200 virtual machines already running reduces the existing run rate. The counterfactual is last month's invoice for the same usage, which is usually easier to evidence and harder to inflate.

## Making the comparison act

Benchmarking has a failure mode that has nothing to do with data quality: it produces a chart and no decision. The framework's functional activities point at the remedy. Practitioners are expected to use KPI and benchmarking data to identify performance gaps and translate them into recommendations prioritized against organizational strategy, and to partner with leadership and finance on improvement targets and accountability so that insights drive measurable outcomes rather than remaining observational data points. Reporting to leadership in a format that is meaningful at the executive level means translating technology efficiency KPIs into narratives.

That translation is where the hospital conversation can be rescued. Cost per bed is a business unit metric. It moves for reasons that have little to do with infrastructure efficiency: case mix, clinical systems, licensing, and how much of the estate has moved to cloud. The useful internal benchmark is the trend within a defined scope, such as cost per bed in the same ward over four quarters, with the drivers named. The external figure becomes context for a discussion about which scopes are comparable, not a verdict.

:::exam-lens Avoidance, savings, and the evidence behind them
Three traps recur. A stem that describes cancelling a planned project and calls the money a saving is testing the avoidance distinction. A stem that describes a team claiming avoidance without a baseline is testing maturity: at crawl, avoidance claims are asserted without a documented baseline or counterfactual. A stem that asks how to run external benchmarking is testing the protection of commercially sensitive information and the use of aggregated or community sources. Read the direction of the comparison too: internal is inside the organization, external is outside it.
:::

:::predict A team retires 60 development environments that were already running, cutting the monthly invoice by $9,000. Is that avoidance?
No. The environments were part of the existing run rate, so the reduction is cost savings or cost reduction, not avoidance. Avoidance would be expenditure prevented on capacity that was planned but never bought. The evidence test differs too: savings compare the new invoice with the previous invoice for the same usage, while avoidance needs a documented counterfactual for spend that never appeared.
:::

## What the hospital changed

The hospital committee ends with two actions rather than one number. The infrastructure team documents the definition of cost per bed for internal use, including the imaging platform and the records licence, and reports the trend by ward for four quarters. The cancelled expansion is logged as avoidance with the approval, the rate and the 90-day horizon attached, and marked as pending validation until the quarter closes and the demand assumption can be checked.

Neither action produces a headline. Both produce a number that will still be defensible when the chief financial officer asks the same question next year.
