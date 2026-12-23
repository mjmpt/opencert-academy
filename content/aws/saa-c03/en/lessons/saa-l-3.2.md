---
id: saa-l-3.2
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-3.2]
lang: en
title: "High-performing compute: EC2 instance types, placement groups and elastic scaling"
summary: "Identify the limiting resource, compare EC2 instance types and validate placement and scaling against measured performance."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/instance-types.html
    title: "Amazon EC2 instance types"
    checked: 2026-12-23
    expect: ["compute optimized", "memory optimized"]
  - url: https://aws.amazon.com/ec2/instance-types/r7i/
    title: "Amazon EC2 R7i instances"
    checked: 2026-12-23
    expect: ["r7i.8xlarge", "r7i.24xlarge"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/ec2/describe-instance-types.html
    title: "AWS CLI reference: ec2 describe-instance-types"
    checked: 2026-12-23
    expect: ["--instance-types", "sizeinmib"]
  - url: https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/placement-strategies.html
    title: "Placement strategies for EC2 placement groups"
    checked: 2026-12-23
    expect: ["seven running instances", "high-bisection"]
  - url: https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/efa.html
    title: "Elastic Fabric Adapter for AI/ML and HPC workloads"
    checked: 2026-12-23
    expect: ["os-bypass", "availability zone"]
  - url: https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/burstable-credits-baseline-concepts.html
    title: "Key concepts for burstable performance instances"
    checked: 2026-12-23
    expect: ["cpucreditbalance", "baseline utilization"]
  - url: https://docs.aws.amazon.com/compute-optimizer/latest/ug/view-ec2-recommendations.html
    title: "Viewing EC2 instance recommendations"
    checked: 2026-12-23
    expect: ["under-provisioned", "memory"]
  - url: https://aws.amazon.com/ec2/instance-types/inf2/
    title: "Amazon EC2 Inf2 instances"
    checked: 2026-12-23
    expect: ["inferentia2", "text summarization"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Three teams report different EC2 bottlenecks
A research computing lab uses the same general-purpose instance family for three jobs. An in-memory comparison peaks at a 600 GiB working set. A 64-node simulation spends much of its time exchanging data between ranks. A status portal stays quiet overnight and receives traffic bursts during office hours. The capacity ticket asks for a candidate instance and a repeatable comparison for each workload.
:::

## Classify the bottleneck with a representative run

For the memory-bound analysis, track peak memory usage, swap activity and runtime. A 600 GiB input could expand or shrink in memory, so measure the actual working set with the real process. After measuring the application, allow room for the operating system, parallel processes and growth. A higher vCPU count alone cannot ensure that the data fits. For the simulation, separately measure compute time and time spent waiting for communication. Faster per-node compute can leave the cluster waiting on the same communication pattern, so track scaling efficiency as you add ranks.

The portal has a different constraint. Measure p95 response latency and request rate during bursts. Compare intermittently high CPU with sustained load that could exhaust CPU credits. If slow response time comes from reconnecting to a database or waiting on a downstream API, expanding the web fleet may increase pressure on that dependency. Record a completed request and the time it took, then break down the slow stages.

| Measured bottleneck | Instance category to evaluate | Check before a commitment |
|---|---|---|
| CPU-heavy encoding or analytics | Compute optimized, such as a C family | Runtime at the same input size and usable vCPU count |
| Large in-memory working set | Memory optimized, such as R or X | Resident memory, swap and space for the OS |
| Temporary high-throughput local scratch | Storage optimized with supported instance store | Application recovery when the local data disappears |
| GPU or accelerator-bound inference | Accelerated computing, such as Inf2 for suitable inference | Model and runtime compatibility, throughput and latency |
| Small average CPU with brief bursts | Burstable performance, such as a compatible T family | Credit balance, baseline and surplus charges |
| Tightly coupled parallel simulation | HPC-capable EC2 with suitable network support | Inter-node communication time and placement availability |

An EC2 instance type reflects a family, generation, attributes and size. Compare supported CPU architectures before moving an image. An x86 binary or dependency cannot be assumed to run unchanged on an Arm-based AWS Graviton instance. Test the build and runtime environment, then benchmark equivalent workloads. For example, the [AWS Inf2 instance page](https://aws.amazon.com/ec2/instance-types/inf2/) describes AWS Inferentia2 for inference workloads including text summarization. Measure request latency and throughput at the same input and output lengths before concluding that an accelerator improves the service's bottleneck.

## Inspect documented instance capacities

The [AWS CLI describe-instance-types Example 1](https://docs.aws.amazon.com/cli/latest/reference/ec2/describe-instance-types.html#examples) looks up a specified instance type. This read-only adaptation compares two R7i sizes for the lab. Use an AWS CLI profile with permission to describe EC2 instance types and the prospective Region.

```bash
aws ec2 describe-instance-types --region eu-west-1 \
  --instance-types r7i.8xlarge r7i.24xlarge \
  --query 'InstanceTypes[].{Type:InstanceType,VCPUs:VCpuInfo.DefaultVCpus,MemoryMiB:MemoryInfo.SizeInMiB}' \
  --output json
```

The example output projects AWS's documented capacities. Results may appear in a different order. The [R7i specification](https://aws.amazon.com/ec2/instance-types/r7i/) lists memory in GiB. Multiply by 1,024 to compare it with the AWS CLI value in MiB.

```json
[
  {"Type": "r7i.8xlarge", "VCPUs": 32, "MemoryMiB": 262144},
  {"Type": "r7i.24xlarge", "VCPUs": 96, "MemoryMiB": 786432}
]
```

The 256 GiB option cannot hold the measured 600 GiB working set. The 768 GiB option leaves 168 GiB for other memory use at that measured peak. Check for memory spikes under production concurrency and compare the cost per completed run. The existence of an instance specification does not guarantee capacity in the intended AZ. Verify type offerings, quota and supply for the planned environment. Use the same input and expected output in both test cases to avoid comparing different amounts of work.

## Choose placement for communication and failure boundaries

A cluster placement group can help tightly coupled nodes that communicate frequently. It places instances in a high-bandwidth network segment within one AZ. Elastic Fabric Adapter (EFA) provides low-latency transport for supported HPC applications and libraries. Check instance, image and application compatibility before selecting it. Run the same 64-node simulation with the planned network configuration and compare message exchange time and overall completion. Be deliberate about the dependency on one AZ. Preserve checkpoints outside the job's failure boundary and prepare a capacity fallback for a new run.

Compare speedup with the amount of capacity requested. If the simulation takes 80 minutes at 32 nodes and 50 minutes at 64 nodes, doubling the nodes improves elapsed time by a factor of 1.6. For a rough compute-capacity comparison, the first run uses 2,560 node-minutes and the second uses 3,200. The faster result can meet a tighter deadline but consumes more capacity under these assumptions. Add worker startup and data loading time to the operational comparison. If a third run with EFA reduces the time spent waiting for communication, record the reduction independently of changes in per-node processing.

A spread placement group is useful for a small set of instances that the application wants on distinct racks. For rack-level spread in a Region, the current limit is seven running instances per AZ per placement group. A partition placement group separates racks between partitions so a distributed data system can place copies in distinct failure domains. Placing two data replicas in the same partition would undermine that choice. Verify the application's placement and replication behavior, not just the group configuration. Use multiple AZs when the service specifically needs to survive the loss of an entire AZ.

## Test the portal's response to a peak

Burstable instances use CPU credits to run above a baseline. With Standard mode, an exhausted credit balance limits performance to baseline. With Unlimited mode, sustained use above the baseline can incur surplus charges under the applicable pricing model. Check the credit metrics alongside application latency and daily CPU load. A fleet with a sustained high load may fit a general-purpose or compute-optimized instance better than a burstable model. To choose, measure the hours of useful work per instance during a typical day and compare the metrics through the whole demand cycle.

For a portal whose office-hour peak is predictable, consider scheduling an increase in available capacity ahead of opening. Use target tracking with a metric that reflects demand as the fleet grows. Verify that new instances become healthy and that latency drops before the office-hour spike. Review AWS Compute Optimizer recommendations as another data point. If an observation period misses a seasonal peak or lacks memory metrics, reject a size reduction that cannot meet the measured need at that peak.

In the release record, capture the old and new instance type, CPU architecture, software version, image, test input size and peak load. Re-run the same portal queries on both configurations in the change window. Use application latency and a completed request as the acceptance condition. Roll back by returning to the earlier launch template if the architecture or runtime change breaks a dependency required by the portal.

:::exam-lens Distinguish specification, placement and elasticity
Use the measured bottleneck to select the instance category. Use placement and a suitable network interface for communication or isolation constraints. Use elastic capacity for changing demand. Compare candidate types in the intended Region and verify client or job performance with the same test data after making a change.
:::
