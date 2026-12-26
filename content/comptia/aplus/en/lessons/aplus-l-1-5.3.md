---
id: aplus-l-1-5.3
exam: aplus
exam_version: "V15 (Core 1: 220-1201, Core 2: 220-1202), launched 2025-03-25"
objective_ids: [aplus-c1-5.3]
lang: en
title: "Troubleshooting storage drives and RAID arrays"
summary: "How to diagnose missing drives, boot device errors, slow or noisy drives, S.M.A.R.T. warnings, data loss and degraded RAID arrays, and how to recover safely."
origin: ai-draft
sources:
  - url: https://learn.microsoft.com/en-us/windows-server/administration/windows-commands/chkdsk
    title: "chkdsk (Microsoft Learn)"
    checked: 2026-11-24
    expect: ["chkdsk"]
  - url: https://learn.microsoft.com/en-us/windows-server/storage/storage-spaces/overview
    title: "Storage Spaces overview (Microsoft Learn)"
    checked: 2026-11-24
    expect: ["storage spaces"]
  - url: https://www.man7.org/linux/man-pages/man8/lsblk.8.html
    title: "lsblk(8) Linux manual page"
    checked: 2026-11-24
    expect: ["lsblk"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
An architect's desktop shows "No bootable device found" after a weekend power cut. The office NAS emails an alert that its RAID 5 array is "degraded". And a user complains that his laptop has become very slow, with the disk at 100 percent in Task Manager and a faint clicking noise. Storage faults risk data loss, so the order of your actions matters as much as the fix.
:::

## What you need to know

### Protect the data first

Before running repair tools on a drive that holds the only copy of important data, check backups. A failing drive can die completely during heavy repair activity. If there is no backup and the drive is failing, copy the most important data first, or stop and send it to a data recovery service.

### Common symptoms

| Symptom | Likely causes |
|---|---|
| "No bootable device" / "Operating system not found" | Wrong boot order, disconnected or failed drive, damaged boot loader, BIOS mode mismatch (UEFI vs legacy) |
| Drive not detected in firmware | Loose data or power cable, failed drive, disabled port, M.2 slot sharing lanes with SATA ports |
| Drive in firmware but not in Windows | Not initialized or no partition, no drive letter, missing storage driver (RAID/NVMe) |
| Clicking or grinding noise (HDD) | Mechanical failure: back up immediately |
| Slow performance, 100 percent disk | Failing drive, nearly full drive, too little RAM causing paging, malware |
| S.M.A.R.T. warning | Drive predicts failure: replace soon |
| Read/write errors, corrupted files | Bad sectors, file system damage, failing cable |
| Extended read/write times | Failing HDD or overheating SSD throttling |

### S.M.A.R.T.

Drives track **S.M.A.R.T.** attributes such as reallocated sectors, pending sectors, error counts, temperature and, for SSDs, wear level. Firmware or tools warn when thresholds are crossed. A warning means plan a replacement now. On Windows, `Get-PhysicalDisk` shows a basic health status; vendor tools give details.

### File system repair

**chkdsk** checks and repairs NTFS file systems. `chkdsk C: /f` fixes errors (needs exclusive access, so it runs at the next restart for the system drive); `/r` also scans for bad sectors and recovers readable data, which takes much longer. Avoid `/r` on a drive that is clearly failing mechanically; copy data off first.

### Boot problems

If the drive is detected but Windows does not start, use **Windows Recovery Environment (WinRE)** from installation media: **Startup Repair**, or the command prompt with `bootrec` and `bcdboot` to rebuild boot files. Check that the firmware boot mode (UEFI) matches how the disk was set up (GPT).

### RAID failures

- A **degraded** array has lost one drive (or two in RAID 6) and still works, but without full redundancy.
- A **failed** array has lost more drives than it can tolerate; data is unavailable.
- **Rebuilding** writes data or parity to a replacement drive. Rebuilds are long and stress the remaining drives.

Steps: identify the failed drive (controller software, NAS dashboard, drive LEDs), confirm backups, replace it with a compatible drive, let the rebuild complete and monitor it. Keep a spare drive for important arrays.

### Choosing what to do with the old drive

Failed or replaced drives may still hold readable data. Do not throw them in a drawer or the bin. Record the serial number, keep the drive in a locked location until disposal, and destroy or sanitize it according to the data destruction policy: wipe if the drive still works and policy allows reuse, or physically destroy it (shredding, drilling, degaussing for HDDs) and keep a certificate of destruction from the disposal vendor. For leased or warranty drives that must be returned, check whether the vendor offers a "keep your drive" option, which lets you keep failed drives that hold sensitive data.

## How it works in practice

**Desktop: "No bootable device".**

```text
1. Enter firmware: is the SSD listed? -> yes, but boot order shows USB first and
   boot mode changed to Legacy after the power cut reset settings (CMOS battery weak)
2. Set boot mode UEFI, SSD first, save -> Windows boots
3. Replace CMOS battery; record settings in the ticket
```

**NAS: degraded RAID 5.**

```text
1. Dashboard: drive 3 status "Failed", array "Degraded"
2. Confirm last night's backup completed
3. Order identical-capacity NAS-rated drive; hot-swap drive 3
4. Rebuild starts: estimated 14 hours; avoid heavy jobs; watch for errors
5. Check S.M.A.R.T. of the other drives; plan replacement if any show warnings
```

**Laptop: slow and clicking.**

```text
PS> Get-PhysicalDisk | Select FriendlyName, MediaType, HealthStatus
FriendlyName   MediaType HealthStatus
ST1000LM035    HDD       Warning
```

Check for a verified backup before reading more from the disk. If the disk holds the only copy of critical data, stop and consult the recovery team. If it makes a grinding sound, power it down. Avoid repeated starts and long scans such as `chkdsk /r` on a suspected mechanical failure. After the approved recovery, replace the drive, restore the operating system and files, and verify them with the user.

On Linux systems, `lsblk` confirms which disks and partitions the kernel sees, and `dmesg` shows I/O errors from failing drives.

### Data recovery options

If files were deleted or a partition was lost on a healthy drive, recovery software can often restore them, as long as nothing new has been written over the space. Stop using the drive and recover to a different disk. For physically failed drives, professional recovery services work in clean rooms and are expensive, which is one more reason to keep good backups.

After every storage repair, confirm that the backup job for that system runs successfully the same night. A replaced drive, a rebuilt array or a reinstalled OS can silently break the backup agent or change the paths it protects, and the next failure is the wrong time to find out.

### Read the storage evidence in context

Different tools answer different questions. Firmware detection tells you whether the device is visible before the operating system loads. Disk Management or `Get-PhysicalDisk` can show what Windows recognizes after startup. `lsblk` lists block devices and partitions on Linux, while kernel messages can expose I/O errors. None of these alone confirms that the user's files are intact or that a backup can be restored. Keep the question specific: is the disk absent, present without a usable volume, visible but unhealthy, or healthy while the boot configuration is wrong?

:::predict The laptop evidence shows a clicking HDD and a health status of `Warning`. Which is the safer first action: run `chkdsk /r`, or protect readable user data and plan drive replacement?
Protect the readable data and plan replacement. The sound and warning together indicate a likely failing device. A repair scan can add substantial reads to a mechanically failing disk, and it does not replace a backup. After replacement and restoration, verify that the user can open required files and that the scheduled backup succeeds.
:::

In a degraded RAID array, verify the bay identity before touching a drive. Match the management display to the physical indicator and serial number if available. A mistaken removal can take a working array beyond its fault tolerance. Confirm a recent backup, replace only the identified failed member, and monitor the rebuild to completion. An estimate is not proof of completion. Confirm the array reports a healthy state before returning normal workloads.

In the ticket, name the backup set and time checked, the drive or bay affected, and the post-repair state. RAID can keep a service available after a member failure, but it does not preserve an earlier version after accidental deletion or ransomware. A backup needs a separate, known restore path.

:::warning Common pitfalls
- **Running repair tools before backing up.** Repairs can finish off a failing drive.
- **Replacing a RAID drive with a smaller or incompatible model.** The rebuild will fail.
- **Pulling the wrong drive from a degraded array.** That can turn degraded into failed. Check bay numbers and LEDs.
- **Ignoring S.M.A.R.T. warnings.** They are early notice of failure.
- **Assuming RAID protects against deletion or ransomware.** It does not.
:::

:::exam-lens Exam focus
- Diagnose boot device errors, missing drives, noises, slow performance and S.M.A.R.T. warnings.
- Use chkdsk, recovery tools and firmware settings appropriately.
- Recognize degraded and failed RAID states and replace a failed drive safely.
- Protect data before repair attempts.
:::

## Summary

- Back up first; repair second.
- Check firmware detection, boot order and boot mode for boot errors.
- S.M.A.R.T. warnings and clicking noises mean replace soon.
- Degraded arrays need a prompt, careful replacement and rebuild.
- RAID is redundancy, not backup.
