---
id: ace-l-3.1b
exam: gcp-ace
exam_version: "exam guide current on 2026-11-22 (PDF carries no date)"
objective_ids: [ace-3.1]
lang: en
title: "Managing VMs: snapshots, images, resizing and patching"
summary: "Back up and restore disks with snapshots and images, resize VMs and disks, and keep operating systems patched with VM Manager."
origin: ai-draft
sources:
  - url: https://cloud.google.com/compute/docs/disks/snapshots
    title: "Disk snapshots (Google Cloud)"
    checked: 2026-11-23
    expect: ["snapshot", "schedule"]
  - url: https://cloud.google.com/compute/docs/images
    title: "Images (Google Cloud)"
    checked: 2026-11-23
    expect: ["image"]
  - url: https://cloud.google.com/compute/docs/os-patch-management
    title: "OS patch management (Google Cloud)"
    checked: 2026-11-23
    expect: ["patch", "vm manager"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Operational scenario
A VM that hosts a legacy reporting tool ran out of disk space on Monday, and on Wednesday a bad update corrupted its configuration. Nobody had a backup. The security team also wants every Linux VM patched monthly with a report. You set up resizing, scheduled snapshots, a golden image and automated patching.
:::

## Disk snapshots, custom images and VM patching

### Snapshots

A **snapshot** is a point-in-time copy of a disk. The first snapshot copies the whole disk, and later ones store only the changes since the previous snapshot, so a chain costs less than full copies. Snapshots are global resources, stored in a Cloud Storage location you choose (multi-regional or regional) and can restore a disk in any zone. Types include standard and **archive** snapshots (cheaper, kept at least 90 days), and **instant snapshots**, which are very fast and stay in the zone, good for quick rollback but not for disaster recovery.

A **snapshot schedule** is a resource policy attached to disks. It defines frequency, start time and **retention** (for example, keep 14 days), so old snapshots are deleted automatically. Snapshots are crash-consistent unless you quiesce the file system or application before taking them. For databases, use the engine's own backup method or an application-consistent snapshot approach.

### Images and machine images

An **image** is a boot disk template. You create a custom image from a disk, snapshot or another image, put it in an **image family**, and use it for new VMs and templates. A **golden image** has the OS hardened and agents installed so every new VM starts the same. A **machine image** captures the whole VM configuration and all its disks, useful for cloning or backing up a complete VM. Use deprecation states to retire an old image safely while still allowing existing users.

### Resizing

| Action | Downtime | Notes |
|---|---|---|
| Increase disk size | None | Then grow the partition and file system inside the guest |
| Decrease disk size | Not supported | Create a smaller disk and copy data |
| Change machine type | VM must be stopped | Stop, change, start |
| Add vCPU or memory with a custom type | VM must be stopped | Same procedure |
| Move VM to another zone | Needs a stop, via snapshot or a move command | Plan it as a change |

### Patch management with VM Manager

**VM Manager** includes **OS Patch Management**. The **OS Config agent** runs on each VM, and a **patch deployment** schedules updates across VMs selected by zone, label or name. You can run one-time patch jobs or recurring deployments, set reboot behavior, add pre and post patch scripts, and get a report on compliance. Windows and Linux are supported. VM Manager needs the OS Config API enabled and metadata `enable-osconfig=TRUE` on the project or VMs.

## Back up, resize and patch VMs safely

Resize the full disk without stopping the VM:

```bash
gcloud compute disks resize reporting-disk --zone=europe-west4-a --size=200GB
gcloud compute ssh reporting-1 --zone=europe-west4-a --tunnel-through-iap --command="sudo growpart /dev/sda 1 && sudo resize2fs /dev/sda1"
```

Make a snapshot schedule so the loss of Wednesday cannot repeat, and attach it:

```bash
gcloud compute resource-policies create snapshot-schedule daily-14d \
  --region=europe-west4 --max-retention-days=14 \
  --start-time=01:00 --daily-schedule --on-source-disk-delete=keep-auto-snapshots \
  --storage-location=eu

gcloud compute disks add-resource-policies reporting-disk --zone=europe-west4-a \
  --resource-policies=daily-14d
```

Take a manual snapshot before risky changes and restore it into a new disk if the change fails:

```bash
gcloud compute disks snapshot reporting-disk --zone=europe-west4-a --snapshot-names=before-upgrade
gcloud compute disks create reporting-disk-restored --zone=europe-west4-a --source-snapshot=before-upgrade
```

To replace the boot disk of a VM, stop it, detach the old boot disk, attach the restored disk as boot and start. Create a golden image from a prepared VM:

```bash
gcloud compute instances stop golden-vm --zone=europe-west4-a
gcloud compute images create web-golden-2026-11 --source-disk=golden-vm --source-disk-zone=europe-west4-a \
  --family=web-golden --storage-location=eu
```

Patch every VM labeled `env=prod` on the first Sunday of the month at 03:00, rebooting if required:

```bash
gcloud compute os-config patch-deployments create monthly-linux \
  --file=patch-deployment.yaml
```

```yaml
instanceFilter:
  groupLabels:
    - labels: { env: prod }
patchConfig:
  rebootConfig: DEFAULT
  apt: { type: DIST }
recurringSchedule:
  timeZone: { id: Europe/Amsterdam }
  timeOfDay: { hours: 3 }
  monthly:
    weekDayOfMonth: { weekOrdinal: 1, dayOfWeek: SUNDAY }
duration: 7200s
rollout:
  mode: ZONE_BY_ZONE
  disruptionBudget: { percentage: 20 }
```

The `ZONE_BY_ZONE` rollout with a disruption budget patches one zone at a time and limits how many VMs are down together, which avoids a repeat of the simultaneous reboot outage.

### Comparing the protection tools

| Tool | Protects against | Restores |
|---|---|---|
| Snapshot schedule | Corruption, deletion of data | A disk to a point in time |
| Machine image | Loss of whole VM definition | The VM with its disks |
| Custom image | Slow or inconsistent builds | New identical VMs |
| Regional persistent disk | Zone failure | Automatic failover, not point in time |

### A maintenance calendar that works

Combine the tools into a routine. Snapshot schedules run daily and keep 14 days. A golden image is rebuilt monthly, after patching, and a new instance template points to the new image family so that MIG rolling updates deliver patched VMs without in-place patching. Long-lived pet VMs, such as the reporting server, are patched in place with VM Manager. Run a restore drill each quarter: create a disk from last night's snapshot, attach it to a test VM and verify that the application starts. A backup that has never been restored is a hope, not a control.

Costs add up quietly. Snapshots of many large disks with long retention are a common line item, and orphaned snapshots from deleted disks remain unless the schedule was created with the `delete-auto-snapshots` behavior for source-disk deletion. Review the snapshot list by age monthly, label snapshots by owner and set the retention to what policy requires rather than what feels safe.

## Operational gotchas to watch for

- **Relying on a regional disk as a backup.** It replicates writes, including corruption. Snapshots give point-in-time recovery.
- **Forgetting to grow the file system.** The disk is bigger but the OS still shows the old size.
- **Snapshots without retention.** Storage grows forever and cost follows.
- **Treating a snapshot as application-consistent.** Flush or quiesce databases first.
- **Patching all VMs at once.** Use zone-by-zone rollouts with a disruption budget.
- **Deleting an image that templates still reference.** New VMs then fail to create.

:::warning Shrinking a persistent disk is not supported in place
You can **grow** a Compute Engine persistent disk online without downtime (then extend the guest OS filesystem), but you cannot shrink an existing disk directly. To downsize, create a smaller disk, copy required data over, verify integrity, and swap the mount cleanly.
:::

:::predict A team needs to patch 40 Linux VMs across two projects every Sunday night with automatic pre-patch tracking and controlled rollout waves. Which built-in Compute Engine capability helps?
**VM Manager** (OS Patch Management) schedules patch deployments across groups of labeled VMs using disruption budgets and tracks patch compliance directly in the console.
:::

Before resizing a VM machine type or swapping a boot disk, take an **on-demand disk snapshot** so rollback takes minutes if an OS driver or application config misbehaves after restart. Keep **snapshot schedules** configured on stateful disks and tag snapshots with retention rules so stale backups do not bloat monthly storage bills.

Audit orphaned persistent disks and forgotten snapshots quarterly to eliminate unnecessary storage charges after retired VMs are deleted, keeping project billing clean across every department.

Verify cross-region snapshot replication rules match your disaster recovery objectives (RPO and RTO) so a regional outage never takes both live disks and backups offline together.

Record every boot-disk resize and custom image promotion inside the change ticket so operators know which exact OS image version underpins each production VM fleet.

:::exam-lens What the exam tests
- Choose snapshots, images or machine images from the recovery or cloning need.
- Configure a snapshot schedule with retention.
- Resize disks and machine types and know which need downtime.
- Use VM Manager patch deployments with labels and rollout limits.
- Know that disks can grow but not shrink.
:::
