---
id: oci-l-1.1
exam: oracle-1z0-1072-26
exam_version: "validated against Oracle Cloud Infrastructure 2026"
objective_ids: [oci-1.1]
lang: en
title: "Choosing OCI Compute shapes, hosts, and capacity models"
summary: "Select between virtual machines, bare metal servers, dedicated virtual machine hosts, flexible shapes, and on-demand, preemptible, or reserved capacity in Oracle Cloud Infrastructure."
origin: ai-draft
sources:
  - url: https://docs.oracle.com/iaas/Content/Compute/Concepts/computeoverview.htm
    title: "Overview of the Compute Service (Oracle)"
    checked: 2026-12-30
    expect: ["Overview of the Compute Service"]
  - url: https://docs.oracle.com/iaas/Content/Compute/References/computeshapes.htm
    title: "Compute Shapes (Oracle)"
    checked: 2026-12-30
    expect: ["Compute Shapes"]
  - url: https://docs.oracle.com/iaas/Content/Compute/Concepts/dedicatedvmhosts.htm
    title: "Dedicated Virtual Machine Hosts (Oracle)"
    checked: 2026-12-30
    expect: ["Dedicated Virtual Machine Hosts"]
  - url: https://docs.oracle.com/iaas/Content/Compute/Concepts/preemptible.htm
    title: "Preemptible Instances (Oracle)"
    checked: 2026-12-30
    expect: ["Preemptible Instances"]
  - url: https://docs.oracle.com/iaas/Content/Compute/Tasks/reserve-capacity.htm
    title: "Capacity Reservations (Oracle)"
    checked: 2026-12-30
    expect: ["Capacity Reservations"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Monday morning capacity ticket
A healthcare analytics team has three separate compute requests queued for the same region. An API tier needs 6 OCPUs and 48 GB of memory per node, a regulated clinical database requires single-tenant physical hardware isolation for VMs, and an overnight batch parser needs short-lived compute capacity that can absorb sudden termination. Treating all three workloads as generic on-demand VMs either breaks compliance rules or leaves resources underutilized.
:::

## Virtual machines, bare metal, and dedicated hosts

Oracle Cloud Infrastructure (OCI) Compute runs workloads on two core instance models: **bare metal** instances and **virtual machines (VMs)**. A bare metal instance gives your tenancy an entire physical server with no hypervisor layer managed by Oracle. You get direct access to all physical CPU cores, memory, and local NVMe storage (on DenseIO shapes), which suits high-performance computing, large databases, or workloads that require running your own hypervisor or forbid multi-tenant hardware sharing.

A **virtual machine** runs on multi-tenant physical hosts managed by Oracle's hypervisor. VMs isolate tenants logically at the hypervisor boundary while allowing fast provisioning and flexible sizing. Most web tiers, microservices, and enterprise application servers run on VMs because they scale quickly and do not require an entire physical server.

When compliance or software licensing rules forbid sharing a physical host with other OCI tenancies, yet you still want multiple smaller VMs instead of one large bare metal server, use a **Dedicated Virtual Machine Host (DVMH)**. A dedicated virtual machine host allocates an entire single-tenant physical server to your tenancy, and OCI runs the hypervisor so you can place multiple VM instances on that dedicated host.

| Compute model | Hypervisor managed by Oracle | Physical isolation | Typical use case |
|---|---|---|---|
| **Standard VM** | Yes | Multi-tenant host | Web apps, APIs, general enterprise tiers |
| **Bare Metal (BM)** | No | Single-tenant physical server | HPC, non-virtualized workloads, custom hypervisors |
| **Dedicated VM Host (DVMH)** | Yes | Single-tenant physical server | Regulated VMs, core-based BYOL licensing requiring physical isolation |

:::exam-lens Choosing between BM and DVMH
On 1Z0-1072-26 scenarios, look closely at whether the team needs **zero hypervisor overhead** or **multiple VMs isolated on private hardware**. Direct hardware access without an Oracle hypervisor points to a **bare metal** shape. Running separate VM instances on a single-tenant physical server for regulatory or licensing rules points to a **Dedicated Virtual Machine Host**.
:::

## Flexible shapes and processor architectures

In OCI, a **shape** defines the number of CPUs, amount of memory, network bandwidth, and maximum VNICs or storage attachments allocated to an instance. Legacy fixed shapes bundle fixed CPU and memory ratios, whereas **flexible shapes** (`*.Flex`) let you choose the exact number of OCPUs and memory (in GB) independently within the shape's supported limits.

Knowing how OCI defines an **OCPU** across processor architectures prevents sizing errors:

- **x86 processors (AMD and Intel)**: Each OCPU represents one physical core with two hardware threads, so **1 OCPU equals 2 vCPUs** (`VM.Standard.E4.Flex`, `VM.Standard.E5.Flex`, `VM.Standard3.Flex`, `VM.Optimized3.Flex`).
- **Arm processors (Ampere Altra)**: Each OCPU represents one physical core with a single thread and no simultaneous multithreading, so **1 OCPU equals 1 vCPU** (`VM.Standard.A1.Flex`).
- **Shape families**: Standard shapes (`Standard`) balance compute, memory, and network for general workloads; Dense I/O shapes (`DenseIO`) include locally attached NVMe SSDs for high-IOPS databases and clustered file systems; GPU shapes (`GPU`) accelerate AI training and rendering; HPC shapes (`HPC`) target tightly coupled parallel jobs with cluster networking.

Flexible shapes also support vertical resizing without rebuilding the instance from scratch. You can change the OCPU count or memory allocation of a flexible VM (or switch between compatible shapes within the same processor family) by stopping the instance, editing its shape configuration, and starting it again. Keep in mind that network bandwidth scales proportionally with the number of allocated OCPUs on flexible shapes, so reducing OCPUs also lowers maximum NIC throughput.

:::warning Processor family changes during resize
Changing an instance from an AMD flexible shape such as `VM.Standard.E4.Flex` to an Arm shape such as `VM.Standard.A1.Flex` is not an in-place resize. Operating system binaries and drivers compiled for x86_64 cannot boot on Arm64. Plan cross-architecture moves as new deployments from architecture-matched images.
:::

## Capacity types: on-demand, preemptible, and reserved

Once you pick a shape, you choose how OCI provisions and guarantees the underlying physical capacity. OCI offers three primary capacity types for standard compute workloads:

1. **On-demand capacity**: The default model. You pay for running compute capacity by the second with no long-term commitment. Capacity comes from the shared regional pool in your chosen availability domain. If an availability domain runs tight on a specialized shape during peak regional demand, an on-demand launch or scale-out request can fail with an out-of-host-capacity error.
2. **Preemptible instances**: Run on spare OCI capacity at a lower rate than on-demand instances, with the trade-off that OCI can reclaim the capacity whenever needed elsewhere. Before terminating a preemptible instance, OCI emits an `instancepreemptionaction` event through the **OCI Events** service **2 minutes** before termination begins. Workloads using preemptible instances must handle sudden interruption, such as stateless batch workers, CI runners, or checkpointed rendering jobs.
3. **Capacity reservations**: Guarantee compute capacity in advance within a specific **availability domain** for a specific shape (or up to five instance configurations per reservation). When an application or disaster-recovery runbook cannot tolerate an out-of-capacity error during failover or a scheduled traffic surge, launching instances against an existing capacity reservation draws from your guaranteed pool.

Understanding what cannot be combined with capacity reservations and preemptible instances is tested frequently:

| Feature or constraint | On-demand | Preemptible | Capacity reservation |
|---|---|---|---|
| **Capacity guarantee** | Best effort from pool | None (reclaimable) | Guaranteed in chosen AD |
| **Interruption notice** | Planned maintenance only | 2-minute Events notice | Planned maintenance only |
| **Compatible with DVMH** | Yes | No | No |
| **Compatible with bare metal** | Yes | No | Yes |
| **Compatible with burstable VMs** | Yes | No | No |
| **Unused capacity charges** | No | No | Yes (billed while reserved) |

Preemptible instances cannot run on bare metal shapes, burstable instances, or dedicated virtual machine hosts, and they cannot use capacity reservations. Likewise, capacity reservations apply to VM and bare metal shapes in a specific availability domain, not to preemptible instances or dedicated virtual machine hosts.

:::predict Predict before checking: you create a capacity reservation for 10 `VM.Standard.E5.Flex` instances in AD-1, launch 6 instances against it, and then stop 2 of those instances without terminating them. How many unused slots remain available in the reservation for new launches?
Only **4** slots remain unused. In OCI, a **stopped** instance launched against a capacity reservation continues to hold its reserved capacity so it is guaranteed to start again. Capacity returns to the unused reservation pool only when the instance is **terminated**.
:::

## Inspecting shapes and reservations with the OCI CLI

Administrators verify available shapes and inspect capacity reservations directly from the OCI CLI before automating deployments. The commands below list available VM shapes in a compartment and inspect an existing capacity reservation's used and available counts.

```bash
# List compute shapes available in a compartment and availability domain
oci compute shape list \
  --compartment-id ocid1.compartment.oc1..exampleuniqueID \
  --availability-domain "Uocm:PHX-AD-1" \
  --output table

# Create a compute capacity reservation in a specific availability domain
oci compute capacity-reservation create \
  --compartment-id ocid1.compartment.oc1..exampleuniqueID \
  --availability-domain "Uocm:PHX-AD-1" \
  --display-name "prod-api-ad1-res" \
  --instance-reservation-configs '[{"instanceShape":"VM.Standard.E5.Flex","reservedCount":6,"instanceShapeConfig":{"ocpus":4,"memoryInGBs":32}}]'

# Inspect used vs available capacity on an existing reservation
oci compute capacity-reservation get \
  --capacity-reservation-id ocid1.capacityreservation.oc1.phx.exampleuniqueID
```

Notice the `--availability-domain` parameter on `capacity-reservation create`. Because capacity reservations hold physical hardware inside one availability domain, you cannot share a single capacity reservation across AD-1 and AD-2. High-availability architectures that span multiple availability domains create separate reservations in each target availability domain.

## Putting the Monday ticket together

Returning to the healthcare analytics team's three requests, each workload maps to a distinct compute choice rather than one default template:

- **API tier (6 OCPUs, 48 GB RAM)**: Deploy a flexible VM shape such as `VM.Standard.E5.Flex` or `VM.Standard.E4.Flex`. If the API tier scales horizontally during known clinical reporting hours or fails over across ADs, pair it with an AD-scoped capacity reservation in each target availability domain.
- **Regulated clinical database**: Place the database VMs on a **Dedicated Virtual Machine Host** if policy requires single-tenant physical servers while keeping OCI-managed VM lifecycle, or choose a **Bare Metal** shape if the database software requires direct access to physical hardware with zero hypervisor layer.
- **Overnight batch parser**: Configure **preemptible instances** for stateless worker nodes and attach an OCI Events rule listening for `instancepreemptionaction` so workers drain current tasks and flush checkpoints within the 2-minute notice window.

Matching shape flexibility, physical isolation, and capacity guarantees to each workload keeps compute predictable during regional demand spikes while avoiding unused hardware commitments where workloads can tolerate interruption.
