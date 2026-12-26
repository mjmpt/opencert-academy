---
id: aiio-l-2.5
exam: nca-aiio
exam_version: "not stated on the page"
objective_ids: [aiio-2.5]
lang: en
title: "Components of an accelerated computing cluster"
summary: "Identify compute nodes, fabric switches and cabling, storage, management nodes, and scheduling in an accelerated cluster."
origin: ai-draft
sources:
  - url: https://www.nvidia.com/en-us/data-center/dgx-superpod/
    title: "NVIDIA DGX SuperPOD (NVIDIA)"
    checked: 2026-12-09
    expect: ["gpu", "training", "inference", "power"]
  - url: https://www.nvidia.com/en-us/networking/products/infiniband/
    title: "NVIDIA InfiniBand Networking (NVIDIA)"
    checked: 2026-12-09
    expect: ["gpu", "training", "infiniband", "ethernet"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A cluster design review approves servers and storage but leaves the fabric, management plane, and cabling plan as follow up items. Six months later the nodes communicate slowly and nobody can state which switch ports carry training traffic. Your component list must cover compute, fabric, storage, and management as one design with an owner and a failure mode for each part.
:::

## What you need to know

### Core ideas for this decision

**Compute nodes**: Accelerated compute nodes hold the GPUs, host CPUs, memory, and local devices that run training and serving jobs. Node count, device pairing, and local storage shape what jobs can run and how they fail. Inventory nodes by device and fabric tier.

**Fabric network**: Switches, adapters, and cables form the node to node fabric that carries collective traffic, often as a dedicated design separate from management traffic. Topology, port counts, and cable quality belong in the component list because a single bad link can degrade a whole job. Document topology and port roles.

**Storage system**: Parallel storage serves datasets and checkpoints to many nodes at the bandwidth training demands, separate from laptop style file sharing. Storage tiering between fast scratch and durable dataset homes is a cluster component with its own failure modes. Separate scratch, dataset, and checkpoint tiers.

| Component | Carries | Failure looks like |
|---|---|---|
| Compute nodes | Training and serving jobs | Device faults and throttling |
| Fabric | Collective traffic | Slow steps at scale |
| Storage | Datasets and checkpoints | Starved or failed jobs |
| Management | Submission and control | Jobs cannot start |
| Scheduler | Allocation policy | Contention and idle devices |

### How the pieces fit together

**Management and login nodes**: Head and login nodes provide access, compilation, and job submission, while management services run scheduling, monitoring, and configuration. If these nodes share fate with compute hardware, maintenance events can halt submissions for healthy accelerators. Isolate management roles from compute jobs.

**Scheduling and resource control**: The scheduler allocates devices, fabric locality, and memory shares to jobs and enforces queues and priorities. Cluster components without scheduling produce contention that looks like hardware failure. Count the scheduler as a cluster component.

## How it works in practice

The component sketch is the checklist the original review skipped. The topology command adds the host internal fabric view, which is one tier of the design the ticket must document end to end.

```bash
cat <<'EOF'
cluster-components:
  compute: dgx-or-hgx-nodes
  fabric: infiniband-or-ethernet-topology-documented
  storage: parallel-dataset-and-checkpoint-tiers
  management: login-and-control-nodes
  scheduler: queues-and-device-allocation
EOF
nvidia-smi topo -m 2>/dev/null || true
```

A cluster is not a pile of servers plus a network diagram added later. Each component has a capacity and a failure mode, and jobs experience the weakest component in their path. The undocumented fabric in the ticket became the bottleneck precisely because it had no owner in the component list. Assigning each row an owner, a capacity figure, and a health signal turns the design review into an operable system. Procurement can then order the full system once, including the cables and switch ports that are easy to forget and expensive to retrofit under load.

:::warning Common pitfalls
- **Listing servers only.** Fabric, storage, and management decide delivered throughput.
- **Leaving cabling undocumented.** Physical errors degrade jobs without software alarms.
- **Sharing management with compute.** Maintenance on one role interrupts the other.
- **Using office file sharing for training.** Dataset delivery needs parallel storage tiers.
- **Treating the scheduler as paperwork.** Allocation policy shapes utilisation directly.
:::

:::exam-lens Exam focus
Trace a slow step across the cluster. A reader fetches data, a worker processes its batch, and participants exchange results. One late participant can make healthy peers appear idle. Identify the first worker to fall behind and compare its storage timing, compute interval and exchange time with a peer. If storage remains stable but exchanges lengthen across a shared link, investigate that link before increasing the number of readers. A cluster-wide average can conceal the first delay. A trace with worker identifiers and synchronized timestamps helps the storage and network teams test competing explanations.
:::

## Case review: localise the slow job by cluster component

A four node training run meets its target. At twelve nodes, step time increases and the user reports that the GPUs appear underused. One team blames the accelerator model; another points to storage because the dataset is large. The evidence is mixed: GPU utilisation falls during the slow interval, storage read throughput remains near its prior level, and fabric counters show congestion on a path used by the expanded node set. The scheduler records all twelve nodes as allocated. These facts weaken the storage and allocation explanations, but do not by themselves prove a switch defect. Device utilisation is an effect, while the path counters and job timeline can help identify the cause.

The operator first confirms that the job received the intended nodes and that all processes joined the same run. Next, compare step timing with storage read activity, collective communication timing, and per-port counters over the same interval. If the GPUs wait while reads stop and storage latency rises, investigate the data tier. If reads continue but collective phases stretch and a small set of ports reports congestion or errors, examine the fabric path and topology. If neither pattern appears, compare CPU preparation and process placement. This evidence sequence narrows the owner without changing several components at once.

The inventory must connect each symptom to a managed component. Compute records identify node, device, memory, and firmware. Fabric records identify adapter, switch, cable route, port role, and counters. Storage records distinguish dataset, scratch, and checkpoint paths. Management records show scheduler allocation and control service health. Without those relationships, “the cluster is slow” is not actionable, and a replacement part may hide rather than resolve the failure. Preserve timestamps and node names so another administrator can reconstruct the path from workload to component.

For this case, pause expansion of the job size, capture a baseline at the known-good four node scale, and run a controlled twelve node comparison with the same input and configuration. The change owner should state the expected counter movement before touching a route or component. A credible resolution is not just a faster rerun: it is a repeatable comparison showing that the suspected component changed and the workload symptom improved, with no new errors elsewhere.

:::predict At larger scale, GPU activity falls while storage reads remain steady and fabric congestion rises on the expanded path. What should be investigated first?
Investigate the affected fabric path and collective timing first. Steady storage reads weaken the storage-starvation explanation, while congestion aligned with the slowdown supports a path bottleneck. Confirm allocation and compare equivalent node scales before changing hardware.
:::

## Summary

- Compute nodes: Inventory nodes by device and fabric tier.
- Fabric network: Document topology and port roles.
- Storage system: Separate scratch, dataset, and checkpoint tiers.
- Management and login nodes: Isolate management roles from compute jobs.
- Scheduling and resource control: Count the scheduler as a cluster component.
