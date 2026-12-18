---
id: ncpmci-l-1.3
exam: nutanix-ncp-mci
exam_version: "NCP-MCI 7.5"
objective_ids: [ncpmci-1.3]
lang: en
title: "Perform network management"
summary: "Configure AHV virtual switches, uplinks, bonds, VLAN subnets, and Flow Virtual Networking overlays while avoiding loops, MTU mismatches, and uplink outages."
scenario: "A network upgrade ticket requires adding two redundant 25 GbE uplinks to an AHV cluster, separating storage and VM traffic cleanly, and provisioning an overlay VPC subnet for a new multi-tier web application."
origin: ai-draft
sources:
  - url: https://www.nutanix.com/products/flow
    title: "Nutanix Flow"
    checked: 2026-12-18
    expect: ["flow virtual networking", "flow network security", "prism central"]
  - url: https://www.nutanix.com/library/datasheets/nutanix-prism
    title: "Nutanix Prism Datasheet"
    checked: 2026-12-18
    expect: ["overlay networking", "vpcs, subnets, and other virtual components", "prism central management plane"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

An enterprise datacenter team is onboarding a multi-tier customer portal onto an AHV cluster. The change ticket specifies dedicated uplink bonding for redundancy, strict VLAN separation for management and production workloads, and a new Flow Virtual Networking VPC with isolated subnets so developers can test routing without waiting for core switch VLAN changes. One incorrect bond setting or trunk mismatch can isolate a host and disconnect running VMs, so every network modification must follow a validated plan.

## What you need to know

### AHV virtual switches, bridges, and uplinks

AHV uses Open vSwitch (OVS) to provide virtual switching between guest VMs, the AHV host, the CVM, and physical switch ports. By default, a cluster deploys with a default virtual switch (`vs0`) backed by bridge `br0` and an uplink bond (`br0-up`). Administrators can manage virtual switches and uplink assignments through Prism Element or Prism Central rather than editing host files manually.

Additional virtual switches can be created when security policy or traffic architecture requires isolating specific physical NICs for dedicated VM traffic or DMZ networks. Before modifying a virtual switch or moving an uplink, confirm which physical NICs carry CVM storage traffic and host management traffic. Never remove the last active uplink from the bridge carrying CVM communication, because doing so isolates the node from the storage fabric.

### Uplink bonding modes and physical switch alignment

AHV supports three primary bond modes for combining physical uplinks:

- **Active-Backup:** One uplink forwards traffic while the standby uplink remains ready for failover. It requires no special aggregation configuration on the physical switches and is resilient across mismatched or non-stacked switches.
- **Balance-SLB (Source Load Balancing):** Distributes traffic across multiple active uplinks based on source MAC addresses and VLANs. It requires no LACP configuration on the upstream switches, though it does not aggregate a single VM's TCP flow across multiple links.
- **Balance-TCP with LACP:** Distributes traffic across active uplinks using Layer 2, 3, and 4 hash information. It provides the strongest multi-flow throughput, yet it requires matching LACP (802.3ad) port-channel configuration on the physical upstream switches.

Always align the AHV bond mode with the physical switch configuration during the same change window. Enabling Balance-TCP without an active LACP port channel on the switch can cause packet drops and unreachable hosts.

### VLAN subnets and IP Address Management (IPAM)

Traditional AHV VM networks map directly to VLAN-backed subnets attached to a virtual switch. You can configure unmanaged VLAN subnets where an external DHCP server or static guest OS configuration assigns IP addresses, or managed VLAN subnets where AHV IPAM allocates IP addresses, gateways, and DNS options automatically when VMs attach.

When configuring managed IPAM subnets, reserve a clean IP pool that does not overlap with any external DHCP server scope. Overlapping pools create intermittent duplicate IP conflicts that are notoriously hard to diagnose during application outages. Verify that the VLAN ID is trunked on every physical switch port serving every host in the cluster so live migrations never drop a VM onto a host lacking that VLAN.

### Flow Virtual Networking and overlay VPCs

Flow Virtual Networking adds software-defined networking capabilities managed from Prism Central. It allows administrators to create Virtual Private Clouds (VPCs), overlay subnets, virtual routers, NAT rules, and routing policies across on-premises clusters and cloud deployments without carving new VLANs on core datacenter switches for every application environment.

Overlay subnets use tunneling (such as Geneve) between hosts and external gateways. Because encapsulation adds header overhead, verify that the underlay physical network supports an appropriate MTU (typically jumbo frames or an MTU above standard 1500 bytes as specified in the Nutanix Flow documentation). Confirm connectivity to external subnets through a configured external subnet and gateway before migrating production tiers into a VPC.

### Network validation and troubleshooting

When troubleshooting connectivity on AHV, work systematically from the VM outward: confirm the VM's vNIC is connected and assigned to the right subnet, verify IP and gateway settings inside the guest, inspect virtual switch uplink health and bond status in Prism, and confirm physical switch trunking and MTU settings. Check whether a Flow Network Security policy is dropping traffic before assuming a routing failure.

| Networking mode | Physical switch requirement | Typical use case |
|---|---|---|
| Active-Backup bond | Standard trunk ports; no LAG required | Simple redundancy across separate switches |
| Balance-SLB bond | Standard trunk ports; no LACP required | Active-active load sharing without switch port channels |
| Balance-TCP (LACP) | Matching 802.3ad LACP port channel | Highest multi-flow aggregate bandwidth |
| VLAN-backed subnet | VLAN trunked on all cluster uplinks | Traditional workloads tied to datacenter VLANs |
| Overlay subnet (VPC) | Routable underlay with sufficient MTU | Multi-tier isolation, self-service networking, and cloud portability |

## How it works in practice

Use this workflow to reconfigure uplinks and deploy a Flow Virtual Networking VPC safely:

1. Document the existing virtual switch, bond mode, uplink speeds, VLAN trunk lists, and physical switch port descriptions before changing any setting.
2. Coordinate with the network team to verify that upstream switch ports match the planned bond mode (for example, LACP enabled for Balance-TCP) and allow all required VLAN IDs.
3. Apply virtual switch uplink changes in Prism one step at a time, validating host and CVM reachability after each update.
4. Create the required VLAN subnets in Prism Central, choosing managed IPAM only if the address pool is exclusively reserved for AHV.
5. Enable Flow Virtual Networking in Prism Central if not already active, verify underlay MTU requirements, and configure the external subnet for north-south routing.
6. Create the application VPC, define isolated overlay subnets for web, application, and database tiers, and configure routing or NAT policies.
7. Deploy test VMs in each tier and validate east-west communication, north-south routing, and live migration between cluster hosts.

Capture post-change screenshots or CLI summaries of bond states and routing tables in the change ticket for future audits.

## Common pitfalls

- **Enabling Balance-TCP without LACP on the physical switches.** Mismatched link aggregation causes dropped frames or intermittent host isolation.
- **Using overlapping IPAM and external DHCP ranges.** Two systems assigning the same IP address creates unpredictable application failures.
- **Forgetting to trunk a new VLAN on every host port.** A VM may work on one host and lose network connectivity immediately after live migration to another host.
- **Ignoring encapsulation MTU overhead for VPC overlays.** Undersized underlay MTUs cause packet fragmentation or silent timeouts on large transfers.
- **Removing the active uplink carrying CVM traffic.** Disrupting CVM networking impacts storage access and cluster stability.

## Exam focus

- Compare Active-Backup, Balance-SLB, and Balance-TCP (LACP) bond modes and their physical switch dependencies.
- Distinguish managed IPAM subnets from unmanaged VLAN subnets.
- Explain when to use Flow Virtual Networking overlay VPCs instead of traditional VLAN-backed subnets.
- Know how to verify uplink health, VLAN trunking, and MTU requirements during network changes and troubleshooting.

## Summary

- AHV virtual switches and OVS bridges connect VMs, hosts, and CVMs to physical uplinks.
- Always align AHV bond modes with upstream physical switch port configuration before cutover.
- Reserve non-overlapping IP pools for managed IPAM VLAN subnets and trunk VLANs consistently across every host.
- Flow Virtual Networking delivers software-defined VPCs, overlay subnets, and routing managed from Prism Central.
- Test connectivity and live migration after every network change to catch trunk or MTU mismatches early.
