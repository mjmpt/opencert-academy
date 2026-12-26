---
id: aplus-l-1-3.3
exam: aplus
exam_version: "V15 (Core 1: 220-1201, Core 2: 220-1202), launched 2025-03-25"
objective_ids: [aplus-c1-3.3]
lang: en
title: "Storage devices: HDD, SSD, NVMe, RAID and removable media"
summary: "How to choose and install hard drives, SATA and NVMe solid state drives, and removable storage, how RAID levels trade capacity for redundancy, and how to prepare a new drive in Windows."
origin: ai-draft
sources:
  - url: https://learn.microsoft.com/en-us/windows-server/storage/storage-spaces/overview
    title: "Storage Spaces overview (Microsoft Learn)"
    checked: 2026-11-24
    expect: ["storage spaces"]
  - url: https://learn.microsoft.com/en-us/windows-server/administration/windows-commands/diskpart
    title: "diskpart (Microsoft Learn)"
    checked: 2026-11-24
    expect: ["diskpart"]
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
A small engineering firm has three storage requests. A CAD workstation boots slowly from a 2 TB hard drive. The office file server needs more space and should survive a single drive failure. And a project manager wants an external drive to take project archives to a client site. You need to pick the right drive types, decide on a RAID level, and install and prepare the drives.
:::

## What you need to know

### Hard disk drives

**HDDs** store data on spinning magnetic platters read by moving heads. Speeds are given in **RPM**: 5,400 RPM (laptops, low power), 7,200 RPM (desktops), 10,000 and 15,000 RPM (older enterprise drives). Form factors are **3.5-inch** (desktops, servers, NAS) and **2.5-inch** (laptops). HDDs offer the lowest cost per terabyte and suit bulk storage and backups, but are slower and more fragile than SSDs.

### Solid state drives

**SSDs** use flash memory with no moving parts: faster, quieter and more shock-resistant.

- **SATA SSDs** use the SATA interface (up to about 600 MB/s) in 2.5-inch or M.2 form.
- **NVMe SSDs** use PCIe lanes and the NVMe protocol for much higher speeds (several GB/s). Usually **M.2**, sometimes add-in cards or U.2 in servers.

**M.2** is a form factor, not a protocol. An M.2 slot may support NVMe, SATA or both; key notches (**M key**, **B+M key**) and length codes (2242, 2260, 2280) must match the slot. **mSATA** is an older small form factor for SATA SSDs.

### RAID

**RAID** (redundant array of independent disks) combines drives for performance, redundancy or both.

| Level | Minimum drives | Usable capacity | Survives | Notes |
|---|---|---|---|---|
| RAID 0 (striping) | 2 | 100% | No failures | Fast, no redundancy |
| RAID 1 (mirroring) | 2 | 50% | 1 failure | Simple, good for OS drives |
| RAID 5 (striping with parity) | 3 | (n-1) drives | 1 failure | Good balance; slow rebuilds on large drives |
| RAID 6 (double parity) | 4 | (n-2) drives | 2 failures | Safer for large arrays |
| RAID 10 (mirror + stripe) | 4 | 50% | 1 per mirror pair | Fast and redundant, costly |

RAID is not a backup. It protects against drive failure, not deletion, ransomware or fire. RAID can be **hardware** (a controller card), **software** (OS features such as Windows Storage Spaces or Linux mdadm) or built into a NAS.

### Removable storage

- **USB flash drives** and **external SSDs or HDDs** over USB or Thunderbolt.
- **Memory cards**: SD, microSD, CFexpress, used in cameras and phones.
- **Optical discs** (CD, DVD, Blu-ray): now rare, but still used for some archives and legacy installs.

For a client visit with sensitive archives, choose an encrypted external SSD (hardware encryption or BitLocker To Go).

## How it works in practice

**CAD workstation.** Install a 1 TB NVMe SSD in the free M.2 2280 slot (check the board supports NVMe in that slot). Clone the HDD or reinstall Windows on the SSD, then keep the HDD as a data drive. Set the SSD first in the firmware boot order.

**File server.** Four 8 TB drives in RAID 6 give 16 TB usable and survive two failures; RAID 5 would give 24 TB but survives only one failure, and rebuilding an 8 TB drive takes a long time with the array at risk. Choose RAID 6, and keep backups elsewhere.

**Prepare a new data drive in Windows.** The graphical tool is **Disk Management** (`diskmgmt.msc`): initialize as **GPT**, create a volume, format NTFS, assign a letter. The same steps with diskpart:

```text
C:\> diskpart
DISKPART> list disk
DISKPART> select disk 2
DISKPART> convert gpt
DISKPART> create partition primary
DISKPART> format fs=ntfs quick label=Data
DISKPART> assign letter=D
```

Be very careful to select the right disk; `clean` and `format` destroy data.

On Linux, `lsblk` lists block devices so you can confirm the new disk before partitioning:

```text
$ lsblk
NAME        SIZE TYPE MOUNTPOINT
nvme0n1     1.8T disk
|-nvme0n1p1 512M part /boot/efi
`-nvme0n1p2 1.8T part /
sda         7.3T disk
```

### Diagnose before replacing a drive

Use the evidence that matches the symptom instead of treating every slow or missing file as a failed disk. For the CAD workstation, collect the boot drive model, interface, health report and recent events. High disk activity on an HDD supports an SSD upgrade; growing reallocated sectors or intermittent disappearance means protect data and plan replacement. Do not make a clone of a failing disk the only copy.

For the file server, first identify the array state in its management view and compare it with the recorded drive serial numbers. A degraded status means redundancy has already been consumed. Confirm the failed member and replacement compatibility before removing a disk. Verify a readable backup; healthy RAID does not prove backup availability. Monitor rebuild progress and alerts; share availability does not prove completion.

Before initializing a Windows data disk, compare `list disk` size with its label and ticket because disk numbers can change. If an existing volume is expected, stop and inspect it; initialization and formatting alter disk structures. After creating a new volume, confirm its label, capacity, letter and file system in Disk Management, then create and reopen a small test file.

:::predict The server alert shows `Array state: Degraded`, bay 3 is marked failed, and the latest backup job is marked successful but has not been restore-tested. What should the technician verify before removing a drive?
Match bay 3 to the recorded drive and confirm the array's supported replacement procedure and the backup's recoverability. A successful job status does not prove restoreability. Keep the system's current state recorded and avoid removing a different member based only on disk order.
:::

### Partition styles and file systems

New drives must be **initialized** with a partition style. **GPT** (GUID partition table) is the modern standard, supports drives larger than 2 TB and many partitions, and is required to boot Windows in UEFI mode. **MBR** (master boot record) is the legacy style, limited to 2 TB and four primary partitions. File system choice depends on the OS and use: **NTFS** for Windows internal drives (permissions, encryption, large files), **exFAT** for removable drives shared between Windows and macOS, **FAT32** for small or very old devices (4 GB file size limit), **ext4** or **XFS** on Linux and **APFS** on macOS.

### Checking drive health

Before reusing or trusting a drive, check its health. Drives report **S.M.A.R.T.** data (self-monitoring, analysis and reporting technology) such as reallocated sectors, wear level on SSDs and power-on hours. Windows shows basic status with `Get-PhysicalDisk | Select FriendlyName, HealthStatus, MediaType`, and vendor tools show more detail. A drive with growing reallocated sectors or a low SSD wear percentage should be replaced before it fails. For the file server, configure alerts so a failed or degraded array sends an email, because an array running with one failed drive gives no visible sign to users until a second drive fails.

Record drive models, serial numbers and RAID layout so failed members can be identified.

:::warning Common pitfalls
- **Installing a SATA M.2 SSD in an NVMe-only slot** (or the reverse). Check the manual.
- **Treating RAID as a backup.** Deletions and ransomware replicate across the array instantly.
- **Choosing RAID 5 for large drives** without considering rebuild time and risk.
- **Selecting the wrong disk in diskpart.** Always confirm size and number with `list disk` first.
- **Using MBR on drives above 2 TB.** MBR cannot address the full size; use GPT.
- **Carrying unencrypted client data on removable drives.** Use encryption.
:::

:::exam-lens Exam focus
- Compare HDDs, SATA SSDs and NVMe SSDs and pick one for a use case.
- Identify form factors: 2.5-inch, 3.5-inch, M.2 (key and length), mSATA.
- Choose a RAID level (0, 1, 5, 6, 10) for capacity and fault tolerance.
- Select removable media for a task and prepare a drive (initialize, partition, format).
:::

## Summary

- HDDs are cheap per TB; SSDs are fast; NVMe is the fastest common option.
- M.2 is a form factor that can carry SATA or NVMe.
- RAID 1, 5, 6 and 10 add redundancy; RAID 0 does not; none replace backups.
- Initialize new disks as GPT and format with the right file system.
- Encrypt removable drives that carry sensitive data.
