---
id: oci-l-3.2c
exam: oracle-1z0-1072-26
exam_version: "validated against Oracle Cloud Infrastructure 2026"
objective_ids: [oci-3.2]
lang: en
title: "OCI File Storage architecture: mount targets, exports, NFS protocols, snapshots, and clones"
summary: "Build shared POSIX filesystems with OCI File Storage mount targets and export options, mount over NFSv3/v4 or in-transit TLS, and recover data with snapshots and clones."
origin: ai-draft
sources:
  - url: https://docs.oracle.com/iaas/Content/File/Concepts/filestorageoverview.htm
    title: "Overview of File Storage (Oracle)"
    checked: 2026-12-30
    expect: ["Overview of File Storage"]
  - url: https://docs.oracle.com/iaas/Content/File/Tasks/managingmounttargets.htm
    title: "Managing Mount Targets (Oracle)"
    checked: 2026-12-30
    expect: ["Managing Mount Targets"]
  - url: https://docs.oracle.com/iaas/Content/File/Tasks/exportoptions.htm
    title: "Working with NFS Exports and Export Options (Oracle)"
    checked: 2026-12-30
    expect: ["Working with NFS Exports and Export Options"]
  - url: https://docs.oracle.com/iaas/Content/File/Tasks/managingsnapshots.htm
    title: "Managing Snapshots (Oracle)"
    checked: 2026-12-30
    expect: ["Managing Snapshots"]
  - url: https://docs.oracle.com/en-us/iaas/Content/File/Tasks/cloningFS.htm
    title: "Cloning File Systems (Oracle)"
    checked: 2026-12-30
    expect: ["Cloning File Systems"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Architecture Ticket: Shared Application Config and Instant Staging Copy
A fleet of 18 Oracle Linux application servers distributed across three availability domains in US East (Ashburn) needs a shared POSIX filesystem for uploaded customer PDFs and shared configuration templates. Earlier attempts using a multi-attach block volume failed because `ext4` cannot safely handle concurrent writes from 18 hosts, and security policy now requires in-transit TLS encryption for NFS mounts plus rapid hourly file recovery and a writable staging clone.
:::

## File Storage service components: file systems, mount targets, and exports

**OCI File Storage (FSS)** provides a fully managed, elastic, durable **NFS** file system capable of scaling to exabytes automatically without pre-provisioning capacity. Unlike Block Volume, which attaches to compute instances within a single availability domain via block devices, File Storage exposes standard POSIX file shares over a Virtual Cloud Network (VCN) so compute instances across **all availability domains in the region** (and on-premises servers over VPN or FastConnect) can mount the same shared directory concurrently.

Four building blocks make up every File Storage deployment:

1. **File System**: The actual storage container holding directories and files inside a single **availability domain** (though accessible across the entire VCN and peered networks). You do not specify a fixed capacity size at creation; capacity grows and shrinks automatically as files are written or deleted.
2. **Mount Target**: A highly available NFS endpoint deployed inside a **subnet** of your VCN. A mount target obtains a private IP address (and optional hostname) in that subnet and handles NFS client connections for one or more file systems. Multiple file systems can share one mount target using different export paths.
3. **Export Set**: Automatically created for each mount target, linking the mount target to its list of exports.
4. **Export and Export Path**: Maps a file system to a specific **export path** (such as `/exports/shared`) on the mount target and defines **NFS export options** controlling client access.

| Storage service | Protocol and interface | Concurrent multi-instance write support | Capacity model | Scope of client access |
|---|---|---|---|---|
| Block Volume | Paravirtualized or iSCSI block device | Only with cluster filesystem (OCFS2/GFS2) | Fixed 50 GB to 32 TB (resizable) | Single availability domain |
| Object Storage | REST API / HTTPS | Yes (object-level atomic PUT, not POSIX) | Unlimited elastic | Regional / global HTTPS |
| File Storage | NFSv3 / NFSv4 (POSIX) | Yes (native POSIX file locking) | Unlimited elastic (pay per used bytes) | VCN-wide across ADs and on-premises |

:::predict Predict before checking: an application runs in AD-1, AD-2, and AD-3, while the File Storage file system and its mount target live in AD-1. Can instances in AD-2 and AD-3 mount that export?
Yes. Even though a file system and mount target reside in one availability domain, any instance in AD-1, AD-2, or AD-3 within the VCN (or connected via peering, VPN, or FastConnect) can mount the mount target's private IP over standard routing and security rules.
:::

## NFSv3/v4 protocols and export options

OCI File Storage supports **NFSv3** and **NFSv4** (including NFSv4.1 features depending on mount configuration, alongside standard NLM/mountd ports for NFSv3). Always open the required VCN **Security List** or **Network Security Group (NSG)** ports between client subnets and the mount target subnet:

- **NFSv3**: Requires TCP/UDP **2048** (mountd), **2049** (NFS), **2050** (NLM), and TCP **111** (rpcbind), plus **2051** if using in-transit TLS.
- **In-transit TLS (`oci-fss-utils`)**: Requires TCP **2051** between client instances and the mount target IP.

**Export options** act as a granular access policy per export, evaluated in order from top to bottom (first matching CIDR wins, up to 100 entries per export):

- **Source (`source`)**: Client IP address or CIDR block (for example `10.0.10.0/24`).
- **Access (`access`)**: `READ_WRITE` or `READ_ONLY`.
- **Require privileged source port (`requirePrivilegedSourcePort`)**: When `true`, clients must originate connections from privileged ports `1 to 1023` (standard root-owned Linux mounts).
- **Identity squash (`identitySquash`)**: Controls how client `UID`/`GID` map on the server:
  - `NONE`: Preserve client UID/GID (default; root on client acts as root on the share).
  - `ROOT`: Map client root (`UID 0`) to the anonymous UID/GID (`65534` by default) while preserving non-root UIDs.
  - `ALL`: Map every client user to the anonymous UID/GID.

```bash
oci fs export create \
  --export-set-id ocid1.exportset.oc1.iad.exampleexp \
  --file-system-id ocid1.filesystem.oc1.iad.examplefs01 \
  --path /exports/shared \
  --export-options '[{"source":"10.0.10.0/24","requirePrivilegedSourcePort":true,"access":"READ_WRITE","identitySquash":"ROOT","anonymousUid":65534,"anonymousGid":65534}]'
```

## Hands-on lab: NFS mount and oci-fss-utils TLS verification

Standard `mount -t nfs` transmits file data unencrypted over the VCN unless wrapped in TLS. Install Oracle's `oci-fss-utils` package on Oracle Linux and mount with `-t oci-fss` to tunnel NFS traffic over TLS automatically through the local `oci-fss-forwarder` daemon to port 2051 on the mount target. Note that `mount -t oci-fss` requires the mount target's **IP address**, not a DNS hostname.

```oca-lab
{
  "id": "oci-l-3-2c-fss-tls-terminal",
  "type": "terminal",
  "title": "Mount File Storage with oci-fss-utils TLS encryption",
  "prompt": "Mount export 10.0.2.15:/exports/shared onto /mnt/shared using oci-fss-utils in-transit TLS, inspect the active mount, and check the oci-fss-forwarder service.",
  "trademark": "Illustrative local OCI exercise based on Oracle Cloud Infrastructure documentation. Oracle and Oracle Cloud Infrastructure are trademarks or registered trademarks of Oracle and/or its affiliates. OpenCert Academy is not affiliated with or endorsed by Oracle.",
  "hostTitle": "admin@app-node-01: ~ (local simulation)",
  "envBadge": "Oracle Linux / oci-fss-utils simulation",
  "promptText": "[admin@app-node-01 ~]$",
  "cwd": "/home/admin",
  "welcome": "Local Linux terminal simulation for OCI File Storage TLS mounting. No commands leave your browser.",
  "helpText": "Use Hint to reveal the exact command for the active task, or clear to clear output.",
  "commands": {
    "findmnt /mnt/shared": "TARGET SOURCE FSTYPE OPTIONS",
    "systemctl status oci-fss-forwarder": "● oci-fss-forwarder.service - OCI FSS TLS Forwarder\n   Loaded: loaded (/usr/lib/systemd/system/oci-fss-forwarder.service; enabled)\n   Active: inactive (dead)"
  },
  "tasks": [
    {
      "id": "mount-oci-fss",
      "prompt": "Mount 10.0.2.15:/exports/shared on /mnt/shared with in-transit TLS using the oci-fss filesystem type.",
      "hint": "sudo mount -t oci-fss 10.0.2.15:/exports/shared /mnt/shared",
      "accept": [
        "^sudo\\s+mount\\s+-t\\s+oci-fss\\s+10\\.0\\.2\\.15:/exports/shared\\s+/mnt/shared(\\s+.*)?$",
        "^mount\\s+-t\\s+oci-fss\\s+10\\.0\\.2\\.15:/exports/shared\\s+/mnt/shared(\\s+.*)?$"
      ],
      "afterCommands": {
        "findmnt /mnt/shared": "TARGET      SOURCE                    FSTYPE OPTIONS\n/mnt/shared 127.0.0.1:/exports/shared nfs4   rw,relatime,vers=4.1,port=2051,addr=127.0.0.1",
        "systemctl status oci-fss-forwarder": "● oci-fss-forwarder.service - OCI FSS TLS Forwarder\n   Loaded: loaded (/usr/lib/systemd/system/oci-fss-forwarder.service; enabled)\n   Active: active (running) since Wed 2026-12-30 17:10:02 UTC\n   Tunnel: 127.0.0.1 -> 10.0.2.15:2051 (TLS 1.3)"
      },
      "output": "oci-fss-utils: starting local TLS tunnel to 10.0.2.15:2051\nMounted 10.0.2.15:/exports/shared on /mnt/shared via oci-fss TLS forwarder.",
      "success": "Mounted the File Storage export over the local TLS forwarder.",
      "diagnostics": [
        {
          "match": "^(sudo\\s+)?mount\\s+-t\\s+nfs\\b",
          "why": "Using -t nfs mounts without oci-fss-utils TLS encryption. Use -t oci-fss to enable in-transit TLS."
        },
        {
          "match": "10\\.0\\.2\\.15:/exports/shared.*\\.oraclevcn\\.com",
          "why": "mount -t oci-fss requires the mount target IP address (10.0.2.15), not a DNS hostname."
        }
      ]
    },
    {
      "id": "verify-findmnt",
      "prompt": "Verify the mounted filesystem target and options on /mnt/shared with findmnt.",
      "hint": "findmnt /mnt/shared",
      "accept": [
        "^findmnt\\s+/mnt/shared(\\s+.*)?$"
      ],
      "output": "TARGET      SOURCE                    FSTYPE OPTIONS\n/mnt/shared 127.0.0.1:/exports/shared nfs4   rw,relatime,vers=4.1,port=2051,addr=127.0.0.1",
      "success": "Confirmed /mnt/shared routes locally through 127.0.0.1 for TLS forwarding."
    },
    {
      "id": "verify-forwarder",
      "prompt": "Check systemctl status oci-fss-forwarder to confirm the TLS tunnel daemon is active.",
      "hint": "systemctl status oci-fss-forwarder",
      "accept": [
        "^(sudo\\s+)?systemctl\\s+status\\s+oci-fss-forwarder(\\s+.*)?$"
      ],
      "output": "● oci-fss-forwarder.service - OCI FSS TLS Forwarder\n   Loaded: loaded (/usr/lib/systemd/system/oci-fss-forwarder.service; enabled)\n   Active: active (running) since Wed 2026-12-30 17:10:02 UTC\n   Tunnel: 127.0.0.1 -> 10.0.2.15:2051 (TLS 1.3)",
      "success": "Confirmed active TLS 1.3 tunnel to mount target 10.0.2.15 on port 2051."
    }
  ]
}
```

## Read-only snapshots and writable clones

OCI File Storage provides **point-in-time, read-only snapshots** inside every file system without consuming extra capacity until files change or are deleted. When users accidentally delete or overwrite critical files, they can restore previous versions directly from the mount point without filing an infrastructure recovery ticket.

- **Instant read-only `.snapshot` recovery**: Every snapshot appears automatically as a directory inside the hidden `.snapshot` folder at the root of the file system (`/mnt/shared/.snapshot/<snapshot_name>`). Even though `ls -la` does not list `.snapshot` by default on some clients, users can `cd /mnt/shared/.snapshot/<name>` and copy deleted or overwritten files directly with `cp` without administrator intervention.
- **Snapshot policies and limits**: You can create manual snapshots on demand or attach **snapshot policies** (hourly, daily, weekly, monthly, or yearly schedules with automatic expiration). A file system supports up to **10,000 snapshots**. You can also lock or restrict snapshot visibility if compliance requires hiding `.snapshot` from unprivileged mount points.
- **Copy-on-write metering**: Creating a snapshot adds zero bytes immediately. Additional storage (`meteredBytes`) accumulates only when live files diverge from the blocks held by existing snapshots.

When a team needs a **writable** independent copy of a file system (such as a staging test environment seeded from production, or a parallel build sandbox), create a **File System Clone** from any snapshot:

- A clone provisions a new independent file system in the **same availability domain** almost instantaneously because it shares existing read-only parent snapshot blocks until modified.
- Only blocks newly written or changed on the clone count as unique `meteredBytes` for the clone, keeping dev and test copies lightweight and fast to spin up.
- Clones can themselves be snapshotted, exported through a mount target, and cloned again for downstream QA teams without impacting production I/O.
- Snapshots taken for **File System Replication** are managed by OCI internally; never delete active replication snapshots manually.

```bash
# Create an on-demand snapshot
oci fs snapshot create \
  --file-system-id ocid1.filesystem.oc1.iad.examplefs01 \
  --name pre-release-20261230

# Clone a writable file system from that snapshot
oci fs file-system create \
  --availability-domain Uocm:US-ASHBURN-AD-1 \
  --compartment-id ocid1.compartment.oc1..examplestaging \
  --source-snapshot-id ocid1.snapshot.oc1.iad.examplesnap01 \
  --display-name shared-staging-clone
```

:::warning Common File Storage mount and snapshot mistakes
- **Forgetting TCP port 2051 when switching to `oci-fss-utils`**: Standard NFS uses port 2049, while `oci-fss-utils` TLS connections terminate on **TCP port 2051** at the mount target.
- **Using a DNS hostname with `mount -t oci-fss`**: `oci-fss-utils` requires the mount target's private IP address in the mount command.
- **Expecting snapshots to isolate against region or AD loss**: Snapshots reside inside the parent file system in the same AD. For AD or regional disaster recovery, use **File System Replication**.
:::

:::exam-lens Key File Storage architecture rules for 1Z0-1072-26
Focus on four distinctions for `oci-3.2`:
1. **Mount target vs file system**: One mount target in a subnet can export multiple file systems using distinct export paths (such as `/app1` and `/app2`).
2. **Export options**: Use `identitySquash: ROOT` to map client root UID 0 to anonymous UID 65534 across shared application nodes.
3. **Snapshots**: Read-only, instant, accessible under `.snapshot/<name>`, up to 10,000 per file system, copy-on-write billing.
4. **Clones**: Writable new file systems created from a snapshot in the same AD, paying only for diverged blocks.
:::
