---
id: rhcsa-l-3.4
exam: rhcsa
exam_version: "EX200 on Red Hat Enterprise Linux 10 (official exam page read 2026-12-11)"
objective_ids: [rhc-3.4]
lang: en
title: "Controlling services and transferring files securely"
summary: "Start, stop, and check the status of network services, and transfer files between systems securely."
origin: ai-draft
sources:
  - url: https://man7.org/linux/man-pages/man1/systemctl.1.html
    title: "systemctl manual page (man7.org)"
    checked: 2026-12-11
    expect: ["systemctl", "unit"]
  - url: https://man7.org/linux/man-pages/man1/ssh.1.html
    title: "ssh manual page (man7.org)"
    checked: 2026-12-11
    expect: ["Secure Shell", "remote"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A web service fails after a deploy while the monitoring shelf still shows green from a stale check. The administrator must determine whether the service unit is active, failed, or masked, restart it through systemd so dependencies settle correctly, and pull the new configuration bundle from the build server without exposing credentials in shell history. Service state vocabulary and secure transfer habits are tested together because production fixes always involve both.

## What you need to know

### Unit state has four words that matter

systemctl status reports Active as active (running), inactive (dead), and failed states, plus loaded unit file location and recent journal lines. is-active returns a code for scripts. is-enabled reports boot persistence separately from runtime state: a service can be enabled yet currently failed, or running yet disabled at boot. Masked units are deliberately dead-ended by symlink to /dev/null. Diagnosis starts by naming which quadrant the service occupies, because each quadrant has a different fix. Restarting a masked unit without unmasking accomplishes nothing, while enabling a failed unit persists the failure.

Name the quadrant before acting: runtime state times boot state. Different fixes live in different quadrants.

### systemctl restart respects dependencies

Starting, stopping, and restarting through systemctl orders dependencies and records intent in the journal. Reload sends SIGHUP where supported for configuration reload without dropping connections. Status output includes the main PID and recent log lines, the fastest triage view available. Exam tasks grade state after reboot as well as now, so enablement must accompany start operations when persistence is required. The deploy failure case needed a restart after configuration fixes, plus enable verification, plus a status read proving active (running) with the new PID.

Restart through systemd, then verify status and enablement separately. Both states are graded.

### Secure transfer rides the SSH trust already built

scp and sftp move files over the authenticated, encrypted SSH channel, inheriting host verification and key authentication from the ssh skill. Recursive directory transfer, preserved timestamps and modes with options, and explicit destination paths determine success. Checksums before and after transfer prove integrity when size alone cannot. Passwords must never appear in command lines, scripts, or shell history where other users can read them. Batch transfers use key authentication with restricted keys where policy allows. The configuration bundle case verifies sha256 on both ends before the service restart that consumes it.

Verify checksums on both ends. Encryption protects transit, not correctness of placement or content.

### Service checks answer which service, which state, why

A complete service answer names the unit, its loaded state, active state, enablement, main PID, and the journal lines explaining the last transition. ss or netstat style socket listings confirm the listening port the service claims. Combining systemctl status with ss -tlnp ties unit truth to network truth when a port conflict is suspected. The stale green monitoring was checking a port that another process had taken, which socket ownership exposes immediately. Triangulating unit state, journal evidence, and socket ownership is the professional diagnostic pattern exam tasks reward.

Triangulate unit, journal, and socket before restarting blindly. The wrong process on the right port mimics health.

Verification means proving the system state, not remembering the commands you ran. Re-run the read only check for the failed web service restart and compare each field with the task requirement: the exact path, permission bits, unit state, mount source, or group membership. Then test persistence where the exam demands it: configurations must survive a reboot without intervention, so confirm boot entries, fstab lines, enabled services, and permanent firewall rules rather than trusting runtime state. Check neighbours too. A new mount must not shadow the directory beneath it, a group change must not break the primary group of another user, and a firewall rule added to the wrong zone passes a glance while failing the grader. Record before and after output with the commands used, because on a performance exam the end state is the only evidence that counts. Build a second-source check into every repair: read the same fact through a different tool such as systemctl status beside journalctl, getent beside dig, or lsblk beside parted print, because two independent views agreeing is stronger evidence than one command repeated. When tools disagree, trust the kernel-visible state shown by tools such as findmnt, ss, or ps over configuration intentions, then fix the source layer feeding the mistaken view. Record tool outputs with timestamps in the ticket so a reviewer can reproduce the diagnosis without guessing which host, user, or moment produced the evidence. Finish by asking what the next reboot, reload, or fresh login will preserve of your change, and prove that persistence explicitly when the task depends on it. That reproducibility is what separates a graded end state from a lucky session.

## How it works in practice

Diagnose a failed web service, restart it correctly, and stage its configuration securely.

1. Read full status including load state, active state, enablement, and journal tail.
2. Check socket ownership for the service port to rule out a conflicting process.
3. Transfer the configuration bundle with scp and verify checksums at both ends.
4. Restart the unit through systemctl and confirm the new main PID.
5. Verify enablement persists for next boot and the port serves again.

```bash
systemctl status httpd --no-pager
systemctl is-enabled httpd
ss -tlnp | grep :80
scp deploy@build:/bundles/httpd-conf.tar.gz /root/
sha256sum /root/httpd-conf.tar.gz
systemctl restart httpd
systemctl is-active httpd && ss -tlnp | grep :80
```

Status first names the quadrant, socket ownership rules out port theft, and checksum verification precedes consuming the transferred bundle. Restart through systemd settles dependencies, and is-active plus socket listing prove both unit and network truth afterwards. Enablement checked separately guarantees the fix survives reboot.

| Question | Command | Proves |
|---|---|---|
| Running now? | systemctl is-active unit | Runtime state code |
| Starts at boot? | systemctl is-enabled unit | Enablement symlink state |
| Whoowns the port? | ss -tlnp | Listening process per socket |
| Bundle intact? | sha256sum both ends | Transfer integrity |

## Common pitfalls

- **Restarting masked units.** Masked means deliberately dead. Unmask before expecting starts.
- **Confusing enabled with running.** Boot persistence and runtime state are independent quadrants. Check both.
- **Passwords in command lines.** History and process lists expose them. Use keys and agents.
- **Transferring without checksum.** Placement and integrity both need proof. Verify both ends.
- **Trusting stale monitoring.** Port checks pass for the wrong process. Confirm socket ownership.

## Exam focus

- Read unit load, active, and enabled state accurately.
- Start, stop, and restart services through systemctl with dependencies.
- Transfer files over SSH and verify integrity at both ends.
- Triangulate unit, journal, and socket evidence for diagnosis.

## Summary

- The failed web service restart comes first: read the current state before changing anything.
- **Unit state has four words that matter**: systemctl status reports Active as active (running), inactive (dead), and failed states, plus loaded unit file location and recent journal lines.
- **systemctl restart respects dependencies**: Starting, stopping, and restarting through systemctl orders dependencies and records intent in the journal.
- **Secure transfer rides the SSH trust already built**: scp and sftp move files over the authenticated, encrypted SSH channel, inheriting host verification and key authentication from the ssh skill.
- **Service checks answer which service, which state, why**: A complete service answer names the unit, its loaded state, active state, enablement, main PID, and the journal lines explaining the last transition.
- Prove the end state with a fresh read only check and confirm it persists after reboot where required.
