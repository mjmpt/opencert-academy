---
id: ocif-l-2.1
exam: oracle-1z0-1085-26
exam_version: "validated against Oracle Cloud Infrastructure 2026"
objective_ids: [ocif-2.1]
lang: en
title: "Compute basics: VMs, bare metal, dedicated hosts, and shapes"
summary: "Compare OCI Compute instance types, processor architectures, flexible shapes, and capacity options such as preemptible and burstable VMs."
origin: ai-draft
sources:
  - url: https://docs.oracle.com/iaas/Content/Compute/Concepts/computeoverview.htm
    title: "Overview of the Compute Service (Oracle)"
    checked: 2026-12-30
    expect: ["Overview of the Compute Service", "bare metal"]
  - url: https://docs.oracle.com/iaas/Content/Compute/References/computeshapes.htm
    title: "Compute Shapes (Oracle)"
    checked: 2026-12-30
    expect: ["Compute Shapes", "OCPU"]
  - url: https://docs.oracle.com/iaas/Content/Compute/Concepts/dedicatedvmhosts.htm
    title: "Dedicated Virtual Machine Hosts (Oracle)"
    checked: 2026-12-30
    expect: ["Dedicated Virtual Machine Hosts"]
  - url: https://docs.oracle.com/iaas/Content/Compute/Concepts/preemptible.htm
    title: "Preemptible Instances (Oracle)"
    checked: 2026-12-30
    expect: ["Preemptible Instances"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Monday capacity intake ticket
An engineering team migrating three workloads into OCI asks for standard virtual machines across the board. The first workload is a web API needing 4 OCPUs and 32 GB of memory, the second is an internal security scanner that requires running a custom hypervisor directly on hardware, and the third is a compliance database whose software license prohibits sharing physical hosts with external customers while still needing multiple isolated VMs. Assigning one compute model to all three fails either compliance or cost targets.
:::

## Virtual machines, bare metal, and dedicated VM hosts

**OCI Compute** lets you provision and manage compute hosts across three core infrastructure isolation models:

1. **Virtual Machine (VM)**: An independent computing environment running on top of an Oracle-managed hypervisor on multi-tenant physical hardware. VMs provision in seconds, support flexible sizing, and fit most web servers, API backends, microservices, and development environments.
2. **Bare Metal (BM)**: A dedicated physical server allocated entirely to your tenancy with **no Oracle-managed hypervisor**. You receive direct access to physical CPU cores, memory, and local NVMe drives (when using Dense I/O shapes). Bare metal suits workloads that cannot tolerate hypervisor overhead, require hundreds of cores or massive memory, or need to run a customer-managed hypervisor.
3. **Dedicated Virtual Machine Host (DVMH)**: A single-tenant physical server reserved exclusively for your tenancy, on which **Oracle manages the hypervisor** so you can launch multiple isolated VM instances on that private hardware. DVMH meets strict regulatory isolation rules or per-socket/per-core Bring Your Own License (BYOL) software agreements without sacrificing VM density.

| Compute model | Who manages the hypervisor | Hardware sharing | Best-fit workloads |
|---|---|---|---|
| **Virtual Machine (VM)** | Oracle | Multi-tenant physical host | Web apps, APIs, microservices, general enterprise tiers |
| **Bare Metal (BM)** | Customer (optional; none by default) | Single-tenant physical server | HPC, non-virtualized workloads, custom hypervisors |
| **Dedicated VM Host (DVMH)** | Oracle | Single-tenant physical server | Regulated VMs, core-based licensing needing physical isolation |

:::exam-lens Choosing between Bare Metal and Dedicated VM Hosts
Exam scenarios on `ocif-2.1` frequently contrast **Bare Metal** and **Dedicated Virtual Machine Host**. When a question asks for **zero hypervisor overhead** or **direct physical hardware access**, choose **Bare Metal**. When a question requires running **multiple separate VMs on single-tenant hardware** to satisfy licensing or compliance isolation, choose **Dedicated Virtual Machine Host**.
:::

## Compute shapes, OCPUs, and flexible sizing

In OCI, a **shape** is a template that determines the number of CPUs, amount of memory, network bandwidth, and maximum VNICs or storage attachments allocated to an instance. OCI offers both legacy fixed shapes and modern **flexible shapes** (`*.Flex`).

With a **flexible shape** (such as `VM.Standard.E4.Flex`, `VM.Standard.E5.Flex`, `VM.Standard3.Flex`, `VM.Optimized3.Flex`, or `VM.Standard.A1.Flex`), you specify the exact number of OCPUs and memory (in GB) independently within the shape's allowed ratio. This avoids paying for oversized fixed tiers when an application needs high memory with moderate CPU, or high CPU with modest memory.

Understanding OCI's **OCPU** metric across CPU vendors prevents sizing mistakes:

- **x86 processors (AMD and Intel)**: Each OCPU corresponds to one physical core with two hardware threads (simultaneous multithreading enabled), so **1 OCPU equals 2 vCPUs**.
- **Arm processors (Ampere Altra)**: Each OCPU corresponds to one physical core running a single thread, so **1 OCPU equals 1 vCPU**.

OCI groups compute shapes into workload-oriented families:

- **Standard (`Standard`)**: Balanced CPU, memory, and network bandwidth for general-purpose enterprise workloads across AMD, Intel, and Ampere Arm processors.
- **Dense I/O (`DenseIO`)**: Includes locally attached high-speed NVMe SSDs for big data, high-transaction databases, and distributed file systems requiring extreme local disk throughput.
- **Optimized (`Optimized`)**: High processor frequency and memory bandwidth built for HPC, financial modeling, and compute-intensive batch jobs.
- **GPU (`GPU`)**: Equipped with NVIDIA GPUs for AI/ML training, inference, graphics rendering, and scientific simulation.

Flexible shapes also support **vertical scaling (resizing)**. You can stop an instance, increase or decrease its OCPUs and memory within the same processor family, and restart it without rebuilding the operating system disk. Note that maximum network bandwidth scales proportionally with allocated OCPUs on flexible shapes.

:::warning Cross-architecture resizes are not supported in place
You cannot resize an existing x86 instance (such as `VM.Standard.E5.Flex`) directly into an Arm instance (`VM.Standard.A1.Flex`) because operating system kernels and compiled binaries differ between x86_64 and Arm64. Plan processor architecture changes as fresh deployments using an architecture-matched image.
:::

## Specialized VM options: burstable, preemptible, and capacity reservations

Beyond standard on-demand billing, OCI provides specialized capacity and CPU profiles to cut costs or guarantee availability:

- **Burstable Instances**: Designed for workloads that stay mostly idle (such as build agents, low-traffic CMS sites, or dev environments) and spike briefly. You pick a baseline CPU utilization (such as 12.5% or 50% of allocated OCPUs) at lower cost, and the instance bursts up to 100% of allocated OCPUs whenever host capacity allows.
- **Preemptible Instances**: Run on spare OCI capacity at lower cost, with the condition that OCI can reclaim the hardware when regional demand rises. OCI sends an `instancepreemptionaction` event **2 minutes** before terminating a preemptible instance. Ideal for fault-tolerant batch jobs, rendering nodes, and stateless worker queues.
- **Capacity Reservations**: Reserve compute capacity in advance inside a specific **Availability Domain** for critical disaster-recovery failovers or planned traffic surges, ensuring instances launch without out-of-capacity errors.
- **Confidential Computing**: Encrypts data in memory during runtime using hardware-based memory encryption (such as AMD SEV) so neither the host hypervisor nor physical operators can inspect guest RAM.

| Compute option | Cost vs standard on-demand | Availability / interruption behavior | Typical use case |
|---|---|---|---|
| **On-demand VM** | Standard per-second rate | Runs until stopped or terminated | Production APIs, ERP tiers, databases |
| **Burstable VM** | Lower rate tied to CPU baseline | Always running; bursts above baseline best-effort | Dev/test, low-utilization web apps |
| **Preemptible VM** | Discounted capacity rate | Reclaimed with 2-minute notice when needed | Stateless batch, CI workers, rendering |
| **Capacity Reservation** | Billed for reserved slots (used or unused) | Guaranteed capacity inside chosen AD | DR standby, predictable traffic spikes |

:::predict A stateless image-processing pipeline processes queued thumbnails from Object Storage and checkpoints progress every 30 seconds. The team wants the lowest possible OCI compute cost and can tolerate sudden node termination. Which capacity model fits best?
**Preemptible instances** fit best. Because workers are stateless and checkpoint frequently, they can handle OCI's 2-minute preemption warning cleanly while reducing compute spend compared to standard on-demand VMs.
:::

## Inspecting shapes and instance lifecycle states

In OCI Compute, an instance transitions through clear lifecycle states (`PROVISIONING`, `RUNNING`, `STOPPING`, `STOPPED`, `TERMINATING`, `TERMINATED`). Understanding billing across states matters on Foundations questions:

- **Stopped VMs**: When you stop a standard VM, OCI pauses compute billing for OCPUs and memory on standard flexible VM shapes (whereas attached Boot Volumes and Block Volumes continue accruing storage charges, and Bare Metal or DVMH hosts may keep host billing unless terminated).
- **Terminated instances**: Permanently releases compute capacity and optionally deletes the attached Boot Volume unless you check the option to preserve the boot volume for later recovery or cloning.

Returning to the Monday intake ticket: the web API runs on a `VM.Standard.E5.Flex` virtual machine, the custom-hypervisor security scanner runs on a **Bare Metal** shape, and the core-licensed compliance database runs inside isolated VMs on a **Dedicated Virtual Machine Host**.
