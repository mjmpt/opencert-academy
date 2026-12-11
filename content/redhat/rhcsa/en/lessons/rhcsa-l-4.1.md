---
id: rhcsa-l-4.1
exam: rhcsa
exam_version: "EX200 on Red Hat Enterprise Linux 10 (official exam page read 2026-12-11)"
objective_ids: [rhc-4.1]
lang: en
title: "GPT partition management"
summary: "List, create, and delete partitions on GPT disks with parted and related tools."
origin: ai-draft
sources:
  - url: https://man7.org/linux/man-pages/man8/lsblk.8.html
    title: "lsblk manual page (man7.org)"
    checked: 2026-12-11
    expect: ["list block devices", "tree"]
  - url: https://www.redhat.com/en/services/training/ex200-red-hat-certified-system-administrator-rhcsa-exam
    title: "RHCSA exam EX200 (Red Hat)"
    checked: 2026-12-11
    expect: ["performance-based", "configurations must persist after reboot"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A new 200 GB disk arrives for a data volume. The administrator must partition it GPT style, create a first partition for the application data, and leave room for growth, then later remove a mis-sized partition without touching the others. Disk identity mistakes here are expensive: partitioning the wrong device destroys its contents at the first write. Enumeration before creation is the whole safety story.

## What you need to know

### Disks are enumerated before they are partitioned

lsblk lists block devices with sizes, types, mountpoints, and tree relationships. Devices appear as sdX or nvmeXnY names with partition children indented beneath. GPT is the modern partitioning scheme using protective protective MBR compatibility plus a primary and backup header with CRC checks, supporting many partitions and large disks beyond legacy limits. parted prints the partition table with parted -s device print, showing free space, partition numbers, start and end sectors, filesystem type guesses, and names. Confirming device size and current contents from this listing prevents the catastrophic wrong-disk write that no undo reverses.

Enumerate first, always. The device name you partition must be proven by size and role.

### Creating partitions reserves space with intent

parted mkpart creates a named partition between start and end positions, using units or percentages. Sizing decisions reserve growth room deliberately rather than consuming the disk on day one. Alignment to physical sector boundaries happens automatically in modern tools. Creating the partition table itself with mklabel gpt on a blank disk precedes any parts. Interactive parted sessions allow inspection between steps, while -s script mode suits repeatable exam sequences. After creation, partprobe or a reboot informs the kernel, and lsblk confirms the new device node before formatting touches it.

Name partitions and reserve growth space at creation. Regretted layouts cost data movement later.

### Removing partitions is surgical and final

parted rm removes a numbered partition, leaving the rest of the table intact. Deleting the wrong number destroys the partition the task needed, and no undelete exists at this layer. Verification by listing after removal confirms the intended hole and surviving partitions. Filesystems on removed partitions become inaccessible even though bytes may linger, which is why backups precede restructuring. Exam tasks pair create and remove operations on GPT disks, grading the final table with print output, so exact numbers and names matter.

Print before and after modifying tables. Numbers shift after deletions, so re-list rather than remembering.

### Partition identity is device plus number

Kernel names such as /dev/sda2 or /dev/nvme0n1p2 identify partitions for formatting and mounting. UUIDs from partitions arrive later with filesystems. Persistent references by filesystem UUID in fstab survive device name changes across hardware moves, a theme the mounting lessons develop. GPT partition GUIDs uniquely identify each partition globally, visible in parted output. Administrators distinguish disk identity, partition number, and filesystem identity as three different handles, choosing the stable one for configuration files. Confusing them is how mounts migrate to the wrong volume after hardware changes.

Use stable identities in persistent config. Device names are enumeration artefacts, GUIDs and UUIDs endure.

Verification means proving the system state, not remembering the commands you ran. Re-run the read only check for the new data disk partitioning and compare each field with the task requirement: the exact path, permission bits, unit state, mount source, or group membership. Then test persistence where the exam demands it: configurations must survive a reboot without intervention, so confirm boot entries, fstab lines, enabled services, and permanent firewall rules rather than trusting runtime state. Check neighbours too. A new mount must not shadow the directory beneath it, a group change must not break the primary group of another user, and a firewall rule added to the wrong zone passes a glance while failing the grader. Record before and after output with the commands used, because on a performance exam the end state is the only evidence that counts. Build a second-source check into every repair: read the same fact through a different tool such as systemctl status beside journalctl, getent beside dig, or lsblk beside parted print, because two independent views agreeing is stronger evidence than one command repeated. When tools disagree, trust the kernel-visible state shown by tools such as findmnt, ss, or ps over configuration intentions, then fix the source layer feeding the mistaken view. Record tool outputs with timestamps in the ticket so a reviewer can reproduce the diagnosis without guessing which host, user, or moment produced the evidence. Finish by asking what the next reboot, reload, or fresh login will preserve of your change, and prove that persistence explicitly when the task depends on it. That reproducibility is what separates a graded end state from a lucky session.

## How it works in practice

Partition a new GPT disk with a named data partition and growth reserve.

1. Enumerate block devices and identify the new disk by size and empty status.
2. Create a GPT partition table on the verified device.
3. Create the named data partition sized to leave explicit growth reserve.
4. Inform the kernel and confirm the new partition node with lsblk.
5. Print the final table and record partition number, start, and end for later steps.

```bash
lsblk -o NAME,SIZE,TYPE,MOUNTPOINTS
parted -s /dev/sdb print
parted -s /dev/sdb mklabel gpt
parted -s /dev/sdb mkpart data ext4 1MiB 100GiB
parted -s /dev/sdb print
lsblk /dev/sdb
```

Enumeration by size proves the target disk before any table write. The GPT label comes first, then a named partition with growth reserve left unallocated deliberately. Script mode keeps the sequence repeatable, and the final print plus lsblk confirm both table state and kernel visibility before formatting begins in later lessons.

| Operation | Command shape | Verify with |
|---|---|---|
| List table | parted -s DEV print | Numbers, sizes, free space |
| Create label | parted -s DEV mklabel gpt | Empty GPT table printed |
| Add partition | parted -s DEV mkpart name fs start end | New numbered partition listed |
| Remove partition | parted -s DEV rm NUMBER | Table without that number |

## Common pitfalls

- **Partitioning the wrong device.** Enumeration by size and role precedes all writes. There is no undo.
- **Consuming the whole disk on day one.** Growth reserves are decided at creation. Regret is expensive.
- **Trusting remembered partition numbers.** Numbers shift after deletions. Re-list before every edit.
- **Forgetting kernel refresh.** New nodes may not appear until partprobe or reboot. Confirm with lsblk.
- **Confusing partition GUID with filesystem UUID.** Different layers, different lifetimes. Choose per use.

## Exam focus

- Enumerate disks and prove the target device identity.
- Create GPT labels and named partitions with growth reserves.
- Remove partitions surgically with before and after listings.
- Distinguish device, partition, and filesystem identities.

## Summary

- The new data disk partitioning comes first: read the current state before changing anything.
- **Disks are enumerated before they are partitioned**: lsblk lists block devices with sizes, types, mountpoints, and tree relationships.
- **Creating partitions reserves space with intent**: parted mkpart creates a named partition between start and end positions, using units or percentages.
- **Removing partitions is surgical and final**: parted rm removes a numbered partition, leaving the rest of the table intact.
- **Partition identity is device plus number**: Kernel names such as /dev/sda2 or /dev/nvme0n1p2 identify partitions for formatting and mounting.
- Prove the end state with a fresh read only check and confirm it persists after reboot where required.
