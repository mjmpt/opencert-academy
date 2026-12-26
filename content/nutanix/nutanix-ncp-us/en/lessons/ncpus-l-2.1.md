---
id: ncpus-l-2.1
exam: nutanix-ncp-us
exam_version: "NCP-US 7.5"
objective_ids: [ncpus-2.1]
lang: en
title: "Configure Nutanix Files with advanced features"
summary: "Configure SMB and NFS shares, per-user quotas, intelligent tiering, erasure coding, compression, and multiprotocol access options in Nutanix Files."
scenario: "A university IT team runs shared storage for Windows engineering labs and Linux compute nodes. Rapidly growing research folders are filling primary flash storage, and several student accounts have consumed far more space than approved. You need to apply quotas, data reduction, tiering, and share security settings."
origin: ai-draft
sources:
  - url: https://www.nutanix.com/products/files
    title: "Nutanix Files Storage"
    checked: 2026-12-18
    expect: ["intelligent tiering, erasure coding and compression", "per-user file storage quotas", "supporting smb and nfs on top of nutanix aos"]
  - url: https://www.nutanix.com/library/datasheets/nus
    title: "Nutanix Unified Storage (NUS) datasheet"
    checked: 2026-12-18
    expect: ["native migration of data from both nfs and smb shares", "metro file sync and file server near-sync", "nus is priced per tib of usable capacity"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
Your university runs a Nutanix Files deployment supporting thousands of student home directories and several high-capacity research shares. Last week, a single simulation script filled a shared folder with temporary output, exhausting free space alerts across the cluster. Meanwhile, Linux compute nodes need read access to datasets uploaded by Windows workstations. Your manager asks you to harden share configuration with per-user quotas, enable space efficiency features, plan cold-data tiering to object storage, and decide where multiprotocol access belongs.
:::

## What you need to know

### Distributed shares vs standard shares

Nutanix Files supports two share layouts tailored to different concurrency patterns:

- **Standard shares:** Hosted and served primarily by a single FSVM at a time. They work well for smaller departmental shares, general application folders, and moderate connection counts.
- **Distributed shares:** Spread top-level directories across multiple FSVMs automatically. They are ideal for home directories, VDI user profiles, and high-concurrency workloads where thousands of users access separate top-level folders simultaneously.

Choosing the wrong share type leads to uneven CPU and network load across FSVMs. When creating a share for home directories or roaming profiles, select a distributed share so load balancing happens natively.

### Quotas and capacity governance

Uncontrolled user writes can threaten shared storage stability. Nutanix Files supports **per-user file storage quotas** and share-level limits to keep consumption predictable:

- **Hard quotas:** Block further writes once a user or share reaches the defined ceiling. Use hard quotas on student home directories, sandbox shares, or tenant folders where runaway writes cannot be tolerated.
- **Soft quotas:** Trigger warnings and notifications when usage crosses a threshold without immediately stopping writes. Soft quotas work well for active production teams where an abrupt write block could crash a critical application.
- **Quota notifications:** Configure automated alerts so users and administrators have time to clean up stale files or request an approved capacity increase before hitting a hard ceiling.

### Data reduction and intelligent tiering

To balance performance and cost, Nutanix Files combines AOS storage efficiency with tiering capabilities:

- **Compression and erasure coding:** Reduce physical footprint on disk for compressible and cold data sets without forcing manual archiving. Always evaluate workload IO patterns before enabling aggressive space-saving settings on latency-sensitive shares.
- **Intelligent tiering:** Automatically moves infrequently accessed (cold) data to lower-cost S3-compatible object storage, such as Nutanix Objects or public cloud object stores, while leaving metadata and active files on primary storage. Remember that under NUS licensing, tiered capacity still counts toward the primary cluster's licensed usable TiB.

### Multiprotocol access and identity mapping

When both Windows (SMB) and Linux (NFS) clients must read or write the same files, enable multiprotocol access carefully. You must define a **native protocol** for permission enforcement (either SMB/NTFS ACLs or NFS POSIX permissions) and configure consistent **user mapping** between Active Directory SIDs and UNIX UIDs/GIDs. Without deterministic user mapping, Linux users may lose access to files created by Windows users, or vice versa.

### Native migration and advanced replication awareness

When onboarding legacy shares into Files, Nutanix provides **native migration** tooling for both SMB and NFS shares, plus API access for scripting repeatable cutovers. On NUS PRO deployments, administrators can also pair Files with advanced replication options such as **Metro File Sync** and **File Server Near-Sync** when strict recovery point objectives (RPOs) are required.

| Advanced feature | Primary purpose | Operational consideration |
|---|---|---|
| Distributed share | Spreads top-level folders across FSVMs | Best for home directories and VDI profiles |
| Standard share | Simple single-FSVM share delivery | Best for low-to-moderate concurrency shares |
| Per-user quota | Prevents one user from filling a share | Choose soft vs hard enforcement by workload risk |
| Compression / EC | Reduces physical storage consumption | Verify workload write profile and latency needs |
| Intelligent tiering | Offloads cold files to S3 object storage | Tiered capacity is licensed at the primary cluster |
| Multiprotocol access | Lets SMB and NFS clients share data | Requires consistent AD-to-UID/GID identity mapping |

## How it works in practice

To remediate the university's runaway storage ticket and prepare the research share for cross-platform access, follow these steps:

1. **Audit current share layout and consumption:** Inspect Prism Files views to identify which shares hold home directories versus research datasets and list the top storage consumers.
2. **Enable or verify storage efficiency settings:** Confirm compression and erasure coding policies match the share's performance tier. Ensure active high-write scratch folders keep appropriate IO headroom.
3. **Configure share-level and per-user quotas:** Apply hard quotas with advance warning thresholds on student home directories. Apply soft quotas on active research shares so ongoing simulations do not abort unexpectedly.
4. **Configure tiering policies for cold data:** Identify shares with large volumes of rarely read files. Connect the approved S3-compatible target (such as Nutanix Objects) and configure tiering age thresholds so cold data moves off primary flash automatically.
5. **Plan multiprotocol mapping for research data:** Create a mapping rule table linking Active Directory groups to UNIX UID/GID ranges. Choose the native protocol that matches the owning team's permission model.
6. **Test from both Windows and Linux clients:** Mount the share from a Windows workstation via SMB and from a Linux compute node via NFS. Verify file creation, ownership, read/write access, and quota enforcement using test accounts.
7. **Schedule native migration for remaining legacy shares:** Use native SMB/NFS migration workflows during off-hours to sync legacy data incrementally before final cutover.
8. **Update operational documentation:** Record quota thresholds, tiering target endpoints, and user-mapping conventions in the team runbook.

:::predict A research share reports 91 percent capacity use after one Linux job writes 4 TB of temporary output. Windows owners can still open existing files, but Linux users see inconsistent ownership on newly created files. The share uses SMB and NFS, quota alerts are absent, and the cold-data tier has not moved anything yet. Which two checks should come first, and what should the administrator change before broad remediation?
Inspect per-user and share consumption against quota policy, then inspect the native protocol and SID-to-UID/GID mapping for the affected files. The burst points to an unbounded writer, while the ownership symptom points to identity mapping. Configure a suitable quota with warning thresholds and correct deterministic mapping in a pilot. Do not treat tiering as a quota or permission control.
:::

```oca-lab
{
  "id": "ncpus-21-university-share-review",
  "type": "branch",
  "title": "Triage the university research share",
  "prompt": "Use the reported capacity and ownership evidence to choose safe checks.",
  "start": "capacity",
  "nodes": {
    "capacity": {
      "prompt": "One Linux job wrote 4 TB of temporary output and per-user alerts are absent. What is the first action?",
      "choices": [
        {
          "label": "Compare the job account's usage and write timeline with the share limit, then configure a tested quota threshold with owner notification.",
          "next": "identity",
          "verdict": "best",
          "outcome": "The burst is tied to an accountable writer and a measurable control.",
          "explain": "The ticket links the sharp growth to one job, so usage history can confirm the source. A tested quota and alert address consumption without assuming tiering will stop writes."
        },
        {
          "label": "Lower the tiering age threshold and assume the temporary files will move before the share fills.",
          "verdict": "avoid",
          "outcome": "An unverified storage optimization is mistaken for write governance.",
          "explain": "Tiering may move eligible cold data, but the job is actively writing and no movement evidence is supplied. Inspect usage and quota behavior first."
        }
      ]
    },
    "identity": {
      "prompt": "Windows reads succeed, but Linux sees inconsistent owners on new cross-protocol files. Which validation is best?",
      "choices": [
        {
          "label": "Test SMB and NFS creation with standard accounts, compare effective permissions, and verify native protocol plus SID-to-UID/GID mapping on a pilot.",
          "verdict": "best",
          "outcome": "The access symptom is isolated with representative identities.",
          "explain": "The cross-protocol ownership difference points to mapping or native permission enforcement. A paired test distinguishes that from a general account or share denial."
        },
        {
          "label": "Grant broad write access to the share and retest only with a domain administrator.",
          "verdict": "avoid",
          "outcome": "The test hides the mapping defect and expands access.",
          "explain": "Administrator success does not establish student permissions, and broad access changes the security boundary. Keep the pilot least-privileged and inspect identity translation."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Using a standard share for thousands of user home directories.** A single FSVM can become a bottleneck even when other FSVMs in the cluster sit idle.
- **Applying hard quotas blindly to critical application shares.** An unexpected write block can cause database exports or batch jobs to fail abruptly. Use soft quotas and alerting where uptime takes priority.
- **Configuring multiprotocol without identity mapping.** Unmapped SIDs and UIDs produce confusing permission-denied errors across Windows and Linux clients.
- **Assuming tiered data reduces primary NUS license requirements.** NUS requires capacity tiered to cloud or another Objects cluster to be licensed at the source primary cluster.
- **Skipping a pilot test with non-admin accounts.** Always validate quotas and ACL inheritance using standard user credentials rather than domain administrator accounts.
:::

:::exam-lens Exam focus
- Distinguish distributed shares (home directories, VDI, high concurrency) from standard shares.
- Explain the operational difference between hard quotas and soft quotas, and how per-user quotas protect shared storage.
- Describe how compression, erasure coding, and intelligent tiering reduce footprint and optimize primary storage.
- State the key requirement for multiprotocol SMB/NFS access: consistent user mapping and choosing a native protocol.
- Identify native migration for SMB/NFS shares and advanced replication options (Metro File Sync, File Server Near-Sync) available with NUS PRO.
:::

## Summary

### Diagnose the evidence before changing the share

The capacity alert and the access report describe separate control planes. Start with a time-bounded comparison of share capacity, per-user consumption, and the job's write rate. If one account's usage rose by 4 TB during the job window, that is direct evidence for a runaway writer. A cluster-wide increase spread across many accounts would instead suggest a workload shift or a retention change. Confirm the share's configured hard or soft limit and whether notifications reached the owner. An absent alert can mean no threshold exists, notifications are misrouted, or the threshold is above current use. Check those possibilities before raising capacity.

Next, reproduce the permission symptom with a non-administrator account. Compare a file created from SMB with one created from NFS, including owner and group values and the effective ACL. If only cross-protocol files fail, review the native protocol and the identity mapping between AD SIDs and UNIX IDs. If both protocols fail for the same user, inspect the account's group membership and share permissions. A successful read by a domain administrator does not prove that student access is correct.

Treat tiering as a later capacity optimization. Cold files may be candidates for an approved object target, but changing an age threshold will not stop an active process from writing more data. Verify the supported target, movement status, and retrieval behavior with a small non-critical dataset. Keep high-write scratch data on a policy suited to its IO pattern. Compression and erasure coding affect physical efficiency, but they do not enforce user consumption limits. Establish a baseline, change one setting at a time, and record the before and after evidence in the change ticket.

For the university case, a safe sequence is to identify the writer, set a quota that gives the research owner time to react, and test the enforcement boundary with a test identity. Then correct identity mapping on a pilot share and validate file creation, read, and ownership from both client types. Only after these checks should administrators tune tiering or other efficiency policies. This sequence distinguishes a capacity governance failure from a cross-protocol authorization failure and keeps the repair tied to observed evidence.

Advanced Nutanix Files configuration protects performance, capacity, and security as file workloads scale. Distributed shares balance high-concurrency folders across FSVMs, while per-user quotas prevent runaway growth from exhausting cluster space. Compression, erasure coding, and intelligent tiering keep primary storage efficient, and multiprotocol access bridges SMB and NFS workflows when backed by clean identity mapping. Testing quotas, permissions, and tiering policies with realistic accounts ensures changes behave predictably before production rollout.
