---
id: aiio-l-1.6
exam: nca-aiio
exam_version: "not stated on the page"
objective_ids: [aiio-1.6]
lang: en
title: "Purpose and use cases of NVIDIA solutions"
summary: "Place DGX systems, HGX platforms, Grace CPUs, networking, DPUs, and software into the jobs each solution is built to do."
origin: ai-draft
sources:
  - url: https://www.nvidia.com/en-us/data-center/dgx-systems/
    title: "NVIDIA DGX Systems (NVIDIA)"
    checked: 2026-12-09
    expect: ["gpu", "training", "inference", "power", "cooling"]
  - url: https://docs.nvidia.com/networking/
    title: "NVIDIA Networking Documentation (NVIDIA Docs)"
    checked: 2026-12-09
    expect: ["data center", "dpu", "bluefield"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A buyer compares a DGX system, a bare GPU board in a custom server, and a cloud instance offer as if they were interchangeable units of GPU. The finance team wants one price per GPU while engineering warns about support, fabric, and software differences. You must write a solution map that assigns each NVIDIA offering to its intended job and states what the integrated system buys beyond the device itself.

## What you need to know

### Core ideas for this decision


**DGX systems as integrated platforms**: DGX systems package GPUs, CPUs, networking, storage paths, and software into a supported appliance for training and development. The premium over components buys validated pairing, support, and deployment speed rather than a different GPU chip. Buy DGX for a supported, ready platform.

**HGX boards as server building blocks**: HGX is a motherboard platform that integrates multiple GPUs with NVLink fabric for server makers to build accelerated systems. The buyer of an HGX based server takes on more integration and validation responsibility than the buyer of a finished DGX appliance. Buy HGX based servers when the vendor integrates them.

**Grace CPUs and Grace Hopper style designs**: Grace is an Arm based CPU family designed to pair closely with NVIDIA accelerators, feeding them efficiently and sharing memory coherence in combined designs. Its role is to remove host side bottlenecks for accelerator heavy nodes. Treat Grace as the host side of an accelerated node.

| Solution | Built for | Buyer responsibility |
|---|---|---|
| DGX appliance | Ready training platform | Site power, cooling, fabric fit |
| HGX server | Custom accelerated servers | Vendor integration and validation |
| Grace CPU designs | Accelerator fed nodes | Platform pairing choices |
| Networking | Node to node fabric | Topology and cabling design |
| BlueField DPU | Infrastructure offload | Service placement choices |

### How the pieces fit together

**Networking portfolio**: ConnectX adapters, Spectrum Ethernet switches, and InfiniBand products move data between nodes and storage at fabric speeds. Networking is sized as part of the AI system, because collective training operations spend much of their time waiting on the fabric when it is undersized. Size fabric for collective operations, not office traffic.

**BlueField DPUs and software**: BlueField data processing units offload networking, storage, and security functions from host CPUs and provide infrastructure services alongside the workload. The software stack that ships with these platforms, including CUDA, NIM, and enterprise AI software where licensed, is part of the solution rather than an afterthought. Count software and support in the solution price.

Exam questions on this topic reward sequencing. First identify what is actually visible, then choose the tool that owns that layer, then state the verification step. Distractors usually swap those steps: they reinstall a driver to fix a scheduling quota, restart a pod to fix a power cap, or check a single node to prove fabric health. If you can name the owner of each layer and the command that reads it, the correct option is usually the one that keeps those layers separate.
A second habit protects the conclusion: separate what the tool measured from what the workload experienced. Device counters, pod states, and switch ports each describe one layer, and the user visible symptom lives at the join between layers. Writing the claim at the correct layer prevents the classic overstatement where a healthy link is reported as a healthy job, or a ready pod is reported as a serving model. Exam scenarios reward that precision because distractors routinely promote evidence from the wrong layer.

### Reading evidence and choosing safely

Read output literally. Fields such as utilisation, memory used, temperature, power draw, and fault codes each answer a narrow question, and none of them answers the others. A healthy utilisation value can hide a memory shortage, a running pod can still return application errors, and a link up state proves only that one port negotiated. Match each field to the claim you are making in the ticket, and you will avoid overstating what a single command proved.
Documentation is part of the fix, not paperwork after it. The next engineer inherits the command, the before and after values, and the layer that moved, which is enough to reproduce the reasoning without repeating the incident. Keep screenshots out of the record when a field or a counter proves the point, and state the expected condition in advance so success is judged against a criterion rather than recognised by vibes after the fact.

A useful habit on a production estate is to print the current value before changing it and to keep that output with the ticket. Tools in this lesson are mostly read only while investigating, so a repeated check is cheap insurance. Where a command can modify state, state the target node, pod, device, or queue in full rather than relying on defaults, because schedulers, cron jobs, and rescue sessions often start somewhere unexpected. Prefer explicit names in scripts and job specifications, quote values that may contain spaces, and check the exit code of the previous command before chaining the next one. Those small habits prevent the classic accident where a relative assumption writes the fix to the wrong node or an untested setting reaches a healthy queue.

## How it works in practice

The inventory sketch records the layers a solution comparison must include. Two short host commands show the CPU side and the accelerator side that a per GPU price hides.

```bash
cat <<'EOF'
job: distributed-training
platform: dgx-hgx-class-node
fabric: infiniband-or-ethernet-sized-for-collectives
host-cpu: grace-or-x86-paired-to-accelerators
offload: bluefield-dpu-where-provided
software: cuda-libraries-frameworks
EOF
lscpu | head -n 5; nvidia-smi -L
```

The comparison in the ticket should be per supported training node, including fabric ports, host pairing, software, and support, not per device on a price list. A bare board can be the right choice for a vendor that integrates and supports the whole server, but it is not the same purchase as an appliance. Cloud instances move the integration to the provider while adding reservation and egress terms. Writing the solution map this way lets finance compare like with like and lets engineering state what support boundary each option creates.

## Common pitfalls

- **Comparing price per GPU only.** Fabric, host, software, and support decide the usable system.
- **Treating networking as an accessory.** Undersized fabric stalls expensive accelerators.
- **Ignoring the host CPU.** Starved hosts leave accelerator capacity idle.
- **Counting hardware without software.** Frameworks, libraries, and support are part of the delivered solution.
- **Assuming appliance means no site work.** Power, cooling, and rack readiness remain the buyer job.

## Exam focus

- For purpose and use cases of nvidia solutions, name the layer that owns the decision, such as hardware, driver, fabric, scheduler, or serving runtime, before choosing any tool or purchase.
- Distinguish what each metric proves on its own from the combination that supports the conclusion, and reject options that promote evidence from the wrong layer.
- Choose the mechanism that attacks the named bottleneck, whether that is device memory, fabric bandwidth, queueing, power, or model conversion, rather than the most powerful sounding option.
- State the verification command and the expected field or counter after the change, including the persistence or resubmission step where settings only apply to new work.
- Price decisions per useful outcome, such as per successful job, per served request, or per delivered training step, instead of per device or per port.

## Summary

- DGX systems as integrated platforms: Buy DGX for a supported, ready platform.
- HGX boards as server building blocks: Buy HGX based servers when the vendor integrates them.
- Grace CPUs and Grace Hopper style designs: Treat Grace as the host side of an accelerated node.
- Networking portfolio: Size fabric for collective operations, not office traffic.
- BlueField DPUs and software: Count software and support in the solution price.
