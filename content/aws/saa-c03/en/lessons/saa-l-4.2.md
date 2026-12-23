---
id: saa-l-4.2
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-4.2]
lang: en
title: "Cost-optimized compute: purchasing options, Spot, Savings Plans and right-sizing"
summary: "Choose an EC2 purchasing option from a measured demand profile and distinguish a pricing commitment from capacity assurance."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/savingsplans/latest/userguide/plan-types.html
    title: "AWS Savings Plans types"
    checked: 2026-12-23
    expect: ["compute savings plans", "ec2 instance savings plans", "fargate"]
  - url: https://docs.aws.amazon.com/savingsplans/latest/userguide/ce-sp-usingPR.html
    title: "Using the Savings Plans utilization report"
    checked: 2026-12-23
    expect: ["utilization", "commitment"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/ce/get-savings-plans-utilization.html
    title: "AWS CLI reference: get-savings-plans-utilization"
    checked: 2026-12-23
    expect: ["--time-period", "usedcommitment"]
  - url: https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/spot-instance-termination-notices.html
    title: "Spot Instance interruption notices"
    checked: 2026-12-23
    expect: ["two minutes", "hibernation"]
  - url: https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/ec2-reserved-instances.html
    title: "Reserved Instances for Amazon EC2 overview"
    checked: 2026-12-23
    expect: ["billing discount", "reserved instances"]
  - url: https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/ec2-capacity-reservations.html
    title: "Amazon EC2 On-Demand Capacity Reservations"
    checked: 2026-12-23
    expect: ["availability zone", "capacity reservation"]
  - url: https://docs.aws.amazon.com/compute-optimizer/latest/ug/what-is-compute-optimizer.html
    title: "What is AWS Compute Optimizer?"
    checked: 2026-12-23
    expect: ["recommendations", "utilization metrics"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Three compute workloads appear on one bill
A publisher runs an EC2 web fleet all week, opens extra workers during book launches and runs rendering jobs that can restart from checkpoints. Its staging fleet also runs overnight when nobody uses it. Finance asks which spend the team can commit to and which costs can fall with demand. The operations ticket requires proof that launch traffic and the deadline for rendering still hold after any change.
:::

## Measure baseline demand before changing how it is purchased

List the use by hour and month for each workload. Group stable, eligible compute separately from variable usage. Use AWS Compute Optimizer recommendations and CloudWatch data to spot oversized resources. Always review the metrics and the observation period. An instance with a low monthly average can still be appropriately sized if it serves a recurring peak that only lasts an hour. Collect latency, throughput and resource pressure for the peak using the real request mix. Right-size the workload first so the proposed commitment covers resources the team expects to keep.

If the staging fleet serves only scheduled working hours, review automated start and stop times and name the owner for any exception. Stopping an EC2 instance can pause its instance compute charge while other resources such as EBS volumes remain chargeable. Staging might still need to run an overnight batch or test. Check that the schedule allows those workloads, document the time zone, and verify that the critical test can run on time. Review orphaned storage and other resources separately.

| Demand or constraint | Option | Verification |
|---|---|---|
| Uncertain or short-lived compute | On-Demand | Actual hourly usage and whether a recurring baseline emerges |
| Predictable spend with changes to instance family or Region | Compute Savings Plans | Eligible spend and utilization under the hourly commitment |
| Stable EC2 family usage within a Region | EC2 Instance Savings Plans | Matching instance scope and whether a planned migration changes the baseline |
| Matching configurations with an existing EC2 commitment | Applicable EC2 Reserved Instance | Billing attributes and whether it is Regional or zonal |
| Interruption-tolerant workers | EC2 Spot Instances | Checkpoint recovery and capacity diversity |
| Guaranteed available capacity for specific EC2 attributes in one AZ | Matching On-Demand Capacity Reservation | Available capacity, placement and recovery requirements |

## Separate the discount from the reservation

Compute Savings Plans cover eligible EC2, Fargate and Lambda usage under a spend-per-hour commitment during the term. EC2 Instance Savings Plans are scoped to a selected instance family and Region. A plan can apply discounted rates where its terms and usage match. If eligible usage drops, the unused portion of the commitment remains a cost. Start a model with the baseline that the publisher expects across low-demand hours, then compare what would remain at the On-Demand rate during a launch. Include a likely move between instance families or Regions in the forecast.

Savings Plans apply rates to eligible usage. Reserve actual AZ capacity separately if the publisher must be able to launch a particular EC2 configuration in a recovery scenario. An On-Demand Capacity Reservation is a capacity mechanism with specific instance attributes. An EC2 Zonal Reserved Instance can include a capacity reservation for its matching scope, while a Regional Reserved Instance supplies its billing benefit without reserving capacity in a specific AZ. Confirm current account commitments, availability requirements and instance matching rules before using one mechanism to satisfy the other's objective.

In a training calculation, suppose the team considers an hourly commitment of 10 currency units and uses 9.8 at the Savings Plans rates in an hour. Utilization is 98 percent. That number does not indicate what proportion of total eligible usage received a discount. Coverage answers the latter question. A high commitment utilization can coexist with substantial eligible usage billed at On-Demand rates. Track both reports and keep the usage assumptions by workload with the estimate. A team can choose a smaller baseline and deliberately accept uncovered surge usage.

## Read the utilization for a real reporting period

The [Savings Plans utilization guide](https://docs.aws.amazon.com/savingsplans/latest/userguide/ce-sp-usingPR.html) explains how the percentage is measured. The [AWS CLI utilization reference](https://docs.aws.amazon.com/cli/latest/reference/ce/get-savings-plans-utilization.html) defines the time period and response fields. The following read-only query projects aggregate values for a training reporting interval. Use a cost-reporting account and a profile authorized for Cost Explorer. Update the bounds to a completed period in the API's supported lookback. The start date is inclusive and the end date is exclusive.

```bash
aws ce get-savings-plans-utilization \
  --time-period Start=2026-12-01,End=2026-12-08 \
  --query 'Total.Utilization.{Used:UsedCommitment,Unused:UnusedCommitment,Percent:UtilizationPercentage}' \
  --output json
```

Record whether the chosen account's data includes other teams and all applicable AWS services. An aggregate can look healthy while the web workload has become smaller and spends from another service consume the remainder. For the review, identify what the commitment actually covers and whether that consumption is expected to persist. Compare consecutive periods under a common reporting scope. The lab query reads the figures and does not create, purchase or modify any pricing commitment.

## Rehearse a Spot interruption and measure cost per result

Use Spot for rendering jobs that can stop and resume. Store checkpoints in durable storage and verify a replacement instance can read them. Prefer a range of compatible instance types and capacity pools when scheduling allows so that one pool's interruption does not halt the entire queue. EC2 sends a notice before stopping or terminating a Spot instance, normally two minutes beforehand. Hibernation begins immediately when that interruption behavior is selected. Make the checkpoint policy independent of receiving a warning in time.

For a training run, simulate losing one worker halfway through an encoding job. Verify that the next worker restores the last checkpoint and generates the same finished output as the uninterrupted job. Measure the time spent redoing work and the time the job waits for another worker. A lower unit rate can still be a poor choice if repeated restarts make the deadline impossible. Keep appropriate stable capacity for the requests or work that cannot tolerate interruptions.

For a move to AWS Graviton, test the application architecture and build dependencies before estimating savings. For a move to Lambda or Fargate, compare real time or duration, resources, request count and capacity requirements for the same workload. Keep service targets and change windows in the comparison. A cost estimate is useful when it can be checked against a completed representative workload and the corresponding consumption.

:::exam-lens Match predictable use, interruption tolerance and capacity needs
Compare actual steady usage with the commercial commitment. Use Spot where the work can restart and measure that behavior. If the scenario needs AWS capacity in a particular AZ, explicitly check the applicable capacity assurance mechanism.
:::

## Check buying decisions against contract dates

Record the exit date of the current application, any planned migration and the date the finance team expects approval. Forecast covered usage during the overlap. Recalculate the expected utilization after the old environment is gone so a temporary migration spike does not drive a multiyear commitment. Keep a note of demand that still needs a capacity reservation even when the financial commitment is revised.
