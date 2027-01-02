---
id: cplus-l-1.7
exam: cloudplus
exam_version: "V4 (CV0-004), launched 2024-09-24"
objective_ids: [cplus-1.7]
lang: en
title: "Virtualization building blocks: clusters, clones and shared storage"
summary: "Shows how a stand-alone host differs from a cluster, what fault and update domains protect, why a clone needs a new identity, and how local disk, SAN, NAS and overlay networks fit together."
origin: ai-draft
sources:
  - url: https://learn.microsoft.com/en-us/azure/virtual-machines/overview
    title: "Virtual machines in Azure (Microsoft Learn)"
    checked: 2027-01-02
    expect:
      - "can be used in various ways"
      - "the size that you choose then determines"
  - url: https://learn.microsoft.com/en-us/azure/virtual-machines/availability-set-overview
    title: "Availability sets (Microsoft Learn)"
    checked: 2027-01-02
    expect:
      - "3 fault domains and 20 update domains"
      - "might share a fault domain"
  - url: https://learn.microsoft.com/en-us/azure/virtual-machines/sizes/overview
    title: "Sizes for virtual machines in Azure (Microsoft Learn)"
    checked: 2027-01-02
    expect:
      - "one of azure's memory-optimized vm instances"
review:
  expert: { by: "Hermes technical review AI", date: "2027-01-02" }
  second: { by: "Hermes editorial review AI", date: "2027-01-02" }
status: published
---

:::brief Calder Vale Manufacturing lab cluster

Calder Vale Manufacturing runs 18 virtual machines on three hosts in its own server room. Two hosts sit in a cluster with shared storage; the third is stand-alone and hosts the quality lab's image analysis server. During a firmware update last month the lab server was cloned to the cluster as a backup, and both copies came up with the same hostname, the same address, and the same licensed analysis agent. The vendor refused to support two registrations of one license. The infrastructure lead needs a plan for cloning, for host placement, and for the GPU card the analysis software insists on seeing directly.

:::

## A virtual machine is hardware you still have to administer

Azure's own description of a virtual machine makes the trade clear: you get virtualization without buying the hardware, and you still configure, patch, and install the software that runs on it. The hypervisor divides one physical host into many guests. Each guest carries its own operating system and kernel, so each guest has its own patch cycle, its own agents, and its own boot process.

The size you choose sets the shape: vCPU count, memory, storage options, and network bandwidth all follow from it. Azure groups sizes into families by intent, such as general purpose, compute focused, memory focused, storage focused, GPU, and FPGA. The E family sits in the memory-optimized group, which is the group to reach for when a database or an in-memory cache needs more RAM than a general purpose size offers. Names encode the family, the vCPU count, and features such as premium storage support or an accelerator.

| Family intent | What it favors | Fits |
|---|---|---|
| General purpose | Balanced CPU, memory, network | Web servers, small databases |
| Compute optimized | More vCPU per unit of memory | Batch, rendering, build agents |
| Memory optimized | High memory to vCPU ratio | Caches, analytics, large databases |
| GPU accelerated | Attached accelerators | Training, inference, video work |
| Storage optimized | Local disk throughput and IOPS | Log processing, data lakes |

## Stand-alone hosts, clusters and what each survives

A stand-alone host is a single point of failure. The guest survives a reboot of the host only if the host comes back, and it does not survive a failed power supply or a bad memory module. That can be acceptable for a lab machine that can be rebuilt in an hour. It is not acceptable for a service with an uptime promise.

A cluster adds three things: several hosts that share a management plane, shared storage that any host can reach, and a scheduler that can start a virtual machine on another host when one fails. That last behavior is the whole point. The scheduler restarts guests elsewhere when a host is lost, and it moves guests off a host before planned maintenance. The price is complexity: shared storage, a quorum of management nodes, and network configuration that every host must get right.

Host affinity rules sit on top of the scheduler. A rule can keep a group of virtual machines on the same host, keep two virtual machines apart, or pin a machine to a set of hosts. Affinity is how licensing and performance requirements get expressed. Two application servers that chat constantly may run better on the same host, while two domain controllers must never share a host. The rule constrains placement; it does not guarantee uptime.

Hardware pass-through takes the opposite approach to isolation. Instead of presenting a virtual device, the hypervisor hands a physical device, such as a GPU, an HBA, or a network adapter, directly to one guest. The guest gets full driver access and native performance. The cost is that the device is bound to that guest: live migration usually stops being possible, snapshots may not capture device state, and clustering features that depend on moving the machine become unavailable. A passed-through device also cannot be shared with another guest unless the hardware and driver support partitioning.

## Fault domains, update domains and the maintenance window

Availability sets in Azure describe two different failure patterns. A fault domain is a group of virtual machines that share a power source and a network switch. An update domain is a group that the platform may restart together during planned maintenance. The platform assigns both to each machine when the set is created, and neither can be changed afterwards.

The numbers are small and worth memorizing: up to three fault domains and twenty update domains per availability set. During maintenance, one update domain restarts at a time, and a restarted domain has 30 minutes to recover before the next one begins. With five update domains and seven virtual machines, placement wraps: the sixth machine joins the first domain and the seventh joins the second.

```text
update domains = 5, virtual machines = 7
domain 1: vm1, vm6
domain 2: vm2, vm7
domain 3: vm3
domain 4: vm4
domain 5: vm5
planned maintenance restarts one domain at a time, 30 minutes to recover
```

Two or more machines in an availability set meet the 99.95 percent service level agreement, and there is no extra charge for the set itself. The set also keeps machines close together, so round-trip latency between them is lower than between availability zones. The catch is that the set does not protect against a datacenter-level event such as a network outage that touches several fault domains. Zones spread machines across separate datacenters and give higher reliability at higher latency and cost.

There is a documented trap with shared fault domains. If you deploy the first machine, stop or deallocate it, then deploy the second, the second machine's disk can land in the same fault domain as the first. The platform sees a free slot and reuses it. The way to avoid it is to deploy the set's machines without stopping or deallocating between them.

## Clones, templates and the identity problem

A clone is a copy of a virtual disk. It starts in minutes and inherits the installed applications, which is why cloning is the fastest way to build a lab. It also inherits everything that should be unique: hostname, IP address, machine identifier, domain membership, and the state of any agent registered with a vendor.

Calder Vale hit exactly that. Two copies of one machine registered the same license and both tried to answer on the same address. The fix is a generalization step before the copy is used: remove machine-specific identity, then let the first boot create a new one. Hypervisors call this generalizing or customizing the guest, and the operating system has its own tool for it. Templates go further by storing a generalized image plus a customization step, so every new machine gets a new name and address at first boot.

| Method | Copy size | First boot work | Best for |
|---|---|---|---|
| Full clone | Full disk copy | Generalize, then join | Production copies, test rigs |
| Linked clone | Shares a parent disk | Parent must stay read-only | Short-lived labs |
| Template | One image, many guests | Customization at deploy | Repeatable builds |

## Local disk, SAN and NAS

Storage for virtual machines comes in three shapes, and the difference is what the host sees. Local disk is attached to the host itself. It is the simplest and often the fastest option, and it ties the guest to that host. A virtual machine on local disk cannot be restarted on another host, which removes the main reason to cluster.

A storage area network presents block devices over a dedicated network, usually Fibre Channel or iSCSI. The host sees a LUN as if it were a local disk, formats it with its own file system, and mounts it. Block storage suits databases and clustered file systems because the guest controls the layout. It needs a separate network, zoning, and multipath configuration, and two hosts must not mount the same block device read-write unless a cluster file system coordinates them.

Network attached storage presents files rather than blocks, over NFS or SMB. Several hosts can mount the same share at once, which makes NAS the usual home for ISO images, templates, and shared folders. Performance is bounded by the file protocol and the network, so a NAS is a poor fit for a latency-sensitive database.

| Option | Host sees | Shared by several hosts | Typical use |
|---|---|---|---|
| Local disk | Block device on the host | No | Scratch, single-host labs |
| SAN | Block LUN over Fibre Channel or iSCSI | Yes, with cluster coordination | Databases, cluster storage |
| NAS | File share over NFS or SMB | Yes | Templates, ISOs, shared files |

## Overlay networks and VM networks

A virtual machine network is the familiar construct: a virtual switch on each host, port groups tagged with a VLAN, and guests with addresses from that segment. Traffic between two guests on the same host stays on the host. Traffic between hosts crosses a physical link tagged with the VLAN. The design is easy to reason about, and it inherits the scaling limits of VLAN identifiers and of the physical network.

An overlay network builds a virtual topology on top of that physical fabric. The hypervisor wraps each guest frame in an outer header and sends it across the underlay to the host that holds the destination guest. VXLAN is the common example. The underlay only needs IP reachability between hosts; the overlay carries the tenant or segment identity in its own header. Overlays make it practical to give each tenant its own address space and to move a guest between hosts without changing its IP address, at the cost of a few bytes of encapsulation and a harder troubleshooting path, because a packet capture on the physical network shows the outer header.

:::exam-lens Placing a feature by what it changes

Objective 1.7 covers matching a virtualization feature to the problem it solves. Apply one rule: decide whether the requirement is about placement, about identity, or about device access. Affinity rules answer placement; a template with customization answers identity; pass-through answers device access and gives up mobility. The common wrong turn is treating a clone as a new machine. It is a copy of an old one until it is generalized. A second wrong turn is expecting a clustered host to provide high availability for a guest whose disk is local, or expecting an overlay to remove the need for IP routing in the underlay.

:::
