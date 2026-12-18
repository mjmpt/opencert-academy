---
id: ncpus-l-2.4
exam: nutanix-ncp-us
exam_version: "NCP-US 7.5"
objective_ids: [ncpus-2.4]
lang: en
title: "Determine the appropriate method to ensure data availability and recoverability"
summary: "Select the right combination of snapshots, replication, Smart Sync, Metro File Sync, Near-Sync, WORM, and DR strategies for Files, Objects, and Volumes."
scenario: "A retail company runs three distinct workloads on Nutanix Unified Storage: point-of-sale database volumes, corporate file shares, and immutable e-commerce order archives. Leadership wants you to match each workload to the right RPO, RTO, and recovery method."
origin: ai-draft
sources:
  - url: https://www.nutanix.com/library/datasheets/nus
    title: "Nutanix Unified Storage (NUS) datasheet"
    checked: 2026-12-18
    expect: ["metro file sync and file server near-sync", "smart sync simplifies the sync of edge data into the core", "write once read many (worm), and immutable storage"]
  - url: https://www.nutanix.com/products/objects
    title: "Nutanix Objects Storage"
    checked: 2026-12-18
    expect: ["geo-distributed redundancy", "object versioning for deeper storage protection", "write-once read-many (worm) policies"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

After a regional power event briefly disrupted a branch office, your retail enterprise reviews its disaster recovery (DR) posture across all Nutanix Unified Storage services. Store managers need near-zero downtime for critical operational shares, analysts need edge camera and telemetry data synced back to the core datacenter, and compliance teams need immutable protection against ransomware encryption across order archives. You must map each workload to the right availability and recoverability method while honoring NUS licensing tiers and realistic Recovery Point Objective (RPO) and Recovery Time Objective (RTO) targets.

## What you need to know

### Start with RPO, RTO, and failure domains

Never pick a replication or snapshot feature before defining what failure you are protecting against:

- **Logical errors or accidental deletion:** Users delete a folder, overwrite a spreadsheet, or corrupt a database table. Local snapshots, Self-Service Restore (SSR), and object versioning provide fast rollback without failing over an entire site.
- **Ransomware and malicious tampering:** Attackers attempt to encrypt active files and delete backups. Immutable snapshots, WORM policies, and Data Lens detection provide recovery points that attackers cannot alter.
- **Node or component failure:** A host or disk fails inside the cluster. AOS resiliency, share-nothing FSVMs, and multi-node Objects distribution keep services online automatically.
- **Site-wide outage:** A datacenter loses power, cooling, or WAN connectivity. Remote replication, Smart Sync, Near-Sync, Metro File Sync, or geo-distributed object redundancy are required to recover at a surviving site.

### Protection options for Nutanix Files

Nutanix Files offers layered protection matching both day-to-day restores and major outages:

- **Local share snapshots and Self-Service Restore:** Allow quick point-in-time recovery of individual files or entire shares without waiting for a storage administrator to pull data from tape.
- **Asynchronous replication:** Copies file server snapshots to a secondary cluster on a scheduled interval. Ideal when RPOs measured in minutes to hours are acceptable over standard WAN links.
- **File Server Near-Sync and Metro File Sync:** Available with **NUS PRO** advanced replication add-ons (or appropriate NCI licensing on NCI mode clusters), these options tighten RPO dramatically for business-critical file shares requiring rapid recovery or near-zero data loss.
- **Smart Sync:** Simplifies synchronizing edge data back into the core datacenter without requiring extra third-party tools, keeping edge, core, and cloud files protected centrally.

### Protection options for Nutanix Objects

Nutanix Objects builds availability directly into the object layer:

- **Intra-cluster resiliency:** Objects are automatically distributed across nodes on AOS so single-node failures do not cause data loss.
- **Object versioning:** Retains prior copies on overwrite or deletion, protecting against software bugs and user mistakes.
- **WORM immutability:** Locks objects until retention expires so neither malware nor rogue accounts can alter or erase archives.
- **Geo-distributed redundancy / replication:** Replicates objects across clusters or regions for off-site disaster recovery and active multicloud continuity.

### Protection options for Nutanix Volumes

Block workloads backed by Volume Groups rely on AOS data protection:

- **Snapshots and Protection Domains / Policies:** Capture consistent point-in-time copies of Volume Groups and replicate them asynchronously to a DR cluster.
- **Application consistency:** Coordinate snapshots with database or OS agents (such as VSS or freeze scripts) when protecting live transactional databases so recovered disks mount cleanly.
- **Cluster resiliency and MPIO:** Keep iSCSI sessions online during host maintenance or single-CVM restarts.

| Workload need | Recommended method | Primary NUS service | Licensing / design note |
|---|---|---|---|
| Accidental file delete | Local snapshots / SSR | Nutanix Files | Fast rollback without full failover |
| Tight RPO / zero-downtime share DR | Metro File Sync / Near-Sync | Nutanix Files | Requires NUS PRO advanced replication (or NCI Ultimate/add-on) |
| Edge-to-core file sync | Smart Sync | Nutanix Unified Storage | Reduces third-party sync tooling |
| Ransomware-proof archive | WORM + Versioning | Nutanix Objects | Lock retention only after policy sign-off |
| Off-site object DR | Geo-distributed replication | Nutanix Objects | Scales across sites with S3 compatibility |
| Database block rollback / DR | VG snapshots + async replication | Nutanix Volumes | Requires NUS PRO; verify app consistency |

### Licensing note on advanced replication

Verify licensing early in DR design. On **dedicated NUS mode** clusters, NUS Advanced Replication and Security add-ons apply to the NUS cluster itself. On **NCI mode** clusters, advanced replication requires NCI Ultimate or NUS Pro with the NCI Advanced Replication add-on. Checking this during architecture review avoids unexpected procurement delays right before a DR test.

## How it works in practice

To build the retail company's availability plan, walk through each workload systematically:

1. **Inventory workloads and classify RPO/RTO:** Meet with application owners to assign each share, Volume Group, and bucket to a tier (for example, Tier 1 near-zero RPO, Tier 2 hourly RPO, Tier 3 long-term immutable archive).
2. **Match protection to failure modes:** Assign local snapshots and versioning for user-error recovery on every tier, WORM for immutable compliance archives, and cross-site replication for Tier 1 and Tier 2 workloads.
3. **Verify WAN bandwidth and latency:** Confirm available throughput and round-trip latency between primary, branch/edge, and DR clusters. Synchronous or Metro options require strict low latency, while async and Smart Sync tolerate higher WAN latency.
4. **Confirm license entitlements:** Verify whether each cluster runs in NCI mode or dedicated NUS mode and confirm Advanced Replication entitlements cover Metro File Sync or File Server Near-Sync where chosen.
5. **Configure schedules and retention policies:** Define snapshot frequency, retention duration, and replication schedules in Prism / Prism Central. Avoid retaining infinite snapshots without monitoring storage runway.
6. **Run an isolated DR failover test:** Schedule a quarterly test in an isolated network. Restore a snapshot of a Volumes database, recover a previous version of a locked Object, and fail over a test Files share to confirm actual RTO matches targets.
7. **Document runbooks and update tickets:** Publish exact failover, failback, DNS cutover, and client remount steps in the operations wiki.

## Common pitfalls

- **Treating replication as a replacement for snapshots or WORM.** Replication faithfully copies deletions and ransomware-encrypted files to the DR site unless paired with immutable point-in-time recovery points.
- **Choosing Metro File Sync over high-latency WAN links.** Low-latency replication requires matching network characteristics; otherwise, writes stall or fail back to degraded modes.
- **Ignoring application consistency for Volumes snapshots.** Crash-consistent snapshots of busy databases may require longer recovery checks or fail to start cleanly without proper quiescing.
- **Assuming DR failover updates client DNS automatically.** Always plan and test how SMB, NFS, iSCSI, and S3 clients locate the DR endpoint during a site outage.
- **Never testing restores.** An untested backup or replication policy is only a hypothesis until an operator successfully recovers data during a drill.

## Exam focus

- Match failure scenarios (user delete, ransomware, node failure, site outage) to the appropriate protection mechanism.
- Contrast local snapshots, async replication, File Server Near-Sync, Metro File Sync, and Smart Sync.
- Explain how WORM and versioning protect Nutanix Objects data from tampering and accidental deletion.
- Describe how Volume Group snapshots and replication protect block workloads (and why app consistency matters).
- Recall the licensing difference for advanced replication between dedicated NUS mode and NCI mode.

## Summary

Ensuring availability and recoverability on Nutanix Unified Storage requires matching each workload's RPO, RTO, and threat model to the right protection layer. Local snapshots and object versioning solve accidental deletions quickly, while WORM locks compliance archives against ransomware and tampering. Node-level resiliency protects against hardware faults automatically, and cross-site options including async replication, Smart Sync, File Server Near-Sync, Metro File Sync, and geo-distributed object redundancy cover site outages. Regular restore drills confirm that every policy delivers real recovery when an incident occurs.
