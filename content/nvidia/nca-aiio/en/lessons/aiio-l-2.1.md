---
id: aiio-l-2.1
exam: nca-aiio
exam_version: "not stated on the page"
objective_ids: [aiio-2.1]
lang: en
title: "Hardware requirements for AI training use cases"
summary: "Identify accelerator count and memory, host CPU and RAM, storage, fabric, power, and support requirements for training nodes."
origin: ai-draft
sources:
  - url: https://www.nvidia.com/en-us/data-center/dgx-h100/
    title: "NVIDIA DGX H100 (NVIDIA)"
    checked: 2026-12-09
    expect: ["gpu", "training", "cooling", "power"]
  - url: https://www.nvidia.com/en-us/data-center/dgx-systems/
    title: "NVIDIA DGX Systems (NVIDIA)"
    checked: 2026-12-09
    expect: ["gpu", "training", "inference", "power", "cooling"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A training proposal lists eight accelerators per node and a headline memory figure, then stalls when the first large job cannot load its dataset fast enough and checkpoints fill the local disk. The purchase assumed the accelerator was the whole node. Your requirements sheet must cover memory per device, aggregate bandwidth, host feeding capacity, storage for datasets and checkpoints, and the fabric that joins nodes.
:::

## What you need to know

### Core ideas for this decision

**Accelerator memory per device**: Model parameters, gradients, optimiser state, and activations together decide per device memory demand, and sharding strategies spread that state across devices when one device cannot hold it. Headline memory marketing figures must be converted into this training state budget before purchase. Budget full training state per device.

**Aggregate compute and bandwidth**: Training throughput depends on device count, memory bandwidth, and the interconnect fractions of time spent computing versus communicating. A node with strong devices on a weak fabric can spend its budget waiting for collectives. Balance device count with fabric bandwidth.

**Host feeding capacity**: CPUs, RAM, and local storage must load batches and write checkpoints without starving accelerators. Input pipeline bottlenecks commonly present as low GPU utilisation with busy hosts, which misdirects blame toward the devices. Size host and storage so devices stay fed.

| Requirement | Sized by | Symptom when short |
|---|---|---|
| Device memory | Training state per device | Out of memory at batch growth |
| Fabric bandwidth | Collective traffic | Low utilisation at scale |
| Host feeding | Data loading rate | Devices idle waiting |
| Storage bandwidth | Epoch reads, checkpoints | Slow starts and saves |
| Power and cooling | Node draw under load | Throttling or trips |

### How the pieces fit together

**Dataset and checkpoint storage**: Training reads large datasets repeatedly and writes checkpoints that can rival dataset size, so storage bandwidth and capacity are training requirements rather than office IT details. Parallel filesystems and fast local tiers exist for this access pattern. Plan storage throughput for epochs and checkpoints.

**Node level integration and support**: Validated nodes arrive with paired drivers, firmware, cooling, and cabling, while hand built nodes transfer that integration work to the buyer. The support boundary should be written into the requirement, because debugging integration faults consumes the same staff the hardware was meant to save. State who validates the whole node.

### Reading evidence and choosing safely

#### Case review: accelerators wait while the first job stalls

A proposed training node has eight accelerators and a memory total that appears to exceed the model’s parameter size. The first run loads slowly, accelerator utilization stays low during input phases, and checkpoint writes extend the job window. One reviewer says the node needs more GPUs. Another says the fabric is undersized. The dashboard’s low utilization alone cannot choose between them.

Separate the evidence by stage. Low device utilization while the host is busy and input queues are empty points toward data loading, CPU preparation, or storage. Long waits during collectives across nodes point toward fabric capacity, topology, or placement. A model that cannot fit its parameters, gradients, optimizer state, and activations on each participating device raises a memory question, even when aggregate memory across the node looks large. These are competing explanations with different remedies; a larger accelerator count may worsen cost without addressing any of them.

The job trace in this case shows that accelerator work proceeds once batches arrive, while host threads remain occupied decoding data. Storage throughput falls during checkpoint writes, and the model state fits the configured per-device allocation. The strongest explanation is therefore host and storage feeding capacity, not a device-memory shortage or collective fabric ceiling. Confirm this by correlating input wait, host utilization, storage throughput, checkpoint duration, and device activity over the same timeline. Do not compare counters from different runs without noting batch size and checkpoint cadence.

The requirements revision should specify host cores and RAM for the input pipeline, a storage tier with adequate read and write behavior for the observed workload, and reserved capacity for checkpoints. It should still document per-device memory assumptions, interconnect topology, power, cooling, and the vendor responsible for integration. A successful adjustment is measured by completed training steps and successful jobs, not a peak utilization screenshot. Retain the original trace and the changed settings so the team can determine whether the new node balance improved useful work. This approach treats the node as a coordinated system: accelerator capacity, host preparation, memory, storage, fabric, and operations all contribute to delivered training throughput.

## How it works in practice

The commands sample the three capacities that jointly limit training: device memory in use, host memory headroom, and filesystem space for data and checkpoints. Run them during a representative job, not on an idle node.

```bash
nvidia-smi --query-compute-apps=pid,process_name,used_memory --format=csv
free -h
df -h /data /checkpoint 2>/dev/null || df -h
cat <<'EOF'
budget: params + gradients + optimiser + activations per device
EOF
```

In the stalled proposal, the device count looked sufficient while the host and storage figures were missing from the sheet entirely. The sampled output would have shown accelerators waiting during data loading and checkpoint writes consuming the local tier. Adding those lines changes the purchase from a device list into a node design with a fabric and storage budget. It also gives acceptance testing a concrete checklist: a node is ready when a representative job model sustains utilisation with the planned dataset and checkpoint pattern.

:::warning Common pitfalls
- **Counting devices without memory maths.** Training state, not weights alone, decides fit.
- **Ignoring the input pipeline.** Starved accelerators idle while hosts struggle to load data.
- **Treating checkpoints as small files.** Checkpoint size and write rate belong in storage sizing.
- **Buying devices for a weak fabric.** Collective waits erase the gain from more devices.
- **Skipping node validation.** Integration faults appear under load, not in a parts list.
:::

:::exam-lens Exam focus
Size for the busiest training phase. Check whether model state and activations fit together, then trace how quickly storage and the CPU can supply the next batch. A job that alternates between productive computation and input stalls can leave expensive accelerators idle even with ample memory.
:::

:::predict A training node shows low accelerator utilization during batch loading, but device memory fits the full training state and collective waits are brief. Host decoding threads are saturated and storage throughput drops during checkpoint writes. Which requirement should the team investigate first?
Investigate host feeding and storage capacity first. The timeline links idle accelerator periods to saturated decoding and slow checkpoint I/O, while the memory and collective evidence weakens the device-memory and fabric explanations. Size the host and storage path against the measured workload, then repeat the same trace after a controlled change.
:::

## Summary

- Accelerator memory per device: Budget full training state per device.
- Aggregate compute and bandwidth: Balance device count with fabric bandwidth.
- Host feeding capacity: Size host and storage so devices stay fed.
- Dataset and checkpoint storage: Plan storage throughput for epochs and checkpoints.
- Node level integration and support: State who validates the whole node.
