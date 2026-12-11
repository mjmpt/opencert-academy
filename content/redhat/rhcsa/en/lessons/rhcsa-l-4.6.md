---
id: rhcsa-l-4.6
exam: rhcsa
exam_version: "EX200 on Red Hat Enterprise Linux 10 (official exam page read 2026-12-11)"
objective_ids: [rhc-4.6]
lang: en
title: "Extending logical volumes and diagnosing permission problems"
summary: "Extend existing logical volumes non-destructively and diagnose and correct file permission problems."
origin: ai-draft
sources:
  - url: https://man7.org/linux/man-pages/man8/lvm.8.html
    title: "lvm manual page (man7.org)"
    checked: 2026-12-11
    expect: ["logical volume", "volume group"]
  - url: https://man7.org/linux/man-pages/man1/chmod.1.html
    title: "chmod manual page (man7.org)"
    checked: 2026-12-11
    expect: ["permissions"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

Two faults arrive together. A data logical volume fills during the morning batch while its volume group still holds free extents. Separately, a service account cannot read a configuration directory after a weekend of hasty chmod work. The administrator must grow storage online without data loss, then diagnose effective permissions across ownership, groups, and path traversal without opening the directory to everyone. Storage growth and permission diagnosis are paired exam themes because both punish guessing.

## What you need to know

### Online extension needs free extents and fs growth

vgs free space is the precondition. lvextend allocates, then the filesystem grows: xfs_growfs /mountpoint for XFS while mounted, resize2fs device for ext4 which can also run online. The application keeps running throughout for supported combinations, which is the operational point of LVM. Percentage forms such as -l +50%FREE consume half the remaining pool. Verification compares lvs size, filesystem size from df, and application headroom together. Extending beyond pool free space fails cleanly with a refusal, which is preferable to partial allocation surprises.

Check free extents first. Grow device, then filesystem, then prove with df.

### Permission diagnosis computes effective access

For a given user and path, effective access is the first matching class: owner if the user owns the object, else group if a member, else others. Each path component directory needs execute for traversal. ACLs, where present, add named entries after the basic classes. The weekend chmod had granted group read on the directory but removed group execute, so members could list names in theory yet could not traverse. Diagnosis lists each component with ls -ld, computes the user's class per component, and fixes the single missing bit. Testing as the affected user with sudo -u confirms the computation.

Compute per component for the affected user. The blocking class names the fix.

### Ownership fixes complement mode fixes

Some permission faults are ownership faults: files owned by the wrong user deny the service account regardless of modes. chown changes owner, chgrp changes group, and recursive forms must be scoped deliberately. Root created artifacts in user directories are the recurring example. Fix ownership to the service account where appropriate, then adjust modes for group sharing. Ownership and mode together determine the effective class, so changing modes alone on wrongly owned files leaves the fault intact. Verification as the affected user closes both.

Wrong owner plus right mode still denies. Check ownership before mode surgery.

### Non-destructive discipline protects live data

Extensions and permission repairs happen on production systems with users attached. Online filesystem growth, targeted chmod clauses, and scoped chown minimise blast radius. Backups or snapshots precede structural changes where available. Staged verification after each small step replaces grand-bang fixes. The batch that filled the disk completes after extension without service restart for supported XFS growth. Exam grading mirrors production: final state must show grown capacity, correct modes, correct ownership, and untouched unrelated files.

Small verified steps on live systems. Blast radius is a gradeable quantity.

Verification means proving the system state, not remembering the commands you ran. Re-run the read only check for the filled volume and locked directory and compare each field with the task requirement: the exact path, permission bits, unit state, mount source, or group membership. Then test persistence where the exam demands it: configurations must survive a reboot without intervention, so confirm boot entries, fstab lines, enabled services, and permanent firewall rules rather than trusting runtime state. Check neighbours too. A new mount must not shadow the directory beneath it, a group change must not break the primary group of another user, and a firewall rule added to the wrong zone passes a glance while failing the grader. Record before and after output with the commands used, because on a performance exam the end state is the only evidence that counts. Build a second-source check into every repair: read the same fact through a different tool such as systemctl status beside journalctl, getent beside dig, or lsblk beside parted print, because two independent views agreeing is stronger evidence than one command repeated. When tools disagree, trust the kernel-visible state shown by tools such as findmnt, ss, or ps over configuration intentions, then fix the source layer feeding the mistaken view. Record tool outputs with timestamps in the ticket so a reviewer can reproduce the diagnosis without guessing which host, user, or moment produced the evidence. Finish by asking what the next reboot, reload, or fresh login will preserve of your change, and prove that persistence explicitly when the task depends on it. That reproducibility is what separates a graded end state from a lucky session.

## How it works in practice

Grow the filled data volume online and repair directory access for the service account.

1. Confirm pool free extents and current LV, filesystem, and df sizes.
2. Extend the logical volume and grow the filesystem online.
3. List each directory component of the failing path with ownership and modes.
4. Compute the service account effective class and fix the missing permission or ownership.
5. Verify batch headroom and service access as the affected user.

```bash
vgs
lvs /dev/vgdata/lvdata
df -h /data
lvextend -l +100%FREE /dev/vgdata/lvdata
xfs_growfs /data
df -h /data
ls -ld /srv /srv/app /srv/app/conf
sudo -u appuser ls /srv/app/conf
```

Free extents are proven before extension, the device grows before the filesystem, and df confirms capacity in the same pass. Permission diagnosis walks each path component rather than staring at the final directory, because traversal faults hide in ancestors. Testing as the service account converts diagnosis into evidence.

| Fault layer | Symptom | Fix shape |
|---|---|---|
| Pool exhausted | lvextend refuses | Free space elsewhere or add PV |
| Filesystem lagging device | df shows old size | Grow filesystem after LV |
| Missing traversal x | Permission denied despite file modes | Add x on ancestor directories for the class |
| Wrong owner | Access denied with open modes | chown to service account |

## Common pitfalls

- **Extending beyond free extents.** The pool refuses honestly. Free or add capacity first.
- **Growing fs before device.** The device size caps the filesystem. Order is fixed.
- **chmod by blanket mode.** Opening others access trades diagnosis for exposure. Fix the effective class.
- **Ignoring ancestor directories.** Traversal failures hide above the target. Walk the whole path.
- **Verifying as root.** Root bypasses checks. Test as the affected service user.

## Exam focus

- Extend logical volumes online from proven free extents.
- Grow filesystems in the correct order after device extension.
- Diagnose permission problems by effective class per path component.
- Correct ownership and modes surgically, verified as the affected user.

## Summary

- The filled volume and locked directory comes first: read the current state before changing anything.
- **Online extension needs free extents and fs growth**: vgs free space is the precondition.
- **Permission diagnosis computes effective access**: For a given user and path, effective access is the first matching class: owner if the user owns the object, else group if a member, else others.
- **Ownership fixes complement mode fixes**: Some permission faults are ownership faults: files owned by the wrong user deny the service account regardless of modes.
- **Non-destructive discipline protects live data**: Extensions and permission repairs happen on production systems with users attached.
- Prove the end state with a fresh read only check and confirm it persists after reboot where required.
