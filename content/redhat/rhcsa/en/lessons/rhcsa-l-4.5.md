---
id: rhcsa-l-4.5
exam: rhcsa
exam_version: "EX200 on Red Hat Enterprise Linux 10 (official exam page read 2026-12-11)"
objective_ids: [rhc-4.5]
lang: en
title: "NFS mounts and autofs"
summary: "Mount and unmount network file systems using NFS and configure autofs for on-demand access."
origin: ai-draft
sources:
  - url: https://man7.org/linux/man-pages/man8/mount.8.html
    title: "mount manual page (man7.org)"
    checked: 2026-12-11
    expect: ["mount point", "file system"]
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

Teams keep home directories and shared project trees on a central file server. Mounting every share permanently at boot creates boot delays when the server is down and stale handles when it returns. The administrator exports shares from the server, mounts them on clients, then replaces permanent mounts with autofs maps so shares appear on first access and idle away afterwards. Network filesystem fluency is a persistent RHCSA theme.

## What you need to know

### NFS shares filesystems over the network

An NFS server exports directories in /etc/exports with client permissions and options such as rw, sync, and root_squash. Clients mount server:path at a local mountpoint with mount -t nfs. Version selection negotiates automatically with fallbacks. Showmount queries list available exports for verification. File ownership maps across systems through uid and gid alignment or anonymous squashing, surprises that explain permission failures on first contact. Permanent NFS fstab entries with _netdev and soft or hard options decide boot behaviour when the server is unreachable: hard mounts retry, soft mounts error, and neither is universally right.

Verify exports from the client before debugging mounts. Server-side export lists are ground truth.

### Autofs mounts on demand and idles away

The autofs service watches map files such as /etc/auto.master for indirect maps, commonly /etc/auto.home and /etc/auto.misc. Browsing into a mountpoint key triggers the mount within seconds. After the inactivity timeout, the share unmounts automatically. This eliminates boot dependency on servers and stale permanent mounts. Indirect maps use a parent directory with leaf keys per share. Direct maps name exact paths. Reloading autofs picks up map changes without client reboots. Exam tasks check both the map content and a timed browse that materialises the mount.

Browse to trigger. An automount that appears only after access is working as designed.

### Options decide failure behaviour under network faults

NFS option choices carry operational consequences. Hard mounts guarantee data integrity by retrying indefinitely, at the cost of hung processes when servers vanish. Soft mounts fail operations with errors, protecting responsiveness at data risk. Timeouts, retransmissions, and transport choices tune behaviour further. Boot mounts must wait for the network, which _netdev expresses. The administrator chooses per share criticality: home servers hard and patient, scratch shares soft and expendable. These tradeoffs are exam fodder because defaults hide them until an outage grades the choice.

Match hard versus soft to data criticality. Defaults are choices someone else made for you.

### Troubleshooting separates server, network, and client layers

Showmount confirms exports. Ping and port checks confirm reachability. Client mount errors name permission, version, or export faults distinctly. Server logs record mountd and rpc requests. Stale handles after server restarts clear by remounting. Permission failures trace to uid mapping and squash rules before modes. The systematic order, server export, network path, client mount, identity mapping, prevents the common spiral of reinstalling clients for server side export omissions. Exam scenarios plant one fault per layer and expect the layer named correctly.

Localise the fault layer before changing anything. Server, network, and client faults look alike from the prompt.

Verification means proving the system state, not remembering the commands you ran. Re-run the read only check for the central project share conversion and compare each field with the task requirement: the exact path, permission bits, unit state, mount source, or group membership. Then test persistence where the exam demands it: configurations must survive a reboot without intervention, so confirm boot entries, fstab lines, enabled services, and permanent firewall rules rather than trusting runtime state. Check neighbours too. A new mount must not shadow the directory beneath it, a group change must not break the primary group of another user, and a firewall rule added to the wrong zone passes a glance while failing the grader. Record before and after output with the commands used, because on a performance exam the end state is the only evidence that counts. Build a second-source check into every repair: read the same fact through a different tool such as systemctl status beside journalctl, getent beside dig, or lsblk beside parted print, because two independent views agreeing is stronger evidence than one command repeated. When tools disagree, trust the kernel-visible state shown by tools such as findmnt, ss, or ps over configuration intentions, then fix the source layer feeding the mistaken view. Record tool outputs with timestamps in the ticket so a reviewer can reproduce the diagnosis without guessing which host, user, or moment produced the evidence. Finish by asking what the next reboot, reload, or fresh login will preserve of your change, and prove that persistence explicitly when the task depends on it. That reproducibility is what separates a graded end state from a lucky session.

## How it works in practice

Export a share, mount it on a client, then convert access to autofs on-demand.

1. Export the project share with safe client options and reload the NFS service.
2. List exports from the client and mount the share at a test point.
3. Verify file access and ownership mapping from the client.
4. Replace the permanent mount with indirect autofs maps and restart autofs.
5. Browse the automount parent, confirm the share materialises, idle past timeout, and confirm it releases.

```bash
# server: /etc/exports
/export/projects 10.20.0.0/24(rw,sync,root_squash)
exportfs -ra
showmount -e fileserver
mount -t nfs fileserver:/export/projects /mnt/projects
findmnt /mnt/projects
# client autofs: /etc/auto.master -> /data /etc/auto.data
# /etc/auto.data: projects -rw,soft fileserver:/export/projects
systemctl restart autofs
ls /data/projects
```

Export verification precedes mounting so client errors localise honestly. The direct mount proves the share works before automount enters the picture. Indirect maps then deliver the same path on demand, and browsing the parent is the trigger that materialises it. The exported options shown choose sync writes with root squashing as the safe server default.

| Mechanism | Appears when | Boot dependency |
|---|---|---|
| Permanent NFS mount | At boot or mount command | Needs server reachable or nofail judgment |
| Autofs indirect | First browse into parent | None, mounts on demand |
| Hard mount behaviour | Retries through outages | Processes can hang waiting |
| Soft mount behaviour | Errors on timeout | Data risk on write failures |

## Common pitfalls

- **Debugging clients for server export faults.** showmount first. Layers before guesses.
- **Permanent mounts without _netdev judgment.** Boot hangs or fails around absent servers. Choose options deliberately.
- **Hard mounts on scratch shares.** Hung processes outlive the outage. Match retry behaviour to criticality.
- **Editing maps without reloading autofs.** Changes sit inert. Restart or reload the service.
- **Ignoring uid mapping.** Squash and mismatch faults masquerade as mode problems. Check identity mapping.

## Exam focus

- Export NFS shares with safe options.
- Mount and verify NFS shares from clients.
- Configure indirect autofs maps for on-demand access.
- Choose hard or soft behaviour per share criticality.

## Summary

- The central project share conversion comes first: read the current state before changing anything.
- **NFS shares filesystems over the network**: An NFS server exports directories in /etc/exports with client permissions and options such as rw, sync, and root_squash.
- **Autofs mounts on demand and idles away**: The autofs service watches map files such as /etc/auto.
- **Options decide failure behaviour under network faults**: NFS option choices carry operational consequences.
- **Troubleshooting separates server, network, and client layers**: Showmount confirms exports.
- Prove the end state with a fresh read only check and confirm it persists after reboot where required.
