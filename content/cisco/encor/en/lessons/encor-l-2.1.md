---
id: encor-l-2.1
exam: encor
exam_version: "v1.2 (blueprint PDF footer 2025 Cisco Systems, Inc.; the Cisco exam page still titles it 'Implementing Cisco Enterprise Network Core Technologies')"
objective_ids: [encor-2.1]
lang: en
title: "Device virtualization: hypervisors, virtual machines and virtual switching"
summary: "Type 1 hypervisors run directly on hardware while type 2 hypervisors run on a host system. A virtual machine is a managed set of virtual hardware, disks and adapters. Virtual switches and port groups connect guests to LAN broadcast domains. Network functions can run as virtual devices with the same Layer 3 behavior. Host placement creates shared failure risks that design must state plainly."
origin: ai-draft
sources:
  - url: https://learn.microsoft.com/en-us/windows-server/virtualization/hyper-v/hyper-v-overview
    title: "Hyper-V virtualization in Windows Server and Windows (Microsoft Learn)"
    checked: 2026-12-10
    expect: ["type-1 hypervisor"]
  - url: https://learn.microsoft.com/en-us/windows-server/virtualization/hyper-v/architecture
    title: "Hyper-V architecture (Microsoft Learn)"
    checked: 2026-12-10
    expect: ["hypervisor"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
A training company runs its lab routers, firewalls and a print server on three aging physical hosts. Downtime for maintenance is growing because each device needs its own hardware window. The platform lead proposes consolidating the lab into virtual machines on two modern hosts with virtual switches, snapshots for classroom resets and a clear rule for which workloads stay physical. The network engineer must explain type 1 and type 2 hypervisors, what a virtual machine owns, and how virtual switching differs from a physical switch in the rack.
:::

:::predict The lab host reports a type 1 hypervisor, yet both virtual routers lose connectivity when one host uplink is unplugged; what does this evidence say about the fault domain?
The hypervisor type does not provide network path redundancy. Both guests share a host uplink or virtual switch path, so inspect physical NIC teaming, uplink mapping and switch connectivity.
:::

## What you need to know

### Type 1 and type 2 hypervisors

A hypervisor is the software layer that creates and runs virtual machines on shared hardware. A type 1 hypervisor, also called bare metal, runs directly on the physical hardware and presents virtual processors, memory and devices to guest operating systems. Examples in vendor documentation include Microsoft Hyper-V in its server role and VMware ESXi. A type 2 hypervisor runs as an application on a host operating system, such as a desktop virtualization product used by a student laptop. The exam distinction is architectural, not a quality ranking. Type 1 designs suit servers and network function consolidation because the guest does not compete with a general purpose host desktop and management features such as live migration assume direct hardware control. Type 2 designs suit learning labs, development machines and occasional legacy applications because installation is simple and hardware requirements are modest. Performance follows the same logic: extra layers and host scheduling add overhead, while a bare metal hypervisor still costs some resources for the management partition. When a stem mentions a server running many guests with high availability features, expect type 1. When a stem mentions a laptop running a test guest inside a workstation operating system, expect type 2

### Virtual machines as managed computers

A virtual machine, VM, is a complete computer definition stored as files and runtime state: virtual processors, allocated memory, virtual disks, firmware settings and virtual network adapters. The guest operating system inside the VM generally cannot tell whether it owns physical hardware, because the hypervisor presents standard devices or optimized synthetic devices with guest drivers. Operations features follow from that definition. A snapshot captures disk and memory state for rollback during a lab exercise. Cloning copies a configured template so ten identical student routers can start from the same baseline. Migration moves a running VM between hosts while storage and network identity stay consistent. Resource controls cap or reserve processor and memory shares so one noisy guest does not consume the host. The exam expects those consequences rather than brand names. A stem that mentions resetting a lab safely points toward snapshots and templates. A stem that mentions moving a running guest between hosts points toward live migration on a type 1 platform. A stem that mentions a VM losing its network identity after a move points toward virtual switch and port group design, which is the next concept

### Virtual switching inside the host

Virtual switching connects VM network adapters to physical networks and to each other. A virtual switch, also called a vSwitch on some platforms, lives in the hypervisor or host networking stack and forwards frames between guest ports and physical uplinks. Port groups or virtual networks define which guests share a broadcast domain, which VLAN tag is applied and which security rules apply at the virtual port. Without that layer, guests on the same host could not reach the LAN except through a physical loop cable trick. With it, a guest behind a physical uplink can use the same VLAN plan as a physical server, and guests on one host can communicate through the virtual switch path. Hardware switches still matter at the rack boundary: the physical switch sees the host uplink, may see multiple guest MAC addresses behind one port and needs trunk or access settings that match the port group plan. Exam traps often mix the two layers. A spanning tree problem between physical switches is not solved by editing a guest operating system. A guest that lands on the wrong VLAN because its port group tags frames incorrectly is not fixed by rebooting the physical core. Naming the layer that owns the forwarding decision resolves the ticket path

### Network functions as virtual devices

Device virtualization also applies to network functions themselves. Routers, firewalls, load balancers and WAN edge devices can run as VMs or containers on standard hosts, which is why lab designs and cloud exchanges can instantiate an IOS XE style router for a routing exercise. The principles objective expects students to recognize that description: a virtual network device performs the same routing, ACL and NAT functions as a physical appliance, with interfaces presented by the hypervisor. Capacity planning changes because processor, memory and virtual adapter performance now compete with other guests on the host. Availability changes because host failure can affect several virtual network functions at once unless anti affinity rules spread guests across hosts. Troubleshooting also changes order: a virtual router that never receives frames may have a disconnected virtual adapter, a wrong port group or a paused VM state before any routing protocol is blamed. That layered thinking is the bridge to the next objectives on VRFs, tunnels and overlays. Host virtualization packages whole devices. Data path virtualization separates routing instances inside one device. Network virtualization overlays carry tenant traffic across a shared underlay. Keeping those three scopes distinct prevents the common exam error of calling every virtual concept a VM

## How it works in practice

The lab host runs a virtual router, a virtual firewall and a print server VM. The checks below confirm hypervisor type, guest state and virtual switch attachment before students reset the lab for a routing exercise.

```text
Host inventory summary:
  Hypervisor     Type 1, bare metal on server hardware
  Virtual switch vLab-Prod  uplinks vmnic0, vmnic1
  Port group     VLAN 120  members: print-server, fw-lab
  Port group     VLAN 130  members: router-lab-a, router-lab-b
router-lab-a# show ip interface brief
Interface              IP-Address      OK?  Method  Status
GigabitEthernet1       10.120.1.2      YES  manual  up
GigabitEthernet2       10.130.1.1      YES  manual  up
router-lab-a# show ip route
10.130.2.0/24 via 10.130.1.2, 00:04:12, GigabitEthernet2
```

The inventory separates the three layers that students often merge. The hypervisor line establishes a type 1 platform, so guest placement and migration features are host managed functions. The virtual switch lines show which port groups carry VLAN 120 and VLAN 130 traffic to the physical uplinks. The router output then proves the guest device itself is healthy: both interfaces are up and a route exists over the lab network. If a student cannot reach a peer router, the team checks the port group first when the guest interface is up but no frames arrive, and checks the guest routing table only after link delivery is proven.

The reset procedure writes the same layering into the run book. Students revert to the template snapshot, confirm that the virtual adapters attach to the correct port groups and only then log in to the guest router. That order prevents the most common lab fault, which is a perfect configuration applied to a router connected to the wrong virtual network. The exercise also demonstrates why anti affinity matters in production: placing the virtual firewall and the virtual router on one host for convenience would recreate a single point of failure that physical separation used to avoid.

### Comparison

| Concept | Type 1 pattern | Type 2 pattern |
| --- | --- | --- |
| Hypervisor placement | Directly on server hardware | Application on a host operating system |
| Typical use | Server and network function consolidation | Student laptop and development testing |
| Guest movement | Live migration between hosts | Manual copy or import on one machine |
| Main limit | Host failure can affect many guests | Host scheduling adds overhead and contention |

```oca-lab
{
  "id": "encor-21-host-uplink-isolation",
  "title": "Trace a virtual router connectivity loss",
  "type": "branch",
  "start": "shared-path",
  "nodes": {
    "shared-path": {
      "prompt": "Two virtual routers lose connectivity when the same host uplink is unplugged. Their guest interfaces remain up. What is the first fault domain to inspect?",
      "choices": [
        {
          "label": "Convert the guests to type 1 hypervisors",
          "verdict": "avoid",
          "outcome": "Hypervisor type does not add a second physical network path.",
          "explain": "The fault followed one unplugged uplink. The guests already depend on the host network path, regardless of virtualization category."
        },
        {
          "label": "Map each virtual switch uplink to physical NICs and verify redundant host connectivity",
          "next": "placement",
          "verdict": "best",
          "outcome": "The shared host uplink is a common dependency for both guests.",
          "explain": "Guest link state only confirms the virtual adapter. The simultaneous loss ties the failure to host switching or its physical uplink."
        }
      ]
    },
    "placement": {
      "prompt": "A maintenance plan now shows both virtual routers placed on the same host, whose second NIC is not connected to a switch. What change directly reduces this shared risk?",
      "choices": [
        {
          "label": "Connect and validate the second uplink, then distribute critical guests across hosts where supported",
          "verdict": "best",
          "outcome": "Network path and host placement both need independent failure domains.",
          "explain": "A disconnected NIC is not redundancy. Independent tested uplinks and host placement address the two dependencies shown in the plan."
        },
        {
          "label": "Take a snapshot before unplugging the active uplink",
          "verdict": "avoid",
          "outcome": "A snapshot records VM state but does not restore network forwarding.",
          "explain": "The interruption is connectivity loss, not guest disk or configuration damage. Snapshot use does not change the switch path."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- Calling any virtual switch a hypervisor and forgetting that guests still need a hypervisor to run.
- Rebooting a guest operating system to fix a wrong port group VLAN assignment.
- Placing production network functions on one host with no anti affinity or backup host plan.
- Assuming a VM snapshot replaces a tested configuration backup for a network device.
- Blaming a routing protocol when the virtual adapter is disconnected in the hypervisor console.
:::

:::exam-lens Exam focus
- Classify a hypervisor scenario as type 1 bare metal or type 2 hosted by placement.
- Name VM properties: virtual hardware, disks, snapshots, cloning and migration.
- Locate forwarding decisions in the virtual switch, port group or physical switch.
- Separate device virtualization from VRF, tunnel and overlay virtualization scopes.
:::

## Case decision lab

## Summary

- Type 1 hypervisors run directly on hardware while type 2 hypervisors run on a host system.
- A virtual machine is a managed set of virtual hardware, disks and adapters.
- Virtual switches and port groups connect guests to LAN broadcast domains.
- Network functions can run as virtual devices with the same Layer 3 behavior.
- Host placement creates shared failure risks that design must state plainly.
