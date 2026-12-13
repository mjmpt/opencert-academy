---
id: saa-l-3.2
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-3.2]
lang: en
title: "High-performing compute: EC2 instance types, placement groups and elastic scaling"
summary: "Select EC2 instance families, sizes and features that fit the workload, and design elastic compute with Auto Scaling."
origin: ai-draft
sources:
  - url: https://aws.amazon.com/ec2/instance-types/inf2/
    title: "Amazon EC2 Inf2 instances (AWS)"
    checked: 2026-12-13
    expect: ["Inferentia2", "text summarization"]
  - url: https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/instance-types.html
    title: "Amazon EC2 instance types"
    checked: 2026-11-23
    expect: ["compute optimized", "memory optimized"]
  - url: https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/placement-groups.html
    title: "Placement groups"
    checked: 2026-11-23
    expect: ["cluster", "spread", "partition"]
  - url: https://docs.aws.amazon.com/autoscaling/ec2/userguide/what-is-amazon-ec2-auto-scaling.html
    title: "What is Amazon EC2 Auto Scaling?"
    checked: 2026-11-23
    expect: ["auto scaling group"]
  - url: https://docs.aws.amazon.com/autoscaling/ec2/userguide/as-scale-based-on-demand.html
    title: "Dynamic scaling"
    checked: 2026-11-23
    expect: ["target tracking"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A genomics lab runs three kinds of jobs on EC2: a memory-hungry in-memory analysis of 600 GB data sets, a tightly coupled simulation across 64 nodes that exchange messages constantly, and a web portal that gets busy only in office hours. Each job is currently running on the same general purpose instance type, and the simulation is slow because of network latency between nodes. You are asked to choose instance types and features for each.

## What you need to know

### EC2 instance families

An instance type name encodes family, generation, attributes and size, for example `m7g.xlarge`: family `m`, generation 7, attribute `g` (Graviton processor), size `xlarge`. Families are grouped by purpose:

| Category | Families (examples) | Strength | Use |
|---|---|---|---|
| General purpose | M, T | Balance of CPU, memory and network. T family is burstable with CPU credits | Web servers, small databases, dev and test |
| Compute optimized | C | High CPU per memory | Batch processing, media encoding, scientific modeling, gaming servers |
| Memory optimized | R, X, z | High memory per vCPU | In-memory databases and caches, large analytics |
| Storage optimized | I, D, H | Fast local NVMe or dense HDD, high IOPS | NoSQL, data warehousing, distributed file systems |
| Accelerated computing | P, G, Inf, Trn, F | GPUs, AWS Inferentia and Trainium, FPGAs | Machine learning training and inference, graphics |
| High performance computing | Hpc | Tuned for tightly coupled HPC | Simulations, CFD |

Processor options: Intel, AMD and **AWS Graviton** (Arm), which often gives better price performance for Linux workloads that support Arm. Letter suffixes show features: `a` AMD, `g` Graviton, `i` Intel, `d` local disk, `n` enhanced networking, `e` extra memory or storage.

The **Nitro System** offloads virtualization to dedicated hardware, giving near bare-metal performance, enhanced networking and EBS optimization. **Enhanced networking** (ENA) and **Elastic Fabric Adapter (EFA)** provide high throughput and low latency, and EFA supports OS-bypass for MPI and machine learning.

### Burstable instances

T family instances earn CPU credits when idle and spend them under load. They suit spiky, low-average workloads such as the portal. If credits run out, performance drops to the baseline (or, in unlimited mode, you pay for the surplus). A constantly busy workload should use M or C instead.

### Placement groups

Placement groups influence where instances run on the hardware:

| Strategy | Effect | Use |
|---|---|---|
| Cluster | Packs instances close in one AZ, low-latency high-throughput networking | Tightly coupled HPC, simulations |
| Spread | Each instance on distinct hardware, up to seven per AZ per group | A few critical instances that must not fail together |
| Partition | Groups of instances in partitions with separate hardware racks | Large distributed stores such as Hadoop, Cassandra, Kafka |

For the 64-node simulation, a cluster placement group with EFA-capable instances in one AZ gives the lowest latency. The trade-off: all nodes share an AZ and the hardware, so use it for jobs that can be rerun.

### Matching resources to demand

Right-size from measurements, not from guesses. Use CloudWatch metrics (CPU, memory via the agent, network), AWS Compute Optimizer recommendations and load tests. A memory-bound job will not speed up with more vCPUs. A CPU-bound job will not benefit from memory optimized instances.

### Elastic scaling

Auto Scaling groups, covered earlier, add and remove capacity. For performance, choose metrics that show saturation before users feel it: average CPU, request count per target, network I/O, or custom metrics such as queue depth and latency. **Predictive scaling** prepares capacity before cyclical peaks. **Warm pools** shorten start-up. **Mixed instance groups** diversify across instance types and capacity pools to improve the chance of finding capacity. AWS Auto Scaling (the scaling plans feature) can coordinate scaling of several resources, and Application Auto Scaling handles ECS, DynamoDB and others.

### Other performance features

- **Hibernate** saves RAM to EBS and resumes quickly, useful for slow-starting applications.
- For a model that summarizes text, benchmark **EC2 Inf2** instances. They use AWS Inferentia2 chips to accelerate inference. Compare latency at the same request rate.
- **Dedicated Hosts and Instances** serve licensing and compliance needs, not performance.
- **Nitro Enclaves** isolate sensitive processing.
- **Capacity Reservations** guarantee capacity in an AZ.

## How it works in practice

Fix the genomics lab:

1. In-memory analysis: move from `m6i.4xlarge` to an `r7i.8xlarge` or `x2idn` instance. Measure with the CloudWatch agent: memory use was 95 percent while CPU was 20 percent, which shows a memory bottleneck.
2. Simulation: create a cluster placement group and launch 64 `hpc7a` or `c7gn` instances with EFA in a single AZ. Use FSx for Lustre for shared data.
3. Portal: use `t4g.medium` instances (Graviton, burstable) in an Auto Scaling group with a scheduled action raising minimum capacity at 07:30 and target tracking on CPU of 45 percent.
4. Review Compute Optimizer findings every month.

```bash
aws ec2 create-placement-group --group-name sim-cluster --strategy cluster
aws ec2 run-instances --image-id ami-0abc1234 --instance-type hpc7a.96xlarge --count 64 \
  --placement GroupName=sim-cluster --network-interfaces DeviceIndex=0,InterfaceType=efa,SubnetId=subnet-0abc1234
```

Check instance details before launching with:

```bash
aws ec2 describe-instance-types --instance-types r7i.8xlarge --query "InstanceTypes[].[VCpuInfo.DefaultVCpus,MemoryInfo.SizeInMiB]"
```

Measure the result after any change in instance type or scaling policy, using the same load test as before, so you know the gain is real.

## Common pitfalls

- **Picking by vCPU count alone.** Memory, network and storage limits decide many outcomes.
- **Running steady loads on burstable instances.** Credits run out.
- **Cluster placement without a retry plan.** A capacity error in one AZ stops the launch. Launch all instances together and have a fallback.
- **Spreading latency-sensitive nodes across AZs.** Cross-AZ latency and cost hurt tightly coupled jobs.
- **Ignoring Graviton.** Many Linux workloads run cheaper and faster on it after a recompile or a base image change.
- **Memory metrics not collected.** EC2 does not report memory to CloudWatch by default. Install the agent.

## Exam focus

- Select the instance family from the workload's bottleneck: compute, memory, storage or accelerators.
- Choose a placement group type for latency, fault isolation or large distributed systems.
- Use EFA and enhanced networking for HPC and machine learning.
- Decide when burstable instances fit.
- Choose scaling metrics and policies that match demand patterns.

## Summary

- Instance families target compute, memory, storage, accelerator and HPC needs. Graviton offers price performance.
- Burstable T instances suit spiky low-average loads.
- Cluster, spread and partition placement groups control latency and failure domains.
- Right-size using metrics and Compute Optimizer.
- Auto Scaling with the right metric keeps performance steady as demand changes.
- EFA and Nitro provide the networking for HPC and ML.
