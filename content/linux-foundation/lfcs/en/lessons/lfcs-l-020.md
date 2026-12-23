---
id: lfcs-l-020
exam: lfcs
objective_ids:
- lfcs-storage-4
lang: en
title: Choose and troubleshoot remote storage paths
summary: Mount remote file services for shared files and treat network block devices as remotely accessed disks
  with local filesystem responsibilities.
origin: ai-draft
sources:
- url: https://docs.kernel.org/admin-guide/nfs/nfs-client.html
  title: NFS Client, Linux kernel documentation
  checked: '2026-12-13'
  expect:
  - NFS client
  - File open and lock state
- url: https://docs.kernel.org/admin-guide/blockdev/nbd.html
  title: Network Block Device, Linux kernel documentation
  checked: '2026-12-13'
  expect:
  - remote server as one of its block devices
  - Unlike NFS
- url: https://man7.org/linux/man-pages/man5/nfs.5.html
  title: nfs(5), Linux manual page
  checked: '2026-12-13'
  expect:
  - hard option is specified
  - silent data corruption
- url: https://man7.org/linux/man-pages/man5/fstab.5.html
  title: fstab(5), Linux manual page
  checked: '2026-12-13'
  expect:
  - The file fstab contains descriptive information
  - For NFS mounts
- url: https://man7.org/linux/man-pages/man5/nfs.5.html#MOUNT_OPTIONS
  title: "Linux NFS client timeout options"
  checked: '2026-12-23'
  expect:
  - "silent data corruption"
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

:::brief Remote storage for a render farm
A design studio moves its shared render assets from a local disk to a storage server. A second ticket asks for a remote block export to support a test appliance. The operations engineer must choose the right access model, configure reliable mounts, and separate network faults from filesystem faults.
:::

## File shares, block devices and mount policy

### Remote file service and remote block device are different layers

NFS presents remote files and directories through a mounted filesystem. Clients use paths, file operations, permissions, and server-side exports. It is suitable when multiple hosts need access to a shared directory tree and the server is responsible for presenting that filesystem. Applications interact with normal files rather than managing a remote disk device.

A Network Block Device (NBD) makes a remote export available to the client as a block device. The client can then place a filesystem on that device and mount it locally. The kernel documentation describes this as using a remote server as a block device. This gives the client filesystem-level responsibility, including formatting, mounting, and checks. It does not automatically make a filesystem safe for concurrent mounts from independent clients. A normal local filesystem should not be mounted read-write on several hosts unless a cluster-aware design explicitly provides coordination.

The choice follows the owner of the filesystem and the sharing model. Use a file protocol when the server owns the directory tree and clients need shared files. Use a block protocol when a client needs a block device abstraction and the application or higher-level storage design controls its use. A remote block connection still depends on network availability and server availability, and latency affects I/O behavior.

### NFS mount configuration and permissions

An NFS mount identifies a server export and local mount point, for example `server:/exports/render` at `/srv/render`. The client needs network reachability, name resolution, and an allowed export. Access can fail if server policy, user or group IDs, or directory permissions do not match.

NFS options affect behavior during interruptions. A hard mount retries operations after server unavailability, while a soft mount can return errors to applications after retry limits. Those choices can affect data integrity and application handling. Do not select retry behavior casually or copy options without understanding their documented semantics. NFS versions and security mechanisms also vary by environment; use the version and authentication policy approved by the storage team.

NFS maintains open and lock state between clients and servers. A network interruption can therefore affect active operations and recovery. The kernel client documentation describes state handling and recovery features. For incident response, distinguish an unresponsive mount from a local filesystem corruption report. Start with DNS, routing, firewall reachability, server health, and mount status before invoking local block-device repair tools.

### NBD has local block-device consequences

An NBD client device, often named `/dev/nbd0`, carries reads and writes to a remote export. The client-side kernel module supports the device, while the server operates in userspace. Inspect the device before use as you would a local disk. Formatting it is destructive to exported data.

The client must connect to the correct server export, confirm the expected size and existing signatures, and use an approved filesystem or higher-level volume manager. A disconnect can interrupt I/O. Applications may block, fail writes, or see device errors depending on the failure and client behavior. Do not detach an NBD device while it is mounted or in use. Unmount dependent filesystems and release the client connection according to the installed NBD tools' documentation.

NBD is not a substitute for NFS when several clients need a shared directory. It exposes a byte range as a block device, not a coordinated shared filesystem. Conversely, NFS does not expose a raw block device for partitioning or local filesystem creation. Keeping that boundary clear prevents accidental filesystem corruption and mismatched responsibility.

### Persistent mounts require dependency awareness

`/etc/fstab` can describe both local and remote mounts. Remote mounts may need network-online ordering or options that allow boot to continue when a server is unavailable. The exact options depend on the init system and distribution. Validate the installed `mount` and systemd documentation for the host rather than assuming every system interprets options identically.

A persistent mount should use a stable server name or address and the approved export path. For NFS, the source is a server and exported path, not a local filesystem UUID. For an NBD filesystem, the mount source is the connected block device or a stable filesystem identifier on that device, with a separate mechanism ensuring the NBD connection exists first. A mount record alone does not establish a block connection.

## Validate the render share as its service account

For a shared render directory, verify name resolution and reachability. Confirm the export with the storage owner, create a mount point, and perform a temporary mount:

```text
getent hosts storage01.example.net
sudo install -d -o root -g root -m 0755 /srv/render
sudo mount -t nfs -o nfsvers=4.2 storage01.example.net:/exports/render /srv/render
findmnt -t nfs,nfs4
df -hT /srv/render
```

The version shown is an example. Confirm server and client support it. Test as the service account, not only as root. If access fails, compare numeric user and group identities and export permissions. If mounting hangs, inspect DNS, routes, firewall policy, server health, and kernel messages.

After the temporary mount works, document it in `/etc/fstab` using the approved option policy:

```text
storage01.example.net:/exports/render  /srv/render  nfs  nfsvers=4.2,_netdev  0  0
```

The `_netdev` marker communicates a network dependency in systemd-managed environments. Check host documentation for boot behavior. Test with `mount -a` and confirm the source and target with `findmnt` before reboot.

For an NBD-backed appliance, establish the connection using the installed client and documented export parameters. Inspect the device before creating or mounting anything:

```text
lsblk -o NAME,SIZE,TYPE,FSTYPE,UUID,MOUNTPOINTS
sudo blkid /dev/nbd0
```

If the export contains a filesystem, verify its identity with the storage owner. If it is confirmed blank and disposable, create the specified filesystem and mount it. Before disconnecting, stop the appliance, unmount, confirm no process is using the device, and follow the NBD client instructions. Do not assume the connection is restored automatically at boot.

When a remote mount becomes unavailable, use `findmnt` and `mount` to establish its state. Check client logs for transport errors, then test name resolution and reachability. Do not run `fsck` against an NFS path: it is not a local block device. For NBD, establish whether the device is connected and whether I/O is failing. Follow the storage provider's recovery procedure before repair because the export may be in use elsewhere or hold the only data copy.

### Comparison

| Property | NFS remote filesystem | NBD remote block device |
|---|---|---|
| Client sees | Files and directories | A block device |
| Filesystem owner | Typically the server export | Client or higher-level storage design |
| Typical access | Shared files through a mount | Block I/O, then local partition or filesystem use |
| Multi-client behavior | Designed for network file access subject to server policy | Requires explicit coordination for shared writable filesystems |
| Failure clues | Name, network, export, identity, or server issues | Connection, device, block I/O, or filesystem issues |
| Repair boundary | Server storage administrator handles underlying filesystem | Coordinate before device-level checks or repair |

The Linux NFS manual describes `hard` retries and the bounded request failure behavior of `soft`. A hard mount is the default. A soft timeout can lead to data corruption with some workloads, so do not adopt it merely to shorten boot delays. Treat mount activation timing and request failure behavior as separate decisions. For the render share, use the planned options and test a small permitted operation as the application account after confirming the resolved mount.

```console
$ findmnt --mountpoint /srv/render --output SOURCE,FSTYPE,OPTIONS
```

## Mount success and remote failure behavior

- **Using a block device when users need shared files.** Prefer a file service such as NFS when the server should own the shared directory tree.
- **Mounting an NBD filesystem read-write from multiple ordinary clients.** Use a cluster-aware filesystem or a single-writer design with explicit fencing.
- **Formatting a remote block export to make it appear usable.** Check signatures and obtain explicit confirmation that the export is blank and assigned to this client.
- **Treating a remote mount outage as local corruption.** Diagnose DNS, routing, firewall, server health, and connection state first.
- **Assuming the `/etc/fstab` record creates an NBD connection.** Configure and order the connection separately from mounting the filesystem on its device.
- **Skipping service-account testing.** Root access does not prove that the application identity has the expected permissions.

:::exam-lens Choose remote file or block storage
- Distinguish a network filesystem from remote block storage by what the client sees.
- Configure and verify a remote mount using the correct server export and local mount point.
- Diagnose remote access failures at the name, network, export, permission, and storage layers.
- Avoid unsafe concurrent use or repair of a remote block device.
:::

## Document access and recovery

- NFS exposes a server-managed file tree through a client mount.
- NBD exposes a remote byte range as a client block device, with local filesystem responsibilities.
- Confirm export, identity, version, connectivity, and boot dependencies before persistent configuration.
- A mount entry does not create an NBD connection or coordinate multiple filesystem writers.
- Diagnose transport and server conditions before considering filesystem repair.
