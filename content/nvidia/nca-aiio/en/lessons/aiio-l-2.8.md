---
id: aiio-l-2.8
exam: nca-aiio
exam_version: "not stated on the page"
objective_ids: [aiio-2.8]
lang: en
title: "Data center networking protocols and key concepts"
summary: "Explain Ethernet, InfiniBand, RDMA, RoCE, NVLink system concepts, routing, congestion, and lossless behaviour in data center fabrics."
origin: ai-draft
sources:
  - url: https://www.nvidia.com/en-us/networking/products/ethernet/
    title: "NVIDIA Ethernet Networking (NVIDIA)"
    checked: 2026-12-09
    expect: ["gpu", "inference", "ethernet", "power"]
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

Design reviewers use Ethernet, RoCE, InfiniBand, and NVLink as if they were four names for the same cable. The resulting bill of materials mixes incompatible expectations about loss, routing, and distance. Your protocol note must place each technology at its layer, state what it carries, and name the configuration companions each one needs in an AI fabric.

## What you need to know

### Core ideas for this decision


**Ethernet as the base**: Ethernet is the dominant data center LAN technology carrying IP traffic between servers, storage, and management systems, with switched topologies and VLAN segmentation. Modern AI Ethernet adds lossless and congestion features so RDMA style traffic can run over it, but those features must be configured rather than assumed. Treat Ethernet as a family that needs AI tuning.

**InfiniBand as a fabric system**: InfiniBand is a purpose built high speed fabric with its own adapters, switches, subnet management, and RDMA semantics designed for low latency collectives. Its strength is a coherent fabric system, and its cost is a separate skills and cabling regime from Ethernet. Choose InfiniBand as a complete fabric system.

**RDMA and RoCE**: Remote direct memory access lets hosts read and write remote memory without involving the remote CPU in each transfer, reducing latency and host overhead. RoCE carries RDMA semantics over Ethernet and therefore inherits the need for lossless or carefully managed Ethernet behaviour. Pair RoCE with an engineered Ethernet loss policy.

| Technology | Layer | Companions needed |
|---|---|---|
| Ethernet | Data center LAN | AI loss and congestion tuning |
| InfiniBand | Fabric system | Adapters, switches, subnet manager |
| RoCE | RDMA over Ethernet | Lossless engineered Ethernet |
| NVLink | Intra node interconnect | Matched processors and devices |

### How the pieces fit together

**NVLink and intra system fabrics**: NVLink connects GPUs and Grace class hosts inside a node or rack scale system with very high bandwidth, sitting below the network fabric in the hierarchy. It is a system interconnect rather than a general data center network, so its reach and purpose differ from switch based fabrics. Place NVLink inside the system boundary.

**Routing, congestion, and flow control**: AI fabrics combine routing or forwarding decisions with congestion notification, explicit queues, and pause based flow control to keep utilisation high without drops. Misaligned settings among adapters and switches turn these mechanisms into stalls, so they are configured as one system. Configure congestion mechanisms end to end.

Work in a fixed order: confirm the symptom, capture the current state with a read only command, make one small change, then repeat the same read only check to prove the state moved. That order matters because AI infrastructure reports different layers at once. A GPU can be present yet unused, a pod can be ready yet the training job can still fail, and a switch port can be up while the fabric route is wrong. Separating those layers prevents the common error of fixing the loudest symptom while leaving the cause untouched. Record the before and after output in the ticket, including the exact command, so a reviewer can reproduce the result without logging in again.
That discipline also applies to neighbouring systems. A change that looks local on one node can alter shared drivers, fabric settings, or scheduler policy for every job that follows, so the ticket record should name the blast radius before the change is approved. Prefer the narrowest reversible step, keep the previous values in the ticket, and re-run the identical read only check afterwards. When the result disagrees with expectation, the comparison itself becomes the evidence for the next step rather than a fresh guessing round.

### Reading evidence and choosing safely

Verification means more than seeing a zero exit code. Re-run the discovery command from the start of the ticket and compare fields, not just the headline. Check persistence where it matters: a driver setting that is not saved, a MIG profile that is not requested by the workload, or a route present only in one node will all pass a casual glance and fail later. Also check for side effects on the nearest neighbours, such as the other GPUs in the node, the other jobs in the queue, or the other tenants on the same fabric.
Capacity decisions deserve the same treatment. Record the assumption behind every number, such as batch size, precision, device draw, or request rate, so a reviewer can recompute the result when conditions change. Infrastructure that was sized for one model generation is routinely asked to carry the next, and the recorded assumptions are the only honest way to predict the impact. Put the assumption and the measurement source in the ticket together, never the bare conclusion alone.

A useful habit on a production estate is to print the current value before changing it and to keep that output with the ticket. Tools in this lesson are mostly read only while investigating, so a repeated check is cheap insurance. Where a command can modify state, state the target node, pod, device, or queue in full rather than relying on defaults, because schedulers, cron jobs, and rescue sessions often start somewhere unexpected. Prefer explicit names in scripts and job specifications, quote values that may contain spaces, and check the exit code of the previous command before chaining the next one. Those small habits prevent the classic accident where a relative assumption writes the fix to the wrong node or an untested setting reaches a healthy queue.

## How it works in practice

The layer sketch prevents the bill of materials error in the ticket. Each named technology answers a different question, so procurement can accept substitutes only within the same layer and role.

```bash
cat <<'EOF'
protocols:
  ethernet: ip-traffic-plus-tuned-rdma
  infiniband: coherent-fabric-system
  roce: rdma-semantics-over-ethernet
  nvlink: intra-node-high-bandwidth
EOF
```

Mixing layers produced the original confusion: switch ports were compared against intra node links, and RDMA was treated as a cable choice rather than a semantics plus loss policy choice. Once each technology sits at its layer, alternatives become comparable: Ethernet based RoCE against an InfiniBand fabric, for example, with the tuning and skills costs stated for each. NVLink then returns to its correct role inside the system, where it multiplies the value of the network fabric instead of replacing it. The protocol note should end with the chosen fabric, its loss policy, and its validation test.

## Common pitfalls

- **Treating all fast links as equivalent.** Layer and reach differ between technologies.
- **Assuming RoCE works on untuned Ethernet.** Loss behaviour must be engineered.
- **Comparing NVLink to switches.** One is intra system, the other is a fabric.
- **Configuring one host only.** Congestion settings must align across the system.
- **Ignoring subnet management.** InfiniBand fabrics need their managers healthy.

## Exam focus

- For data center networking protocols and key concepts, name the layer that owns the decision, such as hardware, driver, fabric, scheduler, or serving runtime, before choosing any tool or purchase.
- Distinguish what each metric proves on its own from the combination that supports the conclusion, and reject options that promote evidence from the wrong layer.
- Choose the mechanism that attacks the named bottleneck, whether that is device memory, fabric bandwidth, queueing, power, or model conversion, rather than the most powerful sounding option.
- State the verification command and the expected field or counter after the change, including the persistence or resubmission step where settings only apply to new work.
- Price decisions per useful outcome, such as per successful job, per served request, or per delivered training step, instead of per device or per port.

## Summary

- Ethernet as the base: Treat Ethernet as a family that needs AI tuning.
- InfiniBand as a fabric system: Choose InfiniBand as a complete fabric system.
- RDMA and RoCE: Pair RoCE with an engineered Ethernet loss policy.
- NVLink and intra system fabrics: Place NVLink inside the system boundary.
- Routing, congestion, and flow control: Configure congestion mechanisms end to end.
