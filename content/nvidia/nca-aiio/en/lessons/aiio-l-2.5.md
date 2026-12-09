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

## Scenario

A cluster design review approves servers and storage but leaves the fabric, management plane, and cabling plan as follow up items. Six months later the nodes communicate slowly and nobody can state which switch ports carry training traffic. Your component list must cover compute, fabric, storage, and management as one design with an owner and a failure mode for each part.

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

Exam questions on this topic reward sequencing. First identify what is actually visible, then choose the tool that owns that layer, then state the verification step. Distractors usually swap those steps: they reinstall a driver to fix a scheduling quota, restart a pod to fix a power cap, or check a single node to prove fabric health. If you can name the owner of each layer and the command that reads it, the correct option is usually the one that keeps those layers separate.
A second habit protects the conclusion: separate what the tool measured from what the workload experienced. Device counters, pod states, and switch ports each describe one layer, and the user visible symptom lives at the join between layers. Writing the claim at the correct layer prevents the classic overstatement where a healthy link is reported as a healthy job, or a ready pod is reported as a serving model. Exam scenarios reward that precision because distractors routinely promote evidence from the wrong layer.

### Reading evidence and choosing safely

Read output literally. Fields such as utilisation, memory used, temperature, power draw, and fault codes each answer a narrow question, and none of them answers the others. A healthy utilisation value can hide a memory shortage, a running pod can still return application errors, and a link up state proves only that one port negotiated. Match each field to the claim you are making in the ticket, and you will avoid overstating what a single command proved.
Documentation is part of the fix, not paperwork after it. The next engineer inherits the command, the before and after values, and the layer that moved, which is enough to reproduce the reasoning without repeating the incident. Keep screenshots out of the record when a field or a counter proves the point, and state the expected condition in advance so success is judged against a criterion rather than recognised by vibes after the fact.

A useful habit on a production estate is to print the current value before changing it and to keep that output with the ticket. Tools in this lesson are mostly read only while investigating, so a repeated check is cheap insurance. Where a command can modify state, state the target node, pod, device, or queue in full rather than relying on defaults, because schedulers, cron jobs, and rescue sessions often start somewhere unexpected. Prefer explicit names in scripts and job specifications, quote values that may contain spaces, and check the exit code of the previous command before chaining the next one. Those small habits prevent the classic accident where a relative assumption writes the fix to the wrong node or an untested setting reaches a healthy queue.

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

## Common pitfalls

- **Listing servers only.** Fabric, storage, and management decide delivered throughput.
- **Leaving cabling undocumented.** Physical errors degrade jobs without software alarms.
- **Sharing management with compute.** Maintenance on one role interrupts the other.
- **Using office file sharing for training.** Dataset delivery needs parallel storage tiers.
- **Treating the scheduler as paperwork.** Allocation policy shapes utilisation directly.

## Exam focus

- For components of an accelerated computing cluster, name the layer that owns the decision, such as hardware, driver, fabric, scheduler, or serving runtime, before choosing any tool or purchase.
- Distinguish what each metric proves on its own from the combination that supports the conclusion, and reject options that promote evidence from the wrong layer.
- Choose the mechanism that attacks the named bottleneck, whether that is device memory, fabric bandwidth, queueing, power, or model conversion, rather than the most powerful sounding option.
- State the verification command and the expected field or counter after the change, including the persistence or resubmission step where settings only apply to new work.
- Price decisions per useful outcome, such as per successful job, per served request, or per delivered training step, instead of per device or per port.

## Summary

- Compute nodes: Inventory nodes by device and fabric tier.
- Fabric network: Document topology and port roles.
- Storage system: Separate scratch, dataset, and checkpoint tiers.
- Management and login nodes: Isolate management roles from compute jobs.
- Scheduling and resource control: Count the scheduler as a cluster component.
