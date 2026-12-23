---
id: lfcs-l-006
exam: lfcs
objective_ids:
- lfcs-operations-deployment-6
lang: en
title: Operate libvirt virtual machines with controlled lifecycle changes
summary: Inspect, define, start, stop, and troubleshoot libvirt domains while protecting guest configuration and
  storage.
origin: ai-draft
sources:
- url: https://www.libvirt.org/manpages/virsh.html
  title: virsh command reference (libvirt)
  checked: '2026-12-13'
  expect:
  - virsh create domain.xml
  - persistent guests
  - transient
- url: https://libvirt.org/formatdomain.html
  title: Domain XML format (libvirt)
  checked: '2026-12-13'
  expect:
  - domain XML
  - memory
  - disk
- url: https://libvirt.org/drvtest.html
  title: "Libvirt test driver documentation"
  checked: '2026-12-23'
  expect:
  - "test:///default"
  - "state in memory"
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

:::brief A build guest disappears after reboot
A software company runs a small build farm on a Linux virtualization host managed by libvirt. A guest was started from an XML file during an incident, but it disappeared after the host rebooted. The systems administrator must restore the intended persistent guest, check its virtual hardware and storage attachment, and avoid changing the wrong domain.
:::

## Connections, definitions and guest lifecycle

### Libvirt connection and domain lifecycle

Libvirt provides a management API for virtualization drivers. `virsh` is its command-line client. A domain is the libvirt term for a virtual machine or another managed guest. The selected connection determines which host and driver receive a command. A command run against a system connection can affect host-wide guests and usually requires administrative privileges; a session connection generally manages the calling user's guests. Check the connection URI when output appears inconsistent with expectations. Never assume that a guest is missing until you have checked the connection and permissions.

A domain can be defined persistently from XML or created for a temporary run. `virsh define` registers a persistent domain configuration. It does not by itself start the guest. `virsh start` starts a defined domain. `virsh create` starts a domain from an XML file for immediate use; the libvirt reference describes created domains as transient or as existing persistent guests with a one-time configuration. A transient domain's definition disappears when it is destroyed or the host shuts down. That behavior explains why a guest created manually from XML may not appear in the autostart inventory after reboot.

Active and inactive describe runtime state. Persistent and transient describe whether a definition is retained. A persistent domain may be inactive, and a transient domain may be active. `virsh list --all` shows known domains, including inactive persistent ones. `virsh domstate` reports state; `virsh dominfo` gives identification and state details.

### Domain XML and resource definitions

Domain XML describes virtual hardware and guest configuration, including name, memory, vCPU allocation, devices, disks, network interfaces, and boot settings. Use `virsh dumpxml` to inspect the effective definition for a known domain. XML is not merely a label file: it contains device sources and identifiers that can point to shared storage, bridges, or host devices. Copying an XML file and defining it unchanged can create duplicate UUIDs, names, or device references. Review identity and resource ownership before cloning or registering it.

Memory and vCPU values describe virtual resources, but host capacity and overcommit policy determine whether they can be satisfied. Excess vCPUs may contend with other guests. A disk entry can refer to a file, block device, network storage, or another source. Confirm its path and format before editing. Removing a disk from a definition does not safely remove underlying data.

### Lifecycle operations and persistence

A graceful shutdown asks the guest operating system to stop. It depends on a working guest agent or ACPI handling, and it may not complete promptly. `virsh destroy` immediately stops a running domain, similar to removing power. It does not delete the domain's persistent definition, but abrupt shutdown can leave guest filesystems or applications in an unclean state. Use it only when a graceful action cannot resolve an urgent problem and the operational impact is understood.

Autostart is a property of a persistent domain. Enabling it requests that libvirt start that domain when the host boots. It does not guarantee that the guest's application is healthy, and it depends on required host networks and storage being available. Check the guest's dependencies before enabling autostart. A guest may start before an external mount or bridge is ready. Ensure the host has a tested recovery path and autostart will not create a resource storm.

### Console, network, and storage troubleshooting

When a running guest is unavailable, inspect its console, virtual NIC, bridge or virtual network, and address assignment before restarting. IP discovery may depend on a guest agent, DHCP leases, or network design. A missing address in one query does not prove the guest has no network connection.

For storage faults, compare the XML source with host storage inventory and recent logs. If a disk source is missing, avoid defining a replacement source with the same guest target without confirming the data. A guest may boot into recovery after a host-side path change, but a successful domain start alone does not establish that the correct disk is attached. Record the domain name, UUID, source, and intended change in the incident record.

## Restore the persistent build guest

The build farm guest was created during an outage by an operator using an XML file. The current administrator checks the connection and inventory before changing anything:

```sh
virsh uri
virsh list --all
virsh dominfo build-worker-07
```

The URI confirms the system libvirt connection. The guest is absent from the domain list, so the administrator locates the approved XML from configuration management and reviews its name, UUID, disk source, and network interface. A backup copy of the XML is retained inside the normal change record. The administrator validates syntax with the available XML validation tool, then registers the definition:

```sh
virt-xml-validate build-worker-07.xml
virsh define build-worker-07.xml
virsh dominfo build-worker-07
```

The commands are examples for a host where the utility and schema are installed. Validation checks XML structure; it does not prove that referenced storage, networks, or hardware are available. The administrator compares the disk source with the datastore inventory and confirms that it is the existing guest disk, not a similarly named stale image. Only then does the administrator start the guest and verify its state:

```sh
virsh start build-worker-07
virsh domstate build-worker-07
virsh domiflist build-worker-07
virsh domblklist build-worker-07 --details
```

The guest enters the running state, but its build service is not yet reachable. The interface list shows it attached to the expected virtual network. The administrator checks the host bridge and DHCP or static addressing policy, then uses the guest console or approved guest agent to confirm operating-system status. Service recovery is recorded separately from the hypervisor lifecycle operation.

Next, the team decides whether this guest should survive host reboot. Because it is a production build worker, its persistent definition is retained and autostart is enabled after checking that its storage and network dependencies start correctly:

```sh
virsh autostart build-worker-07
virsh dominfo build-worker-07
```

For a planned maintenance window, the administrator requests a guest shutdown and waits for it to complete. If the guest does not stop, inspect its console and application state before choosing a force stop. A destructive command has a different operational meaning from a clean shutdown:

```sh
virsh shutdown build-worker-07
virsh domstate build-worker-07
```

If an emergency requires immediate stopping, first consider application consistency and the effect on active work. A forced stop should be documented and followed by a guest filesystem and service check at the next boot. It is not a routine substitute for shutdown.

| Operation | Domain definition retained? | Guest state afterward | Appropriate use |
|---|---|---|---|
| `define` | Yes, persistent | Usually inactive until started | Register reviewed XML for ongoing management |
| `create` | Temporary unless using an existing persistent guest's one-time XML | Starts immediately | Controlled temporary run or one-time configuration |
| `start` | Yes when already persistent | Active if successful | Start a previously defined inactive domain |
| `shutdown` | Yes | Stops after guest handles the request | Planned, graceful maintenance |
| `destroy` | Yes for a persistent domain | Stops immediately | Urgent stop when graceful shutdown is not viable |
| `undefine` | Removes persistent definition | Does not itself mean disk data is safe to delete | Retire a domain after reviewing storage and metadata |

Libvirt documents a local test driver for command practice. The driver maintains mock guest state in memory and `test:///default` connects to its built-in configuration. For lifecycle practice use the interactive `virsh -c test:///default` session so its connection stays open between commands. This upstream driver does not boot a QEMU guest or operate on a real disk. Use it to learn the relationship between `uri`, `list --all`, and the selected connection before running real guest administration commands.

```console
$ virsh -c test:///default list --all
```

## Domain selection and stop risks

- **Using the wrong connection URI.** Confirm the URI and permissions before deciding a domain is missing or issuing lifecycle commands.
- **Confusing active with persistent.** Check both runtime state and whether a definition is retained for host startup.
- **Assuming XML validation proves readiness.** It checks structure, not whether disk paths, networks, or devices are available.
- **Reusing XML without checking identity.** Review name, UUID, disk sources, and network attachments before defining a copy.
- **Using `destroy` as a normal shutdown.** It is an immediate stop and can interrupt guest writes or jobs.
- **Deleting storage after undefining a guest.** Confirm data ownership, backups, and retention separately from removing the libvirt definition.

:::exam-lens Persistent and transient domains
- Distinguish defining a persistent domain from creating a transient runtime guest.
- Use `virsh` inspection commands to check the selected connection and domain state.
- Read domain XML for memory, CPU, disk, and network configuration.
- Choose graceful shutdown or immediate stop based on the incident and data risk.
- Explain why XML validation does not establish that host resources are ready.
:::

## Verify the guest and its service

- Confirm the libvirt connection before inspecting or changing guests.
- Persistent definition and active runtime state are independent properties.
- Review XML identity and every host resource reference before registering it.
- Verify storage, networking, and guest health after starting a domain.
- Treat immediate stops and storage deletion as separate, high-impact actions.
