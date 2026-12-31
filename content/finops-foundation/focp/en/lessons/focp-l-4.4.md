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
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Cobalt Manufacturing and the first carbon report

Cobalt Manufacturing has to publish technology emissions alongside its financial results for the first time this year. The sustainability team has the corporate numbers from energy bills and facilities. It has almost nothing for cloud, nothing for the two data centres, and a list of forty software subscriptions whose suppliers report in formats that cannot be compared. The CFO has asked the FinOps team for a technology view within six weeks. The FinOps analyst has cloud billing data with carbon estimates attached for about two thirds of usage, and no idea what to do about the rest.

:::

## Carbon is a second measurement on the same estate

The FinOps Foundation's framework places sustainability in the optimize usage and cost domain, and defines it as the way an organization makes decisions about using technology that consider both its impact on the environment and its broader sustainability goals. That framing matters for practitioners: this is not a reporting obligation bolted onto the FinOps practice. It is the same estate, the same usage, measured on a second axis.

The framework's first functional activity is to understand the impact: assess the technology carbon footprint across all technology categories, identifying and measuring the environmental impact of technology use across cloud, data centre, SaaS, AI, or end-user computing. It then gives a practical instruction that many teams need permission for: establish baseline emissions data even where coverage is incomplete, using directionally correct estimates where precise data is unavailable.

The second activity is to align sustainability with optimization goals. The framework's phrasing is the most useful sentence in the capability for exam purposes: treat usage efficiency as the primary lever for both cost and carbon reduction. Sustainability improvements are most durable when they emerge from the same optimization activities that reduce waste and improve resource utilization. That is why the capability sits in this domain and not in the reporting domain. The bill and the emissions curve move for the same reasons.

The third activity is governance and reporting: integrate sustainability data into FinOps reporting, incorporate carbon and related emissions data into cost allocation, forecasting, and unit economics so that environmental impact is visible alongside financial spend, and engage intersecting disciplines where they exist. The framework also lists the capabilities where sustainability data gets used beyond this one, including data ingestion, allocation, reporting and analytics, unit economics, and KPIs and benchmarking.

Regulation is the reason this has moved up the agenda. The framework notes that regulation requiring more regular reporting of environmental impacts, including direct and indirect carbon emissions, is being enacted in many areas of the world, and that visibility into carbon use across all technology domains is becoming increasingly important for cost allocation, reporting, forecasting, and other critical IT functions.

## The levers that align, and the ones that fight

Usage optimization and carbon reduction mostly point the same way. The framework states that usage optimization recommendations correlate closely with lower carbon emissions by only using what is needed, and only when it is needed, and gives examples: right-size workloads to match actual demand, rationalize unused SaaS licenses, refresh on-premises equipment on an efficient lifecycle schedule. Every waste reduction from the previous lesson is also an emissions reduction, which is a useful argument when an engineering team has no appetite for a cost programme.

Rate optimization is where the conflict appears. The framework is direct: sustainability efforts can run counter to cost savings in rate optimization efforts, where reserved discounts on certain resources might discourage optimizing them or scaling them down. A three-year commitment on a fleet that should shrink next year is a carbon liability as well as a financial one. The framework's own conclusion is that an optimal approach only looks to purchase rate discounts for the level of resources that is actually required at any given time.

Two more conflicts are worth memorizing because they sound like operational decisions rather than sustainability decisions. Some operational policies conflict with sustainability goals, for example operational policies to run blade servers at only 30% maximum CPU utilization to support availability. And some technology resources or services in certain locations may be less expensive but more carbon intensive, or the reverse, which creates a tradeoff every time a workload is placed. The framework's placement capability asks teams to weigh cost, value, sovereignty, resilience, and sustainability in the same trade-off model, which is exactly where these arguments should be settled.

| Technology category | Where the organization can act | How fast the effect appears | What limits the organization |
|---|---|---|---|
| Cloud | Scheduling, rightsizing, region and service choice, commitments sized to real demand | Weeks to months | Region choice is constrained by residency and latency |
| Data centre or colocation | Hardware refresh, utilization policy, consolidation | Years, tied to refresh cycles | Fixed hardware investment and long refresh cycles |
| SaaS | Contract terms, unused entitlements, vendor selection | At renewal | Depends on the vendor's commitments and reporting transparency |
| AI and GPU workloads | Placement, scheduling, model and hardware choice | Months | Energy intensity of GPU clusters and the regional energy mix |
| End-user computing | Device lifecycle, procurement, disposal | Years | Procurement cycles and device refresh policy |

The framework makes the category point explicitly: the degree to which organizations can optimize their carbon footprint will vary significantly by technology category. Cloud environments offer dynamic, on-demand optimization opportunities that can be acted upon relatively quickly, while on-premises data centres and colocation facilities are constrained by fixed hardware investments and longer refresh cycles. SaaS platforms present a different set of considerations, where the organization's ability to directly influence carbon outcomes is limited and largely dependent on the sustainability commitments and reporting transparency of the vendor.

## Embodied carbon and the edges of the boundary

Most practitioners start with operational emissions: the energy used to run and cool the estate. The framework pushes further. To achieve outcomes related to sustainability, organizations need to consider embodied carbon, which captures the full lifecycle of technology resources, from the sourcing of materials and energy used to build and operate infrastructure to the disposal of outdated equipment.

Embodied carbon extends across all FinOps scopes. The framework names the manufacturing and disposal of on-premises servers and networking equipment, hardware refresh cycles for end-user computing devices, and the upstream emissions associated with third-party SaaS platforms. This is where a technology carbon report stops looking like a cloud bill. A server that was manufactured three years ago carries emissions whether or not it is fully utilized, and a SaaS subscription carries the upstream emissions of the provider's infrastructure whether or not any user logs in.

AI workloads get their own paragraph in the framework, and exam questions follow it. Training and inference workloads running on GPU clusters are materially more energy-intensive than general-purpose compute, and their carbon profile varies significantly based on the energy mix of the region where they run. As AI spend becomes a standard part of the technology portfolio, the framework expects sustainability implications of AI infrastructure choices to become a meaningful input to both workload placement decisions and vendor selection, and suggests treating AI as a distinct category within sustainability accounting.

The framework also widens the lens beyond carbon. This capability references environmental impacts in terms of carbon and equivalents, however it should also consider all measurable environmental impacts, including CO2e, water usage, waste generation, and other impacts as data becomes available to the practitioner. If your organization reports water withdrawal, that number has a home in this capability.

## Directionally correct beats perfectly measured

The most common failure in this capability is a data quality argument that stops the work. The framework anticipates it. Sustainability data available from data providers, technology vendors, and billing sources will vary in scope, granularity, and quality, and FinOps teams will need to collaborate with sustainability personas to determine the necessary granularity and how best to adjust or normalize data from different sources.

Then comes the instruction that resolves the deadlock: the primary goal of this capability is to use whatever data is available, even when it is incomplete, to make recommendations to the organization regarding sustainable technology use. The framework warns that architectural, usage efficiency, and rate optimization decisions will continue to be made without this input if all efforts are centered on data quality rather than on using data to make directionally-correct, if imperfect, recommendations.

```csv
category,emissions_tco2e,method,quality_flag,notes
cloud_compute,412,provider_reported,measured,region mix available for two of three regions
cloud_storage,96,provider_reported,measured,
on_prem_data_centre,288,energy_bill_estimate,estimated,facility totals split by server count
saas_subscriptions,174,spend_based_estimate,estimated,spend multiplied by category factor
end_user_devices,63,lifecycle_amortised,estimated,embodied share only
```

Three rules keep a table like that honest. Label the method and the quality flag in the same row as the number, so a reader never mistakes an estimate for a measurement. Document assumptions, estimation methodologies, and data quality limitations to ensure transparency and reduce the risk of misinterpretation or regulatory exposure. And keep the estimated rows in the report rather than in a footnote, because the framework's whole point is that the decision gets made with imperfect data either way.

:::exam-lens Where the conflicts are, and what the baseline is for

Expect one question on the tension between sustainability and rate optimization. The correct answer is that reserved discounts on certain resources might discourage optimizing them or scaling them down, and that an optimal approach only looks to purchase rate discounts for the level of resources that is actually required at any given time. An answer that says sustainability and rate optimization always align is wrong.

Expect another on data quality. The framework tells teams to establish baseline emissions data even where coverage is incomplete, using directionally correct estimates where precise data is unavailable. An answer that says to defer the analysis until the vendor provides measured data for every service is wrong, because the framework warns that decisions will be made without sustainability input if data quality becomes the only focus.

A third angle is the boundary. Embodied carbon covers the full lifecycle, including manufacturing, disposal, end-user devices, and upstream SaaS emissions. An answer that limits the footprint to the electricity used by cloud instances misses most of the framework's list.

:::

:::warning The efficiency programme that increases emissions

A commitment purchase, a lift-and-shift to a cheaper region, and a policy that keeps spare capacity warm can each reduce a cost line while increasing emissions. The framework's example of running blade servers at only 30% maximum CPU utilization to support availability is a real tradeoff, not a mistake, and the right move is to make the tradeoff visible rather than to reverse it silently. Put the carbon figure next to the cost figure in the same recommendation, and let the person who owns availability see both. The same applies to the reservation you are about to buy for a fleet that should shrink: the discount and the emissions lock-in last for the same term.

:::

:::predict A team wants to move a nightly training job to a region where compute is cheaper. What does the framework say about the carbon question?
It says the carbon profile of GPU workloads varies significantly based on the energy mix of the region where they run, and that some resources or services in certain locations may be less expensive but more carbon intensive. So the cheaper region is a placement decision with two variables, and the comparison should price both. If the cheaper region is also the dirtier grid, the team is trading cost for emissions on a workload that the framework describes as materially more energy-intensive than general-purpose compute, and that trade belongs in the placement record rather than in a footnote.

:::

## What Cobalt published

Cobalt published a baseline with the methods attached. Cloud compute and storage were marked as measured, using the provider's own figures for the two regions where they existed. The data centres were estimated from energy bills split by server count, and the report said so. SaaS was estimated from spend, with a named factor and a note that the vendor had not responded to the data request. End-user devices were included at their embodied share only, which the sustainability team had not considered until the FinOps analyst raised the refresh cycle.

The report also carried three recommendations that were already in the optimization plan: schedule the pre-production estate, retire the snapshot schedule that a weekly rebuild had outgrown, and hold the next commitment purchase to the steady floor. The CFO asked for one change, which was to put the emissions estimate next to every saving in the quarterly review. That single formatting decision did more than the report, because it made the tradeoff visible to the people who make the decisions.
