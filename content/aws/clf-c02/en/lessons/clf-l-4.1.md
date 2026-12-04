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

## Scenario

A video analytics startup has four kinds of compute and a bill that grew faster than revenue. A web API runs every hour of the year at a steady load. A nightly batch job processes footage, can restart if interrupted, and finishes whenever it finishes. A licensed database needs a physical server because the license counts sockets. Twice a year the company runs a large customer demo and must be sure the capacity exists in one Availability Zone that day. The finance lead opens a ticket: "For each workload, what is the cheapest option that still works, and what do we commit to?"

## What you need to know

### Compute purchasing options

| Option | How it works | Commitment | Fits |
|---|---|---|---|
| **On-Demand Instances** | Pay by the second or hour for what runs | None | Short, unpredictable or new workloads, tests |
| **Savings Plans** | Commit to a dollar amount of compute use per hour, for one or three years, for a lower rate | 1 or 3 years | Steady usage that may change instance type or service |
| **Reserved Instances (RIs)** | Commit to a specific instance configuration in a Region or AZ for one or three years | 1 or 3 years | Steady usage of a known instance type; also offered for RDS and other services |
| **Spot Instances** | Use spare EC2 capacity at a large discount; AWS can reclaim it with a two-minute warning | None | Fault-tolerant, flexible jobs: batch, CI builds, rendering, analysis |
| **Dedicated Hosts** | A physical server fully dedicated to you, with socket and core visibility | On-Demand or reserved | Per-socket or per-core licenses, compliance |
| **Dedicated Instances** | Your instances on hardware not shared with other customers, without host-level control | On-Demand or reserved | Isolation requirements without license needs |
| **On-Demand Capacity Reservations** | Reserve capacity in a specific AZ for any duration, billed at On-Demand rates | None; cancel any time | Guaranteed capacity for events or recovery plans |

### Savings Plans in more detail

There are several Savings Plans types. Two matter most for this exam:

- **Compute Savings Plans** apply to EC2 usage regardless of instance family, size, AZ, Region or operating system, and also to AWS Fargate and AWS Lambda. They are the most flexible.
- **EC2 Instance Savings Plans** apply to one instance family in one Region, with a larger discount in exchange for less flexibility.

You commit to a spend per hour, such as 10 dollars of compute per hour. Use up to that amount gets the discounted rate; use above it is billed On-Demand.

### Upfront payment choices

Savings Plans and Reserved Instances offer **all upfront**, **partial upfront** and **no upfront** payment. More upfront gives a bigger discount. Three-year terms give bigger discounts than one-year terms.

### Sharing discounts in AWS Organizations

With consolidated billing in AWS Organizations, the discount from Reserved Instances and Savings Plans bought in one account can apply to matching usage in other accounts of the same organization. The management account can turn off sharing for specific accounts. This lets a central team buy commitments for the whole company.

### Data transfer pricing

| Traffic | Typical charge |
|---|---|
| **Inbound** from the internet to AWS | Generally no charge |
| **Outbound** from AWS to the internet | Charged per GB, lower per GB at higher volume |
| **Between Regions** | Charged per GB |
| **Between Availability Zones** in a Region | Charged for many services |
| **Within one AZ** using private IPs | Often free |

Outbound data transfer is one of the three main cost drivers, with compute and storage. Amazon CloudFront can lower the cost of serving content to users.

### Storage pricing

Storage is priced mainly per GB-month. Cheaper classes trade a lower storage price for retrieval fees, minimum storage durations or slower access. S3 Standard costs more per GB than S3 Glacier Deep Archive but has no retrieval fee. EBS volume types differ in price by performance, and provisioned IOPS add cost. Requests, such as S3 PUT and GET calls, are charged too.

## How it works in practice

The finance lead and the architect work through the workloads.

```text
Workload                 Pattern                       Choice
Web API                  24x7, steady, may move to     Compute Savings Plan, 1 year,
                         containers next year          no upfront, sized to the baseline
Nightly batch            Interruptible, flexible       Spot Instances, several instance
                         start and finish              types, job checkpoints progress
Licensed database        Per-socket license            Dedicated Host
Demo days                Must have capacity in one AZ  On-Demand Capacity Reservation for
                         two days a year               the demo window, then cancel
Anything above baseline  Peaks, tests                  On-Demand
```

### Sizing the Savings Plan

The architect opens the Savings Plans recommendations in the Billing and Cost Management console. Based on the last 30 days, it suggests an hourly commitment and shows the estimated saving. The team commits to slightly less than the steady baseline, so that every committed dollar is used, and lets peaks run On-Demand.

### Making Spot safe

The batch job saves progress after each video file. If AWS reclaims a Spot Instance, the two-minute notice lets the job finish the current file, and the next instance picks up from the last checkpoint. Using several instance types increases the chance that spare capacity is available.

### Comparing the bill

```text
Monthly compute, planning units
                     Before (all On-Demand)   After
Web API                      100                 72   (Savings Plan)
Nightly batch                 60                 18   (Spot)
Licensed database             40                 40   (Dedicated Host, needed)
Demo capacity                  0                  3   (reservation, 2 days)
Total                        200                133
```

## Common pitfalls

- **Running interruptible batch jobs On-Demand.** Spot is built for them at a large discount.
- **Putting a production database that cannot stop on Spot.** Spot capacity can be reclaimed with two minutes' notice.
- **Buying a commitment larger than steady use.** Unused commitment is still paid; size to the baseline.
- **Confusing Dedicated Hosts with Dedicated Instances.** Only Dedicated Hosts give socket and core visibility for licensing.
- **Thinking a Capacity Reservation is a discount.** It guarantees capacity at On-Demand rates; combine it with a Savings Plan for a discount.

## Exam focus

- Choose On-Demand, Savings Plans, Reserved Instances, Spot, Dedicated Hosts, Dedicated Instances or Capacity Reservations for a described workload.
- Know the one and three year terms and the upfront payment options.
- Explain how discounts are shared across accounts in AWS Organizations.
- Describe data transfer charges: inbound generally free, outbound and inter-Region charged.
- Understand that storage classes trade storage price against retrieval cost and speed.

## Summary

- On-Demand has no commitment; Savings Plans and Reserved Instances trade a 1 or 3 year commitment for lower rates.
- Compute Savings Plans are the most flexible and also cover Fargate and Lambda.
- Spot is the cheapest for interruptible work; AWS gives a two-minute warning before reclaiming it.
- Dedicated Hosts support per-socket licenses; Capacity Reservations guarantee capacity in an AZ.
- Inbound data is generally free, outbound and inter-Region transfer are charged, and storage price varies by class.
