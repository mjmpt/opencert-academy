---
id: ccna-l-1.2
exam: ccna-v2
exam_version: "v2.0, first test date 2027-02-03"
objective_ids: [ccna2-1.2]
lang: en
title: "Hypervisors, virtual machines and containers: roles, differences and what they mean for the network"
summary: "What a hypervisor does, how virtual machines and containers differ, and how virtual switches and host networking connect them to the physical network."
origin: ai-draft
sources:
  - url: https://learningcontent.cisco.com/documents/marketing/exam-topics/200-301_CCNA_v2.0_Exam_Topics_PDF.pdf
    title: "200-301 CCNA v2.0 exam topics (Cisco, PDF)"
    checked: 2026-11-23
  - url: https://csrc.nist.gov/glossary/term/hypervisor
    title: "NIST glossary, hypervisor"
    checked: 2026-11-23
    expect: ["hypervisor"]
  - url: https://csrc.nist.gov/glossary/term/virtual_machine
    title: "NIST glossary, virtual machine"
    checked: 2026-11-23
    expect: ["virtual machine"]
  - url: https://csrc.nist.gov/pubs/sp/800/190/final
    title: "NIST SP 800-190, Application Container Security Guide"
    checked: 2026-11-23
    expect: ["container"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

The server team asks the network team to prepare ports for a new virtualization cluster. They plan 60 virtual machines on four hosts, plus a container platform for a web application. The network engineer must answer three questions: what traffic arrives on each switch port, how many MAC addresses will each port see, and what changes when workloads move between hosts.

## What you need to know

### Hypervisors

A **hypervisor** is software that lets one physical computer run several isolated virtual machines. NIST defines it as the software that provides the virtualization layer between the hardware and the guest operating systems. It allocates CPU, memory, storage and network to each guest and keeps guests apart.

There are two types.

| Type | Runs on | Examples of the category | Typical use |
|---|---|---|---|
| **Type 1 (bare metal)** | Directly on the hardware | VMware ESXi, Microsoft Hyper-V, KVM | Data centers, production servers |
| **Type 2 (hosted)** | On top of a host operating system | VirtualBox, VMware Workstation | Labs, desktops, testing |

For network work, Type 1 is what you meet in a data center and Type 2 is what you meet on a laptop in a lab.

### Virtual machines

A **virtual machine (VM)** is a complete emulated computer: virtual CPU, memory, disk and network cards, running its own operating system. Each VM is isolated from the others. Benefits and limits:

- **Benefits**: consolidation of many servers on fewer hosts, snapshots, live migration between hosts, different operating systems on one host, strong isolation.
- **Limits**: each VM carries a full operating system, so it uses more memory and disk and starts in tens of seconds to minutes.

### Containers

A **container** packages an application with its libraries but shares the host's operating system kernel. NIST SP 800-190 describes containers as a form of operating-system-level virtualization. A container image is small, starts in seconds and is easy to copy.

| Feature | Virtual machine | Container |
|---|---|---|
| Isolation | Hardware level, own kernel | Process level, shared kernel |
| Size | Gigabytes | Megabytes |
| Start time | Seconds to minutes | Milliseconds to seconds |
| Guest OS | Full, can differ from host | Same kernel family as host |
| Density per host | Tens | Hundreds |
| Typical tool | Hypervisor | Container runtime and orchestrator |

Because containers share a kernel, a kernel flaw can affect all of them. That is why security guidance stresses image scanning, limited privileges and network segmentation between containers.

### How guests reach the network

A guest has a **virtual NIC (vNIC)** connected to a **virtual switch (vSwitch)** inside the hypervisor. The vSwitch is a Layer 2 switch in software. It connects vNICs to one or more **physical NICs (uplinks)**, which connect to the physical switch.

Three consequences matter to a network engineer:

1. **Many MAC addresses per port.** One physical switch port sees the MAC addresses of every VM on that host. Port security with a low maximum will shut the port. Raise the limit or do not apply it on host ports.
2. **VLANs by trunk.** To place VMs in different VLANs, the physical port is usually an 802.1Q **trunk** that carries the VLANs the host needs. The vSwitch tags or untags frames per port group.
3. **Mobility.** When a VM live-migrates to another host, its MAC and IP stay the same, but the physical switch port that sees them changes. The needed VLANs must exist on the destination host's ports, or the VM loses connectivity.

Containers typically use bridge or overlay networks created by the host. A container host usually presents a few MAC addresses to the switch, and container IP addresses may be hidden behind NAT on the host or carried in an overlay.

## How it works in practice

You prepare the switch ports for the four hosts. Each host has two uplinks in a port channel and carries three VLANs.

```
SW-DC1(config)# vlan 110
SW-DC1(config-vlan)# name VM-WEB
SW-DC1(config-vlan)# vlan 120
SW-DC1(config-vlan)# name VM-APP
SW-DC1(config-vlan)# vlan 130
SW-DC1(config-vlan)# name VM-MGMT
SW-DC1(config-vlan)# exit
SW-DC1(config)# interface range GigabitEthernet1/0/1, GigabitEthernet1/0/2
SW-DC1(config-if-range)# switchport mode trunk
SW-DC1(config-if-range)# switchport trunk allowed vlan 110,120,130
SW-DC1(config-if-range)# spanning-tree portfast trunk
SW-DC1(config-if-range)# end
```

The command `spanning-tree portfast trunk` lets a trunk to a host come up without the spanning tree delay. Use it only on ports that connect to hosts, not to other switches.

After the hosts connect, check what the switch learned:

```
SW-DC1# show mac address-table interface GigabitEthernet1/0/1
          Mac Address Table
Vlan    Mac Address       Type        Ports
110     0050.56a1.0001    DYNAMIC     Gi1/0/1
110     0050.56a1.0002    DYNAMIC     Gi1/0/1
120     0050.56a1.0010    DYNAMIC     Gi1/0/1
130     0050.56a1.0020    DYNAMIC     Gi1/0/1
```

One port, four MAC addresses, three VLANs. That is normal for a hypervisor host. If the team later moves the VM with MAC 0050.56a1.0010 to host 2, the switch learns that address on the other port within seconds of the VM sending its first frame. The hypervisor sends a gratuitous announcement after migration to speed this up.

For the container platform, the network team does not configure containers. They give the container hosts a routed or VLAN network, agree on address ranges for the pod or container networks so they do not overlap with the campus, and open the ports the application needs. In this example the web application publishes TCP 443 on the host, and the access list on the firewall allows only that port from the user VLANs.

## Common pitfalls

- **Applying port security with a maximum of 1 to a host port.** The first extra VM address shuts the port. Plan for many MAC addresses.
- **Forgetting a VLAN on one host's trunk.** Live migration then moves the VM to a host that cannot reach its VLAN. Keep the allowed VLAN list identical on all cluster ports.
- **Treating containers as small VMs.** They share a kernel and they are replaced, not patched. Do not rely on a fixed IP for a container that restarts.
- **Overlapping address ranges.** Container and overlay networks often use private ranges that collide with campus subnets.
- **Running spanning tree guard features that disagree with the host.** BPDU guard on a trunk to a host with a software bridge can err-disable the port. Check how the host behaves.

## Exam focus

- State the role of a hypervisor and tell Type 1 from Type 2.
- Compare a VM and a container on isolation, size, startup and the operating system they use.
- Explain how vNICs, vSwitches and uplinks connect guests, and why host-facing switch ports are usually trunks.
- Decide what the physical switch must provide for virtualized hosts: VLANs, a port channel, no restrictive port security.

## Summary

- A hypervisor splits one physical host into isolated virtual machines. Type 1 runs on hardware, Type 2 on an operating system.
- A VM has its own operating system. A container shares the host kernel and is lighter.
- A vSwitch links vNICs to the physical uplinks, so one switch port can learn many MAC addresses.
- Host ports are usually 802.1Q trunks with identical VLAN lists on every host in a cluster.
- Container security depends on image hygiene, limited privileges and segmentation.
