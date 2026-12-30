---
id: ocif-l-2.3b
exam: oracle-1z0-1085-26
exam_version: "validated against Oracle Cloud Infrastructure 2026"
objective_ids: [ocif-2.3]
lang: en
title: "File Storage, lifecycle rules, backups, replication, and selection"
summary: "Learn OCI File Storage (NFS), Object Lifecycle Management, Retention Rules, Pre-Authenticated Requests, Block Volume backups, and cross-region replication."
origin: ai-draft
sources:
  - url: https://docs.oracle.com/iaas/Content/File/Concepts/filestorageoverview.htm
    title: "Overview of File Storage (Oracle)"
    checked: 2026-12-30
    expect: ["Overview of File Storage"]
  - url: https://docs.oracle.com/iaas/Content/Block/Concepts/blockvolumebackups.htm
    title: "Block Volume Backups (Oracle)"
    checked: 2026-12-30
    expect: ["Block Volume Backups"]
  - url: https://docs.oracle.com/iaas/Content/Object/Tasks/usinglifecyclepolicies.htm
    title: "Object Storage Object Lifecycle Management (Oracle)"
    checked: 2026-12-30
    expect: ["Object Lifecycle Management"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Enterprise storage governance audit
A media production department needs a shared hierarchical POSIX directory mounted simultaneously by forty Linux render nodes, an automated way to age out raw camera footage after 90 days, temporary download links for an external vendor without creating IAM users, and off-site disaster recovery backups for its database Block Volumes. Each requirement maps to a distinct OCI storage service or lifecycle feature.
:::

## OCI File Storage (FSS) for shared enterprise file systems

**OCI File Storage** is a durable, scalable, enterprise-grade **network file system (NFSv3)** service designed for workloads that need traditional directory trees, POSIX permissions, file locking, and concurrent read-write access from thousands of Compute instances or Kubernetes (OKE) pods.

Key characteristics of OCI File Storage:

- **Shared hierarchical directories**: Unlike Object Storage (flat key-value buckets via HTTP) or Block Volume (raw virtual disk attached to one host or cluster), File Storage presents standard directories and files mounted over NFS.
- **Mount targets inside a subnet**: You create a **Mount Target** inside a VCN subnet, export one or more file systems through export paths, and mount them from Compute instances in the same VCN or peered/FastConnect networks. Export options let administrators control read-only vs read-write access per client CIDR and configure root squashing for security.
- **Elastic scaling to exabytes**: You never pre-provision a fixed disk size; File Storage expands and shrinks automatically and bills only for the actual data stored.
- **Snapshots and cloning**: Read-only **snapshots** capture point-in-time file states inside the `.snapshot` directory for instant user-level file recovery without restoring entire servers. You can also **clone** file systems and enable **cross-region File Storage replication** for disaster recovery.
- **Encryption and high availability**: Like other OCI storage services, File Storage encrypts data at rest and in transit (via optional in-transit TLS mounting) and maintains redundant copies across Fault Domains or Availability Domains inside the region.

## Object Storage multipart uploads and CLI inspection

For large video files, database dumps, or archive transfers exceeding 100 MiB, **Object Storage Multipart Upload** splits a single large object into smaller parts and uploads them concurrently in parallel threads. If one part fails mid-transfer due to a transient network drop, OCI retries only that failed chunk rather than restarting a multi-gigabyte upload from zero. Once all parts arrive, Object Storage assembles them atomically into the final object. If a client crashes mid-transfer and leaves orphaned uncommitted parts consuming storage, an **Object Lifecycle Management** rule targeting `multipart-uploads` cleans them up automatically after a configured number of days.

Administrators frequently verify bucket tiers, lifecycle rules, and volume backup policies from the OCI CLI during storage audits:

```bash
# Inspect bucket storage tier and auto-tiering status
oci os bucket get \
  --namespace-name examplens \
  --bucket-name raw-footage-prod

# List active Block Volume backup policies in the compartment
oci bv backup-policy list \
  --compartment-id ocid1.compartment.oc1..exampleprod
```

| Storage service | Interface / protocol | Shared concurrent writes | Typical workloads |
|---|---|---|---|
| **Block Volume** | iSCSI / Paravirtualized raw disk | Requires cluster-aware filesystem | OS boot volumes, Oracle/PostgreSQL databases, low-latency disks |
| **File Storage** | NFSv3 (POSIX directories) | Built-in across thousands of hosts | Shared home directories, OKE persistent volumes, media/ERP shared mounts |
| **Object Storage** | HTTPS REST API / SDK / S3-compat | Built-in across unlimited HTTP clients | Backups, static web assets, data lakes, logs, unstructured media |

## Object Storage lifecycle, PARs, versioning, and WORM retention

Managing petabytes of objects manually does not scale. OCI Object Storage includes built-in governance and automation controls:

1. **Object Lifecycle Management (OLM)**: Automates tier transitions and deletion based on object age (days since last modified) and optional prefix filters. For example, a single lifecycle policy can move `logs/` objects from Standard to **Infrequent Access** after 30 days, transition them to **Archive** after 90 days, delete them after 365 days, and abort incomplete multipart uploads after 7 days.
2. **Pre-Authenticated Requests (PARs)**: Generate a time-limited, secret HTTPS URL that grants external users or scripts temporary read, write, or list access to a specific object, prefix, or bucket **without creating an OCI IAM user or making the bucket public**. When the PAR expires or is revoked, access ends immediately.
3. **Object Versioning**: Retains previous versions of an object whenever it is overwritten or deleted, enabling recovery from accidental deletions or application bugs.
4. **Retention Rules (WORM)**: Enforce **Write-Once-Read-Many (WORM)** immutability so protected objects cannot be overwritten or deleted until the retention period expires. Once a retention rule is **locked** (after its 14-day lock delay), even tenancy administrators and Oracle Support cannot shorten or remove the protection early.
5. **Object Storage Replication**: Asynchronously replicates newly written or deleted objects from a source bucket to a read-only destination bucket in another OCI region for disaster recovery.

## Block Volume backups, clones, and cross-region replication

Protecting **Block Volumes** and **Boot Volumes** relies on three distinct operations:

- **Block Volume Backups**: Create a point-in-time snapshot stored **regionally in OCI Object Storage** (separate from the Availability Domain hosting the volume). You can run manual backups or attach **Backup Policies** (Bronze, Silver, Gold, or custom schedules) for automated daily, weekly, monthly, and yearly retention. Because backups live regionally in Object Storage, you can restore a backup taken in `AD-1` into `AD-2` or copy it to another region for DR.
- **Volume Clones**: Create an immediate, writable point-in-time copy of a Block Volume inside the **same Availability Domain** without waiting for a full copy to finish (ideal for spinning up a test database copy from production).
- **Cross-Region Asynchronous Replication**: Replicates Block Volumes continuously on a schedule to a standby region so failover instances can attach replicated disks rapidly with lower RPO than periodic manual backup copies.

:::exam-lens Backup versus Clone versus Cross-Region Replication
Keep these three Block Volume operations distinct:
- **Need a quick writable test copy in the SAME Availability Domain?** -> **Volume Clone**.
- **Need a backup stored in regional Object Storage to restore into ANOTHER AD?** -> **Block Volume Backup**.
- **Need ongoing automated disk sync to ANOTHER region for low-RPO DR?** -> **Cross-Region Replication**.
:::

## Interactive decision lab: choosing OCI storage and governance features

Work through three enterprise storage tickets in the decision lab below to choose the exact OCI service or control for each scenario.

```oca-lab
{
  "id": "ocif-l-2-3b-storage-decision-branch",
  "type": "branch",
  "title": "Match workload needs to OCI storage and lifecycle tools",
  "prompt": "Review three operational tickets and pick the OCI storage service or feature that meets each requirement cleanly.",
  "trademark": "Illustrative local OCI exercise based on Oracle Cloud Infrastructure documentation. Oracle and Oracle Cloud Infrastructure are trademarks or registered trademarks of Oracle and/or its affiliates. OpenCert Academy is not affiliated with or endorsed by Oracle.",
  "start": "s1",
  "nodes": {
    "s1": {
      "prompt": "Ticket 1: Forty Linux render nodes across your VCN must mount the same hierarchical POSIX directory concurrently over NFS to read and write shared project assets.",
      "choices": [
        {
          "label": "Provision OCI File Storage and mount it via a Mount Target",
          "next": "s2",
          "verdict": "best",
          "outcome": "Shared POSIX NFSv3 filesystem across all nodes",
          "explain": "OCI File Storage exposes a standard shared NFSv3 directory tree that scales elastically for thousands of concurrent clients."
        },
        {
          "label": "Attach one Block Volume to all 40 VMs with ext4",
          "next": "s2",
          "verdict": "avoid",
          "outcome": "Corrupts standard filesystems without cluster locking",
          "explain": "Standard filesystems like ext4 cannot safely share one block device across 40 writers; File Storage handles multi-host POSIX file sharing natively."
        },
        {
          "label": "Create an Object Storage bucket and access it via REST API",
          "next": "s2",
          "verdict": "avoid",
          "outcome": "Lacks native POSIX directory hierarchy and NFS locking",
          "explain": "Object Storage is an HTTP key-value object store rather than a shared POSIX NFS directory mount."
        }
      ]
    },
    "s2": {
      "prompt": "Ticket 2: An external audit partner without an OCI account needs 48-hour download access to five PDF reports stored in a private Object Storage bucket.",
      "choices": [
        {
          "label": "Create a Pre-Authenticated Request (PAR) scoped to the target prefix with a 48-hour expiration",
          "next": "s3",
          "verdict": "best",
          "outcome": "Time-limited keyless access without exposing the bucket",
          "explain": "A PAR grants temporary scoped HTTPS access without creating IAM accounts or turning the bucket public."
        },
        {
          "label": "Switch the bucket visibility to Public for two days",
          "next": "s3",
          "verdict": "avoid",
          "outcome": "Exposes all bucket contents to the entire internet",
          "explain": "Public buckets grant unauthenticated access to every object in the bucket rather than scoping access to specific files."
        },
        {
          "label": "Move the five files into a Block Volume backup",
          "next": "s3",
          "verdict": "avoid",
          "outcome": "Not externally downloadable via HTTPS link",
          "explain": "Block Volume backups are internal volume snapshots rather than shareable partner downloads."
        }
      ]
    },
    "s3": {
      "prompt": "Ticket 3: Compliance requires automatically moving log objects from Standard to Archive after 90 days and purging them after 7 years.",
      "choices": [
        {
          "label": "Configure an Object Lifecycle Management policy on the bucket",
          "verdict": "best",
          "outcome": "Automated age-based tier transitions and expiration",
          "explain": "Object Lifecycle Management automates moving objects to Infrequent Access or Archive and deleting expired objects."
        },
        {
          "label": "Enable Object Storage Auto-Tiering",
          "verdict": "avoid",
          "outcome": "Moves only between Standard and Infrequent Access, never Archive or Delete",
          "explain": "Auto-Tiering optimizes between Standard and Infrequent Access based on reads, but does not archive or purge objects on a schedule."
        },
        {
          "label": "Create a Block Volume Silver Backup Policy",
          "verdict": "avoid",
          "outcome": "Applies to Block Volumes, not Object Storage buckets",
          "explain": "Backup Policies schedule snapshots for Block and Boot Volumes rather than managing Object Storage object tiers."
        }
      ]
    }
  }
}
```

:::predict Your team enables a **Retention Rule** on an audit bucket and locks it permanently after verifying the configuration. Six months later, an administrator asks to delete older files early to free space. Can a tenancy administrator delete the locked retention rule or shorten its duration?
No. Once a Retention Rule is **locked** (and its 14-day lock confirmation delay expires), it becomes irreversible. Neither tenancy administrators nor Oracle Support can delete the rule or shorten its retention window, ensuring strict regulatory WORM compliance.
:::

:::warning Choosing the right OCI storage service cleanly
- **Auto-Tiering vs Lifecycle Management**: Auto-Tiering moves objects automatically between **Standard and Infrequent Access** only; it never moves objects to **Archive** or deletes them. Use **Object Lifecycle Management** when you need Archive transitions or automated deletion.
- **Volume Clone vs Backup**: A **Clone** stays in the same Availability Domain and requires no separate backup restore step, whereas a **Backup** resides regionally in Object Storage so you can restore into another AD or copy across regions.
:::

By mapping raw disk workloads to **Block Volume**, shared POSIX directories to **File Storage**, and unstructured web or backup objects to **Object Storage** with lifecycle rules and PARs, every dataset sits on the simplest and most economical OCI tier.
