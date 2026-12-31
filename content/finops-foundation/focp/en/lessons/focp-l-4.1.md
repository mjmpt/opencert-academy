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
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Northwind route-planning platform

Northwind Logistics is replacing a route-planning service that runs on four physical servers in a leased facility. The engineering lead has proposed moving the service to the same instance family in the public cloud, keeping four servers of the same size, and calling the project finished. Finance has asked a different question: what will the service cost per delivered order at next year's volume, and what would change if the batch parts of the job moved to a managed queue or a serverless option. Nobody has written down the constraints yet. A regulatory rule keeps address data in the country, and the dispatch desk needs sub-second responses at peak. The migration date is eight weeks away and procurement has already asked for a three-year commitment quote.

:::

## Design-time choices fix both the rate and the usage

Every line on a cloud invoice is a quantity multiplied by a rate. The FinOps Foundation's framework page on rate optimization makes the same point: cloud cost, in particular, is based on the amount of a resource you use multiplied by the rate that you pay for it. The rate is the part that commitments and negotiations can move. The quantity is set much earlier, by whoever chose the instance family, the region, the storage tier, and the number of copies running at once. By the time the invoice arrives, both numbers have been fixed for at least a billing period.

The FinOps Foundation's framework describes value and cost efficiency as best achieved by architecting it into a system's design, or as early in the life of a system as possible. The capability page adds that there are many ways to design and operationalize a workload, whether it is an application, a data pipeline, an AI workload, or a shared platform service. A virtual machine, a container environment, a serverless function, and a fully managed software product can each satisfy the same requirement. They differ in what you pay for, what your team must operate, and how much of the cost you can still change after launch.

Architecting and workload placement is the capability that connects those options to business goals. It is not a purchasing exercise, and it is not a design review with the bill attached afterwards. The framework describes the activity as evaluating and directing workload placement within and across technology categories in a way that provides transparency to cost, usage, and impact, while supporting operational objectives and establishing or maintaining cost effectiveness.

The framework's term for doing this early is shifting left. At the crawl maturity level, placement follows default patterns and rules of thumb, without a documented trade-off model. Shifting left means the trade-off model used at design time follows the workload into build, instead of getting discarded once the design is approved. That last detail matters more than it sounds. A design that compared three options and then dropped the comparison is a design nobody can defend when the build team changes the storage tier six weeks later.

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
option,monthly_run_cost,orders_per_month,cost_per_order,blocking_constraint
vm_lift_and_shift,8400,1200000,0.0070,data_residency
containers_on_managed_nodes,6100,1200000,0.0051,data_residency
serverless_batch_plus_vm_api,5300,1200000,0.0044,dispatch_latency
```

One-off transition cost belongs in the same comparison, because a parallel run is a real cost line and not a footnote:

```
cost_per_order = (monthly_run_cost + one_off_transition_cost / payback_months) / orders_per_month
```

With a transition cost of 46,000 and a payback window of 18 months, the container option adds about 2,555 per month to the figure above. Whether that still beats the lift and shift depends on the volume assumption, which is why the assumption belongs in the table with a named owner.

## Onboarding and the questions this objective produces

The framework treats onboarding as the operationalization of the chosen placement decision: bringing the workload into the target environment in a way that provides transparency to cost, usage, and impact. Resource requirements must also satisfy technology policies, including tagging requirements, so that automation, chargeback, and reporting can see the workload. The framework also notes that transition states such as parallel run create unanticipated financial and sustainability impacts, which is why a decommission date belongs in the plan and not in a backlog.

:::exam-lens Placement decisions and the three cost levers

The objective tests whether you can tell architecting and workload placement apart from rate optimization and usage optimization. The distinction is timing and object. Architecting decides which service, which size class, which region, and how many copies, before or during build. Rate optimization decides what you pay per unit of the service you chose. Usage optimization decides whether a resource runs, and at what size, after it exists. A question that describes a team choosing between a container platform and a managed queue at design time is asking about this capability, not about commitment coverage.

Two confusions appear often. The first is treating this capability as new workloads only. The framework states plainly that it applies to both new workload demand and existing workloads. The second is treating the comparison as a cost spreadsheet alone. Constraints and non-functional requirements are part of the method, and an option that violates them is excluded before cost is discussed.

:::

:::warning Parallel run without an end date

A parallel run is the most common way a migration quietly doubles its cost. The old estate keeps billing while the new one is validated, and the decommission step slips because nobody owns it. The framework flags transition states such as parallel run as a source of unanticipated financial and sustainability impacts. Name the decommission date in the plan, tag both estates with the same service name so the overlap shows on one line, and write the exit criteria down before cutover. The same discipline applies to the storage volumes and snapshots the old estate leaves behind.

:::

:::predict A team has already signed a three-year commitment for the four servers it intends to replace with containers. What went wrong, and what would the design review have shown?
The comparison ran after the commitment purchase, so the rate decision was made against a placement option that was about to change. The review would have compared the four-server option with the container option, priced the unused commitment against the container saving, and sequenced the change so the commitment expired with the servers. Commitment discounts are not resources: they cover the resource types named in their terms, and the organization still pays for a commitment when nothing matching it runs. This is why the framework describes a strong interrelationship between rate optimization and usage optimization, and why a plan that buys coverage before the placement decision pays twice.

:::

## What Northwind took to the design review

Northwind arrived with four rows instead of one proposal. The lift and shift was priced at 8,400 per month. Containers on managed nodes came in at 6,100 with a transition cost that took 18 months to pay back. The serverless option for the batch job failed the dispatch latency constraint on the interactive path, so the team kept it as a batch-only component and priced the API on virtual machines. Two constraints were written down and given owners: address data stays in the country, and the dispatch desk keeps a sub-second target at peak.

Procurement got a different answer than it expected. The three-year quote was cut back to cover only the steady API tier, and the batch tier stayed on demand until the container migration finished. That decision cost nothing to make at design time and would have cost a year of unused coverage if it had been made after cutover.
