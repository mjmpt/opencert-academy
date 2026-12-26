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

:::brief Scenario
An operations team adds a fourth ESX host to a production cluster during a Thursday change window. Once the host joins the cluster, guest VMs can migrate to it manually only when forced over management links, and vSAN/vMotion health checks immediately raise connectivity alarms. Standard VM network traffic reaches the corporate LAN without errors.

This outage pattern usually points to a mismatch between physical switch port VLAN tagging, virtual distributed switch uplink assignment, or VMkernel adapter configuration. Understanding how vSphere separates management, vMotion, storage, and tenant VM traffic builds the core foundation needed before layering modern Virtual Private Cloud (VPC) concepts on top of the physical fabric.
:::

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

:::warning Common pitfalls
- Assigning a different VLAN or MTU on one host's VMkernel port, causing intermittent vMotion or storage failures only when VMs land on that host.
- Enabling jumbo frames on the vDS and VMkernel adapter without raising MTU on the physical top-of-rack switch ports.
- Configuring Route Based on IP Hash on a vDS port group while leaving upstream physical switch ports configured as independent access/trunk ports without aggregation.
- Sharing one unthrottled uplink for management, vMotion, and storage without Network I/O Control shares, letting rebuild traffic starve host heartbeats.
- Using standard switches (vSS) across large multi-host clusters where manual edits create silent configuration drift.
- Confusing traditional VLAN-backed port groups with VPC networking constructs like dedicated logical routers, shared gateways, and transit gateways.
:::

:::exam-lens Exam focus
- Distinguish vSS, vDS, and VPC networking capabilities and control scopes.
- Know the purpose of dedicated VMkernel adapters (management, vMotion, storage, provisioning) and how to verify end-to-end MTU with `vmkping`.
- Match NIC teaming policies (originating virtual port, LBT, IP hash/LACP) to the required upstream physical switch configuration.
- Recognize core 9.0 VPC terms: isolated policy-driven virtual networks, dedicated logical router, shared gateway, and transit gateway.
- Explain how Network I/O Control prevents bandwidth starvation across competing infrastructure traffic types.
:::

## Summary

Virtual networking connects VMs and ESX services to physical switches through structured layers of isolation and redundancy. Using vSphere Distributed Switches ensures consistent port groups, VLANs, teaming policies, and MTU sizes across every host, while dedicated VMkernel adapters and Network I/O Control keep management, vMotion, and storage traffic predictable. Building on that physical and virtual foundation, VPC networking adds self-service isolated subnets, dedicated logical routers, shared gateways, and transit gateways to simplify integration with the upstream fabric.

## Read the evidence in layers

Suppose the new host can reach the management network and guest VMs are reachable, but vMotion and vSAN checks fail only when traffic originates from that host. The pattern narrows the search, but it does not identify a cause by itself. A wrong VLAN on the VMkernel port is plausible. So are an incorrect vDS uplink mapping, a physical trunk that omits the service VLAN, or an MTU mismatch. “The guest network works” only proves that its own port group and path work. It does not prove that the vMotion or storage VMkernel adapters use the same VLAN, uplink, or packet size.

Use a comparison against a healthy peer host. Record the vDS, port group, VMkernel service flag, VLAN, address and subnet, MTU, and active/standby uplinks on both hosts. Compare the physical switch ports and their trunk configuration as well. This is stronger evidence than comparing only screenshots in vCenter, because a centrally defined port group can still be paired with a host-specific physical connection that is wired or configured differently. If the distributed definitions match but the new host's physical port lacks the storage VLAN, the trunk is the leading explanation. If both sides carry the VLAN but only larger packets fail, investigate the end-to-end MTU path next.

Keep the test scoped to the affected service. A successful management ping does not validate vMotion VMkernel reachability. A small packet can pass where a larger packet with the do-not-fragment condition fails. Conversely, an MTU test failure does not prove that the MTU is the only issue if the source VMkernel adapter, route, or destination is wrong. First verify the selected source interface and target address. Then test the expected packet size across the path, including VMkernel interface, vDS, physical NIC, and upstream switch. Use the actual configured MTU and supported test values for the environment. The example command in this lesson illustrates the method; it is not evidence that every environment uses the same interface name or packet size.

Teaming creates another common false lead. If the port group uses Route Based on Originating Virtual Port or LBT, independent physical trunk ports can be appropriate. If the configuration uses IP Hash or LACP, the upstream aggregation must match. A mismatch can create intermittent or asymmetric behavior that looks like a service configuration defect. Do not change the teaming policy during initial diagnosis simply because a path is down. Confirm the effective vDS policy and corresponding physical switch configuration first, then make one controlled correction and retest the same source, destination, and service.

When evidence points to congestion rather than loss of reachability, inspect NIOC and link utilization. A storage rebuild can compete with management or migration traffic on shared uplinks. NIOC shares and reservations can protect critical queues, but they do not repair a missing VLAN, bad route, or physical link. The distinction matters: a bandwidth symptom should be supported by utilization or queue evidence during the event. If the problem is a deterministic failure from the new host while the link is idle, increasing shares is unlikely to address the cause.

VPC concepts belong above this host-level troubleshooting sequence. A VPC provides an isolated, policy-driven network model with a dedicated logical router; shared gateways support interoperability among VPCs, and transit gateways simplify integration with the physical fabric. These constructs do not replace checking a VMkernel adapter's VLAN or MTU. When a tenant reports that an application subnet cannot reach an external service, identify whether the fault is inside the VPC, at its shared or transit gateway, or in the upstream fabric. When a host's vMotion interface cannot reach its peer, begin with the host's VMkernel and physical path. Naming the layer prevents an administrator from changing tenant routing to compensate for a host transport fault.

:::predict In the host-add ticket, the new host's management and guest networks pass, its vMotion VMkernel port is on VLAN 220 with MTU 9000, and the peer passes a 8972-byte do-not-fragment test; the new host fails that test to the same peer while small pings pass. What should the administrator compare first, and what evidence would distinguish a VLAN fault from an MTU path fault?
Compare the new host's VMkernel and vDS settings with the peer, then verify the physical trunk and MTU at each hop. A missing VLAN 220 on the new host's switch path supports a VLAN fault. If VLAN 220 is present end to end and small packets pass but the appropriately sized do-not-fragment test fails, the evidence points to an MTU inconsistency or path limit. Keep the source interface and target fixed during retesting so the comparison isolates the path rather than changing variables.
:::

```oca-lab
{
  "id": "vvfadm-2-4-host-network-triage",
  "type": "branch",
  "title": "Triage the host expansion ticket",
  "prompt": "Use the recorded host and switch evidence to choose a safe diagnostic sequence.",
  "start": "path-evidence",
  "nodes": {
    "path-evidence": {
      "prompt": "The new host passes small management pings. Its vMotion VMkernel uses VLAN 220 and MTU 9000. The peer host passes a 8972-byte do-not-fragment test, but the new host fails to that same peer. What should you verify before changing the port group?",
      "choices": [
        {
          "label": "Compare the new host's VMkernel source, VLAN 220 carriage, vDS uplink mapping, and end-to-end MTU with the healthy peer, then retest the same destination.",
          "verdict": "best",
          "next": "physical-match",
          "outcome": "The comparison preserves the useful evidence",
          "explain": "The successful small ping does not validate the jumbo path, and the peer provides a control. Checking interface, VLAN, uplink, and MTU in order can separate a missing service VLAN from a path-size limit before any configuration is altered."
        },
        {
          "label": "Raise the new host's VMkernel MTU above 9000 and restart its management agents because guest traffic already works.",
          "verdict": "avoid",
          "outcome": "The proposed change adds an unsupported variable",
          "explain": "Guest reachability says nothing about the vMotion VMkernel path. Raising one endpoint beyond the configured design cannot fix a missing VLAN and may create a new mismatch. First compare the documented path with the working peer."
        }
      ]
    },
    "physical-match": {
      "prompt": "The comparison shows the VMkernel and vDS settings match the peer, but the new host's physical trunk omits VLAN 220. The port group uses originating virtual port teaming, and the switch ports are independent trunks. What is the next change-window action?",
      "choices": [
        {
          "label": "Convert the vDS port group to IP Hash and build an aggregation channel on one switch without changing the missing VLAN.",
          "verdict": "avoid",
          "outcome": "A teaming redesign leaves the proven omission in place",
          "explain": "The physical trunk still excludes VLAN 220, so vMotion traffic remains unable to use that path. IP Hash also requires matching upstream aggregation configuration. Correct the documented VLAN gap first and retain the current teaming design."
        },
        {
          "label": "Add VLAN 220 to the approved trunk configuration for the new host, verify the change on both redundant paths, and repeat the same vMotion reachability and MTU checks.",
          "verdict": "best",
          "outcome": "The repair addresses the demonstrated path gap",
          "explain": "The omitted VLAN is direct evidence for the service failure. Independent trunks are consistent with originating virtual port teaming, so the scoped correction is to permit the required VLAN and validate both paths before returning the host to scheduling."
        }
      ]
    }
  }
}
```
