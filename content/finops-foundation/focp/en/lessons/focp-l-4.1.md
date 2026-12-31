---
id: focp-l-4.1
exam: focp
exam_version: "FinOps Framework 2026"
objective_ids: [focp-4.1]
lang: en
title: "Placing a workload before the invoice exists"
summary: "Decide architecture and workload placement with cost, constraints and value in one conversation, and review existing workloads on a cadence instead of after the bill."
origin: ai-draft
sources:
  - url: https://www.finops.org/framework/capabilities/architecting-workload-placement/
    title: "Architecting & Workload Placement (FinOps Foundation)"
    checked: 2026-12-31
    expect:
      - "value and cost efficiency is best achieved by architecting it into a system"
      - "confirm constraints and non-functional requirements"
      - "placement follows default patterns and rules of thumb"
  - url: https://www.finops.org/framework/domains/
    title: "FinOps Domains (FinOps Foundation)"
    checked: 2026-12-31
    expect:
      - "this domain focuses on value through optimization"
      - "resources used are purchased at the lowest acceptable cost and impact"
review:
  expert: { by: "Codex technical AI", date: "2026-12-31" }
  second: { by: "Codex editorial AI", date: "2026-12-31" }
status: published
---

:::brief Northwind route-planning platform

Northwind Logistics is replacing a route-planning service that runs on four physical servers in a leased facility. The engineering lead has proposed moving the service to the same instance family in the public cloud, keeping four servers of the same size, and calling the project finished. Finance has asked a different question: what will the service cost per delivered order at next year's volume, and what would change if the batch parts of the job moved to a managed queue or a serverless option. Nobody has written down the constraints yet. A regulatory rule keeps address data in the country, and the dispatch desk needs sub-second responses at peak. The migration date is eight weeks away and procurement has already asked for a three-year commitment quote.

:::

## Design-time choices fix both the rate and the usage

For a metered service, start with the quantity used and the applicable rate. Architecture affects both. Adding a second replica doubles the instance hours if both run continuously. A different region can change the unit rate. A managed service can replace a fixed fleet with requests billed as they arrive. Include fixed fees, minimum commitments and transfer charges separately when they apply.

The easiest time to influence a system's cost is when the team still has a choice of designs. A virtual machine, a container, a serverless function or a managed product might all meet the same requirement. For an application, a data pipeline, an AI workload or a shared platform, compare the billing units, who will operate each option and which costs can still change after launch.

Architecting and workload placement connects each design choice to a business outcome. For each candidate environment, estimate the capacity required, the bill it would generate and the impact on operations. Compare options within a category and across categories. A cheaper location that cannot meet the recovery target can be ruled out before procurement starts negotiating.

At Crawl, teams often rely on defaults or experience to decide placement. Shifting left brings cost and value into design discussions. Record the assumptions behind the three options and keep that comparison available during implementation. When the build team proposes a different storage tier six weeks later, it can check whether the original performance and cost assumptions still hold.

## Reviewing existing workloads, not only new demand

The capability covers both new workload demand and existing workloads. The framework lists the change types by name: modernization, re-platforming, relocation, replacement, consolidation and retirement. Each one is a placement decision, and each one carries a cost consequence that shows up months after the decision was made.

Finding candidates is a data exercise before it is an engineering exercise. The framework suggests identifying candidates from new demand and existing workloads, guided by spend, usage, value and adoption signals. In practice that means sorting the bill by service and by account, then asking which workloads are large, which are growing, which are barely used, and which no longer serve a product. A service that costs a lot and carries little traffic is a candidate. So is a service that is cheap today and projected to triple next quarter.

Before any option is compared, confirm constraints and non-functional requirements: security, reliability, regulatory, performance, compliance, sustainability. The framework puts this step before the viable candidate set is validated, and the order is deliberate. A placement option that fails a residency rule or a latency requirement is not a cheaper option, it is not an option. Teams that skip this step produce comparisons that look rigorous and cannot be implemented.

Constraints also include the ones nobody wrote down. A support contract that only covers a named region, a data processing agreement, a shared service that other teams call, a disaster recovery test the auditors have already seen. The framework warns about second-order effects when you assess the impact of architectural change, and those effects usually appear in exactly these places.

## Comparing placement options on one sheet

A comparison table is the fastest way to make a trade-off visible to people who will not read a design document. Fill in only the columns that change the decision, and keep the same rows for every option.

| Placement option | What the team still owns | How cost moves with demand | Useful review trigger |
|---|---|---|---|
| Data center or colocation | Hardware, refresh cycle, power, space | In steps, through a purchase | Refresh date, contract end, capacity ceiling |
| Private cloud | Platform, hardware pool, tenancy model | In chunks as the pool grows | Pool saturation, new tenant onboarding |
| Public cloud virtual machines | Operating system, sizing, scheduling, storage tier | Per instance and per hour | Rightsizing review, new instance generation |
| Container environment | Images, requests and limits, node pool size | Per node and per workload request | Node utilization, scaling events |
| Serverless function | Code, memory setting, invocation trigger | Per execution, controlled by the trigger | Invocation volume, cost per thousand runs |
| Managed SaaS product | Contract terms, seat or consumption counts | Per seat, user, or consumption unit | Renewal date, entitlement review |

The second column is where most arguments start. A data center option looks cheaper on a unit rate and carries a refresh cycle, a power bill, and staff that the unit rate does not show. A serverless option looks cheap per execution until a trigger fires more often than anyone predicted.

Then build the financial business case as a small table with numbers a finance partner will accept. The framework calls for value comparisons between architectural options and placement options across relevant technology categories, and for success measures and a validation approach.

```csv
option,monthly_run_cost,orders_per_month,cost_per_order,constraint_to_verify
vm_lift_and_shift,8400,1200000,0.0070,data_residency
containers_on_managed_nodes,6100,1200000,0.0051,data_residency
serverless_batch_plus_vm_api,5300,1200000,0.0044,dispatch_latency
```

One-off transition cost belongs in the same comparison, because a parallel run is a real cost line and not a footnote:

```
cost_per_order = (monthly_run_cost + one_off_transition_cost / comparison_months) / orders_per_month
```

Suppose containers require 46,000 more in transition costs than the VM option. Spread over an 18-month comparison, that adds about 2,556 per month. At the stated volume the adjusted monthly cost is about 8,656, above the VM option at 8,400. Simple payback takes 20 months because 46,000 divided by the monthly difference of 2,300 is 20. A change in volume or rates could change the decision.

## Onboarding and the questions this objective produces

The framework treats onboarding as the operationalization of the chosen placement decision: bringing the workload into the target environment in a way that provides transparency to cost, usage, and impact. Resource requirements must also satisfy technology policies, including tagging requirements, so that automation, chargeback, and reporting can see the workload. The framework also notes that transition states such as parallel run create unanticipated financial and sustainability impacts, which is why a decommission date belongs in the plan and not in a backlog.

:::exam-lens Placement decisions and the three cost levers

Check that you can tell architecting and workload placement apart from rate optimization and usage optimization. The distinction is timing and object. Architecting decides which service, which size class, which region, and how many copies, before or during build. Rate optimization decides what you pay per unit of the service you chose. Usage optimization decides whether a resource runs, and at what size, after it exists. A question that describes a team choosing between a container platform and a managed queue at design time is asking about this capability, not about commitment coverage.

Two confusions appear often. The first is treating this capability as new workloads only. The framework states plainly that it applies to both new workload demand and existing workloads. The second is treating the comparison as a cost spreadsheet alone. Constraints and non-functional requirements are part of the method, and an option that violates them is excluded before cost is discussed.

:::

:::warning Parallel run without an end date

A parallel run is the most common way a migration quietly doubles its cost. The old estate keeps billing while the new one is validated, and the decommission step slips because nobody owns it. The framework flags transition states such as parallel run as a source of unanticipated financial and sustainability impacts. Name the decommission date in the plan, tag both estates with the same service name so the overlap shows on one line, and write the exit criteria down before cutover. The same discipline applies to the storage volumes and snapshots the old estate leaves behind.

:::

:::predict A team has already signed a three-year commitment for the four servers it intends to replace with containers. What went wrong, and what would the design review have shown?
The comparison ran after the commitment purchase, so the rate decision was made against a placement option that was about to change. The review would have compared the four-server option with the container option, priced the unused commitment against the container saving, and sequenced the change so the commitment expired with the servers. Commitment discounts are not resources: they cover the resource types named in their terms, and the organization still pays for a commitment when nothing matching it runs. This is why the framework describes a strong interrelationship between rate optimization and usage optimization, and why a plan that buys coverage before the placement decision pays twice.

:::

## What Northwind took to the design review

Northwind compared three options at the same order volume. The VM option cost 8,400 per month. Containers cost 6,100 in monthly operations but required 20 months to recover the extra transition cost. A third option used serverless processing only for batch work and kept the interactive API on VMs. At 5,300 per month it warranted a pilot to verify peak dispatch latency, residency and the cost of running both systems during migration.

Procurement requested a revised quote limited to the steady API tier. The team deferred signing until the pilot established which resources would still qualify and how many hours they would run. That left the batch workload free to move without stranding a three-year commitment.
