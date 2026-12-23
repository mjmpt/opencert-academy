---
id: lfcs-l-022
exam: lfcs
objective_ids:
- lfcs-storage-6
lang: en
title: Mount network filesystems on demand
summary: Configure a systemd automount point and verify its paired mount behavior.
origin: ai-draft
sources:
- url: https://www.freedesktop.org/software/systemd/man/latest/systemd.automount.html
  title: systemd.automount (systemd)
  checked: '2026-12-13'
  expect:
  - implement on-demand mounting
  - a matching mount unit file
  - activated when the automount path is accessed
- url: https://www.freedesktop.org/software/systemd/man/latest/systemd.mount.html
  title: systemd.mount (systemd)
  checked: '2026-12-13'
  expect:
  - may be accompanied by an automount unit
  - Mounts listed in /etc/fstab
- url: https://man7.org/linux/man-pages/man5/fstab.5.html
  title: fstab(5) (Linux man-pages)
  checked: '2026-12-13'
  expect:
  - recommended to use systemctl daemon-reload
  - Each filesystem is described on a separate line
- url: https://www.freedesktop.org/software/systemd/man/257/systemd-escape.html
  title: "systemd-escape manual, systemd 257"
  checked: '2026-12-23'
  expect:
  - "Appends the specified unit type suffix"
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

:::brief Avoid waiting for network storage during boot
A design studio keeps archived project files on an NFS server that is sometimes offline during maintenance. Workstations should mount the archive only when a user opens its directory, rather than delaying every boot while the server is unavailable. You configure a systemd automount point and make sure the first access triggers the corresponding mount.
:::

## Automount trigger, backing mount and dependencies

### Automount behavior

A systemd automount unit supervises a path and initiates a matching mount unit when that path is accessed. The automount point and mount are separate units. The `.automount` unit becomes active first; an access to the directory causes systemd to start the associated `.mount` unit. This can defer network contact until the data is needed and can make boot less dependent on an optional remote filesystem.

Keep the mount directory itself present with permissions appropriate to the users who need the archive. Before the remote filesystem is mounted, the local directory is only a placeholder. Files written there while the remote mount is absent can consume local disk space and later become hidden beneath the mounted filesystem. Restrict write access where accidental local writes would be costly, and include mount-state checks in operational procedures.

The unit name is derived from the mount path. For `/srv/archive`, the corresponding names are `srv-archive.automount` and `srv-archive.mount`. A typo or mismatched path prevents the intended pairing. Mount and automount units are system-manager units that require administrative control. They should not be nested because an inner automount can keep its parent mounted and defeat the expected idle behavior.

### Pick one configuration source

For straightforward mounts, `/etc/fstab` is a familiar central configuration file. systemd reads fstab entries and dynamically creates mount units; an `x-systemd.automount` option requests on-demand behavior. After editing fstab on a systemd host, reload the manager and inspect the generated units. Avoid defining the same path in both fstab and native unit files unless you understand precedence. A native unit takes precedence when both define an automount point.

Select a single ownership model for each mount. If fstab is the source of truth, make changes there and inspect systemd generated units rather than editing generated files. Generated units are runtime representations, not durable configuration. With native files, store them under the system configuration directory, reload the manager after edits, and inspect both units with `systemctl cat` and `systemctl status`. This makes it easier to determine which setting actually controls the target.

Native unit files are useful when the mount needs explicit dependencies or settings that are clearer in unit syntax. A `.automount` file names the path it controls, while a companion `.mount` file defines the source, target and filesystem options. The `Where=` value and unit filename must agree. For network mounts, systemd adds network-related ordering dependencies to the mount unit. Avoid copying `After=network-online.target` onto the automount unit; systemd documents that this can create an ordering cycle.

### Failure and access planning

An automount changes when the mount is attempted, not whether the remote server is healthy. The first process accessing the path may wait while the network filesystem is mounted. Applications that probe the directory can trigger that attempt even if no user explicitly opens it. Keep critical local services from treating optional remote content as mandatory, and document what users see when the server is unavailable.

Consider how clients access the remote tree. A shell, file indexer, backup agent, or desktop preview can repeatedly touch the path and cause mount attempts. If the server is intentionally offline for a maintenance window, communicate the expected delay and avoid automated jobs that scan the archive. Troubleshooting should separate DNS, network reachability, export authorization, and local unit configuration; success at one layer does not establish success at the others.

An idle timeout can let systemd attempt to unmount an idle filesystem. It is disabled by default for automount units. Choose a timeout only when the application workload and open-file behavior are understood. An unmount may fail while files are busy. For data that must be present at boot, an automount is not a substitute for an explicit availability dependency and health check.

| Method | Activation point | Suitable situation |
|---|---|---|
| Ordinary mount at boot | During boot ordering | Required local or remote data |
| systemd automount | First access to the path | Optional or infrequently used data |
| Manual `mount` command | Administrator runs command | Short diagnostic or temporary use |

## Check the trigger and the resulting NFS mount

For a simple NFS archive, an fstab record can ask systemd to create an automount unit. Confirm the NFS client tools, server export, access policy and network route independently. The example uses a documentation address and a dedicated mount directory; replace them with values approved for the environment.

```sh
mkdir -p /srv/archive
```

Add a single line to `/etc/fstab`:

```fstab
192.0.2.40:/exports/archive /srv/archive nfs defaults,_netdev,x-systemd.automount 0 0
```

Reload and start the generated automount unit. The escaped unit name for `/srv/archive` is `srv-archive`:

```sh
systemctl daemon-reload
systemctl start srv-archive.automount
systemctl status srv-archive.automount
```

The automount should be active before any access to the directory. Inspect the corresponding mount unit state, then trigger a mount by listing the path:

```sh
systemctl status srv-archive.mount
ls -la /srv/archive
systemctl status srv-archive.mount
findmnt /srv/archive
```

The first status check may show the mount inactive because no access has triggered it yet. The `ls` operation accesses the path; the later status and `findmnt` output show whether the mount succeeded. If it fails, inspect `journalctl -u srv-archive.mount` and test name resolution, routing, server export permissions and client support. A reachable host does not prove that the requested export is available.

For a native unit design, ensure the `.automount` and `.mount` files use the exact same `Where=/srv/archive` target and escaped names. Enable or start the automount unit, not the mount unit, when deferred activation is the intent. Check `systemd-escape --path --suffix=automount /srv/archive` when deriving unfamiliar names.

The systemd 257 automount manual requires the mount and automount units to be named after the path they control. Use `systemd-escape --path --suffix=automount` to derive a name when the path contains characters whose escaped forms are easy to miss. With `/srv/archive` the example produces `srv-archive.automount`. Derive the paired mount with `--suffix=mount`. Check the status of both before touching the directory because access to the path can trigger the NFS attempt.

```console
$ systemd-escape --path --suffix=automount /srv/archive
srv-archive.automount
```

## Premature triggers and dependency loops

- **Starting only the mount unit.** That mounts immediately; start the automount unit for access-triggered behavior.
- **Mismatching the unit name and path.** Derive names from the absolute mount point and confirm `Where=`.
- **Putting network ordering on the automount unit.** The mount unit handles network dependencies; misplaced ordering can form a cycle.
- **Assuming the path is mounted because it exists.** A directory can exist before the remote filesystem is mounted; use `findmnt` and unit status.
- **Letting background probes trigger mounts unexpectedly.** Identify services that inspect the path and account for their waits.
- **Using automount for mandatory boot data.** Required services need explicit availability handling and health checks.

:::exam-lens Separate an automount from its mount
- Explain how an automount unit activates its paired mount on access.
- Match a mount path to the escaped `.automount` and `.mount` unit names.
- Choose between boot-time and on-demand mounting based on service requirements.
- Diagnose activation with unit status, logs and mount-table tools.
:::

## Record pre-access and post-access state

- systemd automount units defer a mount until path access.
- Each automount needs a matching mount unit for the same path.
- fstab can request systemd automount behavior, while native units offer explicit structure.
- The first access can wait on network and server availability.
- Verify actual mount state instead of relying on directory existence.
