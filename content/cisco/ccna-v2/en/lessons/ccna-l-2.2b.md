---
id: ccna-l-2.2b
exam: ccna-v2
exam_version: "v2.0, first test date 2027-02-03"
objective_ids: [ccna2-2.2]
lang: en
title: "Edge ports for access points, virtualized hosts, appliances and IoT devices"
summary: "Port configuration for controller-based and standalone access points, hypervisor hosts, network appliances and IoT devices, with the safety settings each one needs."
origin: ai-draft
sources:
  - url: https://learningcontent.cisco.com/documents/marketing/exam-topics/200-301_CCNA_v2.0_Exam_Topics_PDF.pdf
    title: "200-301 CCNA v2.0 exam topics (Cisco, PDF)"
    checked: 2026-11-23
  - url: https://standards.ieee.org/ieee/802.1Q/10323/
    title: "IEEE 802.1Q, Bridges and Bridged Networks"
    checked: 2026-11-23
    expect: ["Bridges and Bridged Networks"]
  - url: https://standards.ieee.org/ieee/802.1AX/6768/
    title: "IEEE 802.1AX, Link Aggregation"
    checked: 2026-11-23
    expect: ["Link Aggregation"]
  - url: https://standards.ieee.org/ieee/802.1AB/6047/
    title: "IEEE 802.1AB, Station and Media Access Control Connectivity Discovery"
    checked: 2026-11-23
    expect: ["Station and Media Access Control Connectivity Discovery"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A hospital floor gets three new device types in one week: wireless access points managed by a controller, a hypervisor host for local systems, and a batch of IoT sensors for infusion pumps and badges. Each needs a different port. The security team insists that no sensor port may be able to reach the clinical servers directly and that no port may be left in the default VLAN.

## What you need to know

### One port type per device role

| Device | Port mode | VLANs | Typical extras |
|---|---|---|---|
| Desktop, printer | Access | One data VLAN | PortFast, BPDU guard, port security |
| IP phone with PC | Access with voice VLAN | Data and voice | PortFast, PoE, QoS trust |
| IoT sensor | Access | A separate IoT VLAN | PortFast, port security with a small limit, storm control |
| **Lightweight AP, local mode** | Access | One management VLAN | PortFast, PoE. User traffic is tunneled to the controller |
| **Lightweight AP, FlexConnect or autonomous AP** | Trunk | Management plus the SSID VLANs | PortFast trunk, PoE, native VLAN set |
| **Hypervisor host** | Trunk (often a port channel) | All VM VLANs | PortFast trunk, LACP or load balancing by the hypervisor |
| **Network appliance** (firewall, load balancer, controller) | Trunk or routed, often LACP | As designed | Matching LACP, jumbo frames if needed |

### Access points

A **controller-based** AP builds a CAPWAP tunnel to its wireless LAN controller. In **local mode** all client traffic goes through the tunnel to the controller, so the AP only needs one VLAN for itself: an access port. The controller places clients in VLANs. In **FlexConnect** mode (or a standalone AP with several SSIDs), client traffic is switched locally at the AP and tagged, so the port must be a trunk with the SSID VLANs allowed and a native VLAN that matches the AP management VLAN.

The AP needs DHCP and a way to find the controller: DHCP option 43, a DNS name, or a statically configured address.

### Virtualized hosts

A hypervisor host connects one or more uplinks carrying all VM VLANs (see the hypervisor lesson). Settings to remember:

- Trunk with an allowed VLAN list that matches every host in the cluster.
- `spanning-tree portfast trunk` so the port forwards immediately and VM tools do not time out.
- A port channel only if the host is configured for LACP. Otherwise use separate ports and let the hypervisor balance by virtual port.
- No port security with a low MAC limit, because the port learns every VM.

### Network appliances

Firewalls, load balancers and wireless controllers often use trunks or routed ports and often use LACP for capacity. Configure both sides identically: LACP mode, VLAN list and native VLAN. Some appliances want the switch ports as access ports in a single VLAN (for a management port). Read the appliance design guide for the mode.

### IoT and printers

IoT devices are often old, cannot be patched and cannot run security software. Keep them in their own VLAN with firewall rules that allow only the traffic they need. Add port-level limits with port security (small maximum, a violation mode of restrict or shutdown) and storm control to stop a faulty device from flooding the VLAN.

## How it works in practice

Three ports on the hospital floor switch.

```
SW-H2(config)# interface GigabitEthernet1/0/10
SW-H2(config-if)# description AP-LOCAL-H2-01
SW-H2(config-if)# switchport mode access
SW-H2(config-if)# switchport access vlan 50
SW-H2(config-if)# spanning-tree portfast
SW-H2(config-if)# power inline auto

SW-H2(config)# interface GigabitEthernet1/0/11
SW-H2(config-if)# description AP-FLEX-H2-02
SW-H2(config-if)# switchport mode trunk
SW-H2(config-if)# switchport trunk native vlan 50
SW-H2(config-if)# switchport trunk allowed vlan 50,60,70
SW-H2(config-if)# spanning-tree portfast trunk
SW-H2(config-if)# power inline auto

SW-H2(config)# interface GigabitEthernet1/0/12
SW-H2(config-if)# description IOT-PUMP-ROOM-14
SW-H2(config-if)# switchport mode access
SW-H2(config-if)# switchport access vlan 80
SW-H2(config-if)# spanning-tree portfast
SW-H2(config-if)# spanning-tree bpduguard enable
SW-H2(config-if)# switchport port-security
SW-H2(config-if)# switchport port-security maximum 1
SW-H2(config-if)# switchport port-security violation restrict
SW-H2(config-if)# storm-control broadcast level 5.00
```

The hypervisor host gets a two-port bundle, using the pattern from the EtherChannel lesson:

```
SW-H2(config)# interface range GigabitEthernet1/0/20, GigabitEthernet1/0/21
SW-H2(config-if-range)# switchport mode trunk
SW-H2(config-if-range)# switchport trunk allowed vlan 110,120,130
SW-H2(config-if-range)# spanning-tree portfast trunk
SW-H2(config-if-range)# channel-group 5 mode active
```

Verify the assignments and the learned addresses in one view each:

```
SW-H2# show interfaces status
Port      Name              Status       Vlan   Duplex Speed Type
Gi1/0/10  AP-LOCAL-H2-01    connected    50     a-full a-1000 10/100/1000BaseTX
Gi1/0/11  AP-FLEX-H2-02     connected    trunk  a-full a-1000 10/100/1000BaseTX
Gi1/0/12  IOT-PUMP-ROOM-14  connected    80     a-full a-100  10/100/1000BaseTX
Po5       HYP-HOST-3        connected    trunk  a-full a-2000

SW-H2# show port-security interface GigabitEthernet1/0/12
Port Security              : Enabled
Port Status                : Secure-up
Violation Mode             : Restrict
Maximum MAC Addresses      : 1
Total MAC Addresses        : 1
```

A real audit would also check that no access port remains in VLAN 1 and that unused ports are shut down and parked in an unused VLAN:

```
SW-H2# show interfaces status | include  1
```

### If the AP does not join the controller

1. The port gives power (`show power inline`) and the AP is on the right VLAN.
2. The AP gets an address from DHCP in that VLAN (`show ip dhcp snooping binding` or the DHCP server).
3. The AP can reach the controller: routing and any firewall between the management VLAN and the controller.
4. The AP has a controller address from DHCP option 43 or DNS.

Only after these checks does the AP image or licensing matter.

## Common pitfalls

- **Access port for a FlexConnect AP.** Only the management VLAN works, and SSIDs mapped to other VLANs fail.
- **Mismatched native VLAN on an AP trunk.** The AP management traffic lands in the wrong VLAN.
- **Port security with maximum 1 on a hypervisor port.** The port shuts down when the second VM appears.
- **IoT devices in the user VLAN.** One compromised sensor then reaches the user network.
- **Leaving unused ports active in VLAN 1.** Shut them and move them to an unused VLAN.
- **Not allowing the VM VLANs on every cluster port.** Migration moves a VM to a host that cannot reach its VLAN.

## Exam focus

- Choose access, trunk or port channel for each device type and name the VLANs it needs.
- Distinguish local mode and FlexConnect AP ports.
- Know which security features fit each port type and which break a virtualization host.
- Verify with `show interfaces status`, `show interfaces trunk`, `show port-security` and `show power inline`.

## Summary

- Match the port mode to the device: access for single-VLAN devices, trunk for devices that carry several.
- Local-mode APs use access ports. FlexConnect and autonomous APs use trunks.
- Hypervisor hosts need identical trunks on every cluster port and no tight MAC limits.
- IoT devices belong in their own VLAN with port-level limits.
- Always set the VLAN, shut unused ports and verify with show commands.
