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

## Scenario

A training proposal lists eight accelerators per node and a headline memory figure, then stalls when the first large job cannot load its dataset fast enough and checkpoints fill the local disk. The purchase assumed the accelerator was the whole node. Your requirements sheet must cover memory per device, aggregate bandwidth, host feeding capacity, storage for datasets and checkpoints, and the fabric that joins nodes.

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

Exam questions on this topic reward sequencing. First identify what is actually visible, then choose the tool that owns that layer, then state the verification step. Distractors usually swap those steps: they reinstall a driver to fix a scheduling quota, restart a pod to fix a power cap, or check a single node to prove fabric health. If you can name the owner of each layer and the command that reads it, the correct option is usually the one that keeps those layers separate.
A second habit protects the conclusion: separate what the tool measured from what the workload experienced. Device counters, pod states, and switch ports each describe one layer, and the user visible symptom lives at the join between layers. Writing the claim at the correct layer prevents the classic overstatement where a healthy link is reported as a healthy job, or a ready pod is reported as a serving model. Exam scenarios reward that precision because distractors routinely promote evidence from the wrong layer.

### Reading evidence and choosing safely

Read output literally. Fields such as utilisation, memory used, temperature, power draw, and fault codes each answer a narrow question, and none of them answers the others. A healthy utilisation value can hide a memory shortage, a running pod can still return application errors, and a link up state proves only that one port negotiated. Match each field to the claim you are making in the ticket, and you will avoid overstating what a single command proved.
Documentation is part of the fix, not paperwork after it. The next engineer inherits the command, the before and after values, and the layer that moved, which is enough to reproduce the reasoning without repeating the incident. Keep screenshots out of the record when a field or a counter proves the point, and state the expected condition in advance so success is judged against a criterion rather than recognised by vibes after the fact.

A useful habit on a production estate is to print the current value before changing it and to keep that output with the ticket. Tools in this lesson are mostly read only while investigating, so a repeated check is cheap insurance. Where a command can modify state, state the target node, pod, device, or queue in full rather than relying on defaults, because schedulers, cron jobs, and rescue sessions often start somewhere unexpected. Prefer explicit names in scripts and job specifications, quote values that may contain spaces, and check the exit code of the previous command before chaining the next one. Those small habits prevent the classic accident where a relative assumption writes the fix to the wrong node or an untested setting reaches a healthy queue.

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

## Common pitfalls

- **Counting devices without memory maths.** Training state, not weights alone, decides fit.
- **Ignoring the input pipeline.** Starved accelerators idle while hosts struggle to load data.
- **Treating checkpoints as small files.** Checkpoint size and write rate belong in storage sizing.
- **Buying devices for a weak fabric.** Collective waits erase the gain from more devices.
- **Skipping node validation.** Integration faults appear under load, not in a parts list.

## Exam focus

- For hardware requirements for ai training use cases, name the layer that owns the decision, such as hardware, driver, fabric, scheduler, or serving runtime, before choosing any tool or purchase.
- Distinguish what each metric proves on its own from the combination that supports the conclusion, and reject options that promote evidence from the wrong layer.
- Choose the mechanism that attacks the named bottleneck, whether that is device memory, fabric bandwidth, queueing, power, or model conversion, rather than the most powerful sounding option.
- State the verification command and the expected field or counter after the change, including the persistence or resubmission step where settings only apply to new work.
- Price decisions per useful outcome, such as per successful job, per served request, or per delivered training step, instead of per device or per port.

## Summary

- Accelerator memory per device: Budget full training state per device.
- Aggregate compute and bandwidth: Balance device count with fabric bandwidth.
- Host feeding capacity: Size host and storage so devices stay fed.
- Dataset and checkpoint storage: Plan storage throughput for epochs and checkpoints.
- Node level integration and support: State who validates the whole node.
