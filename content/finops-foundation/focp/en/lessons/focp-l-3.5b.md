---
id: focp-l-3.5b
exam: focp
exam_version: "FinOps Framework 2026"
objective_ids: [focp-3.5]
lang: en
title: "Allocating shared platform cost into the unit"
summary: "Drivers, shared cost allocation and reporting cadence decide whether a unit cost is a number you can price against. This lesson works through two allocation proxies for the same platform bill."
origin: ai-draft
sources:
  - url: https://www.finops.org/framework/capabilities/unit-economics/
    title: "Unit Economics (FinOps Foundation)"
    checked: 2026-12-31
    expect:
      - "define controllable drivers behind resource efficiency metrics"
      - "document metric definitions, assumptions, and cost inclusions"
      - "surface a rough unit cost where the usage decision happens"
      - "establish a cadence for metric review, adoption, modification, and refresh"
  - url: https://www.finops.org/framework/capabilities/allocation/
    title: "Allocation (FinOps Foundation)"
    checked: 2026-12-31
    expect:
      - "fixed allocations, proportional or by using proxy metrics"
      - "the allocation and reporting of shared costs can be complex"
      - "where a business decision is explicitly made to centrally budget for shared cost items"
review:
  expert: { by: "Codex technical AI", date: "2026-12-31" }
  second: { by: "Codex editorial AI", date: "2026-12-31" }
status: published
---

:::brief The platform bill nobody owns
Northwind Retail's container platform costs $18,000 a month across compute, observability and ingress. Three products run on it: orders, returns and subscriptions. The platform team is told the cost is infrastructure, not product cost. The order service owner is told his unit cost is $0.045 per order and is about to use it in a pricing conversation. Neither number is wrong, and together they are misleading, because the order service consumes most of the platform and none of that consumption appears in its unit cost.
:::

## Drivers before denominators

A unit cost is only useful if someone can move it. The framework asks engineering personas to define controllable drivers behind resource efficiency metrics and to explain their impact on business metrics. That phrasing is deliberate. A driver is the thing that changes consumption: orders processed, scans per parcel, seats active in a month, tokens consumed per request, gigabytes retained per tenant.

Work the chain backwards from the unit. Cost per order depends on the cost of the order service and on order volume. The cost of the order service depends on the compute per order, the storage retained per order, the API calls per order and the share of shared platform it consumes. Each of those is a driver, and each has an owner. When the unit cost moves, the driver list is how you find out which one moved.

The framework also notes that baselines help demonstrate efficiency gains as adoption grows, and that point-of-consumption awareness can reduce surprise spend. A rough unit cost shown where the usage decision happens, such as a cost-per-token note in a development environment or a cost-per-request line in a design document, changes behavior earlier than a monthly report. The framework describes exactly this as surfacing a rough unit cost where the usage decision happens.

## Getting shared cost into the unit

Shared cost is the hard part. The allocation capability describes a shared cost strategy that defines how each set of shared resources is allocated to budgets, and it is candid that "the allocation and reporting of shared costs can be complex". Examples in the framework include support costs that benefit all users, centralized networking services, and shared environments such as platforms and containers.

Three approaches are worth comparing. You can agree each team's share in advance, calculate it from another cost or choose a measurable activity that tracks demand for the service. Document the reason for the choice before publishing the unit metric.

| Mechanism | How it works | When it fits |
|---|---|---|
| Fixed allocation | The same amount is charged to each consumer every period | Stable, predictable shared service with an agreed funding split |
| Proportional allocation | Cost is split in proportion to a measured usage driver, such as compute hours or stored gigabytes | The driver is measurable for every consumer |
| Proxy metric allocation | Cost is split by a stand-in metric, such as orders processed or active users | The real driver is hard to measure but a related business volume is available |

Leadership may decide to fund the platform centrally. In that case the platform owner keeps the budget, and each product owner can still see an estimated share in a showback report. Record that choice. Before using a product’s departmental charges to set prices, add its share of centrally funded services to the calculation. Otherwise a product can appear profitable simply because another department pays part of its costs.

Two rules keep the allocation honest. First, document metric definitions, assumptions and cost inclusions, which the framework lists as part of the practitioner's role. Second, choose the granularity deliberately: allocation of shared cost elements can draw on other sources such as the configuration management database, observability or utilization data, and the framework expects the methods to increase in intricacy as the organization demands more detailed reporting.

## Two proxies, two answers

Northwind's order service carries $14,400 of direct monthly cost and processes 320,000 orders. The platform bill is $18,000. Returns processes 60,000 items and subscriptions serves 20,000 accounts. Suppose the platform team can measure compute share and finds it is 60 percent orders, 30 percent returns, 10 percent subscriptions. The orders share by business volume is 320,000 divided by 400,000, which is 80 percent.

```text
proxy A, business volume (orders share 80%):
  platform allocated to orders = $18,000 x 0.80 = $14,400
  fully loaded cost per order   = ($14,400 + $14,400) / 320,000 = $0.0900

proxy B, measured compute share (orders share 60%):
  platform allocated to orders = $18,000 x 0.60 = $10,800
  fully loaded cost per order   = ($14,400 + $10,800) / 320,000 = $0.0788
```

The same platform, the same month and the same service produce $0.0900 or $0.0788 depending on the proxy. That is not a reason to avoid allocation. It is the reason to publish the rule. A pricing conversation can proceed on $0.0788 when the rule is measured compute, because the rule tracks what the service actually consumes. It cannot proceed on a number that changes when someone picks a friendlier proxy.

The framework's maturity guidance explains why the fully loaded figure matters. At walk maturity, unit economics begin to account for fully loaded costs, or costs outside of direct technology use, and business unit metrics become more trustworthy. At run, unit metrics incorporate fully loaded costs across all applicable technology categories and are defined and considered early, shaping build versus buy, architecture, workload placement, migration, sourcing and pricing decisions.

:::exam-lens Direct cost, fully loaded cost, and who owns the shared piece
A product owner quotes a unit cost that excludes platform and support costs. That figure captures direct cost. Before setting a price, include the appropriate share of common costs. A team can allocate those costs using a fixed share, a proportion or a proxy metric. Leadership can also choose to fund them centrally. Document who made that decision and which costs it covers.
:::

## Reporting where the decision happens

A unit cost that lives in a monthly finance pack arrives too late to shape anything. The framework's maturity description for the earliest level is blunt about this: at crawl, most of the value is cultural, getting engineers to treat design choices as per-unit cost choices, with resource-efficiency metrics showing up in design reviews rather than only in reporting. The functional activities reinforce it, asking practitioners to provide visibility to unit metrics in the appropriate channels for each persona, including where the usage decision occurs.

Three reporting habits make the difference.

- **Publish the definition with the number.** Metric, period, inclusions, exclusions and the proxy rule. The framework asks practitioners to document metric definitions, assumptions and cost inclusions for consistent interpretation, and to clarify business data sources and unit definitions to reduce debate.
- **Set a review cadence.** The framework asks for a cadence for metric review, adoption, modification and refresh. Metrics get retired. The framework notes that regular review allows adjustment of metrics where needed, addition of new metrics to drive good behavior, or retirement of metrics that no longer serve the organization, including cases where comparisons across dissimilar products create more confusion than insight.
- **Report the trend, not the point.** The framework's view is that the most actionable view is a trend over time within a defined FinOps scope. A single month of cost per order invites an argument about one invoice. Six months invites a conversation about drivers.

One more link closes the loop with the rest of the domain. The cost performance indicator needs both a planned or expected and an actual unit economic metric for the period, because it compares outcomes delivered against cost spent. A team with no unit metric cannot compute it, and a team with a unit metric measured only after the fact can compute it only retrospectively.

:::warning A proxy that quietly becomes the truth
A proxy can drift away from real consumption. Suppose orders still receive 80 percent of the platform bill by business volume but now account for only 45 percent of compute. If compute drives the cost, the order service is subsidizing the other products. Review the proxy alongside the metric and compare it with measured consumption on a regular schedule. Record the next review date.
:::

## Choosing the Northwind allocation

```oca-lab
{
  "id": "focp-l-3.5b-shared-cost-proxy",
  "type": "branch",
  "title": "Choose an allocation basis for a shared platform",
  "prompt": "The order product owner needs a fully loaded unit cost for a pricing decision. Choose the allocation approach and the reporting that goes with it.",
  "trademark": "Browser simulation based on FinOps Foundation framework pages (CC BY 4.0). FinOps is a trademark of the FinOps Foundation. OpenCert Academy is not affiliated with the FinOps Foundation.",
  "start": "start",
  "nodes": {
    "start": {
      "prompt": "The $18,000 platform bill serves three products. The order product will set a price from its unit cost. Which basis do you propose?",
      "choices": [
        {
          "label": "Allocate by a documented driver that tracks platform consumption, and publish the rule with the metric",
          "next": "review",
          "verdict": "best",
          "outcome": "A fully loaded unit cost the product owner can price against",
          "explain": "Proportional or proxy allocation tied to a real driver, with the definition documented, is what makes a fully loaded business unit metric trustworthy."
        },
        {
          "label": "Split the platform bill evenly across the three products",
          "verdict": "avoid",
          "outcome": "The smallest product carries a share of cost it does not drive",
          "explain": "A fixed equal split ignores consumption. It is defensible for a stable shared service with an agreed funding split, not for a pricing decision on a platform whose usage is uneven."
        },
        {
          "label": "Report direct cost only and note that platform cost is central",
          "verdict": "avoid",
          "outcome": "The price excludes cost the product consumes",
          "explain": "Central budgeting of shared cost is a legitimate explicit decision for showback, but a direct-only unit cost understates the cost of serving an order and is a crawl-level view."
        }
      ]
    },
    "review": {
      "prompt": "The measured driver gives $0.0788 per order and a business volume proxy gives $0.0900. What do you publish?",
      "choices": [
        {
          "label": "The measured-driver figure, with the proxy rule, the period, the inclusions and the six-month trend",
          "next": "close",
          "verdict": "best",
          "outcome": "One number, one rule, one trend",
          "explain": "The framework asks for documented definitions, assumptions and cost inclusions, and treats the trend within a defined scope as the most actionable view."
        },
        {
          "label": "The lower of the two figures, so the product stays competitive",
          "verdict": "avoid",
          "outcome": "The number is chosen before the rule",
          "explain": "Selecting the proxy that produces the friendlier number makes the metric unfalsifiable. The rule is chosen on how well it tracks consumption, then the number follows."
        }
      ]
    },
    "close": {
      "prompt": "Six months later the platform team asks to stop reporting cost per order. What is the right response?",
      "choices": [
        {
          "label": "Drop it, since direct cost per order is already reported",
          "verdict": "avoid",
          "outcome": "Pricing decisions lose sight of platform consumption",
          "explain": "Removing the fully loaded view returns the organization to a crawl-level direct cost metric while the pricing decision still depends on total cost."
        },
        {
          "label": "Keep it while it informs decisions, and put the metric and the proxy on a review cadence with a named owner",
          "verdict": "best",
          "outcome": "The metric stays honest and can be retired deliberately later",
          "explain": "The framework asks for a cadence for metric review, adoption, modification and refresh, so metrics can be adjusted or retired on evidence rather than dropped when they become inconvenient."
        }
      ]
    }
  }
}
```

:::predict The platform team proposes to allocate shared cost by number of support tickets raised by each product. What is the main risk for a unit cost used in pricing?
A support ticket count is a proxy for effort, not for consumption of the platform. It will be noisy, it can be influenced by the team that raises tickets, and it will not move when the product's compute or storage share changes. If a proxy is unavoidable, document it and review it on a cadence, because a proxy that quietly becomes the truth misprices the product.
:::

## What the order owner can price

The order product owner ends the quarter with one number she can defend: $0.0788 per order, on a measured compute driver, with the direct cost and the allocated share shown separately and the last six months plotted. The platform team keeps its bill, and now has a reason to keep the driver measurement current, because the allocation depends on it.

The finance director gets what she asked for two lessons ago. Not a lower number, but a number that moves for reasons the business can name.
