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

:::brief Scenario
An enterprise datacenter team is onboarding a multi-tier customer portal onto an AHV cluster. The change ticket specifies dedicated uplink bonding for redundancy, strict VLAN separation for management and production workloads, and a new Flow Virtual Networking VPC with isolated subnets so developers can test routing without waiting for core switch VLAN changes. One incorrect bond setting or trunk mismatch can isolate a host and disconnect running VMs, so every network modification must follow a validated plan.
:::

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

### Resolve a network change with layered evidence

The customer portal change combines physical uplinks, traditional VLANs, and an overlay VPC. Treat these as separate layers with dependencies. First preserve the current state: record which NICs carry management and CVM traffic, the switch port descriptions, bond mode, VLAN list, link state, and MTU. A diagram that labels two links as redundant does not establish that the switch ports land on independent paths or that their configurations match. Confirm the physical topology with the network team before editing the AHV switch.

Bond symptoms can look similar while having different causes. Balance-TCP relies on matching LACP configuration upstream. If one side is not in the expected port channel, link state may look healthy while traffic is dropped or distributed unexpectedly. Active-Backup and Balance-SLB have different switch requirements. Compare the configured AHV mode with the actual switch settings and the change record. Do not select Balance-TCP solely because links are 25 GbE; a throughput goal does not substitute for compatible switch configuration. If only one VM fails on a VLAN, a host-port trunk omission is more plausible than a cluster-wide LACP fault, but check the scope rather than assuming.

For a VLAN-backed subnet, verify the VM attachment, guest IP and gateway, and VLAN allowance on each host path used by the workload. A workload that succeeds on three hosts and fails only on the fourth is valuable comparative evidence. Confirm the destination port's live configuration and compare it with the working ports. Then test a controlled migration and retain the result. If every host fails, investigate shared gateway, address assignment, or upstream routing before changing a single host port. Managed IPAM also requires an address pool that does not overlap another DHCP service. Duplicate addresses can present as intermittent reachability, so compare leases and reservations with the approved pool.

Overlay diagnosis needs another distinction. East-west communication between VPC subnets and north-south access through an external subnet are different paths. If tier VMs can communicate within the VPC but cannot reach an external service, inspect the external subnet, gateway, and routing policy. If large transfers fail while small probes succeed, verify underlay MTU end to end, including encapsulation overhead. A successful ping alone does not prove that larger packets traverse the overlay. Avoid changing the guest MTU until the physical underlay and overlay requirements have been checked.

Apply the smallest approved correction at the layer supported by evidence, then retest VM connectivity, CVM and host management reachability, the relevant route, and migration behavior. Save before and after state in the ticket. This gives the next operator a way to distinguish a repaired trunk from a bond, IPAM, or overlay issue and avoids broad changes that could disrupt unrelated traffic.

:::predict Network change evidence: after a VM is migrated to Host 4, its VLAN-backed interface loses connectivity. The VM works on Hosts 1 through 3. Prism reports the VM subnet and guest gateway unchanged, and the physical switch inventory shows the VLAN on the first three host ports but has no entry for Host 4. What is the leading cause and the safest next verification?
The leading cause is inconsistent VLAN trunking on Host 4's physical switch port. Compare the live allowed-VLAN configuration on that port with the other three, then confirm the VM's vNIC and subnet assignment before making a scoped correction. The stable guest address and failure only after migration point toward the destination host's path, but the inventory omission is not proof of live switch state. If the VLAN is absent, update the approved port configuration and retest a controlled migration. If it is present, continue with uplink health, bond state, and guest ARP or gateway reachability rather than changing the VM address without evidence.
:::

```oca-lab
{
  "id": "ncpmci-13-host4-vlan-branch",
  "type": "branch",
  "title": "Trace the Host 4 migration outage",
  "start": "isolate",
  "nodes": {
    "isolate": {
      "prompt": "A VLAN-backed portal VM works on Hosts 1 to 3 and fails only after moving to Host 4. Its subnet and guest gateway are unchanged. The inventory omits Host 4's VLAN entry. What should you verify first?",
      "choices": [
        {"label": "Compare the live allowed-VLAN list on Host 4's switch port with the working host ports", "verdict": "best", "outcome": "The check tests the destination-specific gap indicated by the migration evidence.", "explain": "The failure follows the VM to one destination host and the inventory has a specific gap there. Live switch state confirms whether a scoped trunk correction is warranted.", "next": "retest"},
        {"label": "Change the VM address and gateway to values from a different subnet", "verdict": "avoid", "outcome": "This alters working guest configuration without explaining the host-specific failure.", "explain": "The guest settings remain stable and the same VM works on three hosts. Preserve its addressing while validating the destination path."}
      ]
    },
    "retest": {
      "prompt": "The live switch check confirms the portal VLAN is absent from Host 4's port. After the approved trunk correction, which evidence best confirms resolution?",
      "choices": [
        {"label": "Retest VM connectivity on Host 4 and complete a controlled migration between a working host and Host 4", "verdict": "best", "outcome": "Both destination access and the migration path are checked after the scoped repair.", "explain": "A successful guest check on Host 4 verifies the immediate VLAN path. A controlled migration confirms the corrected port works when the VM changes hosts again."},
        {"label": "Enable LACP on every rack port because the links are 25 GbE", "verdict": "avoid", "outcome": "A broad bond change adds risk and is unsupported by the VLAN-specific finding.", "explain": "The confirmed defect is a missing VLAN on one switch port. LACP alignment matters only if the selected AHV bond mode requires it; link speed alone does not establish that requirement."}
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Enabling Balance-TCP without LACP on the physical switches.** Mismatched link aggregation causes dropped frames or intermittent host isolation.
- **Using overlapping IPAM and external DHCP ranges.** Two systems assigning the same IP address creates unpredictable application failures.
- **Forgetting to trunk a new VLAN on every host port.** A VM may work on one host and lose network connectivity immediately after live migration to another host.
- **Ignoring encapsulation MTU overhead for VPC overlays.** Undersized underlay MTUs cause packet fragmentation or silent timeouts on large transfers.
- **Removing the active uplink carrying CVM traffic.** Disrupting CVM networking impacts storage access and cluster stability.
:::

:::exam-lens Exam focus
- Compare Active-Backup, Balance-SLB, and Balance-TCP (LACP) bond modes and their physical switch dependencies.
- Distinguish managed IPAM subnets from unmanaged VLAN subnets.
- Explain when to use Flow Virtual Networking overlay VPCs instead of traditional VLAN-backed subnets.
- Know how to verify uplink health, VLAN trunking, and MTU requirements during network changes and troubleshooting.
:::

## Summary

- AHV virtual switches and OVS bridges connect VMs, hosts, and CVMs to physical uplinks.
- Always align AHV bond modes with upstream physical switch port configuration before cutover.
- Reserve non-overlapping IP pools for managed IPAM VLAN subnets and trunk VLANs consistently across every host.
- Flow Virtual Networking delivers software-defined VPCs, overlay subnets, and routing managed from Prism Central.
- Test connectivity and live migration after every network change to catch trunk or MTU mismatches early.
