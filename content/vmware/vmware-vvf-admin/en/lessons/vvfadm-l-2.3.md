---
id: vvfadm-l-2.3
exam: vmware-vvf-admin
exam_version: "2V0-16.25 Exam Guide, November 2026"
lang: en
objective_ids: [vmware-vvf-admin-2.3]
title: "Understand VMware storage fundamentals and vSAN options"
summary: Compare VMFS, NFS, vSAN OSA, and vSAN ESA architectures, storage policies, and fault domain design in VVF 9.0.
scenario: A retail company is refreshing an aging fiber-channel cluster while adding a new edge site that will run hyperconverged NVMe storage. The storage lead must explain datastore options, vSAN deprecation notices, and policy-based resilience in VVF 9.0.
sources:
  - url: https://blogs.vmware.com/cloud-foundation/2025/06/17/announcing-availability-of-vsan-9-0/
    title: "Modernize Storage with VMware vSAN in VMware Cloud Foundation 9.0"
    checked: 2026-12-18
    expect: ["modernize storage with vmware vsan", "vmfs and nfs datastore types", "vvols will be deprecated beginning with vvf/vcf 9.0"]
  - url: https://blogs.vmware.com/cloud-foundation/2026/10/16/why-vsan-esa-only-supports-nvme-solid-state-storage-devices/
    title: "Why vSAN ESA Only Supports NVMe Solid State Storage Devices"
    checked: 2026-12-18
    expect: ["support of vsan osa on all-flash configurations continues", "deprecation of hybrid clusters in vsan osa was announced in the vcf 9.0 release notes"]
  - url: https://blogs.vmware.com/cloud-foundation/2026/06/12/modernize-with-virtualized-storage/
    title: "Modernize with Virtualized Storage"
    checked: 2026-12-18
    expect: ["vSAN uses these policies to define the storage characteristics", "tolerance of a single failure", "policies are not static"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
origin: ai-draft
---

## Scenario

A retail organization operates two different environments. The primary data center runs existing Fibre Channel arrays presenting shared VMFS datastores, while a planned regional fulfillment site has no external SAN hardware and intends to deploy NVMe-only hyperconverged servers. During the architecture review, one engineer proposes migrating everything onto vVols and keeping hybrid spinning-disk vSAN nodes from an older lab.

The storage lead must clarify current VVF 9.0 storage support before procurement approves hardware. That means contrasting traditional external storage (VMFS and NFS) with software-defined vSAN architectures, flagging important deprecation notices in version 9.0, and explaining how Storage Policy-Based Management (SPBM) governs availability and performance without static LUN carving.

## What you need to know

### Traditional external datastores: VMFS and NFS

External storage remains a core part of VVF 9.0 environments. VMFS (Virtual Machine File System) is a clustered block file system formatted on top of Fibre Channel, iSCSI, or NVMe-oF LUNs. Multiple ESX hosts mount the same VMFS datastore concurrently using distributed locking so live migration and HA restarts work smoothly across cluster members.

NFS (Network File System) provides file-level shared storage over standard IP networking. In NFS datastores, the external storage array handles the underlying file system and exposes mount points to ESX hosts. Both VMFS and NFS datastore types remain fully supported for VVF clusters that rely on dedicated external arrays.

### Key VVF 9.0 deprecation notices

Architectural decisions must account for current lifecycle announcements. First, vVols will be deprecated beginning with VVF/VCF 9.0, so teams designing greenfield clusters should not standardize new long-term deployments on vVols. Second, the deprecation of hybrid clusters in vSAN OSA was announced in the VCF 9.0 release notes, while support of vSAN OSA on all-flash configurations continues. Reviewing deprecation notices before ordering hardware prevents expensive rework shortly after deployment.

### vSAN OSA versus vSAN ESA

VMware vSAN pools local storage devices inside ESX hosts into a single shared datastore managed through policies. Version 9.0 supports two distinct vSAN architectures: Original Storage Architecture (OSA) and Express Storage Architecture (ESA).

| Storage option | Underlying media / transport | Resilience model | Best operational fit | Key 9.0 consideration |
|---|---|---|---|---|
| VMFS | Block LUNs over FC, iSCSI, or NVMe-oF | Managed by the external array (RAID, snapshots) | Existing SAN investments and large external block arrays | Supported core datastore type |
| NFS | File shares over Ethernet/IP | Managed by the external NAS array | Simple IP-based shared storage and array-side snapshots | Supported core datastore type |
| vSAN OSA (All-Flash) | Disk groups (cache tier + capacity tier) | Object-based SPBM policies (FTT, RAID) | Existing all-flash vSAN hardware refreshing in place | All-flash supported; hybrid deprecated |
| vSAN ESA | NVMe-only single-tier storage pool | High-efficiency object storage pool with native RAID-5/6 and snapshots | New hyperconverged deployments needing NVMe performance | Only supports NVMe solid-state devices |

vSAN ESA removes the rigid cache-and-capacity disk group boundary used in OSA. Every NVMe drive contributes to a single unified storage pool for both performance and capacity, simplifying device replacement and improving efficiency when paired with RAID-5/6 erasure coding and space-saving features.

### Storage Policy-Based Management (SPBM)

Unlike traditional LUN-based provisioning where every VM on a datastore inherits the same RAID level, vSAN uses storage policies to define storage characteristics per VM or per virtual disk. A policy declares requirements such as Failures to Tolerate (FTT), failure tolerance method (mirroring vs. erasure coding), encryption, and IOPS limits.

For example, a policy declaring tolerance of a single failure (FTT=1) ensures data remains accessible even if one physical host or discrete storage device fails. Crucially, policies are not static. Administrators can edit a policy or assign a new policy to a running VM when business requirements change, and vSAN orchestrates the underlying object reconfiguration online without downtime.

### Fault domains and capacity planning

By default, each ESX host acts as an independent fault domain in vSAN. If a cluster spans multiple server racks and a top-of-rack switch failure could take down several hosts at once, administrators group hosts inside the same rack into a named fault domain. That instructs vSAN to place mirror components and witness objects across separate racks rather than placing two copies inside the same physical rack.

Capacity planning must always account for slack space and policy overhead. RAID-1 mirroring with FTT=1 consumes twice the raw capacity of the stored data. Administrators also preserve operational slack space so vSAN can rebuild missing objects automatically after a host failure without running out of free capacity across surviving nodes.

## How it works in practice

The storage lead translates these fundamentals into a concrete storage plan covering both retail sites:

1. Keep the primary data center on its supported external VMFS block arrays while planning phased modernization, verifying datastore connectivity and multipathing across all hosts.
2. Remove vVols from the greenfield design proposal because vVols will be deprecated beginning with VVF/VCF 9.0.
3. Eliminate hybrid spinning-disk nodes from the fulfillment site hardware bill of materials because hybrid vSAN OSA is deprecated in version 9.0.
4. Select validated NVMe-only servers for the fulfillment site so the new hyperconverged cluster can deploy vSAN ESA directly.
5. Design vSAN fault domains that align with physical server racks and power distribution units so a single rack outage never removes more than one copy of critical data.
6. Create standardized SPBM policies for production databases, general-purpose VMs, and non-critical test workloads rather than applying one uniform policy to every disk.
7. Document capacity overhead and rebuild slack space before purchasing drives so the cluster stays healthy during host maintenance or unexpected drive failures.
8. Test policy updates on a non-production VM first to verify resynchronization network traffic stays within normal latency limits.

## Common pitfalls

- Designing new greenfield clusters around vVols despite deprecation beginning with VVF/VCF 9.0.
- Ordering spinning-disk hybrid drives for new vSAN OSA clusters when hybrid clusters are deprecated in 9.0.
- Attempting to deploy vSAN ESA on SATA or SAS SSDs; ESA strictly requires NVMe solid-state devices.
- Confusing host-level raw capacity with usable capacity after FTT mirroring overhead and required rebuild slack space.
- Forgetting to configure fault domains when hosts span multiple racks sharing single top-of-rack switches.
- Assuming storage policies are permanent after deployment instead of updating SPBM policies online as workload criticality shifts.

## Exam focus

- Compare VMFS, NFS, vSAN OSA (all-flash), and vSAN ESA in terms of hardware requirements and architecture.
- Recall key 9.0 deprecation notices: vVols deprecated beginning with VVF/VCF 9.0, and hybrid vSAN OSA deprecated while all-flash OSA continues.
- Explain why vSAN ESA only supports NVMe solid-state storage devices.
- Understand how SPBM policies enforce FTT, mirroring versus erasure coding, and online policy changes.
- Know when to configure rack-level fault domains to protect against correlated hardware failures.

## Summary

VVF 9.0 supports both traditional external datastores (VMFS and NFS) and software-defined vSAN clusters. Administrators must align designs with version 9.0 lifecycle updates: avoid new vVols and hybrid vSAN OSA builds, use all-flash configurations for existing OSA clusters, and deploy NVMe-only hardware for vSAN ESA. Using Storage Policy-Based Management (SPBM) with well-planned fault domains and slack space lets teams adapt resilience and performance per workload without disruptive LUN migrations.
