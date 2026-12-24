---
id: clf-l-4.1
exam: clf-c02
exam_version: "exam guide revision 1.3 (2026-10-29), latest on the revisions page"
objective_ids: [clf-4.1]
lang: en
title: "AWS compute pricing: commitments, interruption, capacity, and licensing"
summary: "Choose a purchasing model from workload stability, interruption tolerance, capacity needs, and licensing requirements, then validate the commitment against actual use."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/instance-purchasing-options.html
    title: "Amazon EC2 billing and purchasing options (AWS documentation)"
    checked: 2026-12-24
    expect: ["On-Demand Instances", "Spot Instances", "Dedicated Hosts", "Reserved Instances", "Savings Plans", "Capacity Reservations"]
  - url: https://docs.aws.amazon.com/savingsplans/latest/userguide/what-is-savings-plans.html
    title: "What are Savings Plans? (AWS documentation)"
    checked: 2026-12-24
    expect: ["one or three year period", "All upfront", "Partial upfront", "No upfront"]
  - url: https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/concepts-reserved-instances-application.html
    title: "How billing works with Reserved Instances (AWS documentation)"
    checked: 2026-12-24
    expect: ["pay for the entire term", "upfront, partially upfront, or monthly"]
  - url: https://docs.aws.amazon.com/aws-certification/latest/cloud-practitioner-02/cloud-practitioner-02-domain4.html
    title: "CLF-C02 exam guide, Domain 4: Billing, Pricing, and Support"
    checked: 2026-12-24
    expect: ["capacity reservations", "pricing models"]
  - url: https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/spot-instance-termination-notices.html
    title: "EC2 Spot Instance interruption notices (AWS documentation)"
    checked: 2026-12-24
    expect: ["two-minute warning", "hibernation"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Video analytics compute renewal
A small video analytics company has four compute costs to review before renewing its annual cloud budget. Its customer API runs all day, the nightly encoding queue can pause and resume from checkpoints, a database license is tied to physical sockets, and a customer demo is scheduled for a specific Availability Zone. Finance wants a lower bill, but the platform lead must show that the API stays available and the batch job can tolerate interruptions. The decision starts with workload evidence, not the largest advertised discount.
:::

## Match purchasing options to workload evidence

| Option | Commitment and billing idea | Good fit | Evidence to collect before choosing |
|---|---|---|---|
| **On-Demand Instances** | No long-term commitment. Pay for the compute used under the service's billing rules. | New workloads, short tests, and variable peaks. | A short baseline is unknown or changes too much to support a commitment. |
| **Compute Savings Plans** | Commit to a consistent hourly spend for one or three years. | A stable compute baseline that may move between EC2, AWS Fargate, and AWS Lambda. | Cost Explorer recommendations and a conservative hourly baseline across the likely services. |
| **EC2 Instance Savings Plans** | Commit to an hourly amount for one EC2 instance family in one Region for one or three years. | A predictable EC2 family and Region with some flexibility in size, operating system, or tenancy. | Stable family and Region, with measured usage above the proposed hourly commitment. |
| **Reserved Instances** | Commit to a matching configuration for one or three years for a billing discount. | A known EC2 configuration, or supported database and cache services where reservations are offered. | Matching attributes, term, payment choice, and expected use for the full term. |
| **Spot Instances** | Use spare EC2 capacity at a variable discount. AWS can interrupt the instance. | Checkpointed batch work, build jobs, or other interruption-tolerant tasks. | The job can checkpoint, restart safely, and use more than one suitable capacity option. |
| **Dedicated Hosts** | Pay for a physical host dedicated to the account, with host and socket visibility. | Server-bound per-socket, per-core, or per-VM licensing and isolation requirements. | License terms, host utilization plan, and approval for the larger placement unit. |
| **Dedicated Instances** | Run instances on single-tenant hardware. | A workload that needs dedicated hardware tenancy but does not need host-level control. | A policy or isolation requirement that specifically accepts dedicated instances. |
| **On-Demand Capacity Reservations** | Reserve EC2 capacity in a named Availability Zone at On-Demand rates. | A known event that must launch matching instances in a specific AZ. | Instance attributes, AZ, time window, and a cancellation plan after the event. |

A discount and a capacity guarantee solve different problems. A Savings Plan or Reserved Instance can lower the bill for eligible matching usage. An On-Demand Capacity Reservation is billed at On-Demand rates and reserves capacity in an Availability Zone. It does not create a discount by itself. A workload can use an eligible Savings Plan benefit while matching a capacity reservation, but that is two separate decisions: one affects the billing rate and the other protects capacity.

## Estimate a commitment without hiding residual costs

The API's last 90 days show a weekday minimum near $7 per hour and a sustained business-hours peak near $13. During the holiday release, spending briefly reaches $19. A proposed $12-per-hour Compute Savings Plan could cover a steady share of eligible usage, including a future move to Fargate or Lambda. It does not mean every dollar of the $12 commitment will be consumed every hour. If eligible usage drops below the commitment, the unused portion does not become a credit for a later hour. If usage rises above it, additional eligible use is billed at the applicable rate.

A useful review uses at least a full operating cycle. Mark weekly and seasonal peaks, identify temporary test resources, and separate compute from storage, networking, licenses, and support charges. Compare the hourly commitment to an ordinary low-demand week as well as a busy period. If migration to a new service is likely, a Compute Savings Plan generally has broader EC2, Fargate, and Lambda coverage than an EC2 Instance Savings Plan. If the fleet is expected to remain in a chosen EC2 family and Region, the narrower EC2 Instance plan can be considered. In both cases, a plan is a financial commitment, not an instruction that launches or keeps resources running.

For Reserved Instances, confirm that the actual running workload matches the reservation attributes and that the organization expects to use the discount for the full term. AWS bills the term even if the matched instance is stopped or missing. A Reservation is not a switch that automatically shuts down an instance after the term. When it expires, the instance continues to run at its applicable rate unless an operator changes or stops it. A renewal ticket should therefore record term end, owner, replacement decision, and the Cost Explorer evidence used.

Savings Plans offer **All Upfront**, **Partial Upfront**, and **No Upfront** payment options. These describe when the commitment is paid, not whether the hourly commitment is optional. Reserved Instance payment choices depend on the offering and can include upfront or monthly billing. Compare total term obligation and cash timing rather than assuming “No Upfront” means “no commitment.” The effective discount depends on eligible usage, selected type, and payment option. Do not copy a public maximum-discount figure into a business case without checking the current price for the exact workload.

## Treat Spot as an interruption policy

The encoding queue stores a checkpoint after each short segment and keeps its input manifest outside the worker. Before enabling Spot, the owner tests that a worker can stop mid-segment, restart without corrupting completed output, and avoid processing the same customer item twice. A job that cannot tolerate interruption should not be assigned to Spot just because the price is attractive. For a mixed fleet, the team can use capacity-optimized or diversified placement choices through an appropriate orchestration service, but the Cloud Practitioner decision is the same: use Spot only when the application can handle capacity interruption.

A low-risk pilot measures completed segments, retry count, and time to resume over a week. If a simulated worker interruption creates a missing output or duplicate billable task, the checkpoint design needs work before a wider rollout. A successful pilot shows that the queue returns to its expected item count and that all finished objects have one verified checksum. The operational owner also sets an interruption alert and a fallback path for a deadline-sensitive run.

## Separate dedicated tenancy from license control

The database vendor licenses the software per physical socket. Dedicated Hosts expose host-level placement and socket or core information that can support eligible server-bound licenses. The licensing team must confirm contract terms and AWS License Manager configuration before the purchase. Dedicated Instances provide single-tenant hardware, but do not give the same physical host and socket control required by this case. Selecting the wrong model can make an apparent compute saving irrelevant because the license is still charged or noncompliant.

At the annual demo, the release coordinator needs twenty matching instances in `eu-west-1a` for two days. The coordinator uses an On-Demand Capacity Reservation only for the required shape and interval, verifies the reservation state and matching attributes before the event, and removes the reservation after the event. The reservation does not ensure the application is healthy or that quota is available. The acceptance record includes the AZ, instance type, target date, launch test, and cleanup confirmation. Capacity reservation charges can remain even when capacity is unused, so an open reservation is not a free standby pool.

Spot interruption notices are best-effort. Stop and terminate notices normally give two minutes, while hibernation starts immediately when its notice is issued. Checkpoint work throughout the job so it can resume even if the notification arrives too late to finish a file.

:::predict A finance lead proposes a 40% discount for a twenty-instance On-Demand Capacity Reservation and asks whether Dedicated Instances meet a per-socket database license. What should the platform lead correct?
An On-Demand Capacity Reservation reserves matching capacity in a specific AZ at On-Demand rates; it is not itself a discount. A Savings Plan may reduce eligible compute charges separately. Dedicated Hosts are the option to evaluate for per-socket or per-core server-bound licensing because they provide physical host visibility. Dedicated Instances provide single-tenant hardware without the same host-level control.
:::

## Validate a purchasing change with a small evidence set

For the API, attach the usage graph, selected Savings Plan type, hourly amount, term, payment option, and a forecast showing what remains outside the commitment. For the batch queue, attach the checkpoint test and interruption result. For the database, attach the approved license interpretation and a host placement estimate. For the demo, attach the AZ capacity test and the cleanup owner. This evidence lets finance compare savings and obligations while operations can review whether the service remains usable.

Reject a proposal when its forecast assumes that a reservation is a discount, treats an hourly commitment as a monthly cap, ignores the term, or relies on Spot for an uncheckpointed job. A safer alternative is to keep the uncertain workload on On-Demand while gathering usage data, then revisit the purchase with a measured baseline. A change record should also list non-compute charges that the purchasing option does not cover, such as EBS volumes, data transfer, software licensing, and support.

:::warning Commitments do not cap a bill
Savings Plans and Reserved Instances do not cap total AWS spend. They apply billing benefits under their eligibility rules, while extra usage and non-covered services can still add charges. An On-Demand Capacity Reservation can incur charges whether or not an instance uses the reserved capacity. Review both usage and commitment reports before treating a plan as a cost-control limit.
:::

:::exam-lens CLF-C02 objective clf-4.1: compare pricing models
Read the scenario for four signals: **stability** points toward a commitment; **interruptibility** can point toward Spot; **required capacity in one AZ** points toward a Capacity Reservation; and **server-bound licensing or host visibility** points toward Dedicated Hosts. On-Demand keeps flexibility without a term. Savings Plans commit hourly usage for one or three years; Compute Savings Plans span EC2, Fargate, and Lambda, while EC2 Instance Savings Plans are tied to an instance family and Region. Reserved Instances are configuration-based commitments. Payment choice changes cash timing, not the fact of commitment.
:::
