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

:::brief Data-Center Provisioning Request: Switch Ports for a 4-Host Virtualization & Container Cluster
The server engineering team is racking four physical servers to run 60 virtual machines plus a containerized web tier. As the network engineer, you must configure the top-of-rack switch ports and answer three operational questions: should ports run in access or 802.1Q trunk mode, why will each port learn dozens of MAC addresses across multiple VLANs, and what breaks during live VM migration if trunk allowed lists diverge across hosts.
:::

## Hypervisors: Type 1 (bare-metal) vs Type 2 (hosted)

A **hypervisor** (virtual machine monitor) is the software layer that abstracts physical CPU, RAM, storage, and NICs so one physical server can host multiple isolated guest virtual machines:

| Hypervisor class | Where it runs | Common examples | Typical role |
|---|---|---|---|
| **Type 1 (bare-metal)** | Directly on server hardware (no general host OS underneath) | VMware ESXi, Microsoft Hyper-V, Linux KVM | Production data centers, private clouds, high-density clusters |
| **Type 2 (hosted)** | Installed as an application on top of an existing host OS (Windows/macOS/Linux) | Oracle VirtualBox, VMware Workstation/Fusion | Developer laptops, desktop testing, CCNA home labs |

## Virtual machines vs containers

A **virtual machine (VM)** virtualizes hardware so every guest boots its own complete operating system kernel, drivers, and virtual devices. A **container** implements OS-level virtualization (as defined in NIST SP 800-190), packaging only the application binaries and libraries while **sharing the host's operating system kernel**:

| Dimension | Virtual Machine (VM) | Container |
|---|---|---|
| Virtualization layer | Hardware level via hypervisor | Operating-system level via container runtime |
| Kernel | **Dedicated guest OS kernel** (Windows & Linux can coexist on one host) | **Shares the host OS kernel** (must match host kernel family) |
| Isolation boundary | Strong hardware/hypervisor boundary | Process/namespace/cgroup boundary (kernel flaw affects all containers on host) |
| Footprint & boot speed | Gigabytes; boots in tens of seconds to minutes | Megabytes; starts in milliseconds to seconds |
| Density per host | Tens of VMs | Hundreds of containers |
| Lifecycle model | Patched and maintained over time; supports snapshots & live migration | Immutable images replaced rather than patched in place |

Because containers share a single kernel, NIST SP 800-190 emphasizes image vulnerability scanning, least-privilege non-root execution, and strict network segmentation between container tiers.

### Virtual switch mechanics: vSwitch vs Distributed vSwitch vs Linux Bridge

From the physical switch's perspective, a hypervisor behaves like a downstream Layer 2 aggregation switch that **does not participate in campus Spanning Tree Protocol (STP)** unless specifically configured. Inside the host:
- **Standard vSwitch / Linux Bridge**: configured per physical server; if an engineer forgets to add `VLAN 130` to Host 3's vSwitch port group while Hosts 1, 2, and 4 have it, VMs lose traffic the moment automated cluster balancing (vMotion / Live Migration) moves them onto Host 3.
- **NIC Teaming / LACP (`802.3ad`) vs Active-Standby**: when a server connects two physical 10G uplinks to one Catalyst stack using **LACP (`channel-group <id> mode active`)**, both links forward load-balanced traffic simultaneously. When a server uses **Active-Standby NIC teaming** without LACP, leave the Catalyst ports as **independent 802.1Q trunks** rather than forcing an EtherChannel bundle, or one standby link will misbehave when failover occurs.

## How virtual workloads reach the physical network

Inside a virtualization host, each VM connects via a **virtual NIC (vNIC)** to a software Layer 2 **virtual switch (vSwitch)**, which forwards frames out one or more physical **uplink NICs** (often teamed or bonded into a **Port-Channel / LACP** bundle) to the top-of-rack physical switch.

Four physical-switch consequences every CCNA engineer must plan for:
1. **High MAC count per physical port**: one physical switch port sees the MAC addresses of **every active VM** behind that host's vSwitch. Applying standard access-layer **Port Security with `maximum 1`** immediately err-disables the host uplink.
2. **802.1Q trunking to hosts**: because VMs on the same physical server belong to different VLANs (`VM-WEB`, `VM-APP`, `VM-MGMT`), host-facing switch ports are normally configured as **802.1Q trunks** carrying all required VLANs while the vSwitch port groups tag/untag frames for each VM.
3. **Live migration & consistent trunk VLAN lists**: when a VM live-migrates from Host 1 to Host 2, its MAC and IP move without downtime, and the hypervisor emits a **gratuitous ARP / RARP** frame so physical switches instantly update their MAC address tables. If Host 2's switch port is missing that VM's VLAN from `switchport trunk allowed vlan`, traffic drops the instant migration finishes.
4. **Container networking & IP address planning**: container runtimes typically attach containers to internal host bridges (behind host NAT/port-publishing like TCP 443) or software overlay networks (e.g., VXLAN). Coordinate pod/container CIDR ranges with the campus IP plan so overlay ranges never overlap existing corporate RFC 1918 subnets.

## Preparing top-of-rack Catalyst ports for virtualization hosts

```text
SW-DC1(config)# vlan 110
SW-DC1(config-vlan)# name VM-WEB
SW-DC1(config-vlan)# vlan 120
SW-DC1(config-vlan)# name VM-APP
SW-DC1(config-vlan)# vlan 130
SW-DC1(config-vlan)# name VM-MGMT
SW-DC1(config-vlan)# exit
SW-DC1(config)# interface range GigabitEthernet1/0/1 - 2
SW-DC1(config-if-range)# switchport mode trunk
SW-DC1(config-if-range)# switchport trunk allowed vlan 110,120,130
SW-DC1(config-if-range)# spanning-tree portfast trunk
SW-DC1(config-if-range)# end
```

Note **`spanning-tree portfast trunk`**: it skips the 30-second STP listening/learning delay on trunk ports facing **end hosts/hypervisors only** (never enable PortFast on switch-to-switch trunks). Verify learned VM MACs per VLAN:

```text
SW-DC1# show mac address-table interface GigabitEthernet1/0/1
          Mac Address Table
Vlan    Mac Address       Type        Ports
110     0050.56a1.0001    DYNAMIC     Gi1/0/1
110     0050.56a1.0002    DYNAMIC     Gi1/0/1
120     0050.56a1.0010    DYNAMIC     Gi1/0/1
130     0050.56a1.0020    DYNAMIC     Gi1/0/1
```

Seeing multiple MAC addresses across VLANs 110, 120, and 130 on a single port (`Gi1/0/1`) confirms normal hypervisor vSwitch trunking.

### Change-window verification and exam-option differentiation

Before signing off on top-of-rack ports for a new server cluster or container node, verify three items across every host port:
1. Run `show interfaces trunk` on every switch facing the cluster and confirm identical **`switchport trunk allowed vlan`** and **native VLAN** settings on all four hosts so live VM migrations never drop packets mid-transfer.
2. Run `show spanning-tree interface Gi1/0/1 detail` to confirm **`portfast trunk`** is active only on host-facing uplinks, while switch-to-switch interlinks keep normal STP convergence and BPDU protection policies cleanly separated.
3. On CCNA scenario questions comparing **VMs vs containers**, eliminate answers claiming containers run independent OS kernels (that is a **VM**), or claiming Type 2 hypervisors (VirtualBox, VMware Workstation) boot directly on bare-metal server hardware without a host OS (that is **Type 1**: ESXi, Hyper-V, KVM).

An engineer enables `switchport port-security` (default `maximum 1`) on `Gi1/0/1` connected to an ESXi host running 15 VMs across VLANs 110 and 120.

:::predict Predict the operational failure before committing this config:
As soon as the second VM transmits a frame through the vSwitch, `Gi1/0/1` hits a Port Security violation and transitions to **`err-disabled`**, disconnecting **all 15 VMs** on that host at once. Never apply default 1-MAC port security to virtualization host uplinks.
:::

:::warning Common virtualization & container networking pitfalls
- **Mismatched `switchport trunk allowed vlan` lists across cluster hosts**: VMs work on Host 1, then silently lose all connectivity the second live migration moves them to Host 2.
- **Enabling BPDU Guard blindly on a host running an STP-speaking software bridge**: receiving a single BPDU err-disables the host uplink; confirm whether the vSwitch emits BPDUs first.
- **Treating containers as stateful, fixed-IP VMs**: containers are ephemeral and frequently recreated with new internal IPs behind host port mapping or service proxies.
- **Letting default Docker/Kubernetes bridge CIDRs (`172.17.0.0/16`, `10.244.0.0/16`) collide with campus RFC 1918 subnets**: breaks routing for users in overlapping corporate blocks.
- **Confusing Type 1 and Type 2 hypervisors**: ESXi, Hyper-V, and KVM are Type 1 (bare-metal); VirtualBox and VMware Workstation are Type 2 (hosted).
:::

:::exam-lens CCNA 200-301 v2.0 objective 1.2 virtualization checklist
- Contrast Type 1 (bare-metal) vs Type 2 (hosted) hypervisors and match common examples to each category.
- Compare virtual machines (own OS kernel, hardware isolation, GB footprint, slower boot) against containers (shared host kernel, process isolation, MB footprint, millisecond/second boot, NIST SP 800-190 security considerations).
- Explain vNIC -> vSwitch -> physical uplink connectivity, why physical host ports use identical 802.1Q trunk VLAN lists plus `spanning-tree portfast trunk`, and how live migration updates switch MAC tables.
:::
