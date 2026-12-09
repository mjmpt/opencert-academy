---
id: aiio-l-2.5b
exam: nca-aiio
exam_version: "not stated on the page"
objective_ids: [aiio-2.5]
lang: en
title: "Accelerated cluster design: topology, storage, and management planes"
summary: "Design cluster topology, storage tiers, separate management and data planes, and failure handling for accelerated clusters."
origin: ai-draft
sources:
  - url: https://www.nvidia.com/en-us/data-center/dgx-superpod/
    title: "NVIDIA DGX SuperPOD (NVIDIA)"
    checked: 2026-12-09
    expect: ["gpu", "training", "inference", "power"]
  - url: https://www.nvidia.com/en-us/networking/products/ethernet/
    title: "NVIDIA Ethernet Networking (NVIDIA)"
    checked: 2026-12-09
    expect: ["gpu", "inference", "ethernet", "power"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A cluster passes single node benchmarks with excellent numbers and then delivers a fraction of that performance on multi node jobs. Storage reads contend with checkpoint writes, and management traffic shares links with collectives. Your redesign note must separate traffic planes, place storage tiers deliberately, and state how the cluster behaves when a node or link fails mid job.

## What you need to know

### Core ideas for this decision


**Topology choices**: Fat tree, rail optimised, and similar topologies trade cable count, cost, and path length between GPU groups. The right topology depends on which collectives dominate the workload and how many nodes each job spans. Match topology to collective patterns.

**Plane separation**: Dedicated fabric for collectives, storage traffic networks, and management networks prevent bursty job traffic from starving control and storage paths. Sharing one converged network demands explicit quality controls rather than hope. Separate planes or engineer the sharing.

**Storage tiers in operation**: Fast local or parallel scratch serves active epochs, durable storage holds governed datasets, and checkpoint targets absorb large periodic writes. Tier confusion shows up as jobs alternating between starved reads and blocked writes. Size tiers for read and write bursts separately.

| Plane | Traffic | Risk when shared |
|---|---|---|
| Collective fabric | Training synchronisation | Job steps stall |
| Storage network | Datasets, checkpoints | Starved reads, blocked writes |
| Management network | Control and login | Submission and monitoring lag |

### How the pieces fit together

**Failure handling**: Cluster jobs need checkpoint restart, node drain procedures, and replacement paths that keep a single hardware fault from cancelling a week of training. Failure design includes spare capacity and tested procedures, not only redundant links. Rehearse node and link failure recovery.

**Operability signals**: Per plane counters, fabric error rates, storage latency, and scheduler queues are the signals that localise the next degradation. A cluster that reports only device utilisation cannot explain multi node slowdowns. Instrument every plane, not only devices.

Work in a fixed order: confirm the symptom, capture the current state with a read only command, make one small change, then repeat the same read only check to prove the state moved. That order matters because AI infrastructure reports different layers at once. A GPU can be present yet unused, a pod can be ready yet the training job can still fail, and a switch port can be up while the fabric route is wrong. Separating those layers prevents the common error of fixing the loudest symptom while leaving the cause untouched. Record the before and after output in the ticket, including the exact command, so a reviewer can reproduce the result without logging in again.
That discipline also applies to neighbouring systems. A change that looks local on one node can alter shared drivers, fabric settings, or scheduler policy for every job that follows, so the ticket record should name the blast radius before the change is approved. Prefer the narrowest reversible step, keep the previous values in the ticket, and re-run the identical read only check afterwards. When the result disagrees with expectation, the comparison itself becomes the evidence for the next step rather than a fresh guessing round.

### Reading evidence and choosing safely

Verification means more than seeing a zero exit code. Re-run the discovery command from the start of the ticket and compare fields, not just the headline. Check persistence where it matters: a driver setting that is not saved, a MIG profile that is not requested by the workload, or a route present only in one node will all pass a casual glance and fail later. Also check for side effects on the nearest neighbours, such as the other GPUs in the node, the other jobs in the queue, or the other tenants on the same fabric.
Capacity decisions deserve the same treatment. Record the assumption behind every number, such as batch size, precision, device draw, or request rate, so a reviewer can recompute the result when conditions change. Infrastructure that was sized for one model generation is routinely asked to carry the next, and the recorded assumptions are the only honest way to predict the impact. Put the assumption and the measurement source in the ticket together, never the bare conclusion alone.

A useful habit on a production estate is to print the current value before changing it and to keep that output with the ticket. Tools in this lesson are mostly read only while investigating, so a repeated check is cheap insurance. Where a command can modify state, state the target node, pod, device, or queue in full rather than relying on defaults, because schedulers, cron jobs, and rescue sessions often start somewhere unexpected. Prefer explicit names in scripts and job specifications, quote values that may contain spaces, and check the exit code of the previous command before chaining the next one. Those small habits prevent the classic accident where a relative assumption writes the fix to the wrong node or an untested setting reaches a healthy queue.

## How it works in practice

The plane sketch is the redesign in one block. The check line matters because benchmarks taken before instrumentation cannot attribute the slowdown the ticket describes.

```bash
cat <<'EOF'
planes:
  fabric: collectives-intra-and-inter-node
  storage: dataset-reads-checkpoint-writes
  management: login-scheduling-monitoring
check: per-plane-counters-before-benchmarks
EOF
```

Single node success followed by multi node disappointment is a classic plane and topology symptom rather than a device problem. Collectives crossing a shared or poorly laid out fabric, checkpoint writes competing with dataset reads, and management delays at job start each produce different evidence. Separating planes and instrumenting each one converts the argument from opinions into counters. The redesign also needs a failure rehearsal, because a cluster that only works when nothing fails will eventually teach its operators the hard way during a production run.

## Common pitfalls

- **Benchmarking one node and buying a cluster.** Multi node behaviour is a fabric property.
- **Converging all traffic by default.** Bursts in one plane can starve the others.
- **One storage tier for everything.** Read bursts and checkpoint writes need separate sizing.
- **No failure rehearsal.** Untested restart paths fail during real incidents.
- **Counters on devices only.** Plane level signals localise slowdowns faster.

## Exam focus

- For accelerated cluster design: topology, storage, and management planes, name the layer that owns the decision, such as hardware, driver, fabric, scheduler, or serving runtime, before choosing any tool or purchase.
- Distinguish what each metric proves on its own from the combination that supports the conclusion, and reject options that promote evidence from the wrong layer.
- Choose the mechanism that attacks the named bottleneck, whether that is device memory, fabric bandwidth, queueing, power, or model conversion, rather than the most powerful sounding option.
- State the verification command and the expected field or counter after the change, including the persistence or resubmission step where settings only apply to new work.
- Price decisions per useful outcome, such as per successful job, per served request, or per delivered training step, instead of per device or per port.

## Summary

- Topology choices: Match topology to collective patterns.
- Plane separation: Separate planes or engineer the sharing.
- Storage tiers in operation: Size tiers for read and write bursts separately.
- Failure handling: Rehearse node and link failure recovery.
- Operability signals: Instrument every plane, not only devices.
