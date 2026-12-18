---
id: ncpmci-l-2.2
exam: nutanix-ncp-mci
exam_version: "NCP-MCI 7.5"
objective_ids: [ncpmci-2.2]
lang: en
title: "Perform storage container management"
summary: "Design, create, tune, and monitor AOS storage containers with appropriate replication factors, space-saving features, reservations, and advertised capacity limits."
scenario: "A multi-department cluster shows unexpected growth in one shared container. You must separate workloads into purpose-built containers, apply targeted optimization settings, and enforce capacity controls without disrupting running VMs."
origin: ai-draft
sources:
  - url: https://www.nutanix.com/products/volumes
    title: "Nutanix Volumes"
    checked: 2026-12-18
    expect: ["deduplication, compression, erasure coding", "thin provisioning", "block storage"]
  - url: https://www.nutanix.com/library/datasheets/nci-edge
    title: "Nutanix Cloud Infrastructure Edge"
    checked: 2026-12-18
    expect: ["tunable redundancy factor with choice of rf2 or rf3", "built-in data replication and recovery"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

An infrastructure team operates a six-node cluster hosting finance databases, virtual desktops, engineering build servers, and long-term log archives. All workloads were placed into the single default storage container during initial setup. After an engineering test filled disks with uncompressed temporary artifacts, finance teams raised concerns about shared storage contention. You need to redesign container policies, apply the right data-reduction features per workload type, and set clear guardrails for reservations and advertised capacity.

## What you need to know

### Role of storage containers in AOS

A storage container is a logical subset of the cluster's single distributed storage pool. Virtual machine disks (vDisks) and Volume Group disks reside inside containers. Containers do not carve rigid physical drives; instead, they carry data services policies such as replication factor, compression, deduplication, erasure coding, encryption, and capacity limits.

Using a handful of well-defined containers keeps operations simple while separating distinct data profiles. Avoid creating dozens of unnecessary one-VM containers, which increases administrative overhead without improving performance.

### Reserved capacity and advertised capacity

Containers support two important capacity guardrails:

- **Reserved Capacity:** Guarantees a minimum amount of physical space exclusively for that container so other containers cannot consume it. Over-reserving space across too many containers reduces flexibility and locks up usable pool capacity.
- **Advertised Capacity:** Places a logical ceiling on how much space a container reports as available to workloads or hypervisors. It acts as a soft quota to stop one department or runaway log job from consuming the entire cluster storage pool.

Monitor both container-level usage and overall pool utilization. Remember that advertised capacity does not physically isolate free space by itself; it limits what clients can write into that container.

### Choosing optimization settings per container

Match storage efficiency settings to the actual I/O pattern of the workloads inside each container:

- **Inline Compression:** Enabled by default on most general-purpose containers. It compresses incoming data blocks with minimal overhead and works reliably for databases, general VMs, and application servers.
- **Deduplication (Cache and On-Disk):** Best suited for highly repetitive data such as linked clones, persistent VDI desktops, or large pools of identical OS templates. Avoid enabling on-disk deduplication for unique, write-intensive databases where extra metadata overhead brings little space savings.
- **Erasure Coding (EC-X):** Calculates parity across stripes of cold, rarely overwritten data. It significantly improves usable capacity efficiency for archives, backup repositories, and long-term logs. Keep EC-X disabled on hot transactional database containers.

### Replication factor and RF3 container flexibility

On a cluster configured with cluster-level Redundancy Factor 2 (RF2), every container uses RF2. On a cluster with five or more nodes configured for Redundancy Factor 3 (RF3), administrators can choose either RF2 or RF3 on individual containers. This lets you protect mission-critical database containers with three copies while keeping test, dev, or archive containers on two copies to preserve usable storage.

Check available raw and usable capacity before converting a large existing container from RF2 to RF3. Creating an additional copy of every data block inside that container immediately consumes extra physical space across the cluster.

### Container maintenance and live adjustment

Most container policy changes, such as enabling compression, adjusting advertised capacity, or modifying replication factor, can be performed non-destructively in Prism Element while VMs stay online. Changes to compression or erasure coding apply to newly written data or during background Curator scans rather than instantly rewriting every historical block. Track actual savings over several Curator cycles before reporting final efficiency numbers to leadership.

When retiring an old container, verify that zero vDisks, Volume Groups, active ISO images, or remote replication mappings still reference it. Empty containers can be removed cleanly through Prism Element after confirming no backup policies target the container name. Always record the final container configuration table in your operations documentation so future administrators know why each container exists and which workloads belong inside it.

| Container profile | Replication factor | Compression | Deduplication | Erasure coding (EC-X) |
|---|---|---|---|---|
| Transactional Databases | RF2 or RF3 (cluster dependent) | Inline ON | OFF | OFF |
| General Production VMs | RF2 | Inline ON | Optional / OFF | OFF |
| VDI / Cloned Workloads | RF2 | Inline ON | ON | OFF |
| Cold Archive / Backups | RF2 | Inline ON | OFF | ON |
| Engineering Test/Dev | RF2 (with advertised cap) | Inline ON | OFF | OFF |

## How it works in practice

Execute a clean container redesign for the six-node cluster using this workflow:

1. Check the cluster redundancy factor (RF2 or RF3) and current free pool capacity in Prism Element.
2. Create dedicated containers matching workload profiles: `prod-db`, `prod-vm`, `vdi-clones`, `archive-cold`, and `eng-dev`.
3. Enable inline compression across all containers. Enable deduplication on `vdi-clones` only, and enable erasure coding (EC-X) on `archive-cold` only.
4. Configure an advertised capacity limit on `eng-dev` to prevent test jobs from exhausting shared cluster storage.
5. Set a modest reserved capacity on `prod-db` only if strict minimum space guarantees are mandated by the database SLA.
6. Confirm that container replication factors match business criticality and that the cluster retains sufficient free space for Curator rebuilds.
7. Migrate VM disks or future deployments into the appropriate container during scheduled change windows, then track storage reduction ratios in Prism over the following week.

## Common pitfalls

- **Creating a separate container for every single VM.** Container sprawl complicates policy management and capacity tracking without adding performance benefits.
- **Enabling EC-X on hot database containers.** Erasure coding targets cold data; hot random writes suffer unnecessary parity overhead.
- **Over-committing reserved capacity across containers.** Locking too much space into rigid reservations starves other healthy workloads of growth headroom.
- **Expecting instant space reclamation after enabling compression or EC-X.** AOS applies optimization to new writes and existing data gradually through background tasks.
- **Raising a container from RF2 to RF3 without checking free space.** Adding a third replica increases physical consumption sharply and can trigger low-space alerts.

## Exam focus

- Distinguish reserved capacity (guaranteed minimum) from advertised capacity (logical upper limit).
- Know which data-reduction features belong on databases, VDI, general VMs, and cold archives.
- Understand how cluster redundancy factor restricts or allows container-level RF2 and RF3 choices.
- Recognize that container policy changes take effect non-destructively, with background jobs optimizing existing data over time.

## Summary

- Storage containers apply logical data services policies inside the cluster's single distributed storage pool.
- Use reserved capacity sparingly for guarantees and advertised capacity as a guardrail against runaway growth.
- Apply inline compression broadly, deduplication for similar/cloned data, and erasure coding for cold archives.
- RF3 clusters let you mix RF2 and RF3 containers to balance resiliency against usable storage capacity.
- Monitor Curator space-reduction metrics over time after modifying container optimization settings.
