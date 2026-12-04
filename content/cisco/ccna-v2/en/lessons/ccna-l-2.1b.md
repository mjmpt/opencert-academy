---
id: ccna-l-2.1b
exam: ccna-v2
exam_version: "v2.0, first test date 2027-02-03"
objective_ids: [ccna2-2.1]
lang: en
title: "802.1Q trunks: tagging, native VLAN, allowed VLANs, DTP and router on a stick"
summary: "How trunks carry several VLANs on one link, how to configure and verify them, and what goes wrong with native VLAN mismatches and pruned VLAN lists."
origin: ai-draft
sources:
  - url: https://learningcontent.cisco.com/documents/marketing/exam-topics/200-301_CCNA_v2.0_Exam_Topics_PDF.pdf
    title: "200-301 CCNA v2.0 exam topics (Cisco, PDF)"
    checked: 2026-11-23
  - url: https://standards.ieee.org/ieee/802.1Q/10323/
    title: "IEEE 802.1Q, Bridges and Bridged Networks"
    checked: 2026-11-23
    expect: ["Bridges and Bridged Networks"]
  - url: https://standards.ieee.org/ieee/802.3/10422/
    title: "IEEE 802.3, Standard for Ethernet"
    checked: 2026-11-23
    expect: ["Ethernet"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

Two switches were connected on Monday. Since then, users in VLAN 30 on the second floor cannot reach the server in the data center, but VLAN 10 and 20 work. The syslog shows repeated messages about a native VLAN mismatch. A branch office also uses a single router link to route between three VLANs, and you must check that configuration too.

## What you need to know

### What a trunk does

A **trunk** carries traffic for several VLANs over one link. IEEE 802.1Q inserts a 4-byte **tag** in the Ethernet frame header with a 12-bit VLAN ID (1 to 4094 usable, 1 to 1005 normal range, 1006 to 4094 extended range on IOS). The receiving switch reads the tag and puts the frame into the right VLAN.

### Native VLAN

One VLAN on a trunk can be **untagged**: the **native VLAN**. Frames in that VLAN cross the trunk without a tag, and untagged frames arriving on the trunk are placed in it. Default is VLAN 1. Both ends of a trunk must agree on the native VLAN. A mismatch causes:

- Frames from one VLAN landing in another (VLAN leakage).
- CDP and spanning tree messages such as "native VLAN mismatch discovered" in the log.

Good practice: change the native VLAN to an unused one (for example 999) on every trunk, and do not use VLAN 1 for user traffic. Both ends must match.

### Allowed VLAN list and pruning

By default a trunk allows all VLANs 1 to 4094. `switchport trunk allowed vlan` limits the list. This is used to cut unnecessary traffic and to control reach. Two classic faults:

- A VLAN missing from the allowed list on one end: that VLAN does not cross the trunk.
- Using `switchport trunk allowed vlan 30` instead of `switchport trunk allowed vlan add 30`. The first replaces the whole list.

### Dynamic Trunking Protocol

**DTP** is a Cisco protocol that negotiates trunking.

| Mode | Behavior |
|---|---|
| `dynamic auto` | Becomes a trunk only if the other side asks |
| `dynamic desirable` | Asks the other side to trunk |
| `trunk` | Always trunk, still sends DTP frames |
| `access` | Always access |
| `nonegotiate` | Do not send DTP frames. Use with `trunk` or `access` |

Two `dynamic auto` ports never form a trunk. Best practice is to configure `switchport mode trunk` and `switchport nonegotiate` explicitly on trunks, and `switchport mode access` on host ports, so no port negotiates anything.

On platforms that support both ISL and 802.1Q, the command `switchport trunk encapsulation dot1q` is required before `switchport mode trunk`. Many current Catalyst switches support only 802.1Q and do not accept or need that command.

### Router on a stick

A router with a single trunk link can route between VLANs by using one **subinterface** per VLAN. The subinterface carries the VLAN tag and holds the gateway address.

## How it works in practice

Fix the data center trunk first. On both switches:

```
SW-F2(config)# interface GigabitEthernet1/0/49
SW-F2(config-if)# description TRUNK-TO-DC
SW-F2(config-if)# switchport mode trunk
SW-F2(config-if)# switchport nonegotiate
SW-F2(config-if)# switchport trunk native vlan 999
SW-F2(config-if)# switchport trunk allowed vlan 10,20,30,999
```

Verify:

```
SW-F2# show interfaces trunk
Port        Mode         Encapsulation  Status        Native vlan
Gi1/0/49    on           802.1q         trunking      999

Port        Vlans allowed on trunk
Gi1/0/49    10,20,30,999

Port        Vlans allowed and active in management domain
Gi1/0/49    10,20,30,999

Port        Vlans in spanning tree forwarding state and not pruned
Gi1/0/49    10,20,30,999
```

The four blocks answer four questions. Mode and native VLAN. Allowed list. Allowed and also existing in the VLAN database. And forwarding in spanning tree. VLAN 30 is missing from the third or fourth block when it is not created or when spanning tree blocks it.

The earlier fault: the first switch allowed `10,20` only. Add VLAN 30:

```
SW-DC(config-if)# switchport trunk allowed vlan add 30
```

Check the other end with `show interfaces trunk`, and the native VLAN with `show interfaces GigabitEthernet1/0/49 switchport`. A mismatch also appears in CDP neighbor details and in the log:

```
%CDP-4-NATIVE_VLAN_MISMATCH: Native VLAN mismatch discovered on GigabitEthernet1/0/49 (1), with SW-DC GigabitEthernet1/0/1 (999).
```

### Router on a stick for the branch

```
BR1(config)# interface GigabitEthernet0/0/1
BR1(config-if)# no shutdown
BR1(config-if)# interface GigabitEthernet0/0/1.10
BR1(config-subif)# encapsulation dot1Q 10
BR1(config-subif)# ip address 10.2.10.1 255.255.255.0
BR1(config-subif)# interface GigabitEthernet0/0/1.20
BR1(config-subif)# encapsulation dot1Q 20
BR1(config-subif)# ip address 10.2.20.1 255.255.255.0
BR1(config-subif)# interface GigabitEthernet0/0/1.99
BR1(config-subif)# encapsulation dot1Q 99 native
BR1(config-subif)# ip address 10.2.99.1 255.255.255.0
```

The physical interface has no IP address. The `native` keyword on the subinterface handles untagged frames. The switch side is a trunk with the matching native VLAN and allowed list. Verify with `show ip interface brief` and `show vlans` on the router. All inter-VLAN traffic crosses the same physical link twice, so the link limits throughput.

### What the tag looks like

The 802.1Q tag adds a 2-byte tag protocol identifier (value 0x8100) and a 2-byte tag control field. The control field holds a 3-bit priority value (802.1p, used for QoS), 1 bit for drop eligibility and the 12-bit VLAN ID. The extra 4 bytes raise the maximum frame size from 1518 to 1522 bytes, which switches handle without any setting. A device that does not understand tags, such as an old NIC, sees the larger frame as a giant and may drop it, which is why a trunk must never be connected to an ordinary host port.

### Diagnosing a VLAN that does not cross

Work through four questions, which mirror the four blocks of `show interfaces trunk`.

1. Is the port trunking at all? `show interfaces trunk` lists only ports that are trunking. A missing port means the mode is wrong, or DTP has not agreed.
2. Is the VLAN in the allowed list on this end and on the other end? Compare both switches.
3. Does the VLAN exist on both switches? A VLAN that is allowed but not created shows in the second block and not in the third.
4. Is spanning tree forwarding for that VLAN on the trunk? A blocked port is missing from the last block. See `show spanning-tree vlan 30`.

The commands `show vlan id 30` and `show mac address-table vlan 30` close the loop: a MAC address learned on the trunk port in VLAN 30 proves frames are crossing.

## Common pitfalls

- **Replacing the allowed VLAN list by accident.** Use `add` and `remove` when you edit a live trunk.
- **Leaving the native VLAN at 1 on one end.** Match both ends, and move away from VLAN 1.
- **Leaving DTP to negotiate.** An attacker can ask a port to trunk. Use `switchport mode access` on hosts.
- **Forgetting to create the VLAN.** A VLAN allowed on the trunk but absent from the database does not forward.
- **Forgetting the subinterface native keyword.** Untagged traffic to the router is dropped.
- **Using a router on a stick for heavy traffic.** The single link becomes the bottleneck.

## Exam focus

- Configure an 802.1Q trunk with native VLAN and allowed VLANs.
- Interpret `show interfaces trunk` and find the VLAN that does not cross.
- Identify the effect of a native VLAN mismatch and DTP mode combinations.
- Configure a router on a stick with subinterfaces and `encapsulation dot1Q`.

## Summary

- A trunk tags frames with 802.1Q. The native VLAN is untagged and must match on both ends.
- The allowed list limits VLANs. Use `add` to change it safely.
- Configure trunks and access ports explicitly and turn DTP off with `nonegotiate`.
- `show interfaces trunk` has four blocks that point at where a VLAN stops.
- Router on a stick uses subinterfaces with `encapsulation dot1Q`.
