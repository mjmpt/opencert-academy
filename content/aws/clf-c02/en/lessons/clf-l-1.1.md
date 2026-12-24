---
id: clf-l-1.1
exam: clf-c02
exam_version: "exam guide revision 1.3 (2026-10-29), latest on the revisions page"
objective_ids: [clf-1.1]
lang: en
title: "Why companies move to AWS: the six advantages of cloud computing"
summary: "Variable cost, economies of scale, no capacity guessing, speed, no datacenter upkeep and global reach, plus high availability, elasticity and agility, each tied to a real decision."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/whitepapers/latest/aws-overview/six-advantages-of-cloud-computing.html
    title: "Six advantages of cloud computing (Overview of Amazon Web Services whitepaper)"
    checked: 2026-11-24
    expect: ["Trade fixed expense for variable expense", "economies of scale", "Stop guessing capacity", "Go global in minutes"]
  - url: https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/ec2-instance-lifecycle.html
    title: "Amazon EC2 instance state changes (Amazon EC2 User Guide)"
    checked: 2026-12-24
    expect: ["Billing by instance state", "Charges are incurred for the storage of any Amazon EBS volumes"]
  - url: https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/using-regions-availability-zones.html
    title: "Regions and Zones (Amazon EC2 User Guide)"
    checked: 2026-11-24
    expect: ["Availability Zones"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Hardware Refresh Decision Brief
A regional retailer runs its web shop on six aging servers in a rented colocation rack. Every November holiday sale, checkout times out under peak traffic; every February, those exact same servers sit at 10% CPU. Before signing a four-year hardware refresh quote, the finance director wants a plain breakdown of AWS's **six advantages of cloud computing** and concrete metrics to prove whether moving to AWS delivers real business value.
:::

## Mapping AWS's six advantages of cloud computing to real decisions

CLF-C02 regularly tests your ability to match a short business scenario to the exact AWS advantage described in the *Overview of Amazon Web Services* whitepaper:

| AWS Cloud Advantage | Plain operational meaning | Retailer decision impact |
|---|---|---|
| **1. Trade fixed expense for variable expense** | Replace up-front server purchases (**CapEx**) with pay-as-you-go metered billing (**OpEx**) | Replace the hardware quote with an estimate for every retained or metered resource across November and February |
| **2. Benefit from massive economies of scale** | AWS can spread purchasing and operating costs across many customers | Compare the quoted AWS rates and support needs with the retailer’s own costs |
| **3. Stop guessing capacity** | Adjust compute as demand changes instead of buying for a single peak | Test whether adding capacity improves November checkout and whether reducing it avoids idle compute charges in February |
| **4. Increase speed and agility** | Provision test and production environments in minutes instead of waiting weeks for purchase orders | Spin up a staging shop the same afternoon and delete failed experiments cheaply |
| **5. Stop spending money running and maintaining data centers** | Offload racking, cabling, power, cooling, and failed disk swaps to AWS | Engineers spend time improving checkout conversion instead of hardware upkeep |
| **6. Go global in minutes** | Deploy workloads into AWS Regions worldwide in clicks without leasing overseas colocation facilities | Expand to international shoppers with low latency while keeping data in chosen Regions |

Notice a subtle distinction tested on the exam: **massive economies of scale** explains how AWS can offer lower unit prices, whereas **right-sizing** (turning off idle servers or shrinking oversized instances) is your own cost-optimization habit.

## Distinguishing High Availability, Elasticity, Scalability, and Agility

These four cloud benefits sound close in prose yet answer completely different architectural questions:

| Benefit | Core question | How AWS architectures deliver it |
|---|---|---|
| **High availability** | Does the shop stay online when a server or datacenter fails? | Multiple instances spread across **two or more Availability Zones** behind a load balancer + Multi-AZ database standby |
| **Scalability** | Can the architecture grow to handle larger workloads? | Scaling resources up or out (even manually) as the business expands |
| **Elasticity** | Does capacity grow AND shrink **automatically** with live demand? | **Amazon EC2 Auto Scaling** adding instances for November peaks and removing them in January |
| **Agility** | How quickly can teams test, launch, or discard new ideas? | On-demand self-service, managed services, and repeatable Infrastructure as Code |

Every elastic system is scalable, but a system resized by hand once a year is scalable without being elastic. Likewise, running a single EC2 instance in one Availability Zone is **not** highly available just because it runs in AWS.

## Proving elasticity without confusing it with global reach

The retailer can make the November claim testable. Suppose a normal weekday serves 1,200 checkout requests per minute and two web instances keep the 95th-percentile response time below 450 milliseconds. A holiday campaign forecast raises demand to 4,800 requests per minute for a three-hour window. The engineering team can use a load test and a controlled scale-out exercise to check whether the service adds capacity before the response-time objective is missed, then removes it after traffic falls. The fourfold request increase is a scenario input, not a promise that four times as many instances will always be enough. CPU, memory, database connections, and cache hit rate can become bottlenecks before the web tier does.

Record the initial and final instance count, the time from the demand signal to healthy capacity, the number of failed checkout attempts, and the 95th-percentile latency. For example, a test may accept a scale-out from two to six healthy instances within eight minutes while keeping failed checkouts below 0.2%. Those are retailer-defined service objectives, not AWS defaults. If CPU rises but the database connection pool is already saturated, adding web instances can worsen the incident. The team should verify each tier and use a rollback trigger, such as pausing the load test if payment errors cross the agreed limit.

The same evidence keeps the six advantages distinct. Variable expense means the bill follows the resources actually provisioned, while economies of scale describes AWS's provider-level purchasing and operating scale. Stopping capacity guesses means the team can provision measured capacity in response to evidence. Speed and agility is visible when a developer can create a disposable test stack and remove it after the experiment. No datacenter upkeep moves hardware maintenance work away from the retailer, but it does not remove responsibility for application operations. Global reach means the team can choose another Region for a business requirement; it does not mean the service or its data automatically appears there.

Portability also needs a business-specific test. The retailer should inventory dependencies before treating a move as reversible: database extensions, operating-system packages, payment-provider allowlists, DNS TTLs, and backups can all affect a return plan. A container image or Infrastructure as Code can make deployment more repeatable, but it does not guarantee that data formats or managed-service features work unchanged elsewhere. A small nonproduction workload is a better portability trial than a checkout cutover. Compare the deployment steps, recovery time, and data-export result with the current runbook, then record which dependencies prevent a quick move.

## Turning advantages into measurable first-year metrics

```text
Retailer AWS proposal (single Region, 2 Availability Zones):
- Baseline web tier:  2 EC2 instances (1 per AZ) behind Elastic Load Balancing
- November peak:      Auto Scaling out up to 8 instances -> scales back to 2 in January
- Database:           Managed RDS Multi-AZ with automatic standby failover
- Measurable KPIs:    Monthly cost per order | Checkout downtime minutes | Time to build staging | Hardware hours = 0
```

Verify available failure domains inside a chosen Region with a quick CLI query:

```bash
aws ec2 describe-availability-zones --region eu-west-1 --query "AvailabilityZones[].ZoneName"
```

:::predict Predict before checking: a startup claims that because it moved its single web server to AWS, its application is automatically highly available and its data is automatically replicated globally. Which two misconceptions are present?
**1. High availability requires designing across multiple Availability Zones** (a single EC2 instance in one AZ is still a single point of failure). **2. "Go global in minutes" is an optional capability, not automatic replication**; your data stays strictly inside the AWS Region you choose unless you configure cross-Region replication.
:::

:::warning Common Cloud Concepts exam traps
- **Mixing up economies of scale with right-sizing**: AWS can reduce unit costs through scale. You can reduce waste by checking usage and removing idle capacity with approval.
- **Confusing elasticity with high availability**: elasticity matches changing demand automatically; high availability survives hardware or AZ failure.
- **Assuming cloud is automatically cheaper**: leaving peak-sized instances running 24x7 all year can cost more than on-premises hardware.
:::

:::exam-lens CLF-C02 Domain 1 (clf-1.1) checkpoints
- Match business clues directly to all **six AWS advantages**: variable expense (CapEx -> OpEx), massive economies of scale, stop guessing capacity, speed and agility, stop running datacenters, and go global in minutes.
- Separate **High Availability** (survives failure across AZs), **Elasticity** (automatic scale out/in with demand), **Scalability** (ability to grow), and **Agility** (fast, low-cost experimentation).
- Remember customer data never leaves your chosen **AWS Region** automatically.
:::
