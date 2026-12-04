---
id: saa-l-4.2
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-4.2]
lang: en
title: "Cost-optimized compute: purchasing options, Spot, Savings Plans and right-sizing"
summary: "How to lower EC2 and container compute costs by choosing between On-Demand, Savings Plans, Reserved Instances and Spot, right-sizing with Compute Optimizer, using Graviton and serverless, and scheduling non-production resources."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/savingsplans/latest/userguide/what-is-savings-plans.html
    title: "What are Savings Plans?"
    checked: 2026-11-24
    expect: ["savings plans"]
  - url: https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/using-spot-instances.html
    title: "Spot Instances (Amazon EC2)"
    checked: 2026-11-24
    expect: ["spot instances", "interrupt"]
  - url: https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/ec2-reserved-instances.html
    title: "Reserved Instances (Amazon EC2)"
    checked: 2026-11-24
    expect: ["reserved instances"]
  - url: https://docs.aws.amazon.com/compute-optimizer/latest/ug/what-is-compute-optimizer.html
    title: "What is AWS Compute Optimizer?"
    checked: 2026-11-24
    expect: ["compute optimizer"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

An online retailer runs 120 EC2 instances, all On-Demand. Production web servers run around the clock at about 15 percent CPU on large instance types. Nightly image processing runs on a fleet that sits idle 20 hours a day. Development and test environments run all weekend. The CFO asks the architecture team to cut compute spending by a third this quarter without hurting the customer site's performance.

## What you need to know

### Purchasing options

| Option | Commitment | Discount | Best for |
|---|---|---|---|
| On-Demand | None | None | Short-term, unpredictable or new workloads |
| Savings Plans (Compute) | 1 or 3 years of $/hour spend | Significant | Steady use across EC2, Fargate and Lambda, any family or Region |
| Savings Plans (EC2 Instance) | 1 or 3 years, one instance family in one Region | Higher | Stable use of a specific family |
| Reserved Instances (Standard, Convertible) | 1 or 3 years for specific attributes | Significant | Steady EC2 and some managed services such as RDS |
| Spot Instances | None | Up to large discounts | Fault-tolerant, flexible, interruptible work |
| Dedicated Hosts / Instances | Varies | None (premium) | Licensing or compliance needs |

**Savings Plans** apply automatically to matching usage up to the committed hourly amount. **Compute Savings Plans** are the most flexible: they apply across instance families, sizes, OS, Regions and to Fargate and Lambda. **Reserved Instances** are tied to instance attributes; **Convertible** RIs can be exchanged. **Capacity Reservations** guarantee capacity in an AZ but do not give a discount by themselves; combine them with Savings Plans or RIs.

### Spot Instances

Spot uses spare EC2 capacity at a steep discount. AWS can reclaim it with a **two-minute interruption notice**. Spot fits batch jobs, CI builds, rendering, big data and stateless containers. Design for interruption: checkpoint work, use **Auto Scaling groups with mixed instances** (On-Demand base plus Spot), spread across several instance types and AZs, and use the capacity-optimized allocation strategy to lower interruption rates.

### Right-sizing

**AWS Compute Optimizer** analyzes CloudWatch metrics and recommends better instance types and sizes for EC2, Auto Scaling groups, EBS, Lambda and ECS on Fargate. Right-size before buying commitments, otherwise you commit to waste. Install the CloudWatch agent for memory metrics to improve recommendations.

### Architecture choices that lower cost

- **Graviton** (Arm-based) instances often give better price-performance for compatible workloads.
- **Auto Scaling** matches capacity to demand instead of sizing for peak all day.
- **Serverless** services such as Lambda and Fargate charge for actual use; good for spiky or low-volume workloads.
- **Containers** pack more workloads per instance.
- **Scheduling**: stop development and test instances outside working hours with Instance Scheduler or EventBridge rules.

### Visibility

Use **Cost Explorer** to see usage by service, account and tag, **Savings Plans recommendations** for commitment size, **AWS Budgets** for alerts, and **cost allocation tags** so each team sees its own costs.

## How it works in practice

The retailer's plan:

```text
1. Visibility: activate cost allocation tags (team, env); Cost Explorer by tag
2. Right-size: Compute Optimizer -> web tier m5.2xlarge at 15% CPU -> m7g.large (Graviton)
   after load testing; Auto Scaling min 4, max 16, target tracking 50% CPU
3. Commit: after right-sizing, buy a 1-year Compute Savings Plan for the steady baseline
   (about 70% of the post-right-sizing On-Demand spend)
4. Spot: image-processing fleet as an Auto Scaling group with mixed instances policy,
   OnDemandBaseCapacity 0, Spot across 6 instance types, capacity-optimized; job checkpoints to S3
5. Schedule: dev/test instances stop at 19:00 and start at 07:00 on weekdays; off at weekends
6. Track: monthly review of savings in Cost Explorer; Budgets alert at 80% of target
```

A mixed instances policy fragment for the batch fleet:

```text
"MixedInstancesPolicy": {
  "InstancesDistribution": {
    "OnDemandBaseCapacity": 0,
    "OnDemandPercentageAboveBaseCapacity": 0,
    "SpotAllocationStrategy": "capacity-optimized"
  },
  "LaunchTemplate": {
    "Overrides": [ {"InstanceType":"c6i.xlarge"}, {"InstanceType":"c6a.xlarge"},
                   {"InstanceType":"c7g.xlarge"}, {"InstanceType":"m6i.xlarge"} ]
  }
}
```

### Rough savings math

If the web tier costs 40,000 USD per month On-Demand and right-sizing halves it to 20,000 USD, a Savings Plan covering 70 percent of that (14,000 USD) at a discount of, say, 30 percent saves about 4,200 USD more. Spot for the batch fleet and scheduling dev/test add further savings. The order matters: right-size first, then commit, then optimize the remainder.

### Watching commitments

Commitments only save money if they are used. Monitor **Savings Plans utilization** and **coverage** reports. Low utilization means you committed too much; low coverage means you could commit more. Review every quarter, and align new commitments with planned migrations so you do not commit to instance families you are about to leave.

### Containers and serverless costs

For containers, **ECS and EKS on EC2** let you use Savings Plans, Spot capacity providers and bin packing to fill instances; **Fargate** removes instance management and supports **Fargate Spot** for interruptible tasks, and Compute Savings Plans cover Fargate too. For Lambda, cost depends on requests, duration and memory size; more memory can finish faster and sometimes cost less, so tune it with real measurements. Lambda functions that run constantly at high volume may be cheaper as containers. Choose the model by usage pattern: steady high load favors instances with commitments, spiky or low load favors serverless.

### Governance that keeps savings

Savings fade when nobody owns them. Give each team a monthly cost report by tag, set AWS Budgets per account with alerts to the owners, and use AWS Organizations service control policies or tag policies to require cost allocation tags on new resources. A short monthly review of the top ten cost changes catches new waste early, such as a forgotten load test fleet or an oversized instance launched for a demo.

## Common pitfalls

- **Buying Reserved Instances or Savings Plans before right-sizing.**
- **Running stateful, interruption-sensitive workloads on Spot** without a fallback.
- **Using a single Spot instance type**, which increases interruptions.
- **Leaving non-production environments on 24/7.**
- **Ignoring Graviton** for compatible workloads.
- **No tagging**, so no team owns its costs.

## Exam focus

- Choose between On-Demand, Savings Plans, Reserved Instances, Spot and Dedicated options for a workload.
- Design Spot-based architectures that tolerate interruption.
- Right-size with Compute Optimizer and use Auto Scaling.
- Use serverless, containers, Graviton and scheduling to reduce compute cost.

## Summary

- Right-size first, then commit with Savings Plans or RIs for steady usage.
- Spot gives large discounts for interruptible, flexible workloads.
- Compute Savings Plans offer the most flexibility across services and Regions.
- Schedule non-production resources and use Auto Scaling for variable load.
- Track utilization and coverage of commitments.
