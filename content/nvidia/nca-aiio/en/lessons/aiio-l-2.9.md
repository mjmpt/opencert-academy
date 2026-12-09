---
id: aiio-l-2.9
exam: nca-aiio
exam_version: "not stated on the page"
objective_ids: [aiio-2.9]
lang: en
title: "High speed network options and use cases"
summary: "Compare InfiniBand, tuned Ethernet with RoCE, NVLink tiers, and storage or management networks by use case and trade off."
origin: ai-draft
sources:
  - url: https://www.nvidia.com/en-us/networking/products/infiniband/
    title: "NVIDIA InfiniBand Networking (NVIDIA)"
    checked: 2026-12-09
    expect: ["gpu", "training", "infiniband", "ethernet"]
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

A procurement cycle asks for the fastest network and rejects every option that costs more than office switches. Training architects respond that the cheapest fabric makes accelerators idle. Your options paper must compare fabric choices by collective efficiency, distance, skills, and total cost, then recommend a tier the finance team can defend without stranding device investment.

## What you need to know

### Core ideas for this decision


**Scale up NVLink domains**: NVLink class interconnects create a high bandwidth domain inside a node or rack scale unit where devices share memory access paths at very low latency. Large domains reduce the need for network collectives across that boundary, at the price of system scale limits. Use NVLink domains to shrink network traffic.

**InfiniBand scale out fabrics**: InfiniBand fabrics deliver low latency RDMA collectives across many nodes as a coherent switched system with managed routing. They suit large tightly coupled training where step time is fabric sensitive and the operator accepts a dedicated fabric skill set. Choose InfiniBand for fabric sensitive training at scale.

**Ethernet with RoCE scale out**: Tuned Ethernet carrying RoCE reuses familiar switching and operations while engineering loss behaviour for RDMA traffic. Its appeal is operational continuity, and its risk is that untuned segments quietly degrade collectives. Choose tuned Ethernet when operations continuity matters.

| Option | Best at | Watch cost |
|---|---|---|
| NVLink domain | Intra system coupling | System scale boundary |
| InfiniBand | Large scale collectives | Dedicated fabric skills |
| Tuned Ethernet RoCE | Familiar operations | Tuning discipline |
| Separate storage plane | Dataset delivery | Extra ports and switches |

### How the pieces fit together

**Storage and management networks**: Parallel storage and management traffic need their own bandwidth and latency design, separate from the collective fabric budget. Sizing them as afterthoughts starves datasets and job control even when the accelerator fabric is excellent. Budget storage and management planes separately.

**Total cost framing**: The cheapest fabric is expensive when it idles accelerators that cost far more per hour. Options should be priced per successful training step at the target scale, including tuning labour and failure waste. Price fabrics per useful training step.

Start from the management plane the exam expects you to name correctly. Hardware, firmware, driver, container runtime, orchestrator, and application are related but they are not interchangeable, and each layer fails in its own way. When output disagrees, trust the layer closest to the symptom: check device state for a GPU symptom, check pod state for a scheduling symptom, and check fabric counters for a network symptom. Change one layer at a time, use the native tool for that layer, and avoid editing generated configuration directly when a command is provided to manage it.
A second habit protects the conclusion: separate what the tool measured from what the workload experienced. Device counters, pod states, and switch ports each describe one layer, and the user visible symptom lives at the join between layers. Writing the claim at the correct layer prevents the classic overstatement where a healthy link is reported as a healthy job, or a ready pod is reported as a serving model. Exam scenarios reward that precision because distractors routinely promote evidence from the wrong layer.

### Reading evidence and choosing safely

When you verify, look for three agreements: the submitted configuration says what you intended, the running system reports the same value, and the user visible behaviour matches the ticket. Many AI settings are read once at job start, so a correct file with a stale job looks broken until the job is resubmitted, while a running setting that was never saved looks fixed until the next allocation. Naming which of those three agreements failed tells you whether to edit, resubmit, or restart, instead of repeating the same command and hoping the output changes.
Documentation is part of the fix, not paperwork after it. The next engineer inherits the command, the before and after values, and the layer that moved, which is enough to reproduce the reasoning without repeating the incident. Keep screenshots out of the record when a field or a counter proves the point, and state the expected condition in advance so success is judged against a criterion rather than recognised by vibes after the fact.

A useful habit on a production estate is to print the current value before changing it and to keep that output with the ticket. Tools in this lesson are mostly read only while investigating, so a repeated check is cheap insurance. Where a command can modify state, state the target node, pod, device, or queue in full rather than relying on defaults, because schedulers, cron jobs, and rescue sessions often start somewhere unexpected. Prefer explicit names in scripts and job specifications, quote values that may contain spaces, and check the exit code of the previous command before chaining the next one. Those small habits prevent the classic accident where a relative assumption writes the fix to the wrong node or an untested setting reaches a healthy queue.

## How it works in practice

The arithmetic charges idle accelerator time to the fabric decision. A fabric that raises busy fraction from the lower figure to the higher one pays for itself in device hours before any other benefit is counted.

```bash
python3 - <<'PY'
# Illustrative: fabric that idles accelerators raises cost per step
device_rate=4.0; busy=0.55
print('effective device rate at 55 percent busy:', round(device_rate/busy,2))
print('effective device rate at 90 percent busy:', round(device_rate/0.90,2))
PY
```

The procurement framing error was comparing switch prices against a budget line while the cost sat inside accelerator hours. Once the options paper prices each fabric by cost per successful step at target scale, the ranking changes and the finance discussion becomes concrete. InfiniBand and tuned Ethernet then compete on delivered efficiency and operational fit rather than on cable price, while NVLink domains shrink the traffic either fabric must carry. Storage and management planes complete the design, because a fast collective fabric fed by slow storage still starves the job.

## Common pitfalls

- **Buying the cheapest switches.** Idle accelerators cost more than the saving.
- **Treating NVLink as the whole fabric.** Scale out traffic still needs a network.
- **Assuming Ethernet needs no tuning.** RoCE performance depends on loss engineering.
- **Forgetting storage planes.** Dataset delivery can bound the job.
- **Benchmarking at small scale.** Fabric rankings change as jobs span nodes.

## Exam focus

- For high speed network options and use cases, name the layer that owns the decision, such as hardware, driver, fabric, scheduler, or serving runtime, before choosing any tool or purchase.
- Distinguish what each metric proves on its own from the combination that supports the conclusion, and reject options that promote evidence from the wrong layer.
- Choose the mechanism that attacks the named bottleneck, whether that is device memory, fabric bandwidth, queueing, power, or model conversion, rather than the most powerful sounding option.
- State the verification command and the expected field or counter after the change, including the persistence or resubmission step where settings only apply to new work.
- Price decisions per useful outcome, such as per successful job, per served request, or per delivered training step, instead of per device or per port.

## Summary

- Scale up NVLink domains: Use NVLink domains to shrink network traffic.
- InfiniBand scale out fabrics: Choose InfiniBand for fabric sensitive training at scale.
- Ethernet with RoCE scale out: Choose tuned Ethernet when operations continuity matters.
- Storage and management networks: Budget storage and management planes separately.
- Total cost framing: Price fabrics per useful training step.
