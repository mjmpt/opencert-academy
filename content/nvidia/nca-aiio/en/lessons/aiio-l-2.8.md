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

:::brief Scenario
Design reviewers use Ethernet, RoCE, InfiniBand, and NVLink as if they were four names for the same cable. The resulting bill of materials mixes incompatible expectations about loss, routing, and distance. Your protocol note must place each technology at its layer, state what it carries, and name the configuration companions each one needs in an AI fabric.
:::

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

:::predict Evidence: a RoCE job runs over Ethernet, but fabric counters show drops and collective throughput falls; the team has already confirmed the GPUs and NVLink domain are healthy. What should the administrator inspect first?
Inspect the Ethernet path loss and congestion configuration across adapters and switches, then compare relevant counters end to end. RoCE carries RDMA over Ethernet, so a healthy intra-node NVLink domain does not establish that the external fabric is correctly tuned.
:::

### Read a counter change in context

At 09:00 the overnight operator hands over a ticket with a screenshot of 82,000 dropped packets on a switch. Two training teams share the switch. One reports slower gradient exchanges from 08:55 onward. The other sees its usual completion times. The screenshot gives no sampling interval and identifies neither the traffic class nor the affected port. The total alone cannot date the loss or connect it to either job.

Ask for two readings from the same interface, including the last counter reset time. Suppose the first reading is 82,000 drops at 09:01 and the next is 82,120 at 09:03. That is 120 new drops over 120 seconds, or one per second on average. A second interface with a lifetime count of 500 might have recorded 300 of those drops in the same interval. The smaller total deserves attention if that interface actually carries the slow job. Neither number is a loss percentage. For that you also need an appropriate packet count for the same interval, direction and class.

Use the allocation record to map the slow workers to adapters. Follow their path through the switch ports and compare that path with the unaffected workers. If the drops belong to storage traffic on another port, keep the observation in the incident record but continue looking for a correlation on the training path. If the affected class accumulates drops during each exchange, ask the fabric owner to review queue occupancy, congestion signals and the approved traffic policy at both ends.

During a controlled repeat, hold worker placement and message sizes fixed. Capture the change in each counter alongside the duration of the same exchange. A faster second run with a different set of workers could have avoided the original path entirely. Record that distinction before accepting the change.

:::warning Common pitfalls
- **Treating all fast links as equivalent.** Layer and reach differ between technologies.
- **Assuming RoCE works on untuned Ethernet.** Loss behaviour must be engineered.
- **Comparing NVLink to switches.** One is intra system, the other is a fabric.
- **Configuring one host only.** Congestion settings must align across the system.
- **Ignoring subnet management.** InfiniBand fabrics need their managers healthy.
:::

:::exam-lens Exam focus
Identify the transport before interpreting a fabric alarm. For RoCE, map the relevant Ethernet interfaces, traffic class and queue behaviour. A clean local GPU interconnect does not establish that a remote exchange crosses the switches without loss. Compare counter changes with the affected job interval and distinguish traffic arriving at a congested queue from traffic discarded there. A switch-wide drop count alone cannot identify the affected application or the correct policy change. If the interface restarted during sampling, discard the interval and collect a fresh baseline before comparing counters.
:::

## Summary

- Ethernet as the base: Treat Ethernet as a family that needs AI tuning.
- InfiniBand as a fabric system: Choose InfiniBand as a complete fabric system.
- RDMA and RoCE: Pair RoCE with an engineered Ethernet loss policy.
- NVLink and intra system fabrics: Place NVLink inside the system boundary.
- Routing, congestion, and flow control: Configure congestion mechanisms end to end.
