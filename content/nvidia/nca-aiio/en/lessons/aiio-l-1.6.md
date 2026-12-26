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

:::brief Scenario
A buyer compares a DGX system, a bare GPU board in a custom server, and a cloud instance offer as if they were interchangeable units of GPU. The finance team wants one price per GPU while engineering warns about support, fabric, and software differences. You must write a solution map that assigns each NVIDIA offering to its intended job and states what the integrated system buys beyond the device itself.
:::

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

### Reading evidence and choosing safely

#### Case review: selecting a platform for a training team

A research group asks procurement for “eight GPUs with support.” The request includes a target to train a model, a deadline, and a weekly budget, but it does not say who will integrate the node or own the software stack. The first quote is a DGX system. A second quote is an HGX based server from an established system vendor. A third quote lists eight accelerator cards and generic rack servers. The device count is similar, but the support boundaries are not.

The team’s first explanation for the price gap is that the premium quote must contain faster GPUs. That claim is not supported by the quote. Compare the accelerator model and configuration before attributing a performance difference to the platform. Another explanation is that the lowest quote is equivalent because the cards have matching model names. It omits validation of the host, fabric, cooling, firmware, and the software image. Those omissions transfer work and risk to the buyer. A lower purchase price can therefore create a higher delivery cost when the team must reproduce a supported configuration itself.

Resolve the decision by mapping duties to products. DGX is a complete, supported platform for an organization that values an integrated deployment and a clear vendor support path. HGX is a multi-GPU building block; a system vendor integrates it into a server, and the buyer should identify which vendor owns node validation. A custom card-based system can be appropriate when the organization has the engineering capacity to qualify all components and accepts responsibility for the resulting configuration. None of these labels alone proves that a workload will meet its target.

The evidence needed to select among them is a workload profile, the required software and driver matrix, the network topology, rack power and cooling availability, and a written support statement. Estimate cost per completed training run, including engineering time and downtime exposure. If the team has no capacity to qualify firmware and fabric combinations, the integrated platform’s support boundary is material evidence. If it already operates a validated server fleet, a vendor-integrated HGX system may fit its process. This decision is about who supplies a tested system and who carries the integration responsibility, not just how many accelerators appear on the invoice.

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

:::warning Common pitfalls
- **Comparing price per GPU only.** Fabric, host, software, and support decide the usable system.
- **Treating networking as an accessory.** Undersized fabric stalls expensive accelerators.
- **Ignoring the host CPU.** Starved hosts leave accelerator capacity idle.
- **Counting hardware without software.** Frameworks, libraries, and support are part of the delivered solution.
- **Assuming appliance means no site work.** Power, cooling, and rack readiness remain the buyer job.
:::

:::exam-lens Exam focus
For a supported system and a custom build, ask who owns integration, qualification and recovery. Match each responsibility to an actual support term. A hardware quote alone says little about the time it will take the team to return a failed node to service.
:::

:::predict A team receives comparable accelerator counts in a supported DGX quote and a lower priced custom server quote, but it has no staff assigned to validate firmware, cooling, and fabric. Which evidence should decide whether the custom quote is truly lower cost?
Compare the delivered support and validation boundary, then include the engineering work and operational risk required to qualify the custom node. Matching accelerator names and counts do not establish equivalent systems. The custom option is only a defensible lower cost choice if the organization can validate and support the full configuration within its workload and availability requirements.
:::

## Summary

- DGX systems as integrated platforms: Buy DGX for a supported, ready platform.
- HGX boards as server building blocks: Buy HGX based servers when the vendor integrates them.
- Grace CPUs and Grace Hopper style designs: Treat Grace as the host side of an accelerated node.
- Networking portfolio: Size fabric for collective operations, not office traffic.
- BlueField DPUs and software: Count software and support in the solution price.
