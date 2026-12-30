---
id: oci-l-3.1b
exam: oracle-1z0-1072-26
exam_version: "validated against Oracle Cloud Infrastructure 2026"
objective_ids: [oci-3.1]
lang: en
title: "Block Volume performance tiers, auto-tuning, and online resizing"
summary: "Scale Block Volume VPU performance tiers from Lower Cost to Ultra High Performance, enable performance and detached auto-tuning, and expand volumes online."
origin: ai-draft
sources:
  - url: https://docs.oracle.com/iaas/Content/Block/Concepts/blockvolumeperformance.htm
    title: "Block Volume Performance (Oracle)"
    checked: 2026-12-30
    expect: ["Block Volume Performance"]
  - url: https://docs.oracle.com/iaas/Content/Block/Tasks/resizingavolume.htm
    title: "Resizing a Volume (Oracle)"
    checked: 2026-12-30
    expect: ["Resizing a Volume"]
  - url: https://docs.oracle.com/iaas/Content/Block/Concepts/overview.htm
    title: "Overview of Block Volume (Oracle)"
    checked: 2026-12-30
    expect: ["Overview of Block Volume"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Change Request: End-of-Quarter Analytics Latency and Disk Space Alert
A PostgreSQL reporting database runs on a 1 TB block volume configured at the default Balanced tier. During month-end batch runs, disk queue depth spikes and query latency triples, while storage utilization reaches 91 percent. Between batch windows, the reporting volume sits mostly idle, and several staging volumes stay detached for three weeks each month. Your change window allows online updates only: no instance reboots and no downtime.
:::

## Elastic performance tiers and Volume Performance Units

OCI Block Volume decouples storage capacity from storage performance using **Volume Performance Units (VPUs)** per GB. Rather than provisioning separate disk classes or migrating data across storage pools, you adjust `--vpus-per-gb` dynamically on an existing block volume or boot volume without detaching it or restarting the instance.

| Performance tier | VPUs per GB | IOPS per GB | Max IOPS per volume | Throughput per GB | Max throughput per volume | Typical workload |
|---|---|---|---|---|---|---|
| Lower Cost | 0 | 2 | 3,000 | 240 KB/s | 480 MB/s | Sequential streaming, logs, detached archives |
| Balanced (default) | 10 | 60 | 25,000 | 480 KB/s | 480 MB/s | Standard OS boot disks and general applications |
| Higher Performance | 20 | 75 | 50,000 | 600 KB/s | 680 MB/s | High-I/O transactional workloads and busy web databases |
| Ultra High Performance | 30 to 120 (steps of 10) | Up to 225 (at 120 VPU) | Up to 300,000 (150,000 PV) | Up to 1,800 KB/s (at 120 VPU) | 2,680 MB/s | Mission-critical databases needing maximum IOPS |

Key scaling rules to verify during capacity planning:

- **Balanced (10 VPUs/GB)** is the default for newly created block and boot volumes.
- **Lower Cost (0 VPUs/GB)** carries no VPU surcharge and delivers up to 3,000 IOPS per volume, making it suited for large sequential reads or writes, though it does not carry the Block Volume IOPS performance SLA.
- **Ultra High Performance (30 to 120 VPUs/GB)** increments in steps of 10 VPUs/GB. Reaching maximum IOPS and throughput above Higher Performance requires **multipath-enabled iSCSI attachments** on supported compute shapes; paravirtualized attachments cap lower (up to 150,000 IOPS).
- **Compute shape network cap**: A small compute shape with limited network bandwidth bottlenecks a high-VPU volume before the volume hits its theoretical ceiling. Always check the instance shape's maximum block storage bandwidth alongside volume VPUs.

:::predict Predict before checking: a 200 GB block volume is set to Balanced (10 VPUs/GB). What are its expected maximum IOPS and throughput before compute shape limits?
At 60 IOPS/GB and 480 KB/s/GB, a 200 GB Balanced volume provides 12,000 IOPS and 96,000 KB/s (about 93.75 MB/s). Both numbers are well below the Balanced per-volume ceilings of 25,000 IOPS and 480 MB/s.
:::

## Performance-based and detached volume auto-tuning

Manual VPU changes work well for predictable maintenance windows, but many workloads experience unplanned bursts or sit detached between test cycles. OCI Block Volume provides two **auto-tuning policies** that adjust VPUs automatically.

1. **Detached Volume Auto-Tuning (`DETACHED_VOLUME`)**: When a volume is detached from all instances, OCI automatically lowers its performance level to **0 VPUs/GB (Lower Cost)** so you stop paying for idle performance tiers. When you reattach the volume, OCI automatically restores the volume to its configured default VPU setting.
2. **Performance-Based Auto-Tuning (`PERFORMANCE_BASED`)**: OCI monitors actual IOPS and throughput demand on the volume. When workload demand approaches the volume's current ceiling, OCI automatically increases VPUs/GB in steps of 10 up to a **maximum VPU per GB cap** (`maxVpusPerGB`, from 20 up to 120) that you specify. When sustained demand drops back down, OCI scales the VPU setting back down toward the baseline tier.

To enable both policies in one CLI update while keeping a baseline of 10 VPUs/GB:

```bash
oci bv volume update \
  --volume-id ocid1.volume.oc1.iad.examplepg01 \
  --vpus-per-gb 10 \
  --autotune-policies '[{"autotune-type":"PERFORMANCE_BASED","maxVpusPerGB":50},{"autotune-type":"DETACHED_VOLUME"}]'
```

Use `oci bv boot-volume update --boot-volume-id <ocid>` with the same `--vpus-per-gb` and `--autotune-policies` flags when tuning an OS boot volume. Auto-tuning for Ultra High Performance levels above 20 VPUs/GB requires multipath-capable iSCSI attachments so the guest OS can actually consume the higher IOPS when OCI scales up.

When sizing auto-tuning policies, check the instance shape network bandwidth and vCPU count alongside the volume ceiling. A small compute shape with a 1 Gbps or 2 Gbps storage network cap saturates its host NIC before an Ultra High Performance volume can deliver 300,000 IOPS. In addition, detached auto-tuning reduces cost during multi-week test pauses without forcing administrators to track manual tier changes in spreadsheets, because OCI restores the baseline VPU setting automatically on the next attach operation.

## Hands-on lab: inspect a volume and adjust VPU performance tier

Practice checking the current block volume state and raising its performance tier from Balanced (10 VPUs/GB) to Higher Performance (20 VPUs/GB) using the OCI CLI simulation below.

```oca-lab
{
  "id": "oci-l-3-1b-vpu-terminal",
  "type": "terminal",
  "title": "Inspect and tune Block Volume VPU performance",
  "prompt": "Inspect block volume ocid1.volume.oc1.iad.exampleapp01, raise its performance tier to Higher Performance (20 VPUs/GB), and verify the updated configuration.",
  "trademark": "Illustrative local OCI exercise based on Oracle Cloud Infrastructure documentation. Oracle and Oracle Cloud Infrastructure are trademarks or registered trademarks of Oracle and/or its affiliates. OpenCert Academy is not affiliated with or endorsed by Oracle.",
  "hostTitle": "operator@oci-lab: ~ (local simulation)",
  "envBadge": "OCI CLI / Block Volume simulation",
  "promptText": "[operator@oci-lab ~]$",
  "cwd": "/home/operator",
  "welcome": "Local OCI CLI simulation for Block Volume inspection and VPU tuning. No commands leave your browser.",
  "helpText": "Use Hint to display the expected command for the active task, or run clear to clean the screen.",
  "commands": {
    "oci bv volume get --volume-id ocid1.volume.oc1.iad.exampleapp01": "{\n  \"data\": {\n    \"availability-domain\": \"Uocm:US-ASHBURN-AD-1\",\n    \"display-name\": \"pg-reporting-data\",\n    \"id\": \"ocid1.volume.oc1.iad.exampleapp01\",\n    \"lifecycle-state\": \"AVAILABLE\",\n    \"size-in-gbs\": 1024,\n    \"vpus-per-gb\": 10\n  }\n}"
  },
  "tasks": [
    {
      "id": "inspect-volume",
      "prompt": "Run a read-only check on volume ocid1.volume.oc1.iad.exampleapp01 to confirm its current size and vpus-per-gb setting.",
      "hint": "oci bv volume get --volume-id ocid1.volume.oc1.iad.exampleapp01",
      "accept": [
        "^oci\\s+bv\\s+volume\\s+get\\s+--volume-id\\s+ocid1\\.volume\\.oc1\\.iad\\.exampleapp01(\\s+.*)?$"
      ],
      "output": "{\n  \"data\": {\n    \"availability-domain\": \"Uocm:US-ASHBURN-AD-1\",\n    \"display-name\": \"pg-reporting-data\",\n    \"id\": \"ocid1.volume.oc1.iad.exampleapp01\",\n    \"lifecycle-state\": \"AVAILABLE\",\n    \"size-in-gbs\": 1024,\n    \"vpus-per-gb\": 10\n  }\n}",
      "success": "Confirmed volume pg-reporting-data is 1024 GB at 10 VPUs/GB (Balanced).",
      "diagnostics": [
        {
          "match": "^oci\\s+bv\\s+volume\\s+list\\b",
          "why": "Use oci bv volume get with --volume-id ocid1.volume.oc1.iad.exampleapp01."
        },
        {
          "match": "^oci\\s+bv\\s+volume\\s+update\\b",
          "why": "Run oci bv volume get first before applying the VPU change."
        }
      ]
    },
    {
      "id": "update-vpu",
      "prompt": "Update ocid1.volume.oc1.iad.exampleapp01 to Higher Performance (20 VPUs/GB).",
      "hint": "oci bv volume update --volume-id ocid1.volume.oc1.iad.exampleapp01 --vpus-per-gb 20",
      "accept": [
        "^oci\\s+bv\\s+volume\\s+update\\s+--volume-id\\s+ocid1\\.volume\\.oc1\\.iad\\.exampleapp01\\s+--vpus-per-gb\\s+20(\\s+.*)?$",
        "^oci\\s+bv\\s+volume\\s+update\\s+--vpus-per-gb\\s+20\\s+--volume-id\\s+ocid1\\.volume\\.oc1\\.iad\\.exampleapp01(\\s+.*)?$"
      ],
      "afterCommands": {
        "oci bv volume get --volume-id ocid1.volume.oc1.iad.exampleapp01": "{\n  \"data\": {\n    \"availability-domain\": \"Uocm:US-ASHBURN-AD-1\",\n    \"display-name\": \"pg-reporting-data\",\n    \"id\": \"ocid1.volume.oc1.iad.exampleapp01\",\n    \"lifecycle-state\": \"AVAILABLE\",\n    \"size-in-gbs\": 1024,\n    \"vpus-per-gb\": 20\n  }\n}"
      },
      "output": "{\n  \"data\": {\n    \"display-name\": \"pg-reporting-data\",\n    \"id\": \"ocid1.volume.oc1.iad.exampleapp01\",\n    \"lifecycle-state\": \"AVAILABLE\",\n    \"size-in-gbs\": 1024,\n    \"vpus-per-gb\": 20\n  }\n}",
      "success": "Updated volume tier to 20 VPUs/GB (Higher Performance) online with zero downtime.",
      "diagnostics": [
        {
          "match": "^oci\\s+bv\\s+volume\\s+update\\b.*--vpus-per-gb\\s+(0|10)\\b",
          "why": "Higher Performance requires --vpus-per-gb 20, not 0 or 10."
        },
        {
          "match": "^oci\\s+bv\\s+volume\\s+update\\b.*--vpus-per-gb\\s+(30|40|50|120)\\b",
          "why": "Values from 30 to 120 select Ultra High Performance. Use 20 for Higher Performance."
        }
      ]
    },
    {
      "id": "verify-update",
      "prompt": "Re-run oci bv volume get to confirm the persisted vpus-per-gb value in the control plane.",
      "hint": "oci bv volume get --volume-id ocid1.volume.oc1.iad.exampleapp01",
      "accept": [
        "^oci\\s+bv\\s+volume\\s+get\\s+--volume-id\\s+ocid1\\.volume\\.oc1\\.iad\\.exampleapp01(\\s+.*)?$"
      ],
      "output": "{\n  \"data\": {\n    \"availability-domain\": \"Uocm:US-ASHBURN-AD-1\",\n    \"display-name\": \"pg-reporting-data\",\n    \"id\": \"ocid1.volume.oc1.iad.exampleapp01\",\n    \"lifecycle-state\": \"AVAILABLE\",\n    \"size-in-gbs\": 1024,\n    \"vpus-per-gb\": 20\n  }\n}",
      "success": "Verified vpus-per-gb is now 20 while the volume remains AVAILABLE."
    }
  ]
}
```

## Online volume resizing and guest OS expansion

When an application volume runs low on disk space, OCI allows **online resizing** of both block volumes and boot volumes up to **32 TB**, increasing size in **1 GB** increments while the volume stays attached and mounted. You can only **increase** volume size; shrinking an existing volume is not supported. To reduce capacity, create a new smaller volume and copy the data at the filesystem level.

Online resizing is a two-phase procedure:

1. **Control-plane expansion**: Resize the volume in the OCI Console, API, or CLI (`oci bv volume update --size-in-gbs <new_size>`). Wait for the volume state to return to `AVAILABLE` and show the new size.
2. **Guest OS rescan and filesystem extension**: Increasing the cloud disk allocation does not automatically grow partitions or filesystems inside Linux or Windows. Inside the guest OS, rescan the block device (or run the OCI-provided rescan commands for iSCSI or paravirtualized disks), extend the partition if partitioned (`growpart`), and grow the filesystem (`resize2fs` for ext4, `xfs_growfs` for XFS, or `oci-growfs` on Oracle Linux images). On Windows Server instances, open Disk Management or run `diskpart` (`rescan` followed by `extend`) to claim the unallocated space on the expanded volume.

For boot volumes that need more root filesystem space, follow the exact same sequence using `oci bv boot-volume update --boot-volume-id <ocid> --size-in-gbs <new_size>` before running `oci-growfs` inside the guest. Remember that boot volumes also require an explicit minimum size equal to or larger than the source image size, and any offline or online resize preserves existing data intact.

```bash
# Phase 1: Expand the block volume in OCI control plane
oci bv volume update \
  --volume-id ocid1.volume.oc1.iad.exampleapp01 \
  --size-in-gbs 2048

# Phase 2: Inside Oracle Linux guest (rescan SCSI/PV device and grow partition + XFS/ext4)
sudo dd iflag=direct if=/dev/oracleoci/oraclevdb of=/dev/null count=1
echo 1 | sudo tee /sys/class/block/sdb/device/rescan
sudo /usr/libexec/oci-growfs -y
```

:::warning Common online resizing and performance mistakes
- **Forgetting the OS rescan and filesystem grow step**: `df -h` keeps showing the old capacity even after OCI reports 2048 GB until the guest OS rescans the disk and expands the partition and filesystem.
- **Attempting to shrink a block volume**: OCI rejects any `--size-in-gbs` smaller than the current provisioned size.
- **Raising VPUs past Ultra High Performance limits on paravirtualized attachments**: Paravirtualized attachments do not support multipath I/O and cap below iSCSI UHP ceilings. Switch to multipath iSCSI before relying on 30 to 120 VPUs/GB.
- **Ignoring replica or backup constraints during resize**: If a volume is part of cross-region replication, review replication behavior before resizing, because resized source volumes propagate capacity changes to replicas only under supported states.
:::

:::exam-lens Choosing VPU tiers and auto-tuning on 1Z0-1072-26
For exam scenarios, match the workload symptom to the OCI Block Volume control:
- **Sequential logs or detached cost savings**: 0 VPUs/GB (Lower Cost) or `DETACHED_VOLUME` auto-tuning.
- **General workloads**: 10 VPUs/GB (Balanced, default).
- **Predictable high random I/O**: 20 VPUs/GB (Higher Performance) or 30 to 120 VPUs/GB (Ultra High Performance) with multipath iSCSI.
- **Unpredictable spikes**: `PERFORMANCE_BASED` auto-tuning with a `maxVpusPerGB` ceiling so VPUs rise during bursts and return to baseline afterward.
- **Low disk space without downtime**: Online resize via `oci bv volume update --size-in-gbs` followed by guest OS rescan and filesystem extension.
:::
