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

:::brief Scenario
A cluster passes single node benchmarks with excellent numbers and then delivers a fraction of that performance on multi node jobs. Storage reads contend with checkpoint writes, and management traffic shares links with collectives. Your redesign note must separate traffic planes, place storage tiers deliberately, and state how the cluster behaves when a node or link fails mid job.
:::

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

### Inspect a recovery rehearsal

A storage team proposes spreading checkpoint writes over ten minutes. Before accepting the new schedule, ask the training owner to restore a complete checkpoint from the trial. A fast write from one worker cannot establish that every required shard belongs to the same training step. Record the selected step, the time the final shard became available and the first successful step after restart. Compare lost work and restart time against the recovery target alongside the change in collective latency.

:::warning Common pitfalls
- **Benchmarking one node and buying a cluster.** Multi node behaviour is a fabric property.
- **Converging all traffic by default.** Bursts in one plane can starve the others.
- **One storage tier for everything.** Read bursts and checkpoint writes need separate sizing.
- **No failure rehearsal.** Untested restart paths fail during real incidents.
- **Counters on devices only.** Plane level signals localise slowdowns faster.
:::

:::exam-lens Exam focus
Draw the path from a worker to its checkpoint target and mark every segment also used by collective traffic. Separate logical networks can still share a physical uplink. If checkpoint writes slow training, compare the same worker group with and without a scheduled write. A test that changes worker placement and write timing together leaves two plausible explanations. A good acceptance record includes both training throughput and the age of the newest recoverable checkpoint. Deferring writes indefinitely can make the throughput chart look better while exposing the team to a larger recovery loss. For a recovery test, record how many steps must be repeated after the most recent usable checkpoint.
:::

## Case review: choose topology and plane boundaries from observed contention

A cluster team plans to add a second training cohort. The current cohort slows during checkpoint windows, while job submission and monitoring also become sluggish. One proposal is to buy more compute nodes. Another is to place every traffic type on the existing high speed fabric and increase its port count. The first proposal does not address shared links; the second assumes bandwidth alone removes contention. Evidence from a normal training period shows stable collective timing. During checkpoint bursts, storage write latency and collective step duration rise together. Management service response time also rises, but its packets use a separate interface on only half the nodes. This pattern points to both data-plane contention and inconsistent management connectivity, not simply insufficient accelerator count.

Separate measurements by phase. Record collective duration, storage throughput and latency, management request latency, and link counters during steady training and checkpoint periods. Map each flow to its path and verify which nodes have the intended interfaces. If collective time rises while storage writes saturate a shared link, separate the storage path or schedule checkpoints to limit interference. If management is slow only on nodes missing the designated path, correct the incomplete plane design. If neither condition is present and collectives remain slow, revisit topology against the communication pattern before purchasing ports.

The resolution is a design change with explicit ownership: training fabric carries collective traffic, storage paths carry dataset and checkpoint I/O, and management connectivity remains reachable during data-plane maintenance. Physical separation is useful when isolation and predictable performance justify its cost. Sharing can be acceptable when capacity, QoS, failure behaviour, and monitoring are deliberately engineered and verified. Do not claim that logical labels alone isolate traffic. The acceptance record should show a representative collective and checkpoint running together, counters for every shared link, and management access tested during the same window. This makes the choice auditable and avoids treating a topology drawing as operational proof.

```oca-lab
{
  "id": "nca-aiio-25b-plane-contention",
  "type": "branch",
  "title": "Resolve checkpoint contention",
  "prompt": "Trace the observed slowdown to the affected path before selecting a topology change.",
  "start": "evidence",
  "nodes": {
    "evidence": {
      "prompt": "Collectives slow only during checkpoint writes. Storage latency rises, and counters show both flows using one saturated uplink. What should the design team evaluate?",
      "choices": [
        {"label": "Add accelerator nodes to increase compute capacity.", "verdict": "avoid", "outcome": "The measured shared path remains the bottleneck", "explain": "The slowdown aligns with storage and collective traffic saturating one uplink. More compute adds demand without resolving the observed contention."},
        {"label": "Evaluate a separate storage path or controlled checkpoint scheduling, then test both flows together with link counters.", "next": "acceptance", "verdict": "best", "outcome": "The proposed change targets the measured interaction", "explain": "The evidence identifies a shared data path during checkpoint activity. Testing concurrent representative traffic verifies whether isolation or scheduling protects collective progress."}
      ]
    },
    "acceptance": {
      "prompt": "A revised drawing labels training, storage, and management networks, but the acceptance test has not run. What evidence is still required?",
      "choices": [
        {"label": "Accept the design because each plane has a name and a diagram.", "verdict": "avoid", "outcome": "Documentation is mistaken for operational isolation", "explain": "Labels do not show the actual paths, contention behaviour, or management reachability during maintenance. Exercise the planned traffic and inspect counters."},
        {"label": "Run a representative collective with checkpoint traffic, inspect each shared link, and verify management access during the same window.", "verdict": "best", "outcome": "Plane behaviour is demonstrated under load", "explain": "Concurrent traffic tests the design condition that caused the incident. Management access during the window confirms that operational control remains available."}
      ]
    }
  }
}
```

:::predict Checkpoint writes coincide with higher storage latency and collective slowdown on a saturated shared uplink. What should the team test?
Test a separate storage path or controlled checkpoint scheduling with representative concurrent traffic and link counters. The timing and saturation point to shared-path contention; adding compute would not address it.
:::

## Summary

- Topology choices: Match topology to collective patterns.
- Plane separation: Separate planes or engineer the sharing.
- Storage tiers in operation: Size tiers for read and write bursts separately.
- Failure handling: Rehearse node and link failure recovery.
- Operability signals: Instrument every plane, not only devices.
