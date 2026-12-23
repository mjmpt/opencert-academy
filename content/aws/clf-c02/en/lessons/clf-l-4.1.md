---
id: clf-l-4.1
exam: clf-c02
exam_version: "exam guide revision 1.3 (2026-10-29), latest on the revisions page"
objective_ids: [clf-4.1]
lang: en
title: "AWS pricing models: On-Demand, Savings Plans, Reserved, Spot and dedicated options"
summary: "Which compute purchasing option fits which workload, how upfront payment and sharing in AWS Organizations work, how data transfer is charged, and how storage tiers change the price."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/instance-purchasing-options.html
    title: "Amazon EC2 billing and purchasing options (AWS documentation)"
    checked: 2026-11-24
    expect: ["On-Demand Instances", "Spot Instances", "Dedicated Hosts", "Reserved Instances", "Savings Plans"]
  - url: https://docs.aws.amazon.com/savingsplans/latest/userguide/what-is-savings-plans.html
    title: "What are Savings Plans? (AWS documentation)"
    checked: 2026-11-24
    expect: ["one or three year period", "Compute Savings Plans"]
  - url: https://docs.aws.amazon.com/whitepapers/latest/how-aws-pricing-works/key-principles.html
    title: "Key principles (How AWS Pricing Works whitepaper)"
    checked: 2026-11-24
    expect: ["no charge for inbound data transfer"]
  - url: https://docs.aws.amazon.com/aws-certification/latest/cloud-practitioner-02/cloud-practitioner-02-domain4.html
    title: "CLF-C02 exam guide, Domain 4: Billing, Pricing, and Support"
    checked: 2026-11-24
    expect: ["capacity reservations"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Video Analytics Compute Cost Audit
A video analytics startup runs four distinct compute workloads all billed at full On-Demand rates: a 24x7 web API that may migrate to Fargate next year, a checkpointed nightly video batch job that tolerates interruptions, a per-socket licensed database, and two annual customer demo days requiring guaranteed capacity in one specific AZ. Pairing each workload with the right **AWS purchasing option** cuts monthly compute spend by roughly a third without sacrificing reliability.
:::

## Comparing all seven EC2 compute purchasing options

| Purchasing option | Commitment | Discount / purpose | Startup workload match |
|---|---|---|---|
| **On-Demand Instances** | None (pay per second/hour) | Standard flexible rate | Traffic spikes above baseline, new experiments, short-term tests |
| **Compute Savings Plans** | **1 or 3 years** (`$/hour` compute spend) | High discount + **highest flexibility**: applies across EC2 families, sizes, OS, Regions, **AWS Fargate**, and **AWS Lambda** | Steady 24x7 web API that may move to containers later |
| **EC2 Instance Savings Plans** | **1 or 3 years** (`$/hour` spend) | Deeper discount limited to **one EC2 instance family in one Region** | Predictable long-running EC2 family staying in one Region |
| **Reserved Instances (RIs)** | **1 or 3 years** | Discount for a fixed instance configuration (also available for **RDS, ElastiCache, Redshift**) | Steady known DB or EC2 workloads |
| **Spot Instances** | None | **Deepest discount** on spare capacity; AWS can reclaim with a **2-minute interruption notice** | Checkpointed nightly video batch, CI builds, stateless rendering |
| **Dedicated Hosts** | On-Demand or Reserved | Physical server dedicated solely to you with **socket & physical core visibility** | Per-socket / per-core **BYOL** database licensing & strict regulatory isolation |
| **Dedicated Instances** | On-Demand or Reserved | Isolated non-shared hardware **without** host/socket control | Hardware isolation without per-socket licensing requirements |
| **On-Demand Capacity Reservations** | None (cancel anytime) | **Guarantees AZ capacity** at On-Demand rates (not a discount by itself; pairs with Savings Plans) | Guaranteed capacity during the two annual customer demo days |

For **Savings Plans** and **Reserved Instances**, choose between **All Upfront** (largest discount), **Partial Upfront**, and **No Upfront**, over **1-year** or **3-year** terms. Inside **AWS Organizations** with consolidated billing, unused RI and Savings Plan discounts automatically share across member accounts (unless disabled by the management account).

## Data transfer and storage pricing rules

| Traffic / resource pattern | Pricing rule to know for CLF-C02 |
|---|---|
| **Inbound data from internet -> AWS** | **Generally no charge** |
| **Outbound data AWS -> internet** | Charged per GB (tiered lower at higher volume; **CloudFront** often lowers delivery cost) |
| **Cross-Region & Cross-AZ data transfer** | Charged per GB across Regions and across AZs for many services |
| **Same-AZ private IP traffic** | Often free |
| **Storage pricing trade-off** | Cheaper storage classes (like Glacier Deep Archive) trade lower per-GB storage price for retrieval fees, minimum durations, and slower restores; requests (PUT/GET) and EBS provisioned IOPS also bill |

```text
Video analytics startup optimized compute portfolio:
- Steady 24x7 Web API        -> 1-year Compute Savings Plan (sized just under baseline; covers future Fargate move)
- Checkpointed Nightly Batch -> Spot Instances across multiple instance types (handles 2-min notice cleanly)
- Per-Socket Licensed DB     -> Dedicated Host (physical socket/core visibility)
- 2-Day Annual Demo Event    -> On-Demand Capacity Reservation in target AZ, canceled right after event
- Peaks above baseline       -> On-Demand Instances
```

:::predict Predict before checking: a finance lead buys an **On-Demand Capacity Reservation** for 20 EC2 instances in `eu-west-1a` expecting a 40% billing discount, and also asks whether **Dedicated Instances** allow bringing per-socket SQL licenses. Correct both misunderstandings.
**1. On-Demand Capacity Reservations guarantee capacity in an AZ at standard On-Demand rates; they do NOT provide a discount** (combine them with a Savings Plan for a discount). **2. Per-socket/per-core BYOL licensing requires Dedicated Hosts** (which expose physical sockets and cores), not Dedicated Instances.
:::

:::warning Common AWS pricing model traps
- **Putting an uninterruptible production database on Spot Instances**: AWS can reclaim Spot capacity with a **2-minute warning**.
- **Over-committing Savings Plans above baseline**: unused hourly commitment is still billed; size commitments to steady 24x7 baseline and let spikes run On-Demand.
- **Forgetting Compute Savings Plans cover Fargate and Lambda**: they are the most flexible commitment option when modernizing from EC2 to containers or serverless.
:::

:::exam-lens CLF-C02 Domain 4 (clf-4.1) checkpoints
- Match all options cold: **On-Demand** (no commitment), **Compute Savings Plans** (1/3 yr, covers EC2 + Fargate + Lambda), **EC2 Instance Savings Plans** (1/3 yr, 1 family/Region), **Reserved Instances** (1/3 yr, EC2/RDS/etc.), **Spot** (cheapest, 2-min notice, interruptible), **Dedicated Hosts** (socket/core visibility for BYOL), **Dedicated Instances** (isolated hardware only), **Capacity Reservations** (guaranteed AZ capacity, no discount).
- Recall upfront options (**All Upfront > Partial Upfront > No Upfront**), cross-account sharing in **AWS Organizations**, and **inbound data transfer = generally free** vs **outbound / inter-Region = charged**.
:::
