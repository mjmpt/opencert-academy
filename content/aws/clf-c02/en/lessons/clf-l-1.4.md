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
| **Hardware maintenance & staff upkeep** | Yearly support contracts + engineer hours swapping disks | Eliminated; staff focus on higher-value product engineering |
| **OS/DB patching & backups** | 100% customer staff labor | Customer on EC2; largely offloaded on managed services (**RDS**, **Fargate**, **Lambda**) |
| **Outbound data transfer** | Included in flat ISP circuit | Metered per GB leaving AWS to the internet or across Regions |

## Licensing strategies: BYOL vs License Included and Dedicated Hosts

| Licensing option | How it works | When to choose |
|---|---|---|
| **Bring Your Own License (BYOL)** | Reuse eligible existing software licenses on AWS; **Amazon EC2 Dedicated Hosts** expose physical sockets and cores to satisfy per-socket or per-core licensing terms | Existing enterprise licenses with cloud mobility or Dedicated Host terms |
| **License Included** | Software license (such as Windows Server on EC2 or commercial RDS engines) is bundled directly into the AWS hourly price | Zero license counting, pay strictly while instances run, no true-up audits |

## Three operational levers that keep cloud bills lean

1. **Right-sizing**: measure real CPU and memory utilization instead of copying oversized on-premises server specs 1-to-1. Use **AWS Compute Optimizer** and **AWS Cost Explorer** recommendations to shrink underutilized instances cleanly.
2. **Scheduling & Automation**: automatically stop non-production dev/test instances overnight and on weekends (cutting runtime roughly in half), and use **AWS CloudFormation** to tear down temporary project environments completely until needed again.
3. **Managed & Serverless services**: even when **Amazon RDS**, **AWS Fargate**, or **AWS Lambda** show a slightly higher unit compute rate than raw EC2, eliminating OS patching, backup verification, and idle server hours lowers true total cost.

```text
Manufacturer 5-year TCO summary (planning units):
- On-premises total (hardware + storage + power/space + contracts + hardware staff): 1,200
- AWS right-sized total (steady compute + night-stopped dev + storage + egress + RDS): 850
- Key actions: 4-week utilization profiling, BYOL vs RDS license-included check, monthly Compute Optimizer review
```

:::predict Predict before checking: a company owns legacy database licenses strictly bound to **physical server sockets and cores**. Which Amazon EC2 purchasing option lets them legally apply **Bring Your Own License (BYOL)** on AWS?
**Amazon EC2 Dedicated Hosts.** Dedicated Hosts allocate a physical server exclusively to your account with full visibility into sockets and physical cores, supporting server-bound BYOL and strict compliance rules.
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
