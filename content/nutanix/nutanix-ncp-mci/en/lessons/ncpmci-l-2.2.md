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

:::brief Scenario
An infrastructure team operates a six-node cluster hosting finance databases, virtual desktops, engineering build servers, and long-term log archives. All workloads were placed into the single default storage container during initial setup. After an engineering test filled disks with uncompressed temporary artifacts, finance teams raised concerns about shared storage contention. You need to redesign container policies, apply the right data-reduction features per workload type, and set clear guardrails for reservations and advertised capacity.
:::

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

### Read capacity signals before changing container policy

Container design is a policy decision inside a shared storage pool. A container boundary can help assign data services and communicate ownership, but it does not create an independent disk shelf. This distinction matters when a team asks for isolation after a growth event. First identify what grew, when it grew, and whether the increase is physical consumption, logical provisioned capacity, or a reporting limit. A displayed advertised limit can be reached even while the pool has free space; conversely, unused advertised capacity does not mean physical capacity is reserved for that team.

In the six-node case, compare the engineering container's logical usage with pool consumption and recent write history. Check whether temporary build artifacts are retained after jobs finish, whether compression is active for new writes, and whether background optimization has had time to process older data. One explanation is that the workload is producing unique, already-compressed artifacts, so deduplication would offer little benefit. Another is that a policy is not enabled or the data has not yet been revisited by background work. The resolution differs: deleting approved temporary files addresses retention, while policy validation and later measurement address configuration. Do not promise immediate reclamation from a setting change.

Protect the database team by examining the actual I/O profile and recovery requirements. A high growth rate alone does not establish a need for RF3. Confirm cluster-level redundancy support, available capacity, and the service's protection objective. Increasing a container's redundancy consumes capacity and can create pressure during rebuild or maintenance. A reservation can guarantee a minimum for a selected workload, but reservations across every department reduce flexibility. Use one only when a documented requirement justifies the commitment. An advertised cap is suitable as a tenant guardrail, provided operators understand it is a logical ceiling rather than physical isolation.

Apply changes incrementally. Inventory vDisks and Volume Groups, identify owners, and plan new placements before moving workloads. Set a clear purpose for each container, such as database, VDI, general VM, archive, or engineering. Avoid excessive fragmentation into one container per VM because policy review and capacity reporting become harder. For each proposed feature, state the expected signal: compression ratio over time, duplicate block reduction for cloned desktops, or capacity improvement for cold data with erasure coding. Compare that signal with latency and free-space trends after the change.

If a container remains full after the advertised limit is raised, investigate the pool and workload rather than repeatedly increasing the limit. Check physical free space, resilience overhead, ongoing Curator activity, and whether another container is consuming capacity. A safe operating decision includes a rollback condition, an owner, and a threshold for pausing new deployments. That makes container management a measurable service control instead of a collection of hopeful toggles.

:::predict The engineering container reached its advertised cap while the storage pool still reports free capacity. Build artifacts grew sharply during the last two days. Which capacity control should be investigated first, and what does the evidence mean?
Investigate the advertised capacity limit first. It is a logical ceiling for that container, so reaching it can block writes even while the shared pool has free space. Separately review the artifact retention and physical pool trend; do not treat the cap as reserved capacity or assume a higher cap removes stored data.
:::

```oca-lab
{
  "id": "nutanix-ncpmci-22-container-capacity",
  "title": "Triage container growth",
  "type": "branch",
  "start": "cap",
  "nodes": {
    "cap": {
      "prompt": "The engineering container reports its advertised ceiling reached, while Prism still shows free pool capacity. What should the ticket owner verify first?",
      "choices": [
        {
          "label": "Raise the limit immediately because free pool capacity proves the container has unused reserved space.",
          "verdict": "avoid",
          "outcome": "A logical limit is mistaken for a reservation.",
          "explain": "Advertised capacity is a ceiling, not a physical reservation. Confirm the configured limit, workload owner, and artifact growth before changing it."
        },
        {
          "label": "Confirm the configured advertised limit and identify the recent artifact growth before proposing a change.",
          "verdict": "best",
          "outcome": "The blocking condition and workload cause are separated.",
          "explain": "The evidence can show whether the container hit a logical cap and whether retained build artifacts drove usage. Pool free space alone answers neither question.",
          "next": "policy"
        }
      ]
    },
    "policy": {
      "prompt": "The cap is correct for the team, and most growth is temporary build output. What is the best follow-up?",
      "choices": [
        {
          "label": "Enable deduplication for every container and report immediate capacity recovery.",
          "verdict": "avoid",
          "outcome": "An unverified optimization promise delays remediation.",
          "explain": "Unique build artifacts may not deduplicate, and existing data optimization is not necessarily immediate. The ticket evidence supports retention review first."
        },
        {
          "label": "Review approved artifact retention and cleanup, then monitor container and pool trends before revisiting the cap.",
          "verdict": "best",
          "outcome": "Growth is addressed at its source and measured.",
          "explain": "Removing approved transient data can reduce demand without weakening the guardrail. Trend review shows whether the configured ceiling remains appropriate."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Creating a separate container for every single VM.** Container sprawl complicates policy management and capacity tracking without adding performance benefits.
- **Enabling EC-X on hot database containers.** Erasure coding targets cold data; hot random writes suffer unnecessary parity overhead.
- **Over-committing reserved capacity across containers.** Locking too much space into rigid reservations starves other healthy workloads of growth headroom.
- **Expecting instant space reclamation after enabling compression or EC-X.** AOS applies optimization to new writes and existing data gradually through background tasks.
- **Raising a container from RF2 to RF3 without checking free space.** Adding a third replica increases physical consumption sharply and can trigger low-space alerts.
:::

:::exam-lens Exam focus
- Distinguish reserved capacity (guaranteed minimum) from advertised capacity (logical upper limit).
- Know which data-reduction features belong on databases, VDI, general VMs, and cold archives.
- Understand how cluster redundancy factor restricts or allows container-level RF2 and RF3 choices.
- Recognize that container policy changes take effect non-destructively, with background jobs optimizing existing data over time.
:::

## Summary

- Storage containers apply logical data services policies inside the cluster's single distributed storage pool.
- Use reserved capacity sparingly for guarantees and advertised capacity as a guardrail against runaway growth.
- Apply inline compression broadly, deduplication for similar/cloned data, and erasure coding for cold archives.
- RF3 clusters let you mix RF2 and RF3 containers to balance resiliency against usable storage capacity.
- Monitor Curator space-reduction metrics over time after modifying container optimization settings.
