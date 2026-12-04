---
id: jn-l-5.1b
exam: jncia-junos
exam_version: "Junos OS 21.2"
objective_ids: [jn-5.1]
lang: en
title: "Maintenance tools: software upgrades, storage, power management and root password recovery"
summary: "How Junos software is installed and upgraded, how to free storage, how to reboot, halt and power off safely, and how the root password is recovered from the console."
origin: ai-draft
sources:
  - url: https://www.juniper.net/documentation/us/en/software/junos/junos-install-upgrade/topics/concept/overview-junos-os-upgrade.html
    title: "Junos OS upgrade overview (Juniper documentation)"
    checked: 2026-11-24
    expect: ["upgrade"]
  - url: https://www.juniper.net/documentation/us/en/software/junos/user-access/topics/topic-map/recovering-root-password.html
    title: "Recover the root password (Juniper documentation)"
    checked: 2026-11-24
    expect: ["root password"]
  - url: https://www.juniper.net/documentation/us/en/software/junos/junos-overview/topics/concept/junos-software-monitoring-tools.html
    title: "Junos OS monitoring tools (Juniper documentation)"
    checked: 2026-11-24
    expect: ["ping"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A security bulletin asks the network team to move all branch routers to a fixed Junos release within 30 days. The first attempt on a pilot router fails with "not enough space". On the same day, a lab router that had not been used for a year turns up, and nobody knows its root password. And during a building power test, an engineer simply pulls the power on a router, which then takes a long time to boot and reports a file system check. The team lead writes a short internal guide: how to upgrade, how to make room, how to shut down safely and how to recover root access. This lesson follows that guide.

## What you need to know

### How Junos software is packaged

Junos is delivered as an install package for a platform family and release. The release number appears in the package name and in `show version`. Before an upgrade, read the release notes for the target release: they list supported hardware, known issues and any required intermediate release. Download packages only from Juniper's support site and check the published checksum.

### Preparing for an upgrade

- Check free space with `show system storage`. The package is usually copied to `/var/tmp`.
- Free space with `request system storage cleanup`. Add `dry-run` first to see which old logs, crash files and temporary files would be deleted.
- Save a rescue configuration and an off-box copy of the configuration.
- Note the current release with `show version`, so the rollback target is known.
- Plan console access. Upgrades include a reboot, and the console is the only view during boot.

### Installing the package

```text
request system software add /var/tmp/<package-name> reboot
```

`request system software add` installs the package. On many platforms the installer first **validates** the current configuration against the new release and stops if something is not supported. The `reboot` option restarts the device at the end, so the new release starts. Without it, the new software is staged and becomes active at the next reboot. Options and behavior differ by platform, so follow the platform's upgrade page for details such as `no-validate`, dual-partition layouts or in-service upgrades.

### Backing out

Some platforms keep the previous image and support `request system software rollback`. Platforms with two boot partitions can take a snapshot of the running system with `request system snapshot`, which gives a known-good copy on the alternate partition. Check what your platform supports before the window, not during it.

### Power management

| Command | Result |
|---|---|
| `request system reboot` | Graceful shutdown and restart |
| `request system reboot at 23:00` or `in 10` | Scheduled restart |
| `request system halt` | Graceful shutdown; the device stops but stays powered, ready to be switched off |
| `request system power-off` | Graceful shutdown and power off, on platforms that support it |

Junos runs on a file system with logs and configuration files being written all the time. Cutting power without a halt can leave files half-written. The device then runs file checks at boot and can lose recent logs or configuration changes. Always halt or power off from the CLI before removing power, and wait for the console to say the system is halted.

### Root password recovery

If nobody knows the root password, it can be reset from the **console**. The general procedure is:

1. Connect to the console port and reboot the device.
2. Interrupt the boot process when prompted and boot into **single-user mode**.
3. At the single-user prompt, type `recovery`. Junos starts the CLI with root privileges.
4. Enter configuration mode, set a new `root-authentication` password and commit.
5. Exit and let the device finish booting normally.

The exact boot prompts and keys depend on the platform and release, and the Juniper documentation has the steps for each. The key fact is that recovery needs **physical console access**. That is why console ports must be physically secured and, where needed, protected with settings that restrict single-user access.

## How it works in practice

### Upgrade runbook on the pilot router

```text
user@br-pilot> show version | match Junos
user@br-pilot> show system storage
user@br-pilot> request system storage cleanup dry-run
user@br-pilot> request system storage cleanup
user@br-pilot> request system configuration rescue save
user@br-pilot> file copy scp://images@10.0.0.30/junos/<package-name> /var/tmp/
user@br-pilot> file checksum sha-256 /var/tmp/<package-name>
user@br-pilot> request system software add /var/tmp/<package-name> reboot
```

After the reboot, the engineer logs in and runs `show version`, `show system alarms` and `show interfaces terse` to confirm the new release and a clean start. `file checksum sha-256` lets the engineer compare the file with the checksum published by Juniper before installing it.

### Shutting down for the power test

```text
user@br-pilot> request system halt
warning: This command will halt the system.
Halt the system ? [yes,no] (no) yes
```

Wait for the console message that the operating system has halted, then remove power. When power returns, the device boots without file system repairs.

### Comparing the maintenance requests

| Need | Command or method |
|---|---|
| Install new software | `request system software add` |
| Free disk space | `request system storage cleanup` |
| Restart now or later | `request system reboot` |
| Shut down before power work | `request system halt` or `request system power-off` |
| Known-good configuration | `request system configuration rescue save` |
| Lost root password | Console, single-user mode, `recovery` |

## Common pitfalls

- **Starting an upgrade without checking space.** The copy or install fails part way. Run `show system storage` and clean up first.
- **Skipping release notes.** Some upgrades need an intermediate release or a newer boot loader.
- **Upgrading without console access.** If the device does not come back, you cannot see why.
- **Pulling power without halting.** It risks file system damage and lost changes.
- **Thinking root recovery works over SSH.** It needs the console and a reboot.
- **Installing a package without checking its checksum.** A corrupted download can fail mid-install.

## Exam focus

- Identify the command that installs Junos software and the role of the `reboot` option.
- Describe preparation steps for an upgrade: storage, rescue configuration, release notes.
- Choose between reboot, halt and power-off for a situation.
- Describe the root password recovery process and its need for console access.

## Summary

- Install software with `request system software add <package>`; add `reboot` to activate it right away.
- Prepare with storage checks, cleanup, a rescue save, release notes and console access.
- `request system storage cleanup` frees space; use `dry-run` first.
- Halt or power off from the CLI before removing power.
- Root password recovery uses the console, single-user mode and `recovery`.
- Physical console security is part of device security.
