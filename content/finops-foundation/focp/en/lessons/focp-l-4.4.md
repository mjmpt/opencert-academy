---
id: focp-l-4.4
exam: focp
exam_version: "FinOps Framework 2026"
objective_ids: [focp-4.4]
lang: en
title: "Carbon, embodied emissions, and the tradeoffs that do not align"
summary: "Add environmental criteria to cost decisions, use the same usage levers for carbon, and report a directionally correct baseline instead of waiting for perfect data."
origin: ai-draft
sources:
  - url: https://www.finops.org/framework/capabilities/sustainability/
    title: "Sustainability (FinOps Foundation)"
    checked: 2026-12-31
    expect:
      - "incorporating sustainability criteria and metrics into finops activities"
      - "treat usage efficiency as the primary lever for both cost and carbon reduction"
      - "training and inference workloads running on gpu clusters are materially more energy-intensive"
      - "use whatever data is available, even when it is incomplete"
  - url: https://www.finops.org/framework/domains/
    title: "FinOps Domains (FinOps Foundation)"
    checked: 2026-12-31
    expect:
      - "organizations will measure efficiency in a variety of ways"
review:
  expert: { by: "Codex technical AI", date: "2026-12-31" }
  second: { by: "Codex editorial AI", date: "2026-12-31" }
status: published
---

:::brief Cobalt Manufacturing and the first carbon report

Cobalt Manufacturing has to publish technology emissions alongside its financial results for the first time this year. The sustainability team has the corporate numbers from energy bills and facilities. It has almost nothing for cloud, nothing for the two data centres, and a list of forty software subscriptions whose suppliers report in formats that cannot be compared. The CFO has asked the FinOps team for a technology view within six weeks. The FinOps analyst has cloud billing data with carbon estimates attached for about two thirds of usage, and no idea what to do about the rest.

:::

## Carbon is a second measurement on the same estate

The FinOps Foundation's framework places sustainability in the optimize usage and cost domain, and defines it as the way an organization makes decisions about using technology that consider both its impact on the environment and its broader sustainability goals. That framing matters for practitioners: this is not a reporting obligation bolted onto the FinOps practice. It is the same estate, the same usage, measured on a second axis.

The framework's first functional activity is to understand the impact: assess the technology carbon footprint across all technology categories, identifying and measuring the environmental impact of technology use across cloud, data centre, SaaS, AI, or end-user computing. It then gives a practical instruction that many teams need permission for: establish baseline emissions data even where coverage is incomplete, using directionally correct estimates where precise data is unavailable.

The second activity is to include environmental impact in optimization work. Start with avoidable consumption. Stopping an unnecessary job can reduce both the bill and the electricity used. Measure both effects separately. A change to the price per hour alone can move the financial result while leaving the machines running exactly as before.

The third activity is governance and reporting. Work with sustainability specialists to bring emissions estimates into the same reports as costs. Agree on how to ingest the data, allocate it to teams and forecast changes. A shared business unit, such as a completed order, lets teams compare cost and emissions per order over time and benchmark the two indicators.

Reporting requirements can cover both direct and indirect emissions. Ask the sustainability team which activities and periods the organization needs to report. If the report spans multiple technology categories, check that the allocation and forecast include the same categories.

## The levers that align, and the ones that fight

Reducing unnecessary work often reduces energy use. A shorter batch run may use less electricity and cost less. Removing an unused SaaS seat might only change the subscription bill. Before reporting an emissions reduction, check which physical activity changed, where it took place and which emissions factor applies.

A rate discount can also create the wrong incentive. Suppose a team plans to retire half a fleet next year. Committing to the entire fleet for three years gives the owner a financial reason to keep machines busy even after demand falls. Size the purchase against the demand expected to remain after efficiency work, then revisit the estimate as the retirement date approaches.

A server policy might cap CPU utilization at 30% to leave room for failover. That reserve can increase the number of servers needed. A cheaper region could also have higher carbon intensity. Compare cost, business value and emissions while checking that each placement meets data sovereignty and resilience requirements.

| Technology category | Where the organization can act | How fast the effect appears | What limits the organization |
|---|---|---|---|
| Cloud | Scheduling, rightsizing, region and service choice, commitments sized to real demand | Weeks to months | Region choice is constrained by residency and latency |
| Data centre or colocation | Hardware refresh, utilization policy, consolidation | Years, tied to refresh cycles | Fixed hardware investment and long refresh cycles |
| SaaS | Contract terms, unused entitlements, vendor selection | At renewal | Depends on the vendor's commitments and reporting transparency |
| AI and GPU workloads | Placement, scheduling, model and hardware choice | Months | Energy intensity of GPU clusters and the regional energy mix |
| End-user computing | Device lifecycle, procurement, disposal | Years | Procurement cycles and device refresh policy |

The pace of change depends on who controls the equipment. A cloud team may be able to move an overnight job this week. A facilities team may have to wait for a hardware refresh. A SaaS buyer can ask for emissions data and compare suppliers at renewal, but usually cannot decide how the supplier runs its servers.

## Embodied carbon and the edges of the boundary

Operational emissions arise from activities such as powering servers and cooling facilities. A lifecycle view also includes embodied emissions associated with materials, manufacturing, transport and disposal. Record the boundaries of each estimate. Adding a separate power figure to a supplier estimate that already includes electricity would count it twice.

Include the emissions associated with making and retiring equipment. A laptop refresh or a network upgrade has an impact before the new hardware draws power. For a hosted service, ask which upstream activities the provider includes in its figures so the same hardware footprint is counted only once.

For AI, compare the electricity used in training with the cumulative demand from serving predictions. A GPU cluster running continuously can draw substantial power. The model, accelerator, utilization and local electricity mix all affect the result. Compare designs using the same volume of useful output at an agreed quality level.

The framework also widens the lens beyond carbon. This capability references environmental impacts in terms of carbon and equivalents, however it should also consider all measurable environmental impacts, including CO2e, water usage, waste generation, and other impacts as data becomes available to the practitioner. If your organization reports water withdrawal, that number has a home in this capability.

## Directionally correct beats perfectly measured

Suppose one provider reports monthly emissions for an account and another reports daily estimates by service. Before combining them, ask sustainability specialists what detail the decision needs. Compare coverage and methods, then choose a common reporting period and document any adjustments. A monthly account total alone cannot establish daily service emissions.

Use the evidence you have to make a bounded recommendation. Label estimated emissions, describe gaps in provider coverage and say which assumptions could reverse the ranking. The team can then decide whether to change the architecture, reduce usage or revise a purchase while it works on better measurements.

```csv
category,emissions_tco2e,method,quality_flag,notes
cloud_compute,412,provider_reported,estimated,region mix available for two of three regions
cloud_storage,96,provider_reported,estimated,
on_prem_data_centre,288,energy_bill_estimate,estimated,facility totals split by server count
saas_subscriptions,174,spend_based_estimate,estimated,spend multiplied by category factor
end_user_devices,63,lifecycle_amortised,estimated,embodied share only
```

Three rules keep a table like that honest. Label the method and the quality flag in the same row as the number, so a reader never mistakes an estimate for a measurement. Document assumptions, estimation methodologies, and data quality limitations to ensure transparency and reduce the risk of misinterpretation or regulatory exposure. And keep the estimated rows in the report rather than in a footnote, because the framework's whole point is that the decision gets made with imperfect data either way.

:::exam-lens Where the conflicts are, and what the baseline is for

Lower rates do not guarantee lower emissions. A team trying to use every reserved discount may postpone downsizing or retiring resources. Estimate the capacity still needed after usage improvements and consider commitments within that amount.

Consider another on data quality. The framework tells teams to establish baseline emissions data even where coverage is incomplete, using directionally correct estimates where precise data is unavailable. An answer that says to defer the analysis until the vendor provides measured data for every service is wrong, because the framework warns that decisions will be made without sustainability input if data quality becomes the only focus.

Check the reporting boundary. Cloud electricity alone misses hardware manufacturing and disposal, end-user equipment and supplier activities. A SaaS footprint may contain both operational and embodied emissions. Check for overlap before adding it to other totals.

:::

:::warning The efficiency programme that increases emissions

A commitment purchase, a lift-and-shift to a cheaper region, and a policy that keeps spare capacity warm can each reduce a cost line while increasing emissions. The framework's example of running blade servers at only 30% maximum CPU utilization to support availability is a real tradeoff, not a mistake, and the right move is to make the tradeoff visible rather than to reverse it silently. Put the carbon figure next to the cost figure in the same recommendation, and let the person who owns availability see both. The same applies to the reservation you are about to buy for a fleet that should shrink: the discount and the emissions lock-in last for the same term.

:::

:::predict A team wants to move a nightly training job to a region where compute is cheaper. What does the framework say about the carbon question?
It says the carbon profile of GPU workloads varies significantly based on the energy mix of the region where they run, and that some resources or services in certain locations may be less expensive but more carbon intensive. So the cheaper region is a placement decision with two variables, and the comparison should price both. If the cheaper region is also the dirtier grid, the team is trading cost for emissions on a workload that the framework describes as materially more energy-intensive than general-purpose compute, and that trade belongs in the placement record rather than in a footnote.

:::

## What Cobalt published

Cobalt labeled the cloud figures as provider estimates and flagged the missing regional data. The team used energy bills and server counts to estimate data center emissions. For SaaS it documented the spend-based factor and the missing supplier response. It included only the embodied share for user devices and recorded the missing operational data as a gap.

The report also carried three recommendations that were already in the optimization plan: schedule the pre-production estate, retire the snapshot schedule that a weekly rebuild had outgrown, and hold the next commitment purchase to the steady floor. The CFO asked for one change, which was to put the emissions estimate next to every saving in the quarterly review. That single formatting decision did more than the report, because it made the tradeoff visible to the people who make the decisions.
