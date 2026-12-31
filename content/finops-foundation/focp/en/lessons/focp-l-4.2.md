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
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Contoso Retail and the commitment nobody consumed

Contoso Retail's central FinOps team bought a spend-based commitment in January, sized to cover the compute it had seen in three regions over two quarters. In February an engineering programme moved the largest batch platform to a different instance family and cut the fleet by a third. By April the commitment was still billing in full while the usage matching it had shrunk. The monthly savings report showed a large gross discount, so the number looked healthy, and nobody could explain why the finance director's net compute bill had barely moved. The team now needs a purchase recommendation for next quarter and cannot tell whether to buy more coverage or repair the one it has.

:::

## Two families of commitment discount

Rate optimization manages the rates you pay for the resources you use. The FinOps Foundation's framework lists the two families that matter most for consumption-based services: spend-based commitment discounts and resource-based commitment discounts are the most popular rate optimizations that cloud service providers offer. Resource-based discounts are primarily reserved instances and committed use discounts. Spend-based discounts are primarily savings plans.

Both families work the same way at the contract level. You commit to using certain resources, resource categories, or an amount of spending over a 1 or 3 year period in exchange for a published, discounted rate. What differs is what the commitment covers when your usage moves, and that difference is the whole decision.

| Instrument | Commitment basis | What it covers | Who typically holds it |
|---|---|---|---|
| Reserved instance | A specific resource configuration | Matching resources in a scope, such as an instance family, size, and region | Central team, or an application team for narrow non-compute commitments |
| Committed use discount | A specific resource configuration | Matching resource usage within the committed terms | Central team |
| Savings plan | An amount of spend per period | A range of eligible usage, often across several compute types | Central team |

Many of these discount constructs exist with SaaS, data cloud platform, and license providers as well, so the same analysis applies outside the compute estate. What changes is the billing source, not the logic.

One organizational point is worth memorizing. An organization's central FinOps team should be the primary driver coordinating purchases of spend-based and resource-based discounts, because these instruments are complex, have many parameters, and can be bought in ways that let their benefits cover resources across the estate. Individual teams can still buy narrow commitments for resources only they use, but the central team should be tracking all of these purchases on behalf of the organization.

## Restriction is what you are paid for

The most useful rule on the page is short: discounts are higher the more restrictive the mechanism. The framework gives the comparison. A three year commitment of a particular size of compute resource in a particular geography yields a higher discount than a one year spend commitment that covers usage of many compute types in any geography.

That is the trade you make every time you buy. You are selling flexibility for rate. The commitment that follows you between instance families costs you some discount. A commitment pinned to one family in one region is worth buying only for usage you are confident will still be running in that family, at that size, in that region, at the end of the term.

```oca-lab
{
  "id": "focp-l-4.2-commitment-choice",
  "type": "branch",
  "title": "Choose a discount instrument for a steady batch fleet",
  "prompt": "Contoso has a batch fleet that has run at the same size, in the same region, in the same instance family, every hour of every day for four quarters. Which instrument do you put in front of procurement?",
  "trademark": "Browser simulation based on FinOps Foundation framework pages (CC BY 4.0). FinOps is a trademark of the FinOps Foundation. OpenCert Academy is not affiliated with the FinOps Foundation.",
  "start": "start",
  "nodes": {
    "start": {
      "prompt": "The fleet is stable, the family is fixed, and the region will not change for regulatory reasons. What do you recommend?",
      "choices": [
        { "label": "A spend-based savings plan sized to the fleet's monthly spend", "next": "sizing", "verdict": "best", "outcome": "Flexible coverage at a lower discount than a pinned instrument", "explain": "Spend-based coverage follows the fleet if it changes family or size, which protects the saving while rightsizing work continues. It trades some discount for that flexibility." },
        { "label": "A resource-based commitment pinned to this family, size, and region", "next": "sizing", "verdict": "best", "outcome": "Higher discount, but only while the pinned configuration keeps running", "explain": "The framework states that discounts are higher the more restrictive the mechanism. A pinned commitment can be the better buy for usage that is genuinely locked, and it becomes a liability the moment the platform moves." },
        { "label": "Wait for the engineering roadmap to be finalised, then buy nothing", "verdict": "avoid", "outcome": "Steady usage keeps paying the on-demand rate month after month", "explain": "The framework warns against waiting for technology use to be fully optimised before considering rate optimisation. Steady, well-understood usage is exactly what commitments are for." }
      ]
    },
    "sizing": {
      "prompt": "How much of the fleet's usage do you cover in this purchase round?",
      "choices": [
        { "label": "Cover the measured steady floor, leaving peak and spiky hours on demand", "verdict": "best", "outcome": "High utilization on the committed portion, no vacancy", "explain": "Coverage should be sized to the level of resources actually required at any given time. Covering the floor keeps utilization high and leaves the variable hours free to be optimised." },
        { "label": "Cover the peak month, so the discount applies to everything", "verdict": "avoid", "outcome": "Vacancy every month that runs below the peak", "explain": "A commitment sized to a peak is paid in full during every quieter month. The framework describes this as a common way to end up paying for resources that are not running." },
        { "label": "Cover the full estate including pre-production environments", "verdict": "avoid", "outcome": "Commitment covers environments that should be scheduled off", "explain": "Pre-production resources are the biggest scheduling target. Committing to them before they are scheduled removes the incentive to turn them off and increases vacancy." }
      ]
    }
  }
}
```

## Coverage and utilization answer different questions

These two metrics are quoted together so often that practitioners start treating them as one number. They are not, and confusing them is the most common error in this objective.

Coverage asks what share of eligible usage is covered by a commitment. Utilization asks what share of the commitment you bought is actually consumed. One purchase can produce high coverage and poor utilization at the same time, which is exactly what happened at Contoso.

```csv
metric,eligible_units,committed_units,consumed_units,value
coverage,1000,700,,0.70
utilization,,700,600,0.86
```

Coverage is 700 divided by 1,000, or 70 percent. Utilization is 600 divided by 700, or about 86 percent. The remaining 100 committed units are vacancy: paid for, not used. The FOCUS specification lists analysis requirements that line up with this practice, including the ability to calculate commitment discount coverage rate with eligibility-adjusted denominator and to track contract commitment burn-down over time.

The denominator is where practitioners get caught. Eligibility is not the same as total spend. Storage classes, marketplace purchases, and services outside the commitment's terms do not count. A coverage figure computed against total invoice spend will look low and will push teams to buy coverage they cannot consume, which is why the FOCUS wording adjusts the denominator for eligibility.

```
coverage    = committed_units / eligible_units
utilization = consumed_units / committed_units
vacancy     = committed_units minus consumed_units
```

Run this per commitment, not per invoice. A portfolio can show 80 percent coverage and 95 percent utilization overall while one three year commitment sits at 40 percent utilization because the workload it covered was retired.

## Buying coverage before usage work is finished

The framework is direct about the interaction with usage optimization. Recommendations to purchase commitments for resources may conflict with recommendations to change the type or size of resource running in a system. It names two consequences. A team looking at the potential benefit of actions in either category may double count potential cost avoidance. A team that acts on both may end up paying for a year for resources that no longer exist in their original form.

The mental model is worth keeping: commitment discounts are not resources. They are similar to coupons that can cover certain types of resources that are running. If no resource is running which matches the type of the commitment, the organization still pays.

Waiting is not the answer either. In an ideal world all usage optimization would be done before rate optimization actions, but engineering constraints make that difficult, and the FinOps team is responsible for doing enough of both to strike the balance. The framework warns that waiting for technology use to be fully optimized before considering rate optimizations almost always leads to paying more than a balanced approach.

The practical reading: buy for the floor you can defend, keep the term shorter where the platform is moving, and never present a commitment saving and a rightsizing saving in the same total without netting them. That netting problem is what hid Contoso's position.

:::exam-lens Coverage, utilization, and the order of the two levers

Expect questions that give you three numbers and ask for one metric. Read the denominator. Coverage divides committed units by eligible units. Utilization divides consumed units by committed units. If the question supplies eligible, committed, and consumed, you can compute both, and the exam wants the one it named.

Expect one question on the interaction with usage optimization. The correct answer is that the two conflict, that double counting is a real risk, and that commitments should be bought for the level of resources actually required. An answer that says to finish all optimization first is wrong, because the framework warns that waiting leads to paying more. An answer that says the two are independent is also wrong.

:::

:::warning The savings report that shows a discount and a rising bill

A gross discount figure can rise while the net bill also rises, because vacancy is billed at the committed rate and the usage outside the commitment is billed at list. A report that shows only the discount produces Contoso's April meeting. Report three lines together: the discount earned, the vacancy paid, and the eligible spend that stayed uncovered. Alert on utilization declines. The framework puts alerting for commitments whose utilization declines or that stop being used into the walk maturity level for a reason.

:::

:::predict A team reports 95 percent coverage and 60 percent utilization on one commitment. Is the problem too little coverage or too much?
Too much. Coverage of 95 percent means almost all eligible usage is inside the commitment. Utilization of 60 percent means two fifths of what was committed is not consumed, so the organization pays for capacity it does not use. The fix is not another purchase. Find what changed in the matching workload, check whether the commitment scope was ever right, and let the term run out or replace it at a size the current fleet supports.

:::

## What Contoso did with the unused commitment

Contoso rebuilt the report before buying anything. The team split eligible compute into three buckets: a steady floor that had run every hour for four quarters, a batch tier mid-migration, and pre-production environments nobody had scheduled. Coverage on the steady floor was 62 percent. Utilization on the existing commitment was 71 percent, with the rest sitting in the bucket the February migration had emptied.

The recommendation for next quarter was deliberately small. Cover the steady floor with a spend-based instrument so coverage follows the platform if it moves again. Leave the batch tier on demand until the migration closes. Put the pre-production estate on a schedule before anyone prices a commitment for it. The gross discount Contoso could report went down. The net bill went down too, which was the number the finance director had been asking about.
