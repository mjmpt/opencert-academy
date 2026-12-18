---
id: vvfadm-l-2.2
exam: vmware-vvf-admin
exam_version: "2V0-16.25 Exam Guide, November 2026"
lang: en
objective_ids: [vmware-vvf-admin-2.2]
title: "Design and govern vSphere compute resources"
summary: Apply cluster scheduling, admission control, CPU and memory management, and live migration concepts to keep workloads stable.
scenario: A finance analytics cluster hosts both latency-sensitive reporting VMs and bursty batch jobs. Month-end processing triggers sluggish dashboards even though average CPU utilization appears moderate. The administrator must diagnose contention and configure compute policies properly.
sources:
  - url: https://blogs.vmware.com/cloud-foundation/2025/06/23/vsphere-in-vcf-9-0-whats-new/
    title: "What's New with vSphere in VMware Cloud Foundation 9.0?"
    checked: 2026-12-18
    expect: ["the minimum supported esx version that vcenter 9.0 can manage is esx 8.0", "clusters and hosts must use image-based lifecycle management", "vcenter version must be higher or equal to the target esx version"]
  - url: https://blogs.vmware.com/cloud-foundation/2025/07/15/vcf-edge-9-0-single-host-edge-site-deployment/
    title: "VCF Edge 9.0: Single Host Edge Site Deployment"
    checked: 2026-12-18
    expect: ["enable drs and ha", "select the esx image and complete the cluster creation", "provide the name for vds and configure the adapter"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
origin: ai-draft
---

## Scenario

During month-end close, the finance team submits a high-priority ticket reporting that interactive reporting dashboards pause for several seconds at a time. When the on-call administrator checks the cluster summary graph, average CPU usage sits near 55 percent and memory consumption looks well below the physical ceiling.

That gap between average metrics and user experience is a classic compute fundamentals problem. A cluster can show comfortable average utilization while individual VMs experience CPU ready wait times, NUMA node mismatches, or memory contention during simultaneous batch spikes. Resolving the ticket requires understanding how ESX schedules vCPUs, allocates memory, enforces resource controls, and balances workloads across hosts with vSphere DRS and vSphere HA.

## What you need to know

### CPU scheduling and right-sizing

Physical servers contain sockets, cores, and optional hyperthreads. The ESX CPU scheduler maps virtual CPUs (vCPUs) from running VMs onto physical logical processors. When multiple vCPUs are ready to run at the same moment but fewer physical cores are free, the scheduler places excess vCPUs in a wait queue measured as CPU ready time.

Oversizing VMs is one of the most common causes of high CPU ready time. Assigning 16 vCPUs to a reporting VM that only needs 4 forces the scheduler to coordinate more physical execution slots together, increasing co-scheduling delays and starving smaller workloads. Right-sizing VMs based on sustained demand and peak patterns reduces contention far more effectively than blindly adding hosts.

### Memory management and allocation states

ESX uses several mechanisms to maximize memory efficiency while protecting performance:

- Transparent page sharing and compression reduce memory pressure before extreme measures occur.
- Memory ballooning relies on the guest VMware Tools driver to reclaim idle guest memory cooperatively.
- Host-level swapping writes active VM pages to disk as a last resort when memory is severely overcommitted, causing severe latency spikes.

For latency-sensitive databases or reporting engines, administrators should track memory active, ballooning, and swapping counters rather than relying only on consumed memory. Setting an appropriate memory reservation guarantees physical RAM for a critical VM and eliminates disk swapping for the reserved portion, though excessive reservations consume cluster headroom and complicate failover planning.

### Resource controls: reservations, limits, and shares

vSphere offers three primary controls to shape compute delivery across resource pools and individual VMs. Each serves a distinct operational purpose and carries different risk during contention.

| Control | Operational meaning | Effect when cluster is idle | Effect during contention | Key risk |
|---|---|---|---|---|
| Reservation | Guaranteed minimum CPU or memory allocation | Reserved memory stays pinned for powered-on VMs | Protects workload performance floor | Blocks power-on or failover if free capacity is insufficient |
| Limit | Hard ceiling on CPU or memory consumption | Enforced even when host has abundant spare capacity | Caps workload regardless of cluster load | Artificial throttling creates mysterious slowdowns |
| Shares | Relative priority ratio (Low, Normal, High, Custom) | No restriction; VMs can use spare capacity | Allocates scarce cycles proportionally | Misconfigured ratios on resource pools can starve sibling VMs |

### Cluster services: vSphere DRS and vSphere HA

Two foundational cluster services turn independent hosts into a resilient compute pool. vSphere Distributed Resource Scheduler (DRS) continuously evaluates host load, VM demand, and placement rules. It uses vMotion to migrate running VMs across hosts without downtime so compute demand stays balanced and affinity or anti-affinity rules remain satisfied.

vSphere High Availability (HA) monitors host and VM health. If a physical server fails unexpectedly, vSphere HA restarts affected VMs on surviving hosts in the cluster. Admission control works with HA to reserve enough failover capacity so a declared number of host failures can be absorbed without running out of resources. Administrators should also understand EVC (Enhanced vMotion Compatibility), which masks newer CPU instruction sets so hosts with different CPU generations in the same cluster can live-migrate VMs safely.

### Affinity rules and maintenance workflows

Sometimes workloads should stay together or remain apart. VM-VM anti-affinity rules prevent two domain controllers or clustered database nodes from running on the same physical host, protecting application redundancy against a single server failure. Host affinity rules keep licensed software pinned to specific physical servers when vendor licensing tracks socket counts.

During a planned maintenance window, placing a host into Maintenance Mode triggers DRS to evacuate running VMs cleanly via vMotion. If a strict reservation, local datastore attachment, or unconnected ISO image blocks vMotion, the evacuation stalls until the administrator resolves the constraint. Checking those dependencies before the change window prevents failed patching schedules.

## How it works in practice

To resolve the finance analytics ticket cleanly, the administrator follows a disciplined troubleshooting sequence:

1. Check per-VM CPU ready time and CPU co-stop during the month-end batch window instead of relying on the cluster average graph.
2. Inspect memory ballooning, compression, and swap-out rates on the reporting VMs and batch workers.
3. Verify NUMA alignment and identify oversized VMs whose vCPU counts exceed both peak application demand and a single physical NUMA node where feasible.
4. Confirm no forgotten CPU or memory limits are capping the reporting VMs even when hosts have spare headroom.
5. Separate batch workloads and interactive reporting workloads using appropriate shares or dedicated resource pools, avoiding unnecessary hard limits.
6. Verify vSphere DRS automation level and confirm VM-VM anti-affinity rules keep redundant reporting nodes on separate hosts.
7. Validate vSphere HA admission control settings so surviving hosts can still support critical reservations after a single host failure.
8. Test changes during a controlled change window and record before-and-after ready time and dashboard latency metrics in the ticket.

## Common pitfalls

- Trusting average cluster CPU utilization while ignoring per-VM CPU ready time and co-stop spikes.
- Oversizing vCPU counts "just in case," which increases scheduling wait times across the entire host.
- Setting hard CPU or memory limits on production VMs to quiet noisy neighbors, causing throttling even when hosts are idle.
- Mixing unverified CPU generations in a cluster without EVC, blocking vMotion during maintenance or DRS balancing.
- Forgetting that high memory reservations reduce the effective failover capacity calculated by vSphere HA admission control.
- Leaving CD/DVD ISOs mounted or using local storage, which blocks automated DRS evacuation during Maintenance Mode.
- Placing both nodes of an HA application pair on the same physical host without an anti-affinity rule.

## Exam focus

- Differentiate reservations, limits, and shares, especially how limits behave when a host is idle.
- Explain why CPU ready time increases on oversized VMs even when average utilization looks modest.
- Identify the roles of vSphere DRS, vSphere HA, admission control, vMotion, and EVC in maintaining resilient clusters.
- Recognize memory reclamation order and why swapping causes severe latency compared with ballooning.
- Choose the correct affinity or anti-affinity rule type for redundancy versus licensing scenarios.

## Summary

Reliable compute performance depends on understanding how the ESX scheduler allocates physical cores and memory to VMs under load. Right-sizing vCPUs, monitoring CPU ready time and memory reclamation, and choosing shares over hard limits prevent artificial bottlenecks. Cluster services tie these controls together: DRS balances running workloads with vMotion, HA restarts VMs after host failures, admission control guards failover headroom, and EVC preserves migration compatibility across hardware generations.
