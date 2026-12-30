---
id: oci-l-3.2d
exam: oracle-1z0-1072-26
exam_version: "validated against Oracle Cloud Infrastructure 2026"
objective_ids: [oci-3.2]
lang: en
title: "File Storage security, usage analysis, meteredBytes metering, and replication"
summary: "Layer IAM, network rules, export options, Vault encryption, and TLS on OCI File Storage; interpret meteredBytes billing and configure cross-AD or cross-region replication."
origin: ai-draft
sources:
  - url: https://docs.oracle.com/en-us/iaas/Content/File/Tasks/intransitencryption.htm
    title: "Using In-transit TLS Encryption (Oracle)"
    checked: 2026-12-30
    expect: ["Using In-transit TLS Encryption"]
  - url: https://docs.oracle.com/en-us/iaas/Content/File/Concepts/FSutilization.htm
    title: "File System Usage and Metering (Oracle)"
    checked: 2026-12-30
    expect: ["File System Usage and Metering"]
  - url: https://docs.oracle.com/en-us/iaas/Content/File/Tasks/FSreplication.htm
    title: "File System Replication (Oracle)"
    checked: 2026-12-30
    expect: ["File System Replication"]
  - url: https://docs.oracle.com/iaas/Content/File/Tasks/exportoptions.htm
    title: "Working with NFS Exports and Export Options (Oracle)"
    checked: 2026-12-30
    expect: ["Working with NFS Exports and Export Options"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Audit and DR Ticket: Unexpected FSS Billing Spike and Cross-Region Failover
A finance audit flagged two findings on a production OCI File Storage deployment. First, an engineering team deleted 800 GB of old build artifacts inside `/mnt/builds`, yet OCI billing and `meteredBytes` remained nearly unchanged four hours later. Second, the security team requires Vault customer-managed keys at rest, strict TLS 1.3 in transit (with FIPS mode on regulated hosts), and verified cross-region replication from US East (Ashburn) to US West (Phoenix) with a documented failover runbook.
:::

## Layered File Storage security: IAM, network, export options, and encryption

Securing OCI File Storage spans both the **control plane** (managing file systems, mount targets, snapshots, and exports) and the **data plane** (clients reading and writing files over NFS).

| Security layer | Scope | Controls enforced |
|---|---|---|
| OCI IAM policies | Control plane | Restricts who can create, delete, snapshot, clone, replicate, or change exports on `file-systems`, `mount-targets`, and `export-sets` |
| VCN Security Lists / NSGs | Network perimeter | Allows NFS ports (`2048-2050`, `111`) or TLS port `2051` strictly from approved client subnets or NSGs |
| NFS Export Options | Mount / export level | Restricts source CIDRs, sets `READ_ONLY` vs `READ_WRITE`, enforces privileged source ports (`1 to 1023`), and configures `identitySquash` |
| Encryption at rest | Storage servers | Mandatory AES-256 encryption using Oracle-managed keys or customer-managed **OCI Vault** keys (`--kms-key-id`) |
| Encryption in transit | Network wire (client to mount target) | Optional TLS via `oci-fss-utils` (`mount -t oci-fss`, with optional `-o fips`) on TCP port `2051` |

Two critical encryption behaviors frequently appear in architecture reviews:

- **Vault customer-managed keys (`--kms-key-id`)**: By default, File Storage encrypts every file system and its snapshots using Oracle-managed keys. Assigning an OCI Vault master key at creation (or updating the file system to use one) lets security teams audit key usage and revoke access. Keep the Vault key accessible in the region where the file system (or replicated target file system) lives.
- **In-transit TLS encryption details**: Installing `oci-fss-utils` on Oracle Linux (or supported distributions) enables `mount -t oci-fss <mount_target_ip>:/<export_path> <local_mount>`. On FIPS-compliant systems, append `-o fips` to enforce FIPS-validated cryptographic modules (`sudo mount -t oci-fss -o fips 10.0.2.15:/exports/shared /mnt/shared`). You do **not** modify export options or mount target settings to turn on TLS, because mount targets listen for TLS connections on **TCP port 2051** automatically; only the VCN security rules must allow port 2051.

:::predict Predict before checking: an administrator adds an OCI Vault key to an existing file system, enables `oci-fss-utils` on Linux clients, and mounts with `-t oci-fss`. Does the mount target require a separate TLS toggle in the OCI Console?
No. The mount target already accepts TLS connections on TCP port 2051. Ensure the subnet Security List or NSG permits TCP port 2051 from the client instances to the mount target IP.
:::

## Usage analysis and meteredBytes metering

Unlike Block Volume, where you pay for the provisioned volume size (`50 GB` to `32 TB`), OCI File Storage bills purely for **consumed storage** measured by the **`meteredBytes`** attribute on each file system.

Understanding what `meteredBytes` counts resolves almost every "deleted files did not reduce my bill" ticket:

1. **Active file data**: The total size of current files stored in the live file system.
2. **File system metadata**: Space consumed by directories, symbolic links, hard links, extended attributes, and access control lists.
3. **Snapshot-retained blocks**: Because snapshots preserve point-in-time blocks via copy-on-write, **deleting a live file does not free `meteredBytes` if any snapshot still references those blocks**. Space is reclaimed only after the last snapshot referencing the deleted file expires or is deleted.
4. **Clone delta data**: For cloned file systems, the parent file system keeps ownership of shared baseline blocks, while the clone's `meteredBytes` reflects its own newly written or modified blocks plus its own metadata and snapshots.
5. **Hourly asynchronous refresh**: The `meteredBytes` property (and client `df` output derived from it) updates asynchronously on an **hourly** cycle rather than instantaneously after `rm`.

To inspect `meteredBytes` and snapshot consumption via OCI CLI:

```bash
oci fs file-system get \
  --file-system-id ocid1.filesystem.oc1.iad.examplefs01 \
  --query "data.{name:\"display-name\", meteredBytes:\"metered-bytes\", state:\"lifecycle-state\"}"

oci fs snapshot list \
  --file-system-id ocid1.filesystem.oc1.iad.examplefs01 \
  --all
```

In our opening audit ticket, deleting 800 GB of build artifacts left `meteredBytes` unchanged for two reasons: first, `meteredBytes` refreshes on an hourly cadence, and second, an existing daily or weekly snapshot still pinned those 800 GB of deleted blocks until that snapshot was removed or expired.

## File System Replication across ADs and regions

**File System Replication** asynchronously copies data and snapshots from a **source file system** to a **target file system** in a different availability domain (same region) or in a different OCI region.

| Replication requirement | File System Replication behavior |
|---|---|
| Target file system state | Must be newly created (empty, unexported, no custom snapshots) and unmounted by writers during active replication |
| Target lifecycle before failover | Target file system is **read-only** while replication is active (you can mount a target read-only via a target mount target to verify files, or inspect replication snapshots) |
| Replication interval | Configurable interval (minimum **15 minutes**) driven by automated replication snapshots |
| Directionality | One-way asynchronous replication from source to target |
| Cross-region prerequisite | Requires Vault/IAM permissions in both regions; target mount target lives in the destination VCN |

How replication and failover work step by step:

1. **Provision the target file system**: Create an empty target file system in the destination AD or region (matching Vault key policies if using customer-managed keys). Do not write data to the target before linking it.
2. **Create the replication resource**: Link the source file system to the target file system with a replication interval (minimum 15 minutes). OCI creates an initial baseline snapshot on the source and transfers it to the target.
3. **Ongoing delta sync**: At each interval, OCI takes a new replication snapshot on the source, calculates the delta from the previous replication snapshot, and sends only changed blocks to the target.
4. **Failover / promotion**: If the primary AD or region becomes unavailable, **detach** (delete) the replication resource on the target side (`oci fs replication delete` or detach in Console). Detaching promotes the target file system from read-only replica mode into an independent **read-write** file system. Create an export on a mount target in the DR VCN and mount clients onto the promoted file system.

```bash
# Create a replication link from Ashburn source to Phoenix target (15-minute interval)
oci fs replication create \
  --compartment-id ocid1.compartment.oc1..exampleprod \
  --source-id ocid1.filesystem.oc1.iad.examplefs01 \
  --target-id ocid1.filesystem.oc1.phx.examplefsdr \
  --replication-interval 15 \
  --display-name fs-iad-to-phx

# Inspect replication status and last snapshot synchronization time
oci fs replication get \
  --replication-id ocid1.replication.oc1.iad.examplerep01
```

:::warning Replication gotchas during DR drills and daily operations
- **Target file system must be unused before enabling replication**: If anyone wrote files, created exports with writes, or created manual snapshots on the target file system first, replication setup fails.
- **Deleting source snapshots managed by replication**: Never delete internal replication snapshots manually; breaking the common baseline forces a full resynchronization.
- **Export options are not automatically replicated**: File System Replication copies file system data and snapshots, not mount targets or VCN export options. Pre-create or automate your DR mount target, security lists, and export rules in the destination region ahead of any failover.
:::

:::exam-lens Recognizing File Storage metering and replication rules on 1Z0-1072-26
Expect `oci-3.2` scenarios to test these operational behaviors:
1. **`meteredBytes` stays high after `rm`**: Check both the **hourly** metering update delay and **existing snapshots** that still hold references to deleted blocks.
2. **In-transit TLS encryption**: Uses `oci-fss-utils` (`mount -t oci-fss`), connects to **TCP port 2051** on the mount target IP, requires no mount target config change, and supports `-o fips`.
3. **File System Replication**: Asynchronous (minimum 15-minute interval), requires an empty target file system, keeps the target read-only until replication is detached/deleted for failover, and requires separate DR mount target and export setup.
:::
