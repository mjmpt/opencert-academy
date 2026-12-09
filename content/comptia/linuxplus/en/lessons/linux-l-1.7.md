---
id: linux-l-1.7
exam: linuxplus
exam_version: "exam objectives document version 5.0 (an earlier copy on the same file host is version 3.0); exam launched July 15, 2025"
objective_ids: [lx-1.7]
lang: en
title: "Virtualization on Linux: hypervisors, guests, and images"
summary: "Explain type 1 and type 2 hypervisors, guests and hosts, images and snapshots, and Linux tools such as KVM and libvirt."
origin: ai-draft
sources:
  - url: https://man7.org/linux/man-pages/man1/systemctl.1.html
    title: "systemctl manual page (man7.org)"
    checked: 2026-12-09
    expect: ["systemctl", "unit"]
  - url: https://man7.org/linux/man-pages/man1/journalctl.1.html
    title: "journalctl manual page (man7.org)"
    checked: 2026-12-09
    expect: ["journal", "messages"]
  - url: https://www.comptia.org/en-us/certifications/linux/
    title: "CompTIA Linux+ Certification (CompTIA)"
    checked: 2026-12-09
    expect: ["Linux+", "XK0-006"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

The infrastructure team is consolidating three ageing physical servers onto one modern host and asks whether the applications will notice. A junior engineer must explain the host and guest relationship, the role of KVM inside the Linux kernel with libvirt managing virtual machines, and the difference between a disk image, a snapshot, and a live migration. A failed boot ticket from the previous week also needs a virtualization lens: a cloned guest booted with the same machine identity as its template and caused duplicate hostname confusion on the network. The change plan must cover identity, networking modes, and image handling before migration day.

## What you need to know

### Core ideas for this ticket


**Hypervisor types**: A type 1 hypervisor runs directly on hardware and manages guests such as KVM based stacks promoted by a host operating system, while a type 2 hypervisor runs as an application on a host operating system. The exam usually tests the placement distinction and the performance and isolation consequences that follow. Classify by what the hypervisor runs on top of.

**KVM and libvirt**: KVM is a Linux kernel module that turns Linux into a hypervisor, and libvirt is the management API and tooling, exposed through virsh, that defines and controls guests. QEMU commonly provides device emulation and process execution for each guest. Name KVM for the kernel role and libvirt or virsh for management.

**Guests, hosts, and images**: The host owns the physical resources, each guest is an isolated virtual machine with virtual CPU, memory, and disks, and a disk image is the portable file that stores a guest filesystem. Copying an image without adjusting identity creates duplicate hostnames, addresses, and machine IDs. Treat cloning as image copy plus identity reset.

| Concept | Role | Exam clue |
|---|---|---|
| Type 1 hypervisor | Runs on hardware | KVM stack, server consolidation |
| Type 2 hypervisor | Runs on host OS | Desktop virtualization |
| Snapshot | Point in time state | Rollback, not backup |
| Bridged network | Guest is a LAN peer | Reachable by other hosts |

### How the pieces fit together

**Virtual networking modes**: Bridged networking attaches the guest to the physical network as a peer, NAT shares the host address through translation, and host only networking isolates guests on a private segment with the host. The mode decides whether outside machines can initiate connections to the guest. Match the mode to who must reach the guest.

**Snapshots and templates**: A snapshot captures guest disk and sometimes memory state at a point in time for rollback, while a template is a prepared image used to create new guests. Snapshots are not backups because they depend on the base image and the host storage. Use snapshots for rollback trials, backups for data protection.

**Resource allocation**: Virtual CPU count, memory, disk, and network bandwidth are assigned per guest and oversubscribed at the host risk. A guest that is starved of memory swaps heavily inside its own kernel while the host still looks idle, which is a useful diagnostic split. Check guest memory pressure before host CPU totals.

Good practice is to treat every change as a small experiment with a rollback thought through in advance. Note the current value before you touch it, prefer a dry run or a validation mode where the tool offers one, and keep a second terminal or session open when the change could affect remote access. After the change, verify from a fresh shell rather than the shell that made the change, because cached environment, loaded modules, and already open sessions can hide a mistake. Finish by confirming permissions, ownership, and persistence across the expected restart path.

### Reading output and choosing safely

Document the verification in plain terms that another administrator can audit. State the command, the relevant line of output, and the expected condition. Avoid copying a full screen of output into a ticket when a status field, a counter, or a single log line proves the point. If verification fails, the next step is to narrow the layer again rather than widening the change. Repeated broad changes destroy the evidence you need and are a favourite trap in scenario questions.

A useful habit on a production host is to print the current value before changing it and to keep that output with the ticket. Tools in this lesson are mostly idempotent when used with explicit targets, so a repeated read is cheap insurance. Where a command can modify data, state the target path or unit name in full rather than relying on the shell working directory, because cron jobs, service units, and rescue shells often start somewhere unexpected. Prefer absolute paths in scripts and service definitions, quote variables that may contain spaces, and check the exit code of the previous command before chaining the next one with &&. Those small habits prevent the classic accident where a relative path writes to the wrong directory or a failed download is fed into an installer.

## How it works in practice

Inspect the existing guests before planning consolidation. These read only virsh commands report state, resources, snapshots, and image files without changing any guest.

```bash
virsh list --all
virsh dominfo app01
virsh snapshot-list app01
ls -lh /var/lib/libvirt/images/
```

virsh list --all shows which guests exist and whether each is running, while dominfo reports the allocated CPU, memory, and autostart setting for the named guest. The snapshot list tells you whether rollback points already exist and how old they are, and the image directory listing shows the underlying disk files and their sizes on the host. In the duplicate identity ticket, the cloned guest booted cleanly because its disk image was valid; the fault was that the hostname, machine ID, and possibly the network configuration were copied with the image. The fix therefore belongs to guest identity preparation, often through cloud-init or a template sealing step, rather than to the hypervisor. For consolidation planning, record per guest memory and CPU from dominfo, confirm the networking mode each guest uses, and test one guest migration or restore on the target host before moving production workloads. That sequence mirrors the exam logic: hypervisor type explains placement, libvirt explains management, and image handling explains portability and identity risks.

## Common pitfalls

- **Calling a snapshot a backup.** Snapshots depend on the base image and host, so they do not protect against host loss.
- **Cloning images without resetting identity.** Duplicate hostnames and machine IDs create confusing network symptoms.
- **Attributing guest swap pressure to the host CPU.** Check memory inside the guest first.
- **Choosing NAT for a server that must accept inbound connections.** Bridged or routed modes fit reachable servers.
- **Confusing QEMU, KVM, and libvirt roles.** KVM is the kernel hypervisor, QEMU emulates devices, and libvirt manages guests.

## Exam focus

- Name the tool that owns this layer and the exact field that proves success, rather than a neighbouring command that merely looks related.
- For virtualization on linux: hypervisors, guests, and images, distinguish the running state from the saved configuration and state which restart or reload is required.
- Reject options that change permissions, restart services, or edit files when the evidence points to a different layer such as name resolution, storage capacity, or socket state.
- Choose the least invasive reversible action first, then verify with a fresh read only check and record the before and after values.

## Summary

- Hypervisor types: Classify by what the hypervisor runs on top of.
- KVM and libvirt: Name KVM for the kernel role and libvirt or virsh for management.
- Guests, hosts, and images: Treat cloning as image copy plus identity reset.
- Virtual networking modes: Match the mode to who must reach the guest.
- Snapshots and templates: Use snapshots for rollback trials, backups for data protection.
- Together these ideas explain the ticket workflow: observe, change one layer, verify persistence, and document the evidence.
