---
id: cplus-l-1.8
exam: cloudplus
exam_version: "V4 (CV0-004), launched 2024-09-24"
objective_ids: [cplus-1.8]
lang: en
title: "Metering, tags and the pricing models that change the bill"
summary: "Explains how metering turns usage into a bill, how pay-as-you-go, reserved, spot and dedicated capacity differ, what a discount actually covers, and how tags and rightsizing evidence attribute the spend."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/savingsplans/latest/userguide/what-is-savings-plans.html
    title: "What are Savings Plans (AWS)"
    checked: 2027-01-02
    expect:
      - "savings plans provide savings beyond on-demand rates"
      - "for a one or three year period"
  - url: https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/using-spot-instances.html
    title: "Use Spot Instances (AWS)"
    checked: 2027-01-02
    expect:
      - "a two-minute warning before it is interrupted"
  - url: https://learn.microsoft.com/en-us/azure/cost-management-billing/reservations/save-compute-costs-reservations
    title: "Save costs with reservations (Microsoft Learn)"
    checked: 2027-01-02
    expect:
      - "provide a billing discount"
      - "discount doesn't apply to the software costs"
  - url: https://learn.microsoft.com/en-us/azure/advisor/advisor-cost-recommendations
    title: "Cost recommendations in Advisor (Microsoft Learn)"
    checked: 2027-01-02
    expect:
      - "over the last seven days"
      - "up to 48 hours for the recommendations"
  - url: https://docs.aws.amazon.com/tag-editor/latest/userguide/tagging.html
    title: "Tagging AWS resources (AWS)"
    checked: 2027-01-02
    expect:
      - "tags are key and value pairs"
      - "tag values are case sensitive"
review:
  expert: { by: "Hermes technical review AI", date: "2027-01-02" }
  second: { by: "Hermes editorial review AI", date: "2027-01-02" }
status: published
---

:::brief Loomcraft Textiles quarterly bill

Loomcraft Textiles runs 60 virtual machines in one cloud region for its ordering site and its warehouse system. The finance manager forwards a quarterly bill with two lines she cannot explain: compute grew 38 percent while the number of machines stayed flat, and storage shows disks nobody remembers creating. The infrastructure team has tags on about half the machines, no commitment plan, and a nightly build that runs on the same on-demand machines as the storefront. She wants the next bill to show which team spends what.

:::

## Metering turns usage into a line on the invoice

Every cloud bill is a metered quantity multiplied by a rate. The meter differs by resource: virtual machines by instance-hour or by second, storage by gigabyte-month, network by gigabyte leaving a region, managed services by capacity or by request. Azure charges an hourly rate based on size and operating system, bills partial hours by the minute, and prices storage separately. That last point matters: a machine that is switched off still has disks, and disks are billed.

Metering is why the bill can move while the inventory does not. A machine that runs one extra hour a day, a snapshot that is never deleted, a test environment left running over a holiday: none of these change the count of machines, and all of them change the metered total. Before optimizing anything, find the unit that moved.

## Four ways to buy the same compute

The list price is one price. The same instance can be bought on demand, committed for a term, bid for at a discount with interruption risk, or run on a host reserved for one customer. Each option trades a different thing: commitment, flexibility, or reliability.

| Model | Commitment | Can be taken back | Best fit |
|---|---|---|---|
| Pay as you go | None | No | Variable load, new workloads |
| Reserved or savings plan | 1 or 3 years | No | Steady baseline |
| Spot | None | Yes, with short notice | Batch, build, stateless work |
| Dedicated host | Host level | No | Licensing, isolation, placement |

Reserved instances and savings plans are the same idea in different shapes. A reservation discounts a specific resource shape in a region; a savings plan commits to an amount of compute per hour and applies more flexibly. AWS Savings Plans commit to an hourly spend for a term of one or three years, and compute savings plans apply across instance family, size, operating system, tenancy and region, including Fargate and Lambda usage. Azure reservations commit to one or three year plans and apply a billing discount to matching resources.

## What a commitment covers, and what it does not

A reservation changes the price of a resource, not the resource. Azure states that the discount does not affect the runtime state of anything, and that after purchase it applies automatically to matching usage. Matching means the attributes chosen at purchase: the SKU, the region, and the scope. A reservation for the wrong size in the wrong region is a reservation that does not match.

Coverage is narrower than the invoice suggests. For virtual machines, a reservation covers compute. It does not cover additional software, Windows licensing, networking, or storage. Azure's page says the same for SQL Database reservations: compute only, with license, network, and storage charges separate. That is why a bill can show a healthy reservation utilization figure and still grow: the committed part is discounted and the uncommitted storage and network lines keep rising.

Commitments are also not permanent. Azure allows exchanging a reservation for another of the same type, and refunding one up to 50,000 USD in a rolling twelve month window. That flexibility is worth knowing before a team refuses to commit out of fear of a wrong purchase.

## Spot capacity is cheap because it can come back

Spot instances use capacity a provider is not currently selling elsewhere. The price follows supply and demand, and the instance can be interrupted when the provider needs the capacity. On AWS the interruption comes with a two-minute warning, and a rebalance recommendation may arrive earlier as a signal that interruption risk has risen.

Two rules decide whether spot is safe. First, the workload must tolerate losing an instance with two minutes of notice: a build agent, a batch render, a stateless web worker behind a load balancer. Second, the workload must be able to get its capacity back: a persistent request, or an auto scaling group that replaces interrupted instances. A single database instance on spot is a bet against the provider's capacity forecast.

Spot also sits outside the commitment system. A savings plan is priced against on-demand usage, while spot capacity is sold at its own market price set by supply and demand, so the two do not stack. A team that buys a commitment sized for total usage and then moves half of it to spot ends up paying for capacity it no longer uses.

## Tags make metering answer a question

A tag is a key and value pair attached to a resource as metadata. Tags are how a metered quantity gets attributed to a team, a project, an environment, or a cost center. In AWS the keys and values are case sensitive, so CostCenter and costcenter are different keys, and Production and production are different values. That sensitivity is the most common reason a cost report shows two rows where the team expected one.

AWS offers three ways to set tags: the service's own API, the Tag Editor console, and the Resource Groups Tagging API. Tags are also used for billing and administration, which is exactly why the documentation warns against putting personal or confidential data in them. A tag is metadata that ends up in reports and exports.

```text
recommended tag set
  costcenter = 4410
  owner      = platform-team
  env        = prod
  app        = ordering
  expiry     = 2027-06-30
```

A tag policy is only as good as its enforcement. Require the keys at creation time where the provider allows it, run a weekly report of untagged resources, and treat an untagged production machine as an incident rather than a cleanup task.

## Rightsizing from utilization evidence

Rightsizing means matching a resource to the load it actually carries. Azure Advisor does this from metrics. Its shutdown recommendation looks for machines with no use at all across the previous week, using CPU and outbound network utilization rather than memory. A shutdown recommendation appears when the 95th percentile of peak CPU across all cores is below 3 percent, the 100th percentile of average CPU over three days is at or below 2 percent, and outbound network utilization is below 2 percent over seven days.

Resize recommendations use CPU, memory and network together. The target thresholds differ by workload type: for user-facing workloads Advisor aims for the 95th percentile of CPU and network at 40 percent or lower on the recommended size and the 99th percentile of memory at 60 percent or lower; for non user-facing workloads the thresholds are 80 percent for both. The default lookback is seven days, and the configurable periods are seven, fourteen, twenty-one, thirty, sixty and ninety days. Changing the period can take up to 48 hours to refresh the recommendations.

Two limits matter when reading a recommendation. The savings estimate uses retail rates, so it ignores discounts the account already has, and it does not account for reserved instances or savings plans. Acting on a cross-family resize while holding a reservation for the old family can raise the cost instead of lowering it. Check the commitment before accepting the resize.

```text
monthly commitment coverage
  fleet             = 60 instances
  hours per month   = 730
  metered hours     = 60 x 730 = 43,800 instance-hours
  committed         = 40 instances x 730 = 29,200 instance-hours (67%)
  pay as you go     = 20 instances x 730 = 14,600 instance-hours (33%)
```

Covering two thirds of a steady fleet with a one year commitment leaves the variable third on demand, where a scale-in event can remove it. That split is a decision about risk, not a discount.

:::exam-lens Commitment, interruption and attribution

Objective 1.8 is about matching a pricing model to a workload and a bill line to a mechanism. Use two rules. First, a discount is tied to a commitment, so anything that may vanish with short notice cannot be committed and anything that must never vanish cannot be spot. Second, a cost report answers only what the tags can separate, so an unattributed line is a tagging problem before it is a pricing problem. The common wrong turn is to buy a reservation for total usage including spot and batch work, or to treat a reservation as covering storage and licensing. It covers the compute it matches, nothing more.

:::
