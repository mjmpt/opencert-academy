---
id: sap-l-3.1
exam: sap-c03
exam_version: "exam guide for SAP-C03 (no version number or date shown on the guide pages read)"
objective_ids: [sap-3.1]
lang: en
title: "Designing around AWS pricing models for compute: On-Demand, Reserved, Savings Plans and Spot"
summary: "On-Demand buys flexibility, commitments buy discounted baselines. Spot is only safe where interruption is designed for. Savings Plans commit dollars of compute, Reserved Instances commit shapes. Rightsizing must precede commitment or discounts lock in waste. Coverage and waste are recurring governance metrics."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/savingsplans/latest/userguide/what-is-savings-plans.html
    title: "What are Savings Plans (AWS)"
    checked: 2026-12-10
    expect: ["savings plans"]
  - url: https://aws.amazon.com/ec2/pricing/on-demand/
    title: "Amazon EC2 On-Demand pricing (AWS)"
    checked: 2026-12-10
    expect: ["on-demand", "pricing"]
  - url: https://aws.amazon.com/pricing/
    title: "AWS pricing (AWS)"
    checked: 2026-12-10
    expect: ["pricing"]
  - url: https://docs.aws.amazon.com/autoscaling/ec2/userguide/as-what-ec2-auto-scaling.html
    title: "Amazon EC2 Auto Scaling (AWS)"
    checked: 2026-12-10
    expect: ["auto scaling"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
A platform runs 120 EC2 instances at steady baseline plus nightly batch that bursts to 300. Every instance is On-Demand, finance asks why the steady baseline pays full price for years of predictable use, and an attempt to save money by moving everything to Spot caused batch failures during capacity interruptions. You need a compute purchasing design that matches commitment to predictability and capacity risk to workload tolerance.
:::

## What you need to know

### Pricing models as risk allocation

On-Demand pricing charges per second or hour with no commitment, which suits unpredictable spikes, short lived experiments and workloads whose shape is still being learned. Reserved Instances commit to a specific instance configuration in a Region for one or three years in exchange for a discount, with regional flexibility options and convertible variants that exchange family or size. Savings Plans commit to a dollar amount per hour of eligible compute usage for one or three years instead of a specific instance shape, automatically applying discounts across families, sizes and Regions within the service scope. Spot Instances use spare capacity at deep discounts with interruption notices when capacity is reclaimed, which suits fault tolerant, stateless and batch work that can checkpoint or restart.

The architectural question is predictability. Baseline load that runs every hour of the year is the commitment candidate, because unused commitment wastes money exactly as idle instances do. Variable load belongs on On-Demand or Spot depending on interruption tolerance. New or rapidly changing workloads should prove their shape on On-Demand before committing, because a three year commitment to the wrong family locks in waste. Savings Plans reduce shape risk compared with classic Reserved Instances because compute can move between families and sizes under the commitment, while still requiring a utilisation forecast. The exam tests this matching of workload shape to pricing model, not the discount percentage.

Commitment coverage arithmetic deserves a concrete habit because percentages mislead when read without the underlying hours. Coverage answers what share of eligible usage a commitment discounted, while waste answers what share of the commitment went unused, and both numbers are needed before praise or alarm. A plan at one hundred percent coverage with twenty percent waste bought too much commitment for the real baseline, while ninety percent coverage with zero waste may be the correct economic point where remaining usage stays flexible for growth. Instance family movement after purchase complicates the reading further, since Savings Plans follow eligible compute across shapes while rigid Reserved shapes strand discounts when teams resize. Quarterly reviews therefore recompute coverage and waste per account and forecast the coming quarters shape from roadmap items such as container migrations, new product launches and decommissions. Purchase authority centralisation matters here because one enthusiastic three year purchase in a single account can strand more money than a diligent rightsizing programme saves in a year. The governance artefact is a living forecast tied to tags, so product decisions see effective prices rather than catalogue rates.

### Rightsizing before committing

A commitment applied to oversized instances discounts waste instead of removing it. Rightsizing uses CloudWatch utilisation and AWS Trusted Advisor or Compute Optimizer style recommendations to choose instance families that match CPU, memory and network behaviour, including Graviton based instances where ARM Linux compatibility allows lower cost per performance. Storage and network attached costs follow instance choices, so a smaller instance with correctly sized EBS volumes removes waste across line items. Bidirectional forecasting matters: growth plans increase the safe commitment, while a planned migration to containers or serverless decreases future EC2 use and argues for flexible Savings Plans over rigid Reserved shapes.

Purchase options interact with architecture patterns. Auto Scaling groups can mix On-Demand baseline capacity with Spot capacity for burst, diversified across instance types and zones so one Spot pool reclaim does not empty the group. Batch systems design checkpointing and idempotent retries so Spot interruptions waste minutes rather than jobs. Stateless web tiers can even run largely on Spot when combined with On-Demand minimums and fast replacement. The wrong pattern in the scenario is single model thinking: everything Spot breaks predictable services, everything On-Demand overpays for the baseline. Professional designs split the fleet by tolerance and forecast each slice separately.

### Forecasting and commitment governance

Commitment decisions need a forecast grounded in usage data. Cost and Usage Reports with instance identifiers show actual hours by family, size, Region and tag, which supports a utilisation and coverage calculation: what percentage of steady usage a proposed commitment would cover, and what waste appears if demand falls. Rebalancing reviews quarterly adjust commitments as the estate evolves. Owned discounts applied automatically at bill level must be visible in cost allocation so teams see effective prices, otherwise chargeback numbers mislead product decisions.

Guardrails prevent commitment sprawl. Purchase authority rests with the central platform team under SCPs or IAM policy that workload accounts cannot buy three year commitments casually. Alerts fire when coverage drops, when waste from unused commitment grows, or when a team launches large On-Demand fleets outside the model. Architecture records state the assumed baseline, the interruption tolerance per workload, and the review date. The exam expects candidates to recommend On-Demand for learning and spiky shapes, commitments for proven baselines, and Spot only where interruption handling is designed, with rightsizing performed before any commitment purchase.

## How it works in practice

Split the fleet: commit the proven baseline with Savings Plans, keep burst on On-Demand, and move checkpointable batch to diversified Spot. The command block creates an Auto Scaling group shape that mixes purchase options through capacity provider style settings.

```bash
aws autoscaling create-auto-scaling-group --auto-scaling-group-name orders-web --min-size 20 --max-size 120 --desired-capacity 40 --vpc-zone-identifier subnet-111aaa,subnet-222bbb --region us-east-1
```

Step 1: export ninety days of instance usage from cost reports by family, size and tag. Identify the steady baseline that ran continuously, the predictable batch pattern, and true spikes that lasted hours.

Step 2: rightsize the baseline first, including a Graviton pilot for compatible Linux workloads, and confirm performance in staging. Size the Savings Plan commitment to the proven baseline with a coverage target that tolerates forecast error.

Step 3: keep the stateless web tier on a mix of committed baseline capacity and On-Demand burst, scaling by target tracking. Reset the failed all Spot experiment: batch moves to Spot only with checkpointing, diversified instance pools and retry logic, with On-Demand fallback for deadline critical jobs.

Step 4: centralise purchasing authority, alarm on coverage and waste, and review the commitment quarterly against migrations to containers or serverless that change the EC2 shape.

### Comparison

| Workload shape | Pricing model | Design requirement |
| --- | --- | --- |
| Unknown or spiky, short lived | On-Demand | No commitment until shape is proven |
| Steady baseline for a year or more | Savings Plans or Reserved Instances | Rightsized forecast with coverage target |
| Interruptible stateless or batch work | Spot Instances | Checkpointing, retries and diversified pools |
| Mixed web tier | Committed baseline plus On-Demand burst | Auto Scaling across zones in a stateless tier |
| Rapidly changing instance shapes | Savings Plans over rigid Reserved shapes | Flexibility across family, size and Region |

:::predict A rightsizing review shows a compute fleet has run near the same baseline for six months, but the proposed commitment covers its peak and recent instance sizes are scheduled to change. What should the purchaser commit to now?
Commit only to the measured, stable baseline after rightsizing and compatibility review. Keep the uncertain peak on flexible On-Demand capacity, then reassess coverage after the instance change rather than locking in the current peak.
:::

```oca-lab
{
  "id": "sap-l-3.1-branch",
  "type": "branch",
  "title": "Choose the commitment scope",
  "prompt": "Read the evidence at each decision point and choose the action that matches it.",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "Cost data shows a stable baseline, a seasonal peak, and an upcoming instance family change. Which purchase decision should the FinOps owner approve for this review?",
      "choices": [
        {
          "label": "Commit to the rightsized stable baseline and cover uncertain peak demand flexibly until the family change is measured.",
          "verdict": "best",
          "outcome": "The purchase covers the measured steady demand without paying commitment rates for a seasonal peak.",
          "explain": "Keep the uncertain peak flexible, then revisit the commitment after the instance family change is measured.",
          "next": "second"
        },
        {
          "label": "Commit to the current peak using rigid instance reservations before validating the planned family change.",
          "verdict": "avoid",
          "outcome": "The reservation would lock in peak capacity while both demand and instance-family fit remain uncertain.",
          "explain": "A rigid shape can leave unused commitment after rightsizing or migration; verify the baseline and compatibility first."
        }
      ]
    },
    "second": {
      "prompt": "Rightsizing has reduced the stable baseline, and usage remains steady below the original forecast. What should the owner check before renewing coverage?",
      "choices": [
        {
          "label": "Recalculate coverage from current usage and compatibility, then commit only to the verified baseline.",
          "verdict": "best",
          "outcome": "The revised purchase reflects the smaller steady baseline and current family compatibility.",
          "explain": "Use current usage and compatibility evidence before renewing a commitment; keep uncertain demand flexible."
        },
        {
          "label": "Renew the original forecasted commitment without checking current usage or instance-family fit.",
          "verdict": "avoid",
          "outcome": "This would renew capacity that rightsizing has already shown may not be needed.",
          "explain": "The original forecast predates the measured reduction and planned family change, so it is not a sound renewal basis."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- Committing three years to oversized instances and discounting waste at scale.
- Running predictable stateful services on Spot with no interruption handling.
- Buying rigid Reserved shapes for a fleet about to migrate to containers.
- Mixing purchase models without reading utilisation by family and tag from cost data.
- Letting every account buy commitments with no central coverage or waste review.
:::

:::exam-lens Exam focus
- Match pricing models to predictability and interruption tolerance.
- Rightsize before committing, including Graviton options where compatible.
- Use Savings Plans for flexible baseline commitment and Spot for designed fault tolerance.
- Forecast coverage from cost and usage data and review quarterly.
- Centralise purchase authority and alarm on coverage and waste.
:::

## Summary

- On-Demand buys flexibility, commitments buy discounted baselines.
- Spot is only safe where interruption is designed for.
- Savings Plans commit dollars of compute, Reserved Instances commit shapes.
- Rightsizing must precede commitment or discounts lock in waste.
- Coverage and waste are recurring governance metrics.
