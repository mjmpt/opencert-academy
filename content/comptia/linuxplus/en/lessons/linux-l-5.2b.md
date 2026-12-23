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
  - url: https://www.freedesktop.org/software/systemd/man/257/systemd.unit.html
    title: "systemd unit mount dependencies, version 257"
    checked: 2026-12-23
    expect:
      - "RequiresMountsFor="
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Recover the application without writing beneath a missing mount
A server stopped booting after a storage change and now reaches emergency mode, with users waiting and a change record that mentions both a new disk and a configuration edit. This exercise rehearses the full incident without shortcuts: choose rescue access, read the failed boot journal, compare lsblk and blkid with fstab, correct the mount entry, test with mount -a, leave emergency mode, and verify the application service and listening socket. The ticket closes only when boot persistence is proven by the configuration test and a fresh service check, not when the emergency shell merely appears fixed.
:::

## Mount dependencies, startup gating and service checks

### Required mounts and wrong-directory writes

**Choosing rescue access**: Emergency mode mounts root read only with minimal services for configuration repair, while rescue mode and installation media provide more tools when the root filesystem itself is damaged. The choice depends on whether the root filesystem mounted, which the boot stage evidence already established. Match rescue access to the failed stage.

**Selecting the failed boot**: journalctl --list-boots identifies the boot that failed, and priority filtered output from that boot names the first failing unit. Reading the current emergency boot instead produces messages about the rescue environment rather than the original fault. Read boot index -1 for the failed boot.

**Comparing identifiers**: lsblk -f and blkid list the real UUIDs and filesystem types, which are compared character by character with fstab. A transposed character or an enumeration name from the old disk layout is the usual finding in storage change incidents. Compare UUIDs literally, not by resemblance.

| Step | Action | Evidence |
|---|---|---|
| Stage | local filesystem mount failed | Boot -1 journal errors |
| Identifiers | lsblk -f and blkid | Real UUID for data disk |
| Repair | Correct fstab line | mount -a succeeds |
| Verify | Boot normally | Multi-user target reached |

### Recovery windows and unit state

**Testing before reboot**: mount -a applies fstab in the running rescue context and surfaces remaining errors immediately, while systemctl daemon-reload refreshes mount handling. Rebooting untested turns a five minute check into another failed boot cycle. Test mounts before leaving rescue.

**Service restoration**: After mounts are repaired, the application service that depends on the data filesystem is started or enabled as designed, then its status and journal are checked. Dependencies declared in the unit explain service order failures that look like application bugs. Start dependent services after mounts.

**Persistence proof**: A fixed boot is proven by the configuration passing mount -a, the journal showing no failed mount units in the repaired boot, and a subsequent normal boot reaching multi-user target. The ticket records all three rather than declaring victory in the emergency shell. Prove persistence, not just current state.

## Restore the data mount and verify the service contract

Identify the failed boot, read its errors, list filesystems with identifiers, confirm UUIDs, test all mounts, and restart the dependent application service.

```bash
journalctl --list-boots --no-pager
sudo journalctl -b -p err --no-pager | tail -n 40
lsblk -f
blkid
sudo findmnt --verify --verbose
sudo systemctl daemon-reload
sudo mount /srv/data
findmnt --mountpoint /srv/data
sudo systemctl start app.service
```

list-boots makes the failed boot selectable instead of a guess, and the error priority view for the selected boot can name the mount unit that failed and its expected device. lsblk -f and blkid then provide the authoritative UUID and filesystem type for the replacement disk, and the fstab correction uses that literal value rather than the enumeration name recorded during the rushed change. Check the table and test only the affected mount to isolate its failure. daemon-reload in the full procedure refreshes systemd view of mount units after the edit. Restarting the application only after mounts verify prevents the service writing into the underlying root directory that a missing mount would expose, a subtle data placement fault worth naming in the ticket. The final proof is a normal boot into multi-user.target with the service active and its socket listening, recorded with running target status and ss output. Exam scenarios compress this whole incident into one question, rewarding boot journal selection, UUID based fstab correction with targeted mount testing, rescue mode vocabulary, and persistence proof over reinstall or format impulses. The disciplined sequence is the answer pattern at every scale, from one mount to a fleet storage migration.

### Add a service-level dependency when data must be mounted

The systemd 257 unit reference documents `RequiresMountsFor=`. Given an absolute path, it adds required dependencies and startup ordering for the mount units needed to access it. This is appropriate for a service that must never write to the ordinary directory beneath its data mount. Determine whether the application really must fail closed if the mount is missing before changing its packaged service definition.

```ini
[Unit]
RequiresMountsFor=/srv/data
```

This fragment is illustrative. The mount dependency can wait for a configured mount for the path. It cannot infer your intended source if the mount entry has been deleted entirely. When the exact filesystem is a requirement, add a documented application preflight or a unit prerequisite appropriate to that service. Test the absent-mount case using a cloned host and controlled storage setup, since attempting it on production would create the same incident the dependency was intended to prevent.

In the recovery window, compare the kernel's mounted source with the approved disk identifier before starting the application. Inspect `findmnt --mountpoint /srv/data` to test the exact attachment point. If the mount is absent, do not treat root filesystem data that happens to be visible there as the application's recovered storage. If recovery uncovered conflicting files, let the application owner reconcile them with its documented recovery process. A blind merge could mix old and new state.

Verify the loaded unit properties after adding the drop-in and reloading the manager. Check the application from its usual client, including a safe operation that relies on the mounted storage. Repeat this after a controlled reboot of the representative host and verify both the new boot ID and the distinct mount source. The validation is complete only when the data-dependent operation succeeds with the planned source after startup. Record the test and time window for the mounted case and the safely controlled absent case.

## Wrong path, reboot gaps and unsafe broad recovery

- **Reading the emergency boot journal.** The failed boot is the previous index, not the rescue session.
- **Guessing UUIDs by resemblance.** Copy the literal blkid value into fstab.
- **Rebooting without mount -a.** Safe testing exists precisely to avoid repeat failures.
- **Starting the app before mounts verify.** Writes can land on the wrong filesystem.
- **Declaring fixed in emergency mode.** Persistence requires a normal boot proof.

:::exam-lens Check the expected mount before starting the unit
Confirm the exact mount source and dependent service order before any writes. Verify both the expected boot target and a real operation on the restored volume.
:::

## Record a complete boot-to-service recovery

- Choosing rescue access: Match rescue access to the failed stage.
- Selecting the failed boot: Read boot index -1 for the failed boot.
- Comparing identifiers: Compare UUIDs literally, not by resemblance.
- Testing before reboot: Test mounts before leaving rescue.
- Service restoration: Start dependent services after mounts.
