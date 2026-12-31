---
id: focp-l-4.2
exam: focp
exam_version: "FinOps Framework 2026"
objective_ids: [focp-4.2]
lang: en
title: "Coverage, utilization, and the commitment worth buying"
summary: "Choose between spend-based and resource-based commitment discounts, read coverage and utilization correctly, and sequence purchases against usage optimization."
origin: ai-draft
sources:
  - url: https://www.finops.org/framework/capabilities/rate-optimization/
    title: "Rate Optimization (FinOps Foundation)"
    checked: 2026-12-31
    expect:
      - "spend-based commitment discounts and resource-based commitment discounts are the most popular rate optimizations"
      - "discounts are higher the more restrictive the mechanism"
      - "commitment discounts are not resources"
  - url: https://focus.finops.org/focus-specification/
    title: "FOCUS Specification (FinOps Foundation)"
    checked: 2026-12-31
    expect:
      - "track contract commitment burn-down over time"
      - "calculate commitment discount coverage rate with eligibility-adjusted denominator"
review:
  expert: { by: "Codex technical AI", date: "2026-12-31" }
  second: { by: "Codex editorial AI", date: "2026-12-31" }
status: published
---

:::brief Contoso Retail and the commitment nobody consumed

Contoso Retail's central FinOps team bought a spend-based commitment in January, sized to cover the compute it had seen in three regions over two quarters. In February an engineering programme moved the largest batch platform to a different instance family and reduced the fleet by a third. By April the commitment was still billing in full while the usage matching it had shrunk. The monthly savings report showed a large gross discount, so the number looked healthy, and nobody could explain why the finance director's net compute bill had barely moved. The team now needs a purchase recommendation for next quarter and cannot tell whether to buy more coverage or repair the one it has.

:::

## Two families of commitment discount

Rate optimization looks at the price paid for each unit of usage. Cloud providers commonly offer discounts in exchange for two kinds of commitment. A Savings Plan sets a spending obligation. A Reserved Instance or a resource-based Committed Use Discount ties the obligation to specified resources.

Both families offer a lower rate in return for a promise over a term, often one or three years. The promise may concern a particular resource, a family of resources or a level of spend. Before choosing, ask which parts of next year's workload would still qualify after a migration.

| Instrument | Commitment basis | What it covers | Who typically holds it |
|---|---|---|---|
| Reserved instance | A specific resource configuration | Matching resources in a scope, such as an instance family, size, and region | Central team, or an application team for narrow non-compute commitments |
| Resource-based committed use discount | A specific resource configuration | Matching resource usage within the committed terms | Central team |
| Savings plan | An amount of spend per period | A range of eligible usage, often across several compute types | Central team |

Many of these discount constructs exist with SaaS, data cloud platform, and license providers as well, so the same analysis applies outside the compute estate. What changes is the billing source, not the logic.

The central FinOps team should coordinate purchases across both families. It can check which workloads qualify and whether one purchase could benefit several teams. A team may buy a narrow commitment for its own resources. Record that purchase centrally as well, so the next buyer can see which demand is already covered.

## Restriction is what you are paid for

The most useful rule on the page is short: discounts are higher the more restrictive the mechanism. The framework gives the comparison. A three year commitment of a particular size of compute resource in a particular geography yields a higher discount than a one year spend commitment that covers usage of many compute types in any geography.

That is the trade you make every time you buy. You are selling flexibility for rate. The commitment that follows you between instance families costs you some discount. A commitment pinned to one family in one region is worth buying only for usage you are confident will still be running in that family, at that size, in that region, at the end of the term.

```oca-lab
{
  "id": "focp-l-4.2-commitment-choice",
  "type": "branch",
  "title": "Choose a discount instrument for a steady batch fleet",
  "prompt": "A separate batch fleet has a steady hourly baseline plus seasonal peaks. It has no existing discount coverage. Choose the offer to take to procurement.",
  "trademark": "Browser simulation based on FinOps Foundation framework pages (CC BY 4.0). FinOps is a trademark of the FinOps Foundation. OpenCert Academy is not affiliated with the FinOps Foundation.",
  "start": "start",
  "nodes": {
    "start": {
      "prompt": "Engineering has confirmed a fixed instance family, size and region for the full year. A one-year fixed configuration saves 35 percent and a one-year flexible plan saves 20 percent on the same baseline. Which offer minimizes cost for that baseline?",
      "choices": [
        {
          "label": "A flexible spend-based plan sized to the hourly baseline",
          "verdict": "avoid",
          "outcome": "The team pays for flexibility it does not expect to use",
          "explain": "This plan discounts the same baseline by only 20 percent. It would merit another look if a migration were likely during the term."
        },
        {
          "label": "A resource-based commitment fixed to this family, size and region",
          "next": "sizing",
          "verdict": "best",
          "outcome": "The confirmed baseline qualifies for the 35 percent discount",
          "explain": "The fixed configuration matches the planned workload for the entire term. With the same demand and duration, the larger discount lowers cost."
        },
        {
          "label": "Wait for the engineering roadmap to be finalised, then buy nothing",
          "verdict": "avoid",
          "outcome": "Steady usage keeps paying the on-demand rate month after month",
          "explain": "The framework warns against waiting for technology use to be fully optimised before considering rate optimisation. Steady, well-understood usage is exactly what commitments are for."
        }
      ]
    },
    "sizing": {
      "prompt": "How much of the fleet's usage do you cover in this purchase round?",
      "choices": [
        {
          "label": "Cover the peak month, so the discount applies to everything",
          "verdict": "avoid",
          "outcome": "Vacancy every month that runs below the peak",
          "explain": "A commitment sized to a peak is paid in full during every quieter month. The framework describes this as a common way to end up paying for resources that are not running."
        },
        {
          "label": "Cover the full estate including pre-production environments",
          "verdict": "avoid",
          "outcome": "Commitment covers environments that should be scheduled off",
          "explain": "Pre-production resources are the biggest scheduling target. Committing to them before they are scheduled removes the incentive to turn them off and increases vacancy."
        },
        {
          "label": "Cover the measured steady floor, leaving peak and spiky hours on demand",
          "verdict": "best",
          "outcome": "High utilization on the committed portion, no vacancy",
          "explain": "Coverage should be sized to the level of resources actually required at any given time. Covering the floor keeps utilization high and leaves the variable hours free to be optimised."
        }
      ]
    }
  }
}
```

## Coverage and utilization answer different questions

These two metrics are quoted together so often that practitioners start treating them as one number. They are not, and confusing them is the most common error in this objective.

Coverage asks what share of eligible usage is covered by a commitment. Utilization asks what share of the commitment you bought is actually consumed. One purchase can produce high coverage and poor utilization at the same time, which is exactly what happened at Contoso.

```csv
metric,eligible_units,committed_units,covered_units,value
coverage,1000,700,600,0.60
utilization,1000,700,600,0.86
```

All units have the same list rate. Across the period, some hours had more demand than the commitment could cover and others had less. The discount applied to 600 of 1,000 eligible units, giving 60 percent coverage. Utilization is 600 divided by 700, or about 86 percent. The remaining 100 committed units are vacancy: paid for, not used. The FOCUS specification lists analysis requirements that line up with this practice, including the ability to calculate commitment discount coverage rate with eligibility-adjusted denominator and to track contract commitment burn-down over time.

The denominator is where practitioners get caught. Eligibility is not the same as total spend. For a compute-only commitment, exclude ineligible storage, marketplace purchases and other services outside its terms. A coverage figure computed against total invoice spend will look low and will push teams to buy coverage they cannot consume, which is why the FOCUS wording adjusts the denominator for eligibility.

```
coverage    = covered_units / eligible_units
utilization = covered_units / committed_units
vacancy     = committed_units minus covered_units
```

Run this per commitment, not per invoice. A portfolio can show 80 percent coverage and 95 percent utilization overall while one three year commitment sits at 40 percent utilization because the workload it covered was retired.

## Buying coverage before usage work is finished

The framework is direct about the interaction with usage optimization. Recommendations to purchase commitments for resources may conflict with recommendations to change the type or size of resource running in a system. It names two consequences. A team looking at the potential benefit of actions in either category may double count potential cost avoidance. A team that acts on both may end up paying for a year for resources that no longer exist in their original form.

A discount agreement changes the bill for eligible usage. It does not by itself launch a machine. If the matching workload disappears, the payment obligation can remain even while the team runs a replacement elsewhere.

Waiting is not the answer either. In an ideal world all usage optimization would be done before rate optimization actions, but engineering constraints make that difficult, and the FinOps team is responsible for doing enough of both to strike the balance. The framework warns that waiting for technology use to be fully optimized before considering rate optimizations almost always leads to paying more than a balanced approach.

The practical reading: buy for the floor you can defend, keep the term shorter where the platform is moving, and never present a commitment saving and a rightsizing saving in the same total without netting them. That netting problem is what hid Contoso's position.

:::exam-lens Coverage, utilization, and the order of the two levers

In this unit-based example, both measures start with the 600 units that received the discount. For coverage, divide by all eligible usage. For utilization, divide by the units bought under the commitment. A purchase of 700 units does not guarantee that 700 units of usage will qualify for the discount in the hours when it is available.

Compare the purchase with the engineering roadmap. Buying a commitment and resizing the same fleet can count the same savings twice. Model the discount on the demand that will remain after planned changes. A stable part of the fleet may already justify a purchase while engineers continue to test other changes.

:::

:::warning The savings report that shows a discount and a rising bill

A gross discount figure can rise while the net bill also rises, because vacancy is billed at the committed rate and uncovered usage is billed separately at the applicable rate. A report that shows only the discount produces Contoso's April meeting. Report three lines together: the discount earned, the vacancy paid, and the eligible spend that stayed uncovered. Alert on utilization declines. The framework puts alerting for commitments whose utilization declines or that stop being used into the walk maturity level for a reason.

:::

:::predict A team reports 95 percent coverage and 60 percent utilization on one commitment. Should the team buy more coverage now?
Investigate the unused commitment first. Coverage of 95 percent means almost all eligible usage is inside the commitment. Utilization of 60 percent means two fifths of what was committed is not consumed, so the organization pays for capacity it does not use. The fix is not another purchase. Find what changed in the matching workload, check whether the commitment scope was ever right, and let the term run out or replace it at a size the current fleet supports.

:::

## What Contoso did with the unused commitment

Contoso rebuilt the report before buying anything. The team split eligible compute into three buckets: a steady floor that had run every hour for four quarters, a batch tier mid-migration, and pre-production environments nobody had scheduled. Coverage on the steady floor was 62 percent. Utilization on the existing commitment was 71 percent, with the rest sitting in the bucket the February migration had emptied.

The recommendation for next quarter was deliberately small. Apply the existing spend commitment to eligible steady demand first. At renewal, size any replacement against the remaining stable hourly demand and verify which migrations the terms allow. Leave the batch tier on demand until the migration closes. Put the pre-production estate on a schedule before anyone prices a commitment for it. The gross discount Contoso could report went down. The net bill went down too, which was the number the finance director had been asking about.
