---
id: ncpmci-l-1.4
exam: nutanix-ncp-mci
exam_version: "NCP-MCI 7.5"
objective_ids: [ncpmci-1.4]
lang: en
title: "Configure cluster storage"
summary: "Configure AOS storage pools, storage optimization features, redundancy factor settings, and Nutanix Unified Storage services to meet capacity and performance goals."
scenario: "A capacity review reveals that several database and archive workloads share the same default storage settings. You must optimize cluster storage configuration, evaluate compression and erasure coding tradeoffs, and plan space for upcoming block and file workloads."
origin: ai-draft
sources:
  - url: https://www.nutanix.com/products/volumes
    title: "Nutanix Volumes"
    checked: 2026-12-18
    expect: ["block storage", "deduplication, compression, erasure coding", "iscsi"]
  - url: https://www.nutanix.com/library/datasheets/nus
    title: "Nutanix Unified Storage (NUS)"
    checked: 2026-12-18
    expect: ["block, file, and object storage", "s3-compatible, smb, or nfs and iscsi protocols", "software-defined data services platform"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
During a quarterly review, a storage administrator notices usable capacity dropping faster than projected. The cluster hosts transactional SQL databases, virtual desktop clones, and long-term compliance archives. Every workload currently uses the same storage container defaults, and an upcoming project will add external iSCSI clients via Nutanix Volumes and SMB shares via Nutanix Files. You need to explain how AOS organizes storage, choose appropriate optimization settings, and keep enough reserve capacity for safe rebuilds.
:::

## What you need to know

### Storage pools, containers, and data resiliency

Nutanix AOS aggregates the physical SSD, NVMe, and HDD devices across all nodes in a cluster into a single distributed storage pool. Administrators do not carve traditional hardware RAID LUNs. Instead, they create logical storage containers inside that pool and apply policies such as compression, deduplication, erasure coding, and replication factor at the container level.

Data resiliency is governed by both the cluster redundancy factor and the container replication factor. A cluster configured for RF2 supports containers using RF2. A cluster configured for RF3 supports containers using either RF2 or RF3, allowing administrators to protect critical databases with three copies while keeping less sensitive workloads on two copies to preserve usable space. Keep resiliency headroom in mind: usable capacity is always smaller than raw installed capacity because replicas and rebuild reserve consume physical space.

### Storage optimization: compression, deduplication, and erasure coding

AOS provides three core space-reduction techniques, each suited to specific workload profiles:

- **Compression:** Reduces the physical size of data blocks using inline or post-process algorithms. Inline compression works well for most general-purpose virtual machines, databases, and file workloads with low CPU overhead.
- **Deduplication:** Eliminates duplicate data blocks across workloads or within clones. It delivers the strongest savings for high-similarity environments such as VDI clones or repeated template images. Avoid enabling heavy deduplication indiscriminately on unique, rapidly changing databases or already compressed media where metadata overhead outweighs savings.
- **Erasure coding (EC-X):** Calculates parity across stripes of cold or write-once data blocks to increase usable storage capacity compared to full mirroring. Because EC-X operates on cold data, it fits archive, backup, and log-retention containers much better than random write-heavy transactional workloads.

Before turning on every optimization toggle at once, review the workload's read/write pattern and check Nutanix recommendations for the AOS release. Measure savings in Prism after enablement rather than guessing final compression ratios.

### Storage tiering and SSD performance considerations

In hybrid clusters combining SSD and HDD tiers, AOS automatically keeps hot, frequently accessed data in the fast SSD tier and tiers colder data down to HDDs. In all-flash or all-NVMe clusters, performance scales more uniformly across nodes without mechanical disk bottlenecks. Always monitor SSD usage and latency metrics in Prism, because if the hot working set exceeds available SSD capacity, reads and writes can spill to slower tiers and raise application latency.

### Nutanix Unified Storage (NUS) integration

Beyond VM virtual disks, AOS supports Nutanix Unified Storage (NUS) to present block, file, and object storage from the same platform. Nutanix Volumes provides scale-out iSCSI block storage using Volume Groups for clustered databases, physical servers, or containers. Nutanix Files delivers SMB and NFS file shares, and Nutanix Objects delivers S3-compatible object storage.

When planning cluster storage for NUS, configure the cluster Data Services IP (DSIP) address so external iSCSI initiators have a stable target address. Confirm whether the workload requires separate containers, quotas, or snapshot schedules so file and block workloads do not starve critical VM storage of space or IOPs.

### Reserved capacity and rebuild space

Never run a Nutanix cluster close to 100 percent utilization. AOS needs free space to rebuild data replicas automatically if a node or disk fails. As available capacity shrinks, the cluster enters warning and critical thresholds, and rebuild resilience degrades. Establish operational alerts at conservative thresholds (for example, 70 percent warning and 80 percent critical, aligned with your site policy) and trigger capacity expansion reviews early.

| Storage capability | Best-fit workload | Key tradeoff or requirement |
|---|---|---|
| Compression | General VMs, databases, and logs | Strong overall savings with modest CPU cost |
| Deduplication | VDI, cloned templates, repeated data | High metadata/RAM requirement on unique random writes |
| Erasure Coding (EC-X) | Cold archives, backups, write-once data | Higher usable ratio; not ideal for hot random writes |
| Replication Factor 2 (RF2) | Standard production workloads | Survives 1 node or disk failure; lower overhead |
| Replication Factor 3 (RF3) | Critical enterprise workloads | Requires 5+ nodes; survives 2 concurrent failures |
| Nutanix Volumes (iSCSI) | Clustered DBs and external block clients | Requires Data Services IP and proper network sizing |

## How it works in practice

Use this structured approach to configure and optimize cluster storage for mixed workloads:

1. Inspect the current cluster storage summary in Prism Element: review raw capacity, usable capacity, resiliency status, SSD/HDD tier usage, and Data Services IP configuration.
2. Separate workloads into clear container profiles: transactional databases, general VMs, VDI/clones, and cold archive/backup data.
3. Configure container settings intentionally. Enable inline compression broadly, reserve deduplication for high-similarity workloads, and reserve erasure coding (EC-X) for cold or archive containers.
4. Set optional container reservations or advertised capacity limits where required to prevent one team's runaway logs from consuming the entire storage pool.
5. Configure the Data Services IP address and create Volume Groups for any iSCSI block clients needing Nutanix Volumes access, granting initiator access strictly by IQN or CHAP policy.
6. Set up capacity alerts in Prism Central and verify that the cluster maintains enough free space to complete a node rebuild safely.

Review space-reduction metrics one week after migration to confirm that observed compression, deduplication, and EC-X ratios match design expectations.

### Match a capacity symptom to its cause

The quarterly report combines three workloads, so a single utilization number is not enough to justify a cluster-wide policy. Break down the trend by container and workload owner. Compare raw and usable capacity, replica overhead, snapshot growth, thin provisioning commitments, and observed data reduction. Capacity can rise because the business added data, because snapshots are retained longer, because a workload changed its write pattern, or because a feature is not producing the expected savings. These explanations lead to different actions. Record the interval and baseline for every comparison.

For the SQL database, examine latency alongside write volume, hot working set, and the cluster's current health. A database may be unique and write-heavy, making deduplication a poor capacity bet. EC-X is intended for cold data and is not the first response to a latency increase on hot random writes. If the application team reports a new query pattern at the same time storage latency rose, preserve that correlation and compare the affected period with earlier measurements. Do not promise that changing a container option will fix a query or a saturated resource.

VDI clones provide a different case. Similar base images and repeated blocks can make deduplication more useful, but actual savings depend on workload data and configuration. Measure the result after a controlled evaluation and include metadata or resource costs in the review. If the desktops have diverged through unique user data or encryption, expected savings may be lower. A large estimate from the number of desktops is not a measured reduction.

Cold compliance archives are a plausible EC-X candidate because their data is retained and less frequently modified. First confirm that the data is genuinely cold, identify retention and recovery requirements, and check that the platform version and current configuration support the planned operation. A frequently accessed archive index or active ingest stream may behave differently from the older objects beside it. Separate those characteristics in the design instead of assigning a policy from the container name alone.

Resiliency and reserve capacity constrain every optimization decision. RF2 or RF3 affects usable capacity, and physical free space is needed for repair after a node or disk fault. Keep the cluster's supported redundancy configuration and required reserve in view when forecasting. Do not describe raw disk totals as available application capacity. For new Nutanix Volumes clients, validate the Data Services IP, network reachability, initiator authorization, and expected capacity before onboarding. SMB shares have their own ownership, quota, and access needs. External block and file services should have planned capacity so their growth does not silently consume the space reserved for VM workloads.

A defensible review ends with a small number of explicit decisions: retain current SQL settings pending latency analysis, evaluate deduplication on representative VDI data, assess EC-X for confirmed cold archive data, and track capacity reserve against the recovery requirement. Assign owners and dates for measurements. This keeps the optimization discussion tied to observed behavior and gives operations a clear signal if the next report differs from the baseline.

:::predict Storage review evidence: a four-node cluster hosts a busy SQL database, VDI clones, and cold compliance archives. Utilization is rising, but the archive container reports substantial cold data while the SQL workload shows increased write latency. An administrator proposes enabling deduplication and erasure coding on every container. What is the better first decision, and what evidence should determine whether any setting changes?
Keep the proposed optimizations workload-specific. Review per-container data temperature, read and write patterns, existing savings, latency, and available rebuild headroom first. The archive's cold data is the strongest candidate for EC-X evaluation, while the similar VDI clones are the clearest deduplication candidate. The SQL latency is evidence to investigate, not proof that storage reduction will help. Avoid enabling both features everywhere. Compare a controlled, supported change against baseline metrics and keep the SQL workload's latency and cluster reserve visible during the review.
:::

:::warning Common pitfalls
- **Enabling erasure coding on write-heavy transactional databases.** EC-X delivers value on cold data; using it on hot random writes adds unnecessary overhead.
- **Turning on deduplication for encrypted or already compressed files.** Random or compressed payloads rarely deduplicate well and waste metadata overhead.
- **Promising raw disk capacity as usable workload capacity.** RF2/RF3 replicas and rebuild headroom reduce usable capacity significantly.
- **Forgetting to configure the Data Services IP before deploying Volumes.** External iSCSI clients require a reachable DSIP to connect reliably.
- **Running the cluster past safe utilization thresholds.** Low free space compromises automatic self-healing during a node failure.
:::

:::exam-lens Exam focus
- Understand the relationship between cluster redundancy factor and container replication factor.
- Match compression, deduplication, and erasure coding (EC-X) to the right workload types.
- Explain how Nutanix Unified Storage delivers block (iSCSI), file (SMB/NFS), and object (S3-compatible) storage.
- Know the role of the Data Services IP and why rebuild reserve space is essential.
:::

## Summary

- AOS pools physical drives across nodes into a distributed storage pool managed through logical containers.
- Apply compression broadly, deduplication to cloned/repeated data, and erasure coding to cold archives.
- RF2 and RF3 govern how many concurrent failures the cluster can tolerate and directly affect usable capacity.
- Nutanix Volumes and NUS extend the cluster to iSCSI block, SMB/NFS file, and S3-compatible object workloads.
- Maintain rebuild headroom and monitor capacity alerts proactively to keep self-healing healthy.
