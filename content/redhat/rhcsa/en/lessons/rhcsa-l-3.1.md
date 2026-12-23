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

:::brief Emergency Console Ticket: Locked Root & Broken Boot Target
A RHEL 10 server rebooted into a broken login state and the root password is unknown after an incident handover. You must interrupt the GRUB boot sequence from the console to gain root access, reset the root password without breaking SELinux labeling, verify the system boots persistently into `multi-user.target` instead of `rescue.target`, and coordinate future planned reboots cleanly.
:::

## Coordinated shutdown, reboot, and systemd targets

Always transition power states through systemd so services stop in dependency order and filesystems flush cleanly (never hard-power-off a running RHEL VM):

- `systemctl reboot` / `systemctl poweroff`: immediate clean reboot or halt.
- `shutdown -r +5 "Planned kernel patching reboot"`: schedules a reboot in 5 minutes and broadcasts a wall warning to logged-in admins; `shutdown -c` cancels a pending shutdown.

### Runtime isolation vs persistent default target

| Systemd target | Services & login state | Typical usage |
|---|---|---|
| `multi-user.target` | Full networking + multi-user CLI login, no GUI | Production RHEL server default |
| `graphical.target` | `multi-user.target` + graphical display manager | Desktop / workstation default |
| `rescue.target` | Root shell with local filesystems mounted, basic init | First-choice local console repair |
| `emergency.target` | Minimal root shell, root filesystem mounted **read-only** | Last resort when `rescue.target` or `/etc/fstab` fails |

- **`systemctl isolate <target>`** switches the running host **right now** (stopping services outside that target).
- **`systemctl set-default <target>`** updates `/etc/systemd/system/default.target` so every **future reboot** lands in that target (verify with `systemctl get-default`).

## Interrupting GRUB to recover root access or boot a specific target

When you cannot sign in normally, press **`e`** at the GRUB 2 boot menu to edit the selected kernel entry temporarily (GRUB edits apply to that single boot only). Move to the line beginning with **`linux`** and append one of two kernel parameters at the end (press **`Ctrl+X`** to boot):

1. **Boot directly into a target**: append `systemd.unit=rescue.target` (or `systemd.unit=emergency.target` if an `/etc/fstab` syntax error blocks normal mounts).
2. **Reset a lost root password**: append **`rd.break`** (or `init=/bin/sh` on newer initrd flows where `rd.break` requires a root password in certain configs; know the `rd.break` sequence thoroughly and check `rw init=/bin/sh` as fallback).

The animated sequence below walks through every mandatory command in the `rd.break` root recovery flow so you never skip remounting `/sysroot` or triggering SELinux autorelabel:

```oca-walkthrough
{
  "id": "rhcsa-l-3-1-rdbreak-flow",
  "mode": "flow",
  "title": "RHEL Boot Interruption & Root Password Recovery Sequence",
  "subtitle": "From GRUB kernel parameter edit through SELinux-safe reboot",
  "trademark": "Illustrative Red Hat Enterprise Linux boot recovery sequence. Red Hat and Red Hat Enterprise Linux are proprietary products and trademarks of Red Hat, Inc. OpenCert Academy is not affiliated with Red Hat, Inc.",
  "nodes": [
    { "id": "grub", "label": "1. GRUB Menu", "sub": "Press e -> append rd.break -> Ctrl+X" },
    { "id": "remount", "label": "2. Remount RW", "sub": "mount -o remount,rw /sysroot" },
    { "id": "chroot", "label": "3. chroot & passwd", "sub": "chroot /sysroot && passwd root" },
    { "id": "relabel", "label": "4. SELinux Marker", "sub": "touch /.autorelabel" },
    { "id": "boot", "label": "5. Exit & Reboot", "sub": "exit; exit (relabels /etc/shadow)" }
  ],
  "edges": [
    { "from": "grub", "to": "remount", "label": "switch_root:/#" },
    { "from": "remount", "to": "chroot", "label": "Writable root" },
    { "from": "chroot", "to": "relabel", "label": "New shadow file" },
    { "from": "relabel", "to": "boot", "label": "Auto-relabel boot" }
  ],
  "steps": [
    {
      "label": "1. Interrupt GRUB and append rd.break",
      "note": "At the GRUB boot screen press 'e', locate the 'linux' kernel line, append rd.break at the end (removing rhgb quiet if you want verbose output), and press Ctrl+X to boot into the initramfs switch_root shell.",
      "activeNodes": ["grub"],
      "activeEdges": []
    },
    {
      "label": "2. Remount /sysroot read-write",
      "note": "At the switch_root:/# prompt, the real OS root filesystem is mounted read-only under /sysroot. Run 'mount -o remount,rw /sysroot' before making any disk edits.",
      "activeNodes": ["grub", "remount"],
      "activeEdges": [0]
    },
    {
      "label": "3. Enter the installed OS with chroot and set password",
      "note": "Run 'chroot /sysroot' so commands act on the real system, then run 'passwd root' to write the new password hash into /etc/shadow.",
      "activeNodes": ["remount", "chroot"],
      "activeEdges": [1]
    },
    {
      "label": "4. Create /.autorelabel for SELinux",
      "note": "Because SELinux is not running inside initramfs, passwd creates /etc/shadow with an unlabeled context! Run 'touch /.autorelabel' so systemd relabels the filesystem on next boot (otherwise root login fails even with the right password).",
      "activeNodes": ["chroot", "relabel"],
      "activeEdges": [2]
    },
    {
      "label": "5. Exit chroot and initramfs to finish booting",
      "note": "Run 'exit' twice (leaving chroot, then leaving initramfs). RHEL relabels, reboots cleanly, and accepts the new root password.",
      "activeNodes": ["relabel", "boot"],
      "activeEdges": [3]
    }
  ]
}
```

## Verifying default boot target and reboot persistence

After recovering access and repairing any broken unit or `/etc/fstab` line, explicitly verify the persistent default boot target and test a clean reboot:

```bash
# Confirm current default target
systemctl get-default

# Ensure server boots into multi-user.target persistently
sudo systemctl set-default multi-user.target
ls -l /etc/systemd/system/default.target

# Practice scheduled reboot warning and cancellation
sudo shutdown -r +5 "Planned maintenance reboot"
sudo shutdown -c

# Perform clean reboot to prove recovery and default target persist
sudo systemctl reboot
```

:::predict Predict before checking: you boot with `rd.break`, run `mount -o remount,rw /sysroot`, `chroot /sysroot`, `passwd root`, and then immediately type `exit` twice without creating `/.autorelabel`. When RHEL finishes booting in Enforcing SELinux mode, why does your brand-new root password get rejected at the login prompt?
Because SELinux was not loaded in the initramfs shell, `passwd` replaced `/etc/shadow` with an unlabeled (`unlabeled_t`) security context. In SELinux **Enforcing** mode, `login` and `sshd` are blocked from reading an unlabeled `/etc/shadow`. Running `touch /.autorelabel` (or `load_policy -i && chcon -t shadow_t /etc/shadow`) restores the proper `shadow_t` context so login succeeds.
:::

:::warning Common boot recovery and target mistakes
- **Forgetting `touch /.autorelabel` after resetting root password**: leaves `/etc/shadow` with a broken SELinux context, locking out all local logins in Enforcing mode.
- **Forgetting `mount -o remount,rw /sysroot`**: `/sysroot` starts read-only in `rd.break`, causing `passwd` or `vi /etc/fstab` writes to fail.
- **Leaving `default.target` set to `rescue.target`**: the host drops back to single-user maintenance on every reboot; verify `systemctl get-default` returns `multi-user.target` or `graphical.target`.
- **Typing `reboot` directly inside `chroot /sysroot`**: inside `rd.break`, systemd is not PID 1 yet; exit both shells cleanly (`exit; exit`) so initramfs finishes the transition cleanly.
:::

:::exam-lens EX200 objective rhc-3.1 boot & target checklist
- Reboot and shut down cleanly with `systemctl reboot`, `systemctl poweroff`, and timed `shutdown` / `shutdown -c`.
- Interrupt GRUB (`e`, edit `linux` line, `Ctrl+X`) to boot `systemd.unit=rescue.target` / `emergency.target` or recover root access (`rd.break` -> `mount -o remount,rw /sysroot` -> `chroot /sysroot` -> `passwd` -> `touch /.autorelabel` -> `exit; exit`).
- Switch targets at runtime (`systemctl isolate`) vs persistently (`systemctl set-default` / `systemctl get-default`).
:::
