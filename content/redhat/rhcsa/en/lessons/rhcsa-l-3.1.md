---
id: rhcsa-l-3.1
exam: rhcsa
exam_version: "EX200 on Red Hat Enterprise Linux 10 (official exam page read 2026-12-11)"
objective_ids: [rhc-3.1]
lang: en
title: "Booting, targets, and interrupting the boot process"
summary: "Boot, reboot, and shut down normally, boot manually into targets, interrupt boot to gain access, and manage the default target."
origin: ai-draft
sources:
  - url: https://man7.org/linux/man-pages/man1/systemctl.1.html
    title: "systemctl manual page (man7.org)"
    checked: 2026-12-11
    expect: ["systemctl", "unit"]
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

A server reboots into a login prompt it cannot pass because a configuration error loops the login service. The on call administrator must interrupt boot, reach rescue mode, repair the cause, return the system to its multi-user default, and reboot cleanly. The same skill set covers planned reboots with queued jobs drained first. Boot fluency separates recovery from reinstall panic.

## What you need to know

### Normal shutdown and reboot are coordinated operations

systemctl reboot and systemctl poweroff ask systemd to stop services in dependency order, synchronise filesystems, and perform the transition. When users are logged in, shutdown warns and can message them, and shutdown -c cancels a scheduled action. Timed shutdown with shutdown -h +30 announces the deadline and allows preparation. Killing power instead skips filesystem synchronisation and service stop hooks, inviting corruption. Exam tasks involving restart persistence grade the state after a clean reboot, so reboot competence includes warning users and draining queued work before issuing the command.

Coordinate before rebooting. Clean transitions protect data and graded state alike.

### Targets are entered by isolating them

Booting into a target happens two ways: set the default so the next boot lands there, or isolate at runtime to switch now. rescue.target provides a root shell with basic services for repair. emergency.target provides a minimal shell without most services, reached when rescue itself fails. graphical and multi-user are the normal login targets. Isolating emergency logs out graphical sessions immediately, which is why rescue is preferred when it works. The administrator repairs in rescue, exits the shell, and the system continues booting into the remaining default target sequence.

Prefer rescue over emergency. Emergency is the last resort with the least tooling.

### Interrupting boot reaches the repair environment

At the GRUB menu, editing the kernel line to add rd.break drops to an emergency shell before the real root is mounted writable, or systemd.unit=rescue.target on the kernel command line selects rescue at boot. From rd.break, the system is not yet switched to the real root: mount -o remount,rw /sysroot prepares repair work, and chroot /sysroot enters the installed environment. Password resets follow this path: mount writable, chroot, run passwd, create the autorelabel marker, exit, and reboot. Skipping the remount or the relabel produces a repaired password the system then relabels incorrectly or rejects.

rd.break lands before the real root mounts. Remount and chroot are the bridge to repair.

### The default target persists across reboots

systemctl set-default changes the boot target symlink so subsequent boots land where intended. Returning a repaired system to multi-user or graphical default is part of the repair, not an afterthought. Exam tasks regularly include the trap of a correct repair left booting into rescue, graded wrong at the next boot check. Verifying with systemctl get-default and then rebooting to prove the landing target closes the loop. Interrupt skills complete the boot picture: knowing where GRUB editing, kernel parameters, and target selection each intervene prevents reinstalling a system one parameter would have saved.

Always verify the default target after recovery work and prove it with a reboot.

Verification means proving the system state, not remembering the commands you ran. Re-run the read only check for the stuck login server recovery and compare each field with the task requirement: the exact path, permission bits, unit state, mount source, or group membership. Then test persistence where the exam demands it: configurations must survive a reboot without intervention, so confirm boot entries, fstab lines, enabled services, and permanent firewall rules rather than trusting runtime state. Check neighbours too. A new mount must not shadow the directory beneath it, a group change must not break the primary group of another user, and a firewall rule added to the wrong zone passes a glance while failing the grader. Record before and after output with the commands used, because on a performance exam the end state is the only evidence that counts. Build a second-source check into every repair: read the same fact through a different tool such as systemctl status beside journalctl, getent beside dig, or lsblk beside parted print, because two independent views agreeing is stronger evidence than one command repeated. When tools disagree, trust the kernel-visible state shown by tools such as findmnt, ss, or ps over configuration intentions, then fix the source layer feeding the mistaken view. Record tool outputs with timestamps in the ticket so a reviewer can reproduce the diagnosis without guessing which host, user, or moment produced the evidence. Finish by asking what the next reboot, reload, or fresh login will preserve of your change, and prove that persistence explicitly when the task depends on it. That reproducibility is what separates a graded end state from a lucky session.

## How it works in practice

Recover a server stuck at login into rescue mode and return it to normal boot.

1. Reboot the system and interrupt boot at the GRUB menu to reach rescue mode.
2. Repair the faulty configuration from the rescue shell.
3. Exit rescue and confirm the system continues to the normal login target.
4. Set the default target explicitly to multi-user and verify with get-default.
5. Reboot cleanly and prove the system lands at the intended target.

```bash
systemctl get-default
shutdown -h +5 "Planned reboot for patching, please finish work"
shutdown -c
systemctl set-default multi-user.target
systemctl get-default
systemctl reboot
```

The timed shutdown announces and schedules, cancellation demonstrates control, and set-default plus get-default proves persistence before the reboot that verifies everything. GRUB interruption is described in prose because the boot menu is interactive, while the systemd commands around it are scriptable and graded by state.

| Target | Purpose | Notes |
|---|---|---|
| graphical.target | Graphical login session | Default on workstations |
| multi-user.target | Console login with network services | Default on servers |
| rescue.target | Root shell with basic services | First repair choice |
| emergency.target | Minimal shell, few services | Last resort repair |

## Common pitfalls

- **Pulling power instead of rebooting.** Unsynchronised filesystems corrupt. Use systemctl transitions.
- **Leaving the default target at rescue.** Repairs pass once and fail every later boot. Reset and verify.
- **Forgetting the remount in rd.break.** The sysroot is read only until remounted writable. Repairs silently vanish.
- **Skipping the relabel after password reset.** SELinux contexts rot remains. Touch the autorelabel marker.
- **Isolating emergency casually.** It logs everyone out with minimal tooling. Prefer rescue when reachable.

## Exam focus

- Reboot and shut down systems cleanly with warnings.
- Boot manually into targets and interrupt boot for repair.
- Set and verify the default boot target.
- Prove recovered systems land correctly after reboot.

## Summary

- The stuck login server recovery comes first: read the current state before changing anything.
- **Normal shutdown and reboot are coordinated operations**: systemctl reboot and systemctl poweroff ask systemd to stop services in dependency order, synchronise filesystems, and perform the transition.
- **Targets are entered by isolating them**: Booting into a target happens two ways: set the default so the next boot lands there, or isolate at runtime to switch now.
- **Interrupting boot reaches the repair environment**: At the GRUB menu, editing the kernel line to add rd.
- **The default target persists across reboots**: systemctl set-default changes the boot target symlink so subsequent boots land where intended.
- Prove the end state with a fresh read only check and confirm it persists after reboot where required.
