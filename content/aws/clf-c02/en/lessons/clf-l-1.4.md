---
id: clf-l-1.4
exam: clf-c02
exam_version: "exam guide revision 1.3 (2026-10-29), latest on the revisions page"
objective_ids: [clf-1.4]
lang: en
title: "Cloud economics: fixed vs variable cost, licensing and right-sizing"
summary: "What changes in the budget after a move to AWS, which costs disappear, how licensing choices affect the bill, and why right-sizing, automation and managed services save money."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/whitepapers/latest/how-aws-pricing-works/key-principles.html
    title: "Key principles (How AWS Pricing Works whitepaper)"
    checked: 2026-11-24
    expect: ["three fundamental drivers of cost with aws: compute, storage, and outbound data transfer"]
  - url: https://docs.aws.amazon.com/whitepapers/latest/aws-overview/six-advantages-of-cloud-computing.html
    title: "Six advantages of cloud computing (Overview of Amazon Web Services whitepaper)"
    checked: 2026-11-24
    expect: ["Trade fixed expense for variable expense"]
  - url: https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/instance-purchasing-options.html
    title: "Amazon EC2 billing and purchasing options (Amazon EC2 User Guide)"
    checked: 2026-11-24
    expect: ["Dedicated Hosts"]
  - url: https://docs.aws.amazon.com/pricing-calculator/latest/userguide/what-is-pricing-calculator.html
    title: "What is AWS Pricing Calculator? (AWS Pricing Calculator User Guide)"
    checked: 2026-12-24
    expect: ["cost estimates"]
  - url: https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/dedicated-hosts-overview.html
    title: "Amazon EC2 Dedicated Hosts and license eligibility (AWS documentation)"
    checked: 2026-12-24
    expect: ["per-socket, per-core, or per-VM", "subject to your license terms"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Five-Year TCO Challenge from the CFO
A manufacturer puts a five-year on-premises hardware budget beside an AWS Pricing Calculator estimate. The CFO suspects the cloud estimate omits hidden items and asks whether existing per-core database licenses can move to AWS. Giving an honest financial answer requires comparing **Total Cost of Ownership (TCO)**, understanding AWS's **three fundamental cost drivers**, choosing between **BYOL** and **License Included**, and applying **right-sizing** and **automation**.
:::

## The three fundamental drivers of AWS cost and TCO

Per the *How AWS Pricing Works* whitepaper, **three fundamental drivers of cost with AWS** shape almost every bill: **compute**, **storage**, and **outbound data transfer** (inbound data transfer from the internet is generally free).

When comparing on-premises IT (**fixed / CapEx**) against AWS (**variable / OpEx**), compare complete **Total Cost of Ownership (TCO)** rather than putting a raw server invoice next to a full cloud bill:

| Cost component | On-Premises (often hidden outside hardware quote) | On AWS |
|---|---|---|
| **Servers & storage arrays** | Up-front CapEx purchase + 4-year refresh cycles | Included in pay-as-you-go compute & storage rates |
| **Power, cooling, rack space, physical security** | Ongoing utility, colocation lease, badge/guard costs | Included in AWS infrastructure pricing |
| **Hardware maintenance & staff upkeep** | Support contracts and team time for physical equipment | AWS operates its physical infrastructure. The customer still owns workload operations and support. |
| **OS/DB patching & backups** | Depends on the in-house service and support contracts | The customer manages the guest OS on EC2. On managed services the boundary depends on the product. For an RDS database, still choose the backup retention and test restores. |
| **Outbound data transfer** | Depends on the carrier and connectivity agreement | Internet egress or cross-Region traffic can incur charges depending on the service, path and allowance. |

## Licensing strategies: BYOL vs License Included and Dedicated Hosts

| Licensing option | How it works | When to choose |
|---|---|---|
| **Bring Your Own License (BYOL)** | Reuse eligible existing software licenses on AWS; **Amazon EC2 Dedicated Hosts** expose physical sockets and cores to satisfy per-socket or per-core licensing terms | Existing enterprise licenses with cloud mobility or Dedicated Host terms |
| **License Included** | An eligible software license (such as Windows Server on certain EC2 AMIs) is bundled into the service charge. | Use the included license when it fits the workload. Check billing units and any separately licensed products. |

## Three operational levers that keep cloud bills lean

1. **Right-sizing**: measure real CPU and memory utilization instead of copying oversized on-premises server specs 1-to-1. Use **AWS Compute Optimizer** and **AWS Cost Explorer** recommendations to shrink underutilized instances cleanly.
2. **Scheduling & Automation**: automatically stop non-production dev/test instances overnight and on weekends (cutting runtime roughly in half), and use **AWS CloudFormation** to tear down temporary project environments completely until needed again.
3. **Managed and serverless services**: compare the AWS bill and the customer work each option requires. Amazon RDS can reduce database administration, while AWS Fargate and AWS Lambda remove the need to run guest hosts for their managed execution environments. The team still needs to verify recovery and account for retained resources.

```text
Manufacturer 5-year TCO summary (planning units):
- On-premises total (hardware + storage + power/space + contracts + hardware staff): 1,200
- AWS right-sized total (steady compute + night-stopped dev + storage + egress + RDS): 850
- Key actions: 4-week utilization profiling, BYOL vs RDS license-included check, monthly Compute Optimizer review
```

## Building a calculator estimate from explicit assumptions

The CFO should be able to reproduce the estimate rather than accept a single monthly total. The following practice rates are fictional planning inputs created for this lesson. They are not AWS list prices, quotes, or current regional rates. A real estimate should use the selected Region, operating system, instance family, storage configuration, transfer destinations, support plan, and any eligible discounts in AWS Pricing Calculator.

Assume a web tier has two baseline instances running 730 hours per month and adds six more instances for 90 hours during planned peaks. For this exercise, use an illustrative rate of 0.10 planning dollars per instance-hour. Compute is therefore (2 × 730 + 6 × 90) × 0.10 = 200 planning dollars. If the team mistakenly leaves all eight instances on for the full month, the same fictional rate yields 8 × 730 × 0.10 = 584 planning dollars. The difference is 384 planning dollars in this simplified compute line. It demonstrates why elasticity and scheduling can affect cost, but it leaves out instance families, operating systems, EBS, load balancing, requests, taxes, and discounts.

Now add 2,000 GB-month of storage at a fictional 0.02 planning dollars per GB-month, or 40 planning dollars. Add 500 GB of outbound transfer at a fictional 0.05 planning dollars per GB, or 25 planning dollars. The simple subtotal is 265 planning dollars. It is not a complete AWS bill. The team must add database hours and storage, snapshots, monitoring, support, and any other relevant usage. Inbound transfer is generally not billed, but the destination and service details should be checked in the calculator rather than assumed for every network path. Keep each assumption visible so finance can challenge quantities separately from rates.

For a five-year comparison, do not multiply one low-traffic month by 60 and call the result a TCO. Model growth, seasonal peaks, nonproduction schedules, data retention, and outbound transfer. Compare equivalent business capacity and availability. On-premises cost should include refresh timing, power, space, support, and staff hours. AWS cost should include services and operational work that remains with the customer. If the database license can be reused, confirm the vendor terms and AWS host requirements before subtracting license cost. A spreadsheet can track assumptions, but AWS Pricing Calculator can make a service-level estimate and expose configuration inputs for review.

## Matching compute purchase commitments to workload risk

Purchase choices change how eligible compute usage is priced; they do not make an application reliable by themselves. On-Demand is a reasonable starting point when usage is uncertain, short-lived, or still being measured. Once Cost Explorer shows a stable amount of eligible hourly usage and the organization can make a one-year or three-year commitment, a Savings Plan may fit. A Compute Savings Plan offers flexibility across eligible compute usage, while an EC2 Instance Savings Plan is tied to an instance family and Region. A Reserved Instance is a commitment associated with a consistent EC2 configuration and term. Compare the terms and forecast utilization before choosing; do not buy a commitment merely because a recommendation displays a possible discount.

Spot capacity is appropriate only when the work can tolerate interruption. A render batch or retryable data transformation can checkpoint progress, requeue unfinished tasks, and use multiple capacity options. The clinic's checkout database or a synchronous customer session should not depend on Spot capacity as its only runtime. The decision record should state how a worker resumes after interruption and how long a queue may wait. If the batch cannot meet its deadline after retries, it needs a different capacity plan.

For the manufacturer, keep the steady database and baseline web demand in the estimate, then compare On-Demand with commitment options using the measured hourly floor. Keep the seasonal six-instance increase separate so it is not treated as guaranteed year-round usage. If that extra capacity is interruptible only for a background job, model it separately as a Spot candidate with a fallback. Re-run the estimate when the instance family, Region, license model, or workload schedule changes. The useful result is not the smallest number on a page; it is a defensible estimate whose risk and assumptions match how the service must run.

:::predict Predict before checking: a company owns legacy database licenses strictly bound to **physical server sockets and cores**. Which Amazon EC2 purchasing option lets them legally apply **Bring Your Own License (BYOL)** on AWS?
**Amazon EC2 Dedicated Hosts.** A host gives your account exclusive use of a physical server and visibility into sockets and cores. That can satisfy a technical requirement for server-bound BYOL. Have the license owner confirm that the actual terms permit the planned use.
:::

:::warning Cloud economics pitfalls
- **Copying on-premises server sizes 1-to-1**: physical servers are sized for multi-year peaks; profile real load and right-size first.
- **Omitting outbound data transfer**: sending large CAD files or videos out to the internet is one of the three core AWS cost drivers.
- **Ignoring hardware staff time in TCO**: two engineers spending half their week on hardware upkeep equals a full salary hidden inside the on-premises baseline.
:::

:::exam-lens CLF-C02 Domain 1 (clf-1.4) checkpoints
- Memorize the **three fundamental drivers of AWS cost**: **compute**, **storage**, and **outbound data transfer** (inbound is generally free).
- Count full **TCO** (power, cooling, space, maintenance contracts, hardware staff hours) when comparing on-premises CapEx against AWS OpEx.
- Match **BYOL** with physical socket/core licensing rules directly to **Amazon EC2 Dedicated Hosts**, and contrast it with **License Included** pricing.
- Recognize **AWS Compute Optimizer**, **right-sizing**, night-stop scheduling, **CloudFormation** teardown, and managed services as core cost-efficiency levers.
:::
