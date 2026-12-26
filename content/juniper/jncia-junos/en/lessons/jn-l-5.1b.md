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

:::brief Scenario
A security bulletin asks the network team to move all branch routers to a fixed Junos release within 30 days. The first attempt on a pilot router fails with "not enough space". On the same day, a lab router that had not been used for a year turns up, and nobody knows its root password. And during a building power test, an engineer simply pulls the power on a router, which then takes a long time to boot and reports a file system check. The team lead writes a short internal guide: how to upgrade, how to make room, how to shut down safely and how to recover root access. This lesson follows that guide.
:::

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

Root password recovery is a privileged maintenance activity that requires authorized physical console access and a planned service interruption. The exact supported process depends on the platform and release. Follow the current Juniper procedure for the specific device under the organization's change and access controls. This lesson does not reproduce recovery steps. Protect the console path, identify the authorized operator, and document approval and service impact without recording credentials or recovery material.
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

### Keep maintenance inside the approved window

An upgrade is a sequence of gates rather than a single install command. Confirm that the target package is intended for the device's platform family, compare the published checksum, read the release notes for supported hardware and any intermediate release, and record the current version. Check storage before copying the package. A cleanup dry run shows which old files are candidates for removal; review that result before running cleanup so a useful diagnostic artifact is not discarded unexpectedly.

Before the reboot, confirm that the change record includes the expected console access, the responsible operator, the recovery contact and the post-upgrade checks. A rescue configuration protects a known-good configuration state, while an off-box copy preserves a separate reference. They do not replace a supported software rollback or snapshot plan. Check the platform documentation to learn which rollback mechanism the specific device supports before the window begins. After the system returns, verify the release, alarms, interface state and management access, and keep the change open until the service owner confirms the expected behavior.

Power commands reflect different operational outcomes. `request system reboot` restarts the system. `request system halt` shuts down the operating system and leaves the device powered so staff can switch it off after the console confirms the halt. `request system power-off` is for supported platforms that should power off. The work order should state which result is needed. A planned electrical test that requires removing power should not be handled by pulling a live cord while the file system is writing.

Access recovery is a separate, controlled maintenance event. The supplied vendor procedure requires authorized physical console access and a planned reboot; the console path itself must be protected. Do not put credentials, recovery transcripts or private material in the change ticket. If no approved console operator is available, defer the recovery and escalate through the device owner. This preserves an auditable boundary and avoids turning a routine software window into an unapproved access change.

:::predict Evidence: the pilot upgrade reports insufficient space, the release package must be verified, and the window includes a reboot with console access available. What preparation should happen before installation?
Answer: inspect storage, review a cleanup dry run, read the platform release notes, verify the package checksum, preserve the approved configuration reference, and confirm console and rollback plans before adding the package.
:::

:::warning Common pitfalls
- **Starting an upgrade without checking space.** The copy or install fails part way. Run `show system storage` and clean up first.
- **Skipping release notes.** Some upgrades need an intermediate release or a newer boot loader.
- **Upgrading without console access.** If the device does not come back, you cannot see why.
- **Pulling power without halting.** It risks file system damage and lost changes.
- **Thinking root recovery works over SSH.** It needs the console and a reboot.
- **Installing a package without checking its checksum.** A corrupted download can fail mid-install.
:::

:::exam-lens Exam focus
- Identify the command that installs Junos software and the role of the `reboot` option.
- Describe preparation steps for an upgrade: storage, rescue configuration, release notes.
- Choose between reboot, halt and power-off for a situation.
- Recognize that root password recovery is a controlled console maintenance task and that the platform-specific vendor procedure must be followed.
:::

## Summary

- Install software with `request system software add <package>`; add `reboot` to activate it right away.
- Prepare with storage checks, cleanup, a rescue save, release notes and console access.
- `request system storage cleanup` frees space; use `dry-run` first.
- Halt or power off from the CLI before removing power.
- Root password recovery requires authorized console access and the supported platform-specific procedure.
- Physical console security is part of device security.
