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
  - url: https://www.freedesktop.org/software/systemd/man/257/systemd.special.html
    title: "systemd emergency and rescue targets, version 257"
    checked: 2026-12-23
    expect:
      - "does not pull in other services or mounts"
  - url: https://docs.redhat.com/en/documentation/red_hat_enterprise_linux/10/html/risk_reduction_and_recovery_operations/troubleshooting-problems-by-using-log-files
    title: "RHEL 10 system journal troubleshooting"
    checked: 2026-12-23
    expect:
      - "journalctl"
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Maintenance console ticket: diagnose a failed boot target
A RHEL 10 VM starts the kernel after scheduled maintenance but stalls before the web service is available. The approved recovery plan gives the administrator out-of-band console access and authorized maintenance credentials. Identify the selected kernel entry, choose a one-boot maintenance target, verify which filesystems are available, and return the server to its recorded normal target.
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
| `emergency.target` | Minimal root shell, with root mount state determined by the boot path | Last resort when `rescue.target` or `/etc/fstab` fails |

- **`systemctl isolate <target>`** switches the running host **right now** (stopping services outside that target).
- **`systemctl set-default <target>`** updates `/etc/systemd/system/default.target` so every **future reboot** lands in that target (verify with `systemctl get-default`).

## Interrupt one boot to select a maintenance target

Use the approved VM console and credentials. At the GRUB 2 menu, select the intended kernel entry and press `e` to edit the entry for this boot only. If site policy permits editing, append `systemd.unit=rescue.target` to the kernel line and start that entry with `Ctrl+X`. Keep the existing root device and storage options. The authorization prompts and availability of GRUB editing depend on the host's configuration.

The flow uses Red Hat Enterprise Linux 10's GRUB editing controls and systemd target behavior. Its labels identify the observations to collect without modifying the installed bootloader. If a necessary local mount fails before the rescue environment is reachable, choose an authorized emergency-target boot and inspect the mount state before editing.

```oca-walkthrough
{
  "id": "rhcsa-l-3-1-rdbreak-flow",
  "mode": "flow",
  "title": "RHEL 10 One-Boot Maintenance Target Selection",
  "subtitle": "GRUB entry selection, boot evidence and service verification",
  "trademark": "Illustrative Red Hat Enterprise Linux boot recovery sequence. Red Hat and Red Hat Enterprise Linux are proprietary products and trademarks of Red Hat, Inc. OpenCert Academy is not affiliated with Red Hat, Inc.",
  "nodes": [
    {
      "id": "grub",
      "label": "GRUB entry",
      "sub": "Select the recorded kernel and open its editor"
    },
    {
      "id": "remount",
      "label": "One-time target",
      "sub": "Append systemd.unit=rescue.target"
    },
    {
      "id": "chroot",
      "label": "Maintenance session",
      "sub": "Authenticate and inspect the failed unit"
    },
    {
      "id": "relabel",
      "label": "Normal default target",
      "sub": "Compare with systemctl get-default"
    },
    {
      "id": "boot",
      "label": "Service validation",
      "sub": "Boot the normal entry and test the service"
    }
  ],
  "edges": [
    {
      "from": "grub",
      "to": "remount",
      "label": "Edit selected entry"
    },
    {
      "from": "remount",
      "to": "chroot",
      "label": "Use authorized console"
    },
    {
      "from": "chroot",
      "to": "relabel",
      "label": "Record maintenance-only override"
    },
    {
      "from": "relabel",
      "to": "boot",
      "label": "Check user-facing service"
    }
  ],
  "steps": [
    {
      "label": "GRUB entry",
      "note": "Verify the intended VM and record the selected kernel before editing the entry for this boot.",
      "activeNodes": [
        "grub"
      ]
    },
    {
      "label": "One-time target",
      "note": "Append systemd.unit=rescue.target to the existing kernel line, keep other parameters and boot the temporary entry.",
      "activeNodes": [
        "grub",
        "remount"
      ],
      "activeEdge": "grub->remount"
    },
    {
      "label": "Maintenance session",
      "note": "Sign in using the approved maintenance credentials. Check the current boot journal and mount state before repairing a unit.",
      "activeNodes": [
        "remount",
        "chroot"
      ],
      "activeEdge": "remount->chroot"
    },
    {
      "label": "Normal default target",
      "note": "Read systemctl get-default to identify the saved target. The one-time GRUB edit does not write that setting.",
      "activeNodes": [
        "chroot",
        "relabel"
      ],
      "activeEdge": "chroot->relabel"
    },
    {
      "label": "Service validation",
      "note": "Start the approved normal boot entry after correcting the verified fault. Record the current kernel, active target, socket and application health.",
      "activeNodes": [
        "relabel",
        "boot"
      ],
      "activeEdge": "relabel->boot"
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

## Inspect the state reached by the one-time boot

The systemd target reference distinguishes an emergency console from rescue mode. Rescue mode pulls in basic system services and local mounts, while emergency mode is deliberately smaller. The root filesystem can be mounted read-only or read-write depending on how the boot reached emergency mode. A shell prompt confirms that part of the boot path is working. It does not show that user-facing services or application storage are available yet. Record the exact console message before attempting to alter settings.

```console
$ cat /proc/cmdline
$ findmnt --mountpoint / --output TARGET,SOURCE,FSTYPE,OPTIONS
$ systemctl --failed
$ journalctl -b -p err --no-pager
```

These reads tell you which kernel parameters reached the booted system, what backs the running root and which units reported failure. Use the actual installed system mount if you later work from separate recovery media. The journal for that media describes the recovery boot unless explicitly pointed at the installed host's persistent journal. When the relevant boot is available, choose it with the recorded boot ID after listing available boots. A host that never reached persistent journal storage requires preserved console or remote logging evidence instead.

Suppose the service failed because a volume was absent. Compare the volume identifier from the change record with the device inventory before changing fstab. If the device is missing because the storage system is unavailable, the next action belongs with storage recovery, not an arbitrary replacement UUID. If the approved volume is present and the saved identifier is wrong, validate the corrected mount table, reload the manager configuration as required, then test only the affected mount on the isolated class VM. Confirm the actual mounted source before letting the service write data.

A one-time maintenance boot can be used to collect diagnostics without changing future default behavior. If the required steady state is `multi-user.target`, keep its configuration and return to it after recovering the prerequisite mounts and service. Verify the configured default and active target independently. Check the web service at its expected address from a permitted client after the restart. The final change record should include the boot ID, selected kernel, target state and application response. For a planned shutdown or reboot, coordinate with the service owner and validate that the previous workload ended cleanly before taking the next boot record.

Practice these transitions only on a disposable recovery VM or through the approved maintenance process. Updating a target can stop units and disconnect a remote session. Keep the console visible through the boot and document the expected login prompt so a delay can be distinguished from an unexpected dependency failure. If a test repair changes policy outside the approved unit or mount, restore the staged copy and restart the investigation from the preserved current-boot evidence.

When verifying the repaired unit, collect the first failed service and the unit that depended on it. A dependency can leave several subsequent jobs unstarted even when their own files are valid. Check which unit returned the actual failure and what it required. During a reboot drill, set a clear completion condition before leaving the console. For example, confirm that the target is active, the mount selects the approved source, and the health request succeeds within the usual startup interval. A return to a login screen is a useful milestone, but an independent application check is needed before closing the original outage ticket.

:::predict The temporary GRUB edit started rescue.target. Why does systemctl get-default still report multi-user.target?
The kernel command line selected one boot target. The default target is the saved entry used when no temporary override selects another target.
:::

:::warning Common boot recovery and target mistakes
- **Entering the wrong VM console**. Confirm the machine and approved maintenance window before editing a boot entry.
- **Treating a one-time kernel parameter as permanent**. Verify the default target independently after recovery.
- **Expecting the same mounts in rescue and emergency mode**. Inspect the active mount table before changing the installed system.
- **Confusing boot completion with service readiness**. Confirm the intended dependency, service state and an actual client request after boot.
:::

:::exam-lens EX200 objective rhc-3.1 boot & target checklist
- Reboot and shut down cleanly with `systemctl reboot`, `systemctl poweroff`, and timed `shutdown` / `shutdown -c`.
- Interrupt the approved GRUB entry to select a one-time maintenance target and verify the configured default separately.
- Switch targets at runtime (`systemctl isolate`) vs persistently (`systemctl set-default` / `systemctl get-default`).
:::
