---
id: vvfadm-l-2.4
exam: vmware-vvf-admin
exam_version: "2V0-16.25 Exam Guide, November 2026"
lang: en
objective_ids: [vmware-vvf-admin-2.4]
title: "Apply VMware virtual networking and VPC fundamentals"
summary: Compare standard and distributed switches, VMkernel services, teaming policies, and VPC networking concepts in VVF 9.0.
scenario: During a host expansion ticket, a newly added ESX host drops vMotion and storage traffic while regular guest VMs stay reachable. The network administrator must trace virtual switch uplinks, VMkernel port groups, and teaming policies while preparing for future VPC networking.
sources:
  - url: https://blogs.vmware.com/cloud-foundation/2025/06/17/modernize-networking-in-vcf-9-0/
    title: "VMware Cloud Foundation 9.0 Networking Re-imagines the Cloud Operating Model for Private Clouds"
    checked: 2026-12-18
    expect: ["virtual private cloud (vpc)-ready out of the box", "isolated, policy-driven virtual networks", "transit gateways simplify the integration with the physical fabric"]
  - url: https://blogs.vmware.com/cloud-foundation/2025/07/02/vmware-virtual-private-cloud/
    title: "VMware Virtual Private Cloud in VMware Cloud Foundation 9.0: A New Era of Private Cloud Networking"
    checked: 2026-12-18
    expect: ["a vpc delivers a simplified, self-service networking model", "a dedicated logical router for the vpc", "a shared gateway that facilitates interoperability between multiple vpcs"]
  - url: https://blogs.vmware.com/cloud-foundation/2025/06/19/network-traffic-separation-in-vsan-storage-clusters-for-vcf-9-0/
    title: "Network Traffic Separation in vSAN Storage Clusters for VMware Cloud Foundation 9.0"
    checked: 2026-12-18
    expect: ["vSAN storage clusters in vcf 9.0", "the network traffic separation feature is only available"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
origin: ai-draft
---

## Scenario

An operations team adds a fourth ESX host to a production cluster during a Thursday change window. Once the host joins the cluster, guest VMs can migrate to it manually only when forced over management links, and vSAN/vMotion health checks immediately raise connectivity alarms. Standard VM network traffic reaches the corporate LAN without errors.

This outage pattern usually points to a mismatch between physical switch port VLAN tagging, virtual distributed switch uplink assignment, or VMkernel adapter configuration. Understanding how vSphere separates management, vMotion, storage, and tenant VM traffic builds the core foundation needed before layering modern Virtual Private Cloud (VPC) concepts on top of the physical fabric.

## What you need to know

### Standard switches versus distributed switches

Every ESX host connects virtual NICs (vNICs) and VMkernel interfaces to physical network adapters (pNICs) through virtual switches. A vSphere Standard Switch (vSS) lives locally on one host and must be configured independently on every server in a cluster. That works for a standalone server, but configuration drift quickly breaks migrations and VLAN consistency at scale.

A vSphere Distributed Switch (vDS) separates the control plane (managed centrally in vCenter) from the data plane (running on each attached host). Administrators define port groups, VLAN tags, MTU sizes, and uplink teaming policies once in vCenter, and every participating host inherits the exact same definition automatically. Consistent port group names and MTU settings are essential for vMotion, storage traffic, and modern software-defined networking.

| Feature | vSphere Standard Switch (vSS) | vSphere Distributed Switch (vDS) | Virtual Private Cloud (VPC) networking |
|---|---|---|---|
| Control scope | Individual ESX host | Cluster or multi-cluster via vCenter | Project or tenant boundary with self-service APIs |
| Configuration consistency | Manual per host; prone to drift | Centralized port groups and templates | Isolated, policy-driven virtual networks |
| Traffic separation | VLANs and per-host VMkernel ports | VLANs, Network I/O Control, NIOC shares | Dedicated logical router, subnets, and shared gateways |
| Advanced features | Basic teaming and port security | LACP, NIOC, NetFlow, health check, jumbo frames | Transit gateways and simplified physical fabric integration |
| Primary use case | Standalone host or initial bootstrap | Production multi-host vSphere clusters | Multi-team self-service private cloud consumption |

### VMkernel adapters and traffic isolation

VMware separates infrastructure control traffic from guest VM workloads using dedicated VMkernel adapters (`vmk0`, `vmk1`, and so on). Each VMkernel adapter carries its own IP address, VLAN, MTU, and enabled service flags:

- **Management:** vCenter communication, SSH/console access, and HA heartbeats.
- **vMotion:** Live VM memory migration traffic, ideally isolated on dedicated VLANs and high-bandwidth uplinks.
- **vSAN / IP storage:** Replication, object rebuild, and NFS/iSCSI block traffic. Consistent jumbo frame MTU (typically 9000 bytes end-to-end across vDS, VMkernel, and physical switches) reduces packet overhead and CPU load.
- **Provisioning / Replication:** Cold migrations, clones, snapshots, and disaster recovery traffic.

Mixing heavy vMotion or storage rebuild traffic with management traffic on a single unthrottled uplink risks disconnecting the host from vCenter during peak bursts. Network I/O Control (NIOC) on a vDS uses shares and reservations to guarantee critical infrastructure queues remain responsive even under congestion.

### NIC teaming, failover, and MTU verification

Uplink redundancy prevents a single failed physical cable or top-of-rack switch from isolating a host. On a vDS port group, administrators configure active, standby, and unused uplinks along with a load-balancing policy such as Route Based on Originating Virtual Port, Route Based on IP Hash, or Route Based on Physical NIC Load (LBT).

Physical switch configuration must match the virtual switch policy. IP Hash and LACP require matching aggregation channels on the upstream switch ports, whereas Route Based on Originating Virtual Port and LBT work with standard independent trunk ports. Whenever jumbo frames are enabled, every hop in the path (VMkernel adapter, vDS switch, physical NIC, and upstream switch ports) must support the larger MTU; a single 1500-byte switch port silently drops large packets and breaks storage or vMotion traffic.

### Virtual Private Cloud (VPC) concepts in 9.0

Modern VMware private cloud networking moves beyond manually allocating VLANs per application ticket. Version 9.0 introduces a VPC-ready operating model with isolated, policy-driven virtual networks. A VPC delivers a simplified, self-service networking model inside a project or tenant boundary.

Key components include a dedicated logical router for the VPC (handling internal subnet routing and isolation), a shared gateway that facilitates interoperability between multiple VPCs, and transit gateways that simplify integration with the physical fabric. For platform administrators, this shifts day-to-day work from creating individual VLAN port groups on tickets to defining upstream connectivity, external IP pools, and guardrails once while teams consume isolated subnets safely.

## How it works in practice

To diagnose and resolve the newly added host's vMotion and storage failure, the network administrator works bottom-up through each layer:

1. Confirm the physical switch ports connected to the new host's uplinks carry the exact trunk VLANs required for management, vMotion, and storage traffic.
2. Verify the new host is attached to the production vDS with the correct physical NICs mapped to the expected uplink slots (for example, `vmnic0` and `vmnic1` on redundant switches).
3. Inspect each VMkernel adapter's IP address, subnet mask, VLAN ID, MTU setting, and enabled service checkboxes.
4. Run `vmkping` from the new host with the DF (don't fragment) bit and target MTU size (such as `vmkping -I vmk1 -d -s 8972 <target-ip>`) to prove end-to-end jumbo frame connectivity.
5. Check the active/standby uplink order on the vMotion and storage port groups to confirm teaming matches the upstream switch design.
6. Verify that Network I/O Control shares protect management and storage queues during congestion.
7. Document the verified host baseline in the change ticket and confirm vCenter health checks clear before releasing the host to DRS scheduling.

## Common pitfalls

- Assigning a different VLAN or MTU on one host's VMkernel port, causing intermittent vMotion or storage failures only when VMs land on that host.
- Enabling jumbo frames on the vDS and VMkernel adapter without raising MTU on the physical top-of-rack switch ports.
- Configuring Route Based on IP Hash on a vDS port group while leaving upstream physical switch ports configured as independent access/trunk ports without aggregation.
- Sharing one unthrottled uplink for management, vMotion, and storage without Network I/O Control shares, letting rebuild traffic starve host heartbeats.
- Using standard switches (vSS) across large multi-host clusters where manual edits create silent configuration drift.
- Confusing traditional VLAN-backed port groups with VPC networking constructs like dedicated logical routers, shared gateways, and transit gateways.

## Exam focus

- Distinguish vSS, vDS, and VPC networking capabilities and control scopes.
- Know the purpose of dedicated VMkernel adapters (management, vMotion, storage, provisioning) and how to verify end-to-end MTU with `vmkping`.
- Match NIC teaming policies (originating virtual port, LBT, IP hash/LACP) to the required upstream physical switch configuration.
- Recognize core 9.0 VPC terms: isolated policy-driven virtual networks, dedicated logical router, shared gateway, and transit gateway.
- Explain how Network I/O Control prevents bandwidth starvation across competing infrastructure traffic types.

## Summary

Virtual networking connects VMs and ESX services to physical switches through structured layers of isolation and redundancy. Using vSphere Distributed Switches ensures consistent port groups, VLANs, teaming policies, and MTU sizes across every host, while dedicated VMkernel adapters and Network I/O Control keep management, vMotion, and storage traffic predictable. Building on that physical and virtual foundation, VPC networking adds self-service isolated subnets, dedicated logical routers, shared gateways, and transit gateways to simplify integration with the upstream fabric.
