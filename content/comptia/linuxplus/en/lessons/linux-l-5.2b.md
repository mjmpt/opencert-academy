---
id: linux-l-5.2b
exam: linuxplus
exam_version: "exam objectives document version 5.0 (an earlier copy on the same file host is version 3.0); exam launched July 15, 2025"
objective_ids: [lx-5.2]
lang: en
title: "Advanced troubleshooting: failed boot to working service"
summary: "Work a complete failed boot incident from journal boot selection through fstab repair to service restoration and verification."
origin: ai-draft
sources:
  - url: https://man7.org/linux/man-pages/man1/journalctl.1.html
    title: "journalctl manual page (man7.org)"
    checked: 2026-12-09
    expect: ["journal", "messages"]
  - url: https://man7.org/linux/man-pages/man5/fstab.5.html
    title: "fstab manual page (man7.org)"
    checked: 2026-12-09
    expect: ["mount"]
  - url: https://man7.org/linux/man-pages/man8/lsblk.8.html
    title: "lsblk manual page (man7.org)"
    checked: 2026-12-09
    expect: ["list block devices", "tree"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A server stopped booting after a storage change and now reaches emergency mode, with users waiting and a change record that mentions both a new disk and a configuration edit. This exercise rehearses the full incident without shortcuts: choose rescue access, read the failed boot journal, compare lsblk and blkid with fstab, correct the mount entry, test with mount -a, leave emergency mode, and verify the application service and listening socket. The ticket closes only when boot persistence is proven by the configuration test and a fresh service check, not when the emergency shell merely appears fixed.

## What you need to know

### Core ideas for this ticket


**Choosing rescue access**: Emergency mode mounts root read only with minimal services for configuration repair, while rescue mode and installation media provide more tools when the root filesystem itself is damaged. The choice depends on whether the root filesystem mounted, which the boot stage evidence already established. Match rescue access to the failed stage.

**Selecting the failed boot**: journalctl --list-boots identifies the boot that failed, and priority filtered output from that boot names the first failing unit. Reading the current emergency boot instead produces messages about the rescue environment rather than the original fault. Read boot index -1 for the failed boot.

**Comparing identifiers**: lsblk -f and blkid list the real UUIDs and filesystem types, which are compared character by character with fstab. A transposed character or an enumeration name from the old disk layout is the usual finding in storage change incidents. Compare UUIDs literally, not by resemblance.

| Step | Action | Evidence |
|---|---|---|
| Stage | local filesystem mount failed | Boot -1 journal errors |
| Identifiers | lsblk -f and blkid | Real UUID for data disk |
| Repair | Correct fstab line | mount -a succeeds |
| Verify | Boot normally | Multi-user target reached |

### How the pieces fit together

**Testing before reboot**: mount -a applies fstab in the running rescue context and surfaces remaining errors immediately, while systemctl daemon-reload refreshes mount handling. Rebooting untested turns a five minute check into another failed boot cycle. Test mounts before leaving rescue.

**Service restoration**: After mounts are repaired, the application service that depends on the data filesystem is started or enabled as designed, then its status and journal are checked. Dependencies declared in the unit explain service order failures that look like application bugs. Start dependent services after mounts.

**Persistence proof**: A fixed boot is proven by the configuration passing mount -a, the journal showing no failed mount units in the repaired boot, and a subsequent normal boot reaching multi-user target. The ticket records all three rather than declaring victory in the emergency shell. Prove persistence, not just current state.

Work in a fixed order: confirm the ticket symptom, capture the current state with a read only command, make one small change, then repeat the same read only check to prove the state moved. That order matters because Linux tools often report different layers at once. A service can be enabled yet inactive, a filesystem can be mounted yet full, and a route can exist while the neighbour is down. Separating those layers prevents the common error of fixing the loudest symptom while leaving the cause untouched. Record the before and after output in the ticket, including the exact command, so a reviewer can reproduce the result without logging in again.

### Reading output and choosing safely

Verification means more than seeing a zero exit code. Re-run the discovery command from the start of the ticket and compare fields, not just the headline. Check persistence where it matters: a mount that is not in the boot configuration, a service that is enabled but not started, or a rule added to the wrong runtime set will all pass a casual glance and fail later. Also check for side effects on the nearest neighbours, such as the parent directory of a new mount, the other users in a group you modified, or the other zones on the same firewall host.

A useful habit on a production host is to print the current value before changing it and to keep that output with the ticket. Tools in this lesson are mostly idempotent when used with explicit targets, so a repeated read is cheap insurance. Where a command can modify data, state the target path or unit name in full rather than relying on the shell working directory, because cron jobs, service units, and rescue shells often start somewhere unexpected. Prefer absolute paths in scripts and service definitions, quote variables that may contain spaces, and check the exit code of the previous command before chaining the next one with &&. Those small habits prevent the classic accident where a relative path writes to the wrong directory or a failed download is fed into an installer.

## How it works in practice

Identify the failed boot, read its errors, list filesystems with identifiers, confirm UUIDs, test all mounts, and restart the dependent application service.

```bash
journalctl --list-boots --no-pager
sudo journalctl -b -1 -p err --no-pager | tail -n 40
lsblk -f
blkid
sudo mount -a
sudo systemctl restart app --no-pager
```

list-boots makes the failed boot selectable instead of a guess, and the error priority view from boot -1 names the mount unit that failed and the device it expected. lsblk -f and blkid then provide the authoritative UUID and filesystem type for the replacement disk, and the fstab correction uses that literal value rather than the enumeration name recorded during the rushed change. mount -a is the pivotal test: it applies every fstab entry including root related lines in a context where failure is safe and visible, so a remaining typo costs minutes instead of another emergency boot. daemon-reload in the full procedure refreshes systemd view of mount units after the edit. Restarting the application only after mounts verify prevents the service writing into the underlying root directory that a missing mount would expose, a subtle data placement fault worth naming in the ticket. The final proof is a normal boot into multi-user.target with the service active and its socket listening, recorded with systemctl get-default and ss output. Exam scenarios compress this whole incident into one question, rewarding boot journal selection, UUID based fstab correction with mount -a testing, rescue mode vocabulary, and persistence proof over reinstall or format impulses. The disciplined sequence is the answer pattern at every scale, from one mount to a fleet storage migration.

## Common pitfalls

- **Reading the emergency boot journal.** The failed boot is the previous index, not the rescue session.
- **Guessing UUIDs by resemblance.** Copy the literal blkid value into fstab.
- **Rebooting without mount -a.** Safe testing exists precisely to avoid repeat failures.
- **Starting the app before mounts verify.** Writes can land on the wrong filesystem.
- **Declaring fixed in emergency mode.** Persistence requires a normal boot proof.

## Exam focus

- Name the tool that owns this layer and the exact field that proves success, rather than a neighbouring command that merely looks related.
- For advanced troubleshooting: failed boot to working service, distinguish the running state from the saved configuration and state which restart or reload is required.
- Reject options that change permissions, restart services, or edit files when the evidence points to a different layer such as name resolution, storage capacity, or socket state.
- Choose the least invasive reversible action first, then verify with a fresh read only check and record the before and after values.

## Summary

- Choosing rescue access: Match rescue access to the failed stage.
- Selecting the failed boot: Read boot index -1 for the failed boot.
- Comparing identifiers: Compare UUIDs literally, not by resemblance.
- Testing before reboot: Test mounts before leaving rescue.
- Service restoration: Start dependent services after mounts.
- Together these ideas explain the ticket workflow: observe, change one layer, verify persistence, and document the evidence.
