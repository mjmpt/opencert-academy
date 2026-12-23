---
id: lfcs-l-005
exam: lfcs
objective_ids:
- lfcs-operations-deployment-5
lang: en
title: Recover a Linux host without making damage worse
summary: Triage boot, kernel, hardware, and filesystem failures, preserve evidence, and choose a safe recovery path.
origin: ai-draft
sources:
- url: https://docs.kernel.org/admin-guide/reporting-issues.html
  title: Reporting issues (Linux kernel documentation)
  checked: '2026-12-13'
  expect:
  - kernel panic
  - recoverable error
  - filesystem issue
- url: https://docs.kernel.org/admin-guide/sysctl/kernel.html
  title: Documentation for /proc/sys/kernel/ (Linux kernel documentation)
  checked: '2026-12-13'
  expect:
  - The value in this file determines the behaviour of the kernel on a panic
  - panic_on_oops
- url: https://www.freedesktop.org/software/systemd/man/257/journalctl.html
  title: "journalctl manual, systemd 257"
  checked: '2026-12-23'
  expect:
  - "underneath the specified directory"
  - "the last boot"
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
exam_version: No version identifier published on the current official pages checked
---

:::brief Boot failure with disk timeouts
A regional food distributor reports that its inventory server rebooted twice overnight and now pauses during startup. The storage controller logged timeouts, while the console shows a filesystem check request and an earlier kernel Oops. The on-call administrator must restore service while preserving evidence and avoiding writes to a potentially failing disk.
:::

## Boot, filesystem and kernel evidence

### Classify the failure before choosing a repair

A symptom is not a diagnosis. Separate a hardware fault, kernel failure, operating-system configuration problem, and filesystem inconsistency. One can cause another: a failing storage path can produce I/O errors, which interrupt writes and leave filesystem metadata inconsistent. A kernel Oops is a serious recoverable error. A kernel panic stops the system. The Linux kernel reporting guide explicitly distinguishes these conditions and recommends collecting the messages around them. Do not label every boot failure a filesystem problem merely because the system cannot reach its normal target.

Start with what the system can still tell you. Record the time, host, recent changes, exact console text, and whether the machine rebooted or froze. If it is running, inspect the current boot's journal and kernel ring buffer. After a reboot, previous boot logs may be available only if persistent journal storage was configured. A remote logging service, hypervisor console, BMC event log, or storage controller log may hold evidence that the local disk no longer can. Preserve timestamps and avoid clearing logs while investigating.

### Protect the data path

When hardware reports read errors, repeated retries can worsen availability and may accelerate a failing device. Check the storage path and device health through the platform's supported management tools. Confirm that the kernel sees the expected block devices and that device names have not shifted. A rescue environment can help inspect filesystems without mounting them for normal use. If the device is physically failing or data is irreplaceable, prioritize an approved image or backup restore procedure before repair attempts. A repair utility changes metadata. It cannot reconstruct missing application data.

Filesystem tools differ by filesystem and distribution. Identify the filesystem with tools such as `lsblk -f` and `blkid`, then use its documented checker while the filesystem is unmounted. Do not run a generic check against a mounted root filesystem. Some filesystems perform journal replay during mount and use different repair procedures; follow the filesystem's own documentation. A clean checker result also does not prove that the underlying disk or controller is healthy.

### Recovery environments and boot diagnosis

A recovery or rescue environment boots a separate userspace so an administrator can inspect the installed operating system without relying on its normal startup. It may expose the root filesystem under a temporary mount point. Verify the target carefully before editing files or running a repair command. In an emergency shell, device names, network access, and available tools may differ from the installed system.

If the system reaches an initramfs prompt, inspect the messages that led there. Common categories include a root device that cannot be found, a filesystem that cannot be mounted, a required module that did not load, or an invalid boot parameter. Compare the configured root identifier with stable identifiers such as filesystem UUIDs. Check whether the expected storage driver is present. If a recent kernel update is suspected, selecting a previously installed kernel from the boot menu can restore access while the new kernel is investigated. That is a diagnostic and recovery step, not proof that the older kernel is the permanent fix.

### Kernel errors and panic behavior

The kernel's documentation describes panic controls under `/proc/sys/kernel`. A positive `panic` value specifies the delay before automatic reboot, zero waits indefinitely, and a negative value requests immediate reboot. `panic_on_oops` controls whether an Oops or BUG causes an immediate panic. These controls affect failure handling; changing them does not repair the cause. In production, a reboot policy must match crash capture, availability, and watchdog design. A host that reboots before a crash dump is collected may lose evidence. A host that waits forever may require an operator to recover it.

Before changing panic settings, understand how the host captures a dump and returns to service. Record the current value and any change. Persistent sysctl configuration is separate from a temporary write to `/proc/sys`. A taint indicator can help explain conditions present during a kernel problem, but interpret it with the boot log and platform history.

## Read the installed host journal from rescue media

The distributor's server is still reachable through its management console, but the application is down. The administrator first records the displayed error and checks the out-of-band storage alert. The console reports an I/O timeout on the virtual disk backing the root filesystem. This evidence changes the plan: do not repeatedly force normal boots or run repair tools against a mounted volume.

From the recovery shell, the operator inventories devices and filesystem types:

```sh
lsblk -o NAME,TYPE,SIZE,FSTYPE,UUID,MOUNTPOINTS
blkid
journalctl --list-boots
```

Compare output with the expected layout. If the root UUID is present but the device reports errors, check the virtual disk and datastore health, then confirm the backup. Stabilize or clone the volume before repair. Do not assume `/dev/vda` is the intended root device in rescue mode.

Once the storage path is stable, the administrator mounts the installed root read-only to inspect logs and configuration. The exact device and filesystem-specific options depend on the verified inventory. The administrator checks the previous boot's journal if available, the kernel messages, and the bootloader entries. Evidence points to a new kernel package followed by storage timeouts. The host can boot an earlier installed kernel for controlled service restoration, while the owner tests the new kernel on a non-production clone.

If filesystem inconsistency remains after the storage issue is resolved, schedule an outage, unmount the affected filesystem, verify a current backup or image, and invoke the filesystem-specific checker in its documented repair mode. Review its proposed changes when the tool supports a no-modify mode. Capture the output. After repair, mount the filesystem and verify important directories, ownership, application data, and service startup. Then review hardware and kernel logs again. A repair is complete only when the original cause has been addressed and monitoring stays clear.

For a kernel panic investigation, preserve console output and remote logs before a reboot when possible. Check the current panic policy rather than changing it reflexively:

```sh
sysctl kernel.panic kernel.panic_on_oops
cat /proc/sys/kernel/tainted
```

The values help explain behavior but do not identify a failed component by themselves. Compare the timestamps with package history, hardware events, and workload changes. Document any setting change and rollback. Validate recovery during a planned window, never by crashing production.

| Evidence | Likely area to investigate | Safe next move |
|---|---|---|
| Repeated device I/O errors | Disk, controller, datastore, or transport | Stabilize or image the device before filesystem repair |
| Root UUID absent in rescue environment | Device discovery, driver, attachment, or identifier | Check device inventory and storage path |
| Oops followed by continued uptime | Kernel or module fault | Preserve logs, correlate changes, assess service health |
| Panic and automatic reboot | Kernel failure policy and crash capture | Inspect logs and panic settings, verify dump handling |
| Filesystem checker reports metadata damage | Filesystem state, possibly secondary to hardware | Repair offline after backup and storage health checks |

A rescue environment has its own journal. After stabilizing the disk and mounting the installed system at `/mnt/recovered`, systemd 257 supports reading the installed host's persistent journal with `--root=`. List the available boots first and use a boot ID from that list. When reading another machine's journal, `-b -1` selects the boot before its most recent recorded boot. Inspecting only that offset can skip the failed boot you need. If the required boot never reached persistent journal storage, use the previously captured console or remote logs. The example runs only the boot inventory against a mounted copy. The mount itself and any filesystem-specific precautions belong to the recovery plan.

```console
$ sudo journalctl --root=/mnt/recovered --list-boots
```

## Actions that can damage recovery evidence

- **Running repair on a mounted filesystem.** Confirm mount state and use the filesystem's supported offline procedure.
- **Treating a filesystem warning as the root cause.** Check the device, controller, and storage service for underlying failures first.
- **Repeatedly rebooting to see whether it clears.** Each attempt can obscure timestamps or trigger more writes. Preserve the evidence and use a controlled recovery plan.
- **Assuming the device name is stable.** Match UUIDs, expected sizes, and the documented system layout before mounting or repairing anything.
- **Changing panic behavior without checking dump handling.** A shorter reboot delay can discard useful evidence, while an indefinite wait can extend an outage.
- **Calling a successful boot a complete repair.** Verify data, logs, hardware status, and recurrence after service returns.

:::exam-lens Recovery order and data protection
- Distinguish an Oops from a panic and identify what evidence each leaves.
- Select a recovery environment when the installed operating system cannot safely repair itself.
- Check device identity and mount state before filesystem maintenance.
- Separate a filesystem symptom from a hardware or storage-path cause.
- Explain how panic settings affect reboot behavior without confusing them with a repair.
:::

## Close the boot recovery incident

- Classify the fault and preserve logs before changing the host.
- Protect a failing storage device before attempting filesystem repair.
- Use verified identifiers and keep repair tools away from mounted filesystems.
- Treat a prior kernel as a controlled recovery option while investigating a regression.
- Review panic and crash-capture behavior as part of the recovery design.
