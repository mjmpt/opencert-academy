---
id: acnt-l-4.5
exam: hpe3-u01
exam_version: "Exam Preparation Guide Revision 6 (date shown as 'January 0001' in the PDF footer, to confirm)"
objective_ids: [u01-4.5]
lang: en
title: "VLANs: segmentation with 802.1Q"
summary: "VLANs partition switches into broadcast domains. Access ports serve one untagged VLAN; trunks carry tagged many. 802.1Q tags preserve identity across links. Different VLANs communicate only through routing. Verify membership, trunks and gateways as one plan."
origin: ai-draft
sources:
  - url: https://standards.ieee.org/ieee/802.1Q/6047/
    title: "IEEE 802.1Q, Virtual Bridged Local Area Networks (IEEE)"
    checked: 2026-12-09
    expect: ["Virtual Bridged Local Area Networks"]
  - url: https://standards.ieee.org/ieee/802.3/6047/
    title: "IEEE 802.3, Ethernet (IEEE)"
    checked: 2026-12-09
    expect: ["Ethernet"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
A school shares one pair of switches between staff laptops, student devices, office printers and a guest WiFi network. Without VLANs, every broadcast reaches every device and guests could browse the staff file share. The design answer is logical segmentation on shared hardware. Building it well means choosing VLAN IDs, access and trunk assignments, and a gateway plan that keeps each group in its own broadcast domain.
:::

## What you need to know

### What a VLAN is and why it exists

A Virtual LAN partitions one physical switch, or a set of switches, into multiple broadcast domains. Ports assigned to different VLANs cannot exchange frames at layer 2 even on the same box. IEEE 802.1Q defines the tagging that carries VLAN identity across trunk links between switches and to routers or multilayer switches. The benefits are traffic control, security separation and flexible moves: a PC changes desk without recabling its VLAN. Typical designs separate staff, students, voice, printers, building systems and guests, each with its own subnet and gateway policy. The exam definition to hold onto is simple: a VLAN is a broadcast domain boundary implemented by the switch. Hosts in different VLANs need a router or multilayer switch to communicate. Hosts in the same VLAN across many switches, joined by trunks, share one broadcast domain. Membership can follow port, MAC address or protocol in advanced designs, but port based VLANs dominate exam scenarios and real access layers alike.

### Access ports and trunk ports

An access port carries traffic for exactly one VLAN, untagged, facing an endpoint such as a PC, printer or AP radio. A trunk port carries tagged traffic for many VLANs between switches, or between a switch and a router or multilayer switch. The 802.1Q tag inserts a VLAN identifier into the frame header, two bytes of tag protocol information plus the ID, so receiving switches place the frame in the correct VLAN. A native VLAN carries untagged frames on a trunk and exists mainly for link local protocols. Native VLAN mismatch between trunk ends is a classic fault because untagged traffic silently lands in the wrong domain. Allowed VLAN lists prune trunks to the VLANs actually needed. AP uplinks often act as trunks when several SSIDs map to several VLANs, with management untagged in a native VLAN. Exam stems cue port type by connection: endpoint cable means access, switch to switch carrying named VLANs means trunk.

### Voice, guest and management VLAN patterns

Real designs give special traffic named homes. Voice VLANs place IP phones in their own domain, often with the PC behind the phone untagged in the data VLAN, and with QoS markings preserved. Printer and IoT VLANs restrict chatty or less trusted devices. Guest VLANs provide internet access with client isolation and no path to internal file services. Management VLANs hold switch and AP administration addresses. Each VLAN needs matching IP subnet, DHCP scope and gateway plan, usually with inter VLAN routing on a multilayer switch or router and policy between zones. The exam may present a tidy requirement, such as guests reach the internet but never the staff share, and expect the VLAN plus routing policy structure rather than a single command. Naming the VLAN, the subnet and the permitted crossing answers such stems. Keep VLAN IDs, subnets and gateway addresses mapped in one table during design so the three numbering planes stay aligned.

### VLAN troubleshooting patterns

Four patterns cover most VLAN tickets. One: link up, no traffic, because the access port sits in the wrong VLAN; verify with show vlan membership. Two: traffic reaches the wrong subnet, because a trunk native VLAN or allowed list mismatch delivers frames oddly; verify both trunk ends. Three: works on one switch, fails after a move to another, because the destination switch lacks the VLAN or trunk path; verify VLAN existence everywhere along the path. Four: everything slow with constant broadcasts, because too many hosts share one big VLAN; count the broadcast domain size. The show command set is the evidence kit: VLAN tables with membership, trunk allowed lists, MAC tables per VLAN and spanning tree states. Exam stems embed one pattern each. Read for the boundary named in the symptom, whether port, trunk or gateway, and answer with the check that exposes that boundary. VLAN faults are table faults until proven otherwise.

## How it works in practice

The school design is written as a port plan first, then a trunk plan. Verification commands follow each block of configuration intent.

```text
VLAN plan
 VLAN 10 Staff    192.168.10.0/24  gateway .1  (multilayer switch)
 VLAN 20 Students 192.168.20.0/24  gateway .1
 VLAN 30 Printers 192.168.30.0/24  gateway .1
 VLAN 40 Guest    192.168.40.0/24  gateway .1, internet only

Access ports: classroom PCs in VLAN 20,
 office PCs in VLAN 10, printers in VLAN 30
Trunk switch to switch: allowed VLANs 10,20,30,40
AP uplink trunk: SSIDs map to VLAN 20 and VLAN 40

Verify:
 show vlan
 show mac-address-table vlan 20
 show interfaces trunk
Guest rule: route to internet, deny to VLANs 10,20,30
```

The plan separates broadcast domains while sharing two switches and one trunk path. Guests associate through the same APs as students yet land in VLAN 40 with internet only routing. The verification list mirrors the design planes: membership, learned stations, trunk state. When a ticket arrives, the technician checks the plane named by the symptom instead of reconfiguring at random. Documentation closes the loop on VLAN work. Record VLAN ID, name, subnet, gateway and member port ranges in one table owned by the design, and update it during moves. Most later VLAN tickets trace back to a table that stopped matching the switches.

### Comparison

| Design element | Purpose | Exam cue |
| --- | --- | --- |
| Access port | One untagged VLAN to an endpoint | PC or printer cable |
| Trunk port | Many tagged VLANs on one link | Switch to switch link |
| 802.1Q tag | Carries VLAN ID inside the frame | Separation across a trunk |
| Native VLAN | Untagged frames on a trunk | Mismatch fault pattern |
| Allowed VLAN list | Prunes trunks to needed VLANs | Traffic missing on one VLAN |
| Inter VLAN routing | Crosses VLANs by IP | Different subnets communicate |

VLAN, subnet and gateway form one aligned triple. Check all three before blaming hardware.


## Field evidence and fault isolation

On a Tuesday change, the help desk moves a printer from port 18 to port 22. The printer receives an address from the student subnet, while its old reservation belongs to the printer subnet. A tempting explanation is a DHCP outage because the address is unexpected. The evidence separates the causes: a laptop still on port 18 receives the staff scope, the trunk status is unchanged, and the printer's MAC appears in the student VLAN's forwarding table on port 22. The port assignment is the direct cause. Correct the access VLAN after checking the approved port map, then renew the lease and verify the address, mask, gateway, and switch VLAN membership together. A scope change by itself would hide the mismatch rather than repair the boundary.

A second ticket reports that staff cannot reach a printer in another building after a switch replacement. Both endpoint addresses are correct and each can reach its local gateway. The trunk between buildings is up, but the allowed VLAN list on one side omits the printer VLAN. This differs from a missing gateway: local first-hop tests pass, while the required VLAN identity never traverses the link. Verify the VLAN exists at both ends, confirm that it is permitted on every trunk in the path, and check the printer access port. If all VLAN carriage checks pass but cross-subnet traffic still fails, move to the layer 3 gateway and policy. This sequence keeps a layer 2 transport fault from being misdiagnosed as an IP addressing problem.

:::predict A printer moved from port 18 to port 22 receives a student-scope address; a staff laptop on port 18 still gets the staff scope, trunks are unchanged, and the printer MAC is learned in the student VLAN. Which fault best fits this evidence?
The printer port is assigned to the wrong access VLAN. Verify the approved port map, correct that membership, renew the lease, and check the full address, mask, and gateway.
:::

:::warning Common pitfalls
- Assuming two VLANs on one switch can talk at layer 2 without routing.
- Forgetting the trunk must allow the VLAN on both ends.
- Creating subnets but no gateway plan for inter VLAN traffic.
- Letting the native VLAN mismatch quietly merge untagged traffic.
- Putting guests and staff in one VLAN and hoping policy alone separates them.
:::

:::exam-lens Exam focus
- Define a VLAN as a broadcast domain boundary.
- Distinguish access ports from 802.1Q trunk ports.
- Align VLAN IDs with subnets and gateways.
- Diagnose wrong membership, trunk and native VLAN faults.
:::

## Summary

- VLANs partition switches into broadcast domains.
- Access ports serve one untagged VLAN; trunks carry tagged many.
- 802.1Q tags preserve identity across links.
- Different VLANs communicate only through routing.
- Verify membership, trunks and gateways as one plan.
