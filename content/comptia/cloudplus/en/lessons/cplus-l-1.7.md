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
  - url: https://learn.microsoft.com/en-us/windows-server/virtualization/hyper-v/overview
    title: "Hyper-V virtualization in Windows Server and Windows (Microsoft Learn)"
    checked: 2027-01-02
    expect:
      - "advanced features like live migration, high availability, and disaster recovery"
  - url: https://learn.microsoft.com/en-us/windows-server/virtualization/hyper-v/deploy/use-gpu-with-clustered-vm
    title: "Use GPUs with Discrete Device Assignment in clustered VMs (Microsoft Learn)"
    checked: 2027-01-02
    expect:
      - "allows you to dedicate one or more physical gpus to a vm"
      - "the cluster restarts the vm on another server in the cluster"
  - url: https://learn.microsoft.com/en-us/azure/storage/elastic-san/elastic-san-introduction
    title: "Introduction to Azure Elastic SAN (Microsoft Learn)"
    checked: 2027-01-02
    expect:
      - "simplifies deploying, scaling, managing, and configuring a storage area network"
      - "using the internet small computer systems interface (iscsi) protocol"
  - url: https://learn.microsoft.com/en-us/azure/storage/files/storage-files-introduction
    title: "Introduction to Azure Files (Microsoft Learn)"
    checked: 2027-01-02
    expect:
      - "azure files provides fully managed file shares"
      - "industry-standard smb and nfs protocols"
  - url: https://www.rfc-editor.org/rfc/rfc7348
    title: "Virtual eXtensible Local Area Network (VXLAN), RFC 7348 (IETF)"
    checked: 2027-01-02
    expect:
      - "inner mac frame is encapsulated"
      - "24-bit value used to designate the individual vxlan overlay network"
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

A cluster groups hosts so that a platform can coordinate virtual machines across them. Hyper-V documents high availability and live migration as enterprise features. For a clustered VM with a GPU assigned through Discrete Device Assignment, Microsoft documents failover by restarting the VM on another host when that host has enough GPU capacity. GPU assignment and migration support depend on the Windows Server release and configuration, so verify the current DDA support matrix before planning maintenance or promising mobility. These behaviors depend on the platform, hardware, and configuration. Do not treat every cluster as a guarantee that every guest will restart elsewhere.

Host affinity rules constrain placement. Depending on the platform, an administrator can express that virtual machines should run together or apart, or restrict a VM to eligible hosts. Use those rules only when the platform documents the rule and its effect. A placement rule does not itself provide failover or guarantee uptime.

Hardware pass-through assigns a physical device to a guest instead of presenting only a virtual device. In Microsoft's documented DDA example, one or more physical GPUs are dedicated to a VM. That example also shows why the feature must be checked against cluster behavior: DDA GPU VMs can fail over under documented prerequisites. GPU assignment and migration support depend on the Windows Server release and configuration, so verify the current support matrix before planning maintenance or promising mobility. Other devices and hypervisors can have different sharing, snapshot, and migration limits, so verify those limits for the chosen platform.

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

Storage choices differ by attachment and access model. Local disks are attached to one host in this example, so another host cannot use them as shared cluster storage without an additional replication or migration mechanism. A storage area network (SAN) presents block storage to compute systems. Azure Elastic SAN is one vendor example: its volumes connect to compute resources over iSCSI. The host or guest then works with blocks rather than a shared directory. Confirm multi-host access and coordination rules for the specific SAN and file system before mounting a volume read-write from more than one host.

Network attached storage (NAS) presents shared files over a network protocol. Azure Files, for example, provides network file shares using SMB or NFS. Multiple clients can use a share subject to the service's protocol, permissions, and consistency behavior. That does not make every NAS suitable for every workload. Check throughput, latency, locking, and application requirements before placing a database or VM disk on a file share.

| Option | Access model | Example or constraint | Typical use |
|---|---|---|---|
| Local disk | Device attached to one host | Not shared across hosts by itself | Scratch, single-host lab |
| SAN | Block storage over a storage network | Azure Elastic SAN uses iSCSI | Block workloads that need managed shared storage |
| NAS | Files over a network protocol | Azure Files supports SMB and NFS shares | User files and application file shares |

## Overlay networks and VM networks

A VM network connects guest interfaces through the host's virtual networking and the physical network. VLANs are one way to separate traffic on that network. The exact switching and routing behavior depends on the hypervisor and network configuration.

An overlay adds a logical network over an underlay. VXLAN is a documented example: it encapsulates an inner Ethernet frame with outer headers and carries a 24-bit VXLAN Network Identifier (VNI) for the overlay. The underlay must forward the encapsulated traffic between the relevant tunnel endpoints. The overlay identifier separates logical segments, but it does not remove the need for working underlay connectivity. Troubleshooting should check both the inner guest traffic and the outer path between endpoints.

:::exam-lens Placing a feature by what it changes

Objective 1.7 covers matching a virtualization feature to the problem it solves. Apply one rule: decide whether the requirement is about placement, about identity, or about device access. Affinity rules answer placement; a template with customization answers identity; pass-through answers device access. Check live migration and restart-based failover separately. A VM that can restart on another GPU host might still need downtime to move. The common wrong turn is treating a clone as a new machine. It is a copy of an old one until it is generalized. A second wrong turn is expecting a clustered host to provide high availability for a guest whose disk is local, or expecting an overlay to remove the need for IP routing in the underlay.

:::
