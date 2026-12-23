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
  - url: https://libvirt.org/manpages/virsh.html#domiflist
    title: "Libvirt virtual interface inventory"
    checked: 2026-12-23
    expect:
      - "virtual interfaces that will be used on the next boot"
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief A clone boots with a duplicate identity
The infrastructure team is consolidating three ageing physical servers onto one modern host and asks whether the applications will notice. A junior engineer must explain the host and guest relationship, the role of KVM inside the Linux kernel with libvirt managing virtual machines, and the difference between a disk image, a snapshot, and a live migration. A failed boot ticket from the previous week also needs a virtualization lens: a cloned guest booted with the same machine identity as its template and caused duplicate hostname confusion on the network. The change plan must cover identity, networking modes, and image handling before migration day.
:::

## Virtual machines, images and network modes

### Hypervisor and guest layers

**Hypervisor types**: A type 1 hypervisor runs directly on hardware and manages guests such as KVM based stacks promoted by a host operating system, while a type 2 hypervisor runs as an application on a host operating system. The exam usually tests the placement distinction and the performance and isolation consequences that follow. Classify by what the hypervisor runs on top of.

**KVM and libvirt**: KVM is a Linux kernel module that turns Linux into a hypervisor, and libvirt is the management API and tooling, exposed through virsh, that defines and controls guests. QEMU commonly provides device emulation and process execution for each guest. Name KVM for the kernel role and libvirt or virsh for management.

**Guests, hosts, and images**: The host owns the physical resources, each guest is an isolated virtual machine with virtual CPU, memory, and disks, and a disk image is the portable file that stores a guest filesystem. Copying an image without adjusting identity creates duplicate hostnames, addresses, and machine IDs. Treat cloning as image copy plus identity reset.

| Concept | Role | Exam clue |
|---|---|---|
| Type 1 hypervisor | Runs on hardware | KVM stack, server consolidation |
| Type 2 hypervisor | Runs on host OS | Desktop virtualization |
| Snapshot | Point in time state | Rollback, not backup |
| Bridged network | Guest is a LAN peer | Reachable by other hosts |

### Clone, snapshot and migration decisions

**Virtual networking modes**: Bridged networking attaches the guest to the physical network as a peer, NAT shares the host address through translation, and host only networking isolates guests on a private segment with the host. The mode decides whether outside machines can initiate connections to the guest. Match the mode to who must reach the guest.

**Snapshots and templates**: A snapshot captures guest disk and sometimes memory state at a point in time for rollback, while a template is a prepared image used to create new guests. Snapshots are not backups because they depend on the base image and the host storage. Use snapshots for rollback trials, backups for data protection.

**Resource allocation**: Virtual CPU count, memory, disk, and network bandwidth are assigned per guest and oversubscribed at the host risk. A guest that is starved of memory swaps heavily inside its own kernel while the host still looks idle, which is a useful diagnostic split. Check guest memory pressure before host CPU totals.

## Inspect a guest before connecting its clone

Inspect the existing guests before planning consolidation. These read only virsh commands report state, resources, snapshots, and image files without changing any guest.

```bash
virsh list --all
virsh dominfo app01
virsh snapshot-list app01
ls -lh /var/lib/libvirt/images/
```

virsh list --all shows which guests exist and whether each is running, while dominfo reports the allocated CPU, memory, and autostart setting for the named guest. The snapshot list tells you whether rollback points already exist and how old they are, and the image directory listing shows the underlying disk files and their sizes on the host. In the duplicate identity ticket, the cloned guest booted cleanly because its disk image was valid; the fault was that the hostname, machine ID, and possibly the network configuration were copied with the image. The fix therefore belongs to guest identity preparation, often through cloud-init or a template sealing step, rather than to the hypervisor. For consolidation planning, record per guest memory and CPU from dominfo, confirm the networking mode each guest uses, and test one guest migration or restore on the target host before moving production workloads. That sequence mirrors the exam logic: hypervisor type explains placement, libvirt explains management, and image handling explains portability and identity risks.

### Compare persistent and active virtual NICs

The libvirt `virsh domiflist` command reports interfaces associated with a guest. Add `--inactive` to query what a persistent domain will use on its next boot. On an active domain, run both commands when a NIC was changed during template work. The sample below inspects a guest called `app01` on the system connection. The exercise's network names and MAC address are illustrative.

```console
$ virsh --connect qemu:///system domiflist app01
$ virsh --connect qemu:///system domiflist app01 --inactive
```

Review the source column and the MAC independently. A bridged adapter can attach the guest to the host's layer-2 network, while a named libvirt network can be NAT or isolated depending on its definition. A named network called `default` does not prove which forwarding mode it currently uses. Inspect its actual definition before drawing a conclusion about access from another machine.

Keep the new clone disconnected or on an isolated network while checking guest identity. Duplicate MAC addresses can confuse delivery at layer 2, while duplicate hostnames and machine IDs surface in higher-level discovery and service registration. A guest may boot normally with either defect. Compare the guest application's intended registration identity, IP configuration and SSH host key management process with the established provisioning procedure before attaching it to a shared network.

A snapshot helps with controlled rollback, but compare its backing dependencies and guest consistency before using it as a migration artifact. Retaining a file on the same datastore does not protect it from that datastore's failure. Confirm whether the migration plan copies disk contents, references a shared volume, or needs a compatible storage pool on the target. For a live migration, record which guest resources and connections must keep working, test with a disposable guest, and verify both host-side domain state and the guest service after the operation.

```oca-lab
{
  "id": "linuxplus-1-7-guest-template",
  "type": "terminal",
  "cwd": "/home/learner",
  "title": "Check the interface that the guest will use on its next boot",
  "prompt": "Read-only terminal simulation. The source and MAC are demonstration values.",
  "promptText": "[learner@guest-template ~]$",
  "hostTitle": "learner@guest-template:~",
  "envBadge": "Simulation",
  "welcome": "Read-only terminal simulation. The source and MAC are demonstration values.",
  "commands": {
    "virsh --connect qemu:///system domiflist app01 --inactive": " Interface   Type      Source       Model    MAC\n------------------------------------------------------------\n -           network   staging      virtio   52:54:00:24:02:09"
  },
  "tasks": [
    {
      "id": "check-1",
      "prompt": "Read the persistent interface configuration for app01.",
      "hint": "Use the second virsh command above.",
      "accept": [
        "^virsh\\s+\\-\\-connect\\s+qemu:///system\\s+domiflist\\s+app01\\s+\\-\\-inactive$"
      ]
    }
  ]
}
```

## Snapshot and template identity hazards

- **Calling a snapshot a backup.** Snapshots depend on the base image and host, so they do not protect against host loss.
- **Cloning images without resetting identity.** Duplicate hostnames and machine IDs create confusing network symptoms.
- **Attributing guest swap pressure to the host CPU.** Check memory inside the guest first.
- **Choosing NAT for a server that must accept inbound connections.** Bridged or routed modes fit reachable servers.
- **Confusing QEMU, KVM, and libvirt roles.** KVM is the kernel hypervisor, QEMU emulates devices, and libvirt manages guests.

:::exam-lens Guest identity and hypervisor configuration
Distinguish a virtual machine definition, its backing disk and the guest identity. Select the live or persistent NIC view for the question asked.
:::

## Verify the clone and the original separately

- Hypervisor types: Classify by what the hypervisor runs on top of.
- KVM and libvirt: Name KVM for the kernel role and libvirt or virsh for management.
- Guests, hosts, and images: Treat cloning as image copy plus identity reset.
- Virtual networking modes: Match the mode to who must reach the guest.
- Snapshots and templates: Use snapshots for rollback trials, backups for data protection.
