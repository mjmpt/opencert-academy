---
id: vcfarch-l-3.4
exam: vmware-vcf-architect
exam_version: "2V0-13.25 Exam Guide, November 2026"
lang: en
objective_ids: [vmware-vcf-arch-3.4]
title: "Create VMware Cloud Foundation (VCF) physical designs"
summary: "Convert a validated VCF logical design into concrete hardware, storage, network, cabling, and addressing specifications ready for procurement and deployment."
scenario: "Hardware quotes are due to the procurement team in two weeks, and the data center engineering team needs exact specifications for compute hosts, NVMe storage devices, vSAN network traffic separation, VLANs, and rack layouts."
sources:
  - url: https://blogs.vmware.com/cloud-foundation/2026/10/16/why-vsan-esa-only-supports-nvme-solid-state-storage-devices/
    title: "Why vSAN ESA Only Supports NVMe Solid State Storage Devices"
    checked: 2026-12-18
    expect: ["support of vsan osa on all-flash configurations continues"]
  - url: https://blogs.vmware.com/cloud-foundation/2025/06/19/network-traffic-separation-in-vsan-storage-clusters-for-vcf-9-0/
    title: "Network Traffic Separation in vSAN Storage Clusters for VCF 9.0"
    checked: 2026-12-18
    expect: ["the network traffic separation feature is only available", "it is not available when a vsan hci deployment option has been selected"]
  - url: https://blogs.vmware.com/cloud-foundation/2025/06/17/modernize-networking-in-vcf-9-0/
    title: "VMware Cloud Foundation 9.0 Networking Re-imagines the Cloud Operating Model for Private Clouds"
    checked: 2026-12-18
    expect: ["full compatibility with existing vsphere vds vlan-based networking architectures", "isolated, policy-driven virtual networks"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
origin: ai-draft
---

:::brief Scenario
The architecture review board approved your VCF logical design last month. Now the project moves into procurement and build readiness. A change request arrives from data center engineering with a firm deadline: produce the VCF physical design specification before the vendor quote expires in ten business days.

The network team wants exact VLAN IDs, BGP autonomous system numbers, MTU settings, and uplink port mappings for top-of-rack switches. The server team needs CPU socket counts, RAM capacity per host, NIC speeds, and boot device specifications. The storage team asks whether the new cluster should standardize on NVMe drives for vSAN Express Storage Architecture (ESA) or reuse existing all-flash SATA/SAS servers running vSAN Original Storage Architecture (OSA). Meanwhile, facility engineers need power draw, cooling load, and rack placement diagrams so each fault domain truly sits on independent power and switching infrastructure.
:::

## What you need to know

### Purpose of a VCF physical design

The physical design converts every abstract component in the logical design into concrete, buildable specifications. Where the logical design defines functional boundaries and design decisions, the physical design provides exact bills of materials, hardware compatibility checks, IP addressing tables, VLAN registries, DNS records, rack elevation drawings, and port-to-port cabling maps.

Every physical decision must still trace back to a logical decision and a business requirement. If the logical design requires rack-level fault domains for production databases, the physical design must prove that hosts in separate fault domains connect to separate top-of-rack switches and independent power distribution units (PDUs). Without that mapping, a logical diagram creates a false sense of resilience.

### Compute and hardware compatibility specifications

Physical compute sizing starts from baseline workload demand plus growth projections, high availability overhead, and maintenance headroom. Specify:

- **CPU**: Socket count, core count, clock speed, and instruction set consistency across cluster hosts so vMotion works smoothly without EVC complications.
- **Memory**: Total DIMM capacity per host, balanced channel population to avoid memory bandwidth degradation, and ECC support.
- **Boot devices**: Redundant, supported enterprise boot media (such as mirrored NVMe or enterprise SSD boot devices) sized for hypervisor installation and core dumps.
- **Network adapters**: Dual-port or quad-port NICs split across separate PCIe slots to protect against a single adapter card or riser failure.
- **Hardware compatibility**: Confirm every server model, BIOS version, firmware release, NIC driver, and storage controller appears on the Broadcom Compatibility Guide for the target VCF version.

### Physical storage design: vSAN ESA and vSAN OSA

Storage architecture is one of the most consequential physical design decisions in VCF. vSAN ESA is engineered exclusively for NVMe solid-state storage devices because its single-tier log-structured architecture removes the dedicated cache tier bottleneck and requires high concurrency and low latency directly from every drive. If your hardware bill of materials includes SATA or SAS SSDs, you cannot deploy vSAN ESA on those drives.

However, support of vSAN OSA on all-flash configurations continues. When brownfield customers need to extend the life of certified SATA or SAS all-flash servers, vSAN OSA remains a valid physical design choice, using a dedicated cache device per disk group and separate capacity devices. For greenfield deployments, standardizing on NVMe-based hosts positions the cluster for vSAN ESA efficiency, simpler single-tier drive management, and modern storage features.

| Physical storage attribute | vSAN ESA | vSAN OSA (All-Flash) |
| :--- | :--- | :--- |
| Supported media types | NVMe solid-state storage devices only | All-flash SATA, SAS, or NVMe SSDs |
| Tiering structure | Single-tier storage pool (no separate cache device) | Two-tier disk groups (cache device plus capacity devices) |
| Typical network baseline | High-throughput redundant NICs (25 GbE, 100 GbE, or higher) | Redundant 10 GbE minimum, 25 GbE or higher recommended |
| Best physical fit | Greenfield clusters targeting NVMe density and lower rebuild overhead | Brownfield refresh or existing certified SATA/SAS all-flash hardware |
| Drive failure blast radius | Individual drive failure without disk group outage | Cache drive failure impacts the entire disk group |

### Physical networking, uplinks, and traffic separation

Physical networking specifications must turn logical traffic zones into concrete switch ports, VLAN IDs, MTU values, and teaming policies. When integrating with existing data center networks, VCF 9.0 retains full compatibility with existing vSphere VDS VLAN-based networking architectures. You can bind physical uplinks (vmnics) directly to distributed switches configured with standard VLAN trunking, LACP or Route Based on Physical NIC Load, and documented MTU settings (typically 9000 bytes end-to-end for overlay and storage paths, or 1500 bytes where legacy switches require it).

At the same time, when the logical design calls for isolated, policy-driven virtual networks, the physical design must size the edge cluster hosts, specify physical NIC bandwidth for Geneve overlay encapsulation, allocate TEP (Tunnel Endpoint) IP pools, and confirm BGP peering parameters with upstream top-of-rack or spine routers.

For disaggregated vSAN storage clusters in VCF 9.0, pay close attention to network traffic separation. In VCF 9.0, the network traffic separation feature is only available for dedicated vSAN storage clusters serving remote compute clusters. It is not available when a vSAN HCI deployment option has been selected. When designing physical NIC layouts for a dedicated vSAN storage cluster, you can plan separate physical paths and subnets to isolate client-facing storage traffic (serving compute clusters) from internal vSAN backend replication and resync traffic. For standard HCI clusters, both traffic flows share the configured vSAN VMkernel network and must be sized together for peak rebuild throughput.

### Physical rack, power, cooling, and addressing

A complete physical design includes facility and addressing tables that engineers can execute without guesswork:

- **Rack elevation diagrams**: Exact U-positions for each host, top-of-rack switch, out-of-band management switch, and PDU feed (A/B side redundancy).
- **Power and cooling budgets**: Peak wattage per chassis, BTU/hr thermal output, and rack weight limits confirmed with data center facilities.
- **IP addressing and VLAN tables**: Exact CIDRs, gateways, subnet masks, VLAN IDs, and DHCP vs static assignments for management, vMotion, vSAN, host overlay TEP, edge overlay TEP, and workload subnets.
- **DNS and NTP records**: Forward and reverse DNS entries for every host, manager appliance, and virtual IP, plus redundant stratum-1 or stratum-2 NTP sources.
- **Cabling matrix**: Source device, source port, destination switch, destination port, optic transceiver type, fiber mode (SMF/MMF), and cable label format.

## How it works in practice

When building a VCF physical design package with engineering teams, execute these steps in order:

1. **Confirm hardware compatibility**: Validate every proposed server, NIC, transceiver, boot device, and NVMe or SSD drive model against the target VCF release compatibility matrix before finalizing the bill of materials.
2. **Validate storage media alignment**: Match the logical storage policy to physical media. Confirm NVMe-only hardware for vSAN ESA clusters, or verify cache-to-capacity ratios for vSAN OSA all-flash clusters.
3. **Check vSAN deployment topology for traffic separation**: Confirm whether a cluster is dedicated storage (disaggregated) or HCI. Apply vSAN network traffic separation only where dedicated storage clusters are deployed; size shared vSAN uplinks appropriately for HCI clusters.
4. **Finalize physical NIC and switch port assignments**: Split each VMkernel and uplink across separate PCIe cards and separate top-of-rack switches. Document exact VLAN trunks, MTU values, and teaming policies for both VDS VLAN-based networks and overlay virtual networks.
5. **Build addressing and cabling workbooks**: Populate spreadsheet tabs for IP subnets, VLAN IDs, BGP ASNs, DNS A/PTR records, NTP servers, and patch-panel cabling labels.
6. **Verify physical fault domain independence**: Cross-check rack elevations with electrical A/B feeds and upstream switch uplinks so no single power strip or rack switch failure takes out more than one fault domain.
7. **Run a pre-build readiness review**: Walk through the package with network, storage, server, and facilities engineers. Resolve missing cable lengths, optic mismatches, or firewall rules before the first rack is powered on.

:::predict During a VCF 9.0 build review, the proposed storage cluster is dedicated to remote compute and uses NVMe devices, while the HCI option was rejected; a network engineer asks to separate client storage traffic from backend vSAN traffic; which physical design path fits, and what should be verified before ordering?
Plan for network traffic separation on the dedicated vSAN storage cluster, because the evidence identifies a disaggregated topology and explicitly rejects HCI. Before ordering, validate the proposed server, NVMe devices, NICs, firmware, and transceivers against the compatibility guidance for the target release, then confirm the physical paths and subnets can implement the intended separation. A general HCI design would not meet the stated topology condition for this feature, even if it had similar hardware. The topology decision and device compatibility are separate checks, so one does not substitute for the other.
:::

:::warning Common pitfalls
- **Ordering SATA/SAS drives for a planned vSAN ESA cluster**: vSAN ESA requires NVMe solid-state storage devices. Discovering incompatible media on the loading dock delays the deployment by weeks.
- **Assuming vSAN network traffic separation works on HCI clusters**: Attempting to configure VCF 9.0 network traffic separation on a standard vSAN HCI cluster fails because the feature is restricted to dedicated vSAN storage clusters.
- **Mismatched MTU settings across the physical path**: Setting MTU 9000 on host vDS and VMkernel interfaces while leaving one upstream trunk port at 1500 causes silent packet fragmentation and severe vSAN or overlay performance degradation.
- **Putting all uplinks on a single multi-port NIC**: Dual-port redundancy protects against a cable or switch failure, but if both ports live on one PCIe card, a single hardware card failure disconnects the entire host.
- **Missing physical fault domain separation**: Defining three logical fault domains while cabling hosts in all three domains to the same top-of-rack switch or single UPS branch defeats rack-level availability.
- **Incomplete DNS and NTP planning**: Deploying VCF without pre-verified forward/reverse DNS records and accurate NTP synchronization causes certificate validation failures and delayed bring-up during the change window.
:::

:::exam-lens Exam focus
For objective `vmware-vcf-arch-3.4`, focus on mapping logical requirements to exact physical infrastructure constraints and avoiding incompatible configurations. Expect questions covering:

- Hardware compatibility checks and media requirements, especially why vSAN ESA only supports NVMe solid-state storage devices while vSAN OSA all-flash support continues.
- Physical NIC placement, uplink redundancy across independent PCIe slots and switches, MTU consistency, and BGP/VLAN planning.
- Identifying when VCF 9.0 vSAN network traffic separation applies (dedicated storage clusters, not HCI deployment options).
- Physical realization of logical fault domains across racks, power feeds, and top-of-rack switches.
- Supporting both VDS VLAN-based networking architectures and isolated policy-driven virtual networks at the physical switch and host layer.
:::

## Summary

A VCF physical design turns an approved logical architecture into an exact, executable blueprint for procurement and data center engineering. It locks down compatible compute hardware, aligns storage media with vSAN ESA (NVMe-only) or vSAN OSA (all-flash) capabilities, enforces MTU and uplink redundancy across physical switches, and correctly applies vSAN network traffic separation only on disaggregated storage clusters. Combined with rigorous rack, power, IP, DNS, and cabling tables, a thorough physical design prevents costly hardware surprises and keeps bring-up predictable.
