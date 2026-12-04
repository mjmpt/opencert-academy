---
id: ccna-l-2.1c
exam: ccna-v2
exam_version: "v2.0, first test date 2027-02-03"
objective_ids: [ccna2-2.1]
lang: en
title: "EtherChannel and LACP: bundling links, modes, load balancing and verification"
summary: "How to bundle links into a port channel with LACP, which settings must match, how traffic is balanced, and how to read show etherchannel summary."
origin: ai-draft
sources:
  - url: https://learningcontent.cisco.com/documents/marketing/exam-topics/200-301_CCNA_v2.0_Exam_Topics_PDF.pdf
    title: "200-301 CCNA v2.0 exam topics (Cisco, PDF)"
    checked: 2026-11-23
  - url: https://standards.ieee.org/ieee/802.1AX/6768/
    title: "IEEE 802.1AX, Link Aggregation"
    checked: 2026-11-23
    expect: ["Link Aggregation"]
  - url: https://standards.ieee.org/ieee/802.1Q/10323/
    title: "IEEE 802.1Q, Bridges and Bridged Networks"
    checked: 2026-11-23
    expect: ["Bridges and Bridged Networks"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

The link between a distribution switch and the core is a single 1 Gbps port that is saturated every morning. Two more ports are free and the core has two free ports. The team wants more capacity and resilience without a spanning tree redesign, and wants the change to be safe if a cable fails. You will create an EtherChannel with LACP.

## What you need to know

### What an EtherChannel is

An **EtherChannel** (also called a **port channel** or link aggregation group) bundles several physical links into one logical link. IEEE 802.1AX (formerly 802.3ad) defines the standard protocol, **LACP**. Benefits:

- More bandwidth: the logical link has the sum of the member speeds, though a single flow uses one member.
- Resilience: if one member fails, traffic continues on the others in under a second.
- One logical link in spanning tree, so the member links are not blocked.

### Negotiation protocols

| Protocol | Standard | Modes |
|---|---|---|
| **LACP** | IEEE 802.1AX | `active` (starts negotiation), `passive` (responds only) |
| **PAgP** | Cisco proprietary | `desirable`, `auto` |
| **Static** | None | `on` (no negotiation) |

An EtherChannel forms when the modes are compatible: active with active, active with passive, desirable with desirable, desirable with auto. Passive with passive does not form. `on` only works with `on`. Use LACP with `active` on both ends as the standard choice because it is vendor-neutral and it detects misconfigurations that `on` would not.

### What must match

All member ports must have identical settings, or the bundle will not form or a port will be suspended:

- Speed and duplex.
- Switchport mode (access or trunk), the access VLAN or the trunk allowed VLANs and native VLAN.
- For routed bundles, the interface must be in the same Layer 3 mode.

Limits: up to 8 active links in a bundle (LACP can keep up to 8 more in standby on many platforms). All links go to the same pair of devices unless the switches support a multi-chassis feature such as stacking or virtual switching.

Configuration on the logical `interface port-channel N` applies to all members. Configure there, not on each member, after you have created the bundle.

### Load balancing

Traffic is hashed per flow, so a flow always uses one member, which preserves frame order. The hash input is set globally, for example `port-channel load-balance src-dst-ip`. With one big flow, one link carries it and the others stay idle. Choose a hash that varies for your traffic (IP addresses and ports when available).

## How it works in practice

Bundle Gi1/0/47 and Gi1/0/48 to the core as a trunk:

```
DS1(config)# interface range GigabitEthernet1/0/47, GigabitEthernet1/0/48
DS1(config-if-range)# switchport mode trunk
DS1(config-if-range)# switchport trunk allowed vlan 10,20,30
DS1(config-if-range)# channel-group 1 mode active
DS1(config-if-range)# exit
DS1(config)# interface Port-channel1
DS1(config-if)# description UPLINK-TO-CORE
DS1(config-if)# switchport trunk native vlan 999
DS1(config)# port-channel load-balance src-dst-ip
```

Configure the other end with `channel-group 1 mode active` (or `passive`) and the same trunk settings. Verify:

```
DS1# show etherchannel summary
Flags:  D - down        P - bundled in port-channel
        I - stand-alone s - suspended
        H - Hot-standby (LACP only)
        R - Layer3      S - Layer2
        U - in use      f - failed to allocate aggregator
Number of channel-groups in use: 1
Number of aggregators:           1

Group  Port-channel  Protocol    Ports
------+-------------+-----------+----------------------------------------
1      Po1(SU)         LACP      Gi1/0/47(P)    Gi1/0/48(P)
```

Read the flags. `Po1(SU)`: Layer 2 and in use. `(P)` on a member: bundled. If a member shows `(s)` it is suspended because its settings differ from the others. `(I)` stand-alone means no LACP partner answered. `(D)` means down.

More detail:

```
DS1# show etherchannel 1 detail
DS1# show lacp neighbor
DS1# show interfaces Port-channel1
```

`show lacp neighbor` lists the partner system and the state flags. If it is empty, the other end does not run LACP on that port or its mode is `on`.

### Layer 3 port channel

For a routed link between two L3 switches, configure the port channel as routed:

```
DS1(config)# interface Port-channel2
DS1(config-if)# no switchport
DS1(config-if)# ip address 10.1.255.5 255.255.255.252
DS1(config)# interface range GigabitEthernet1/0/45, GigabitEthernet1/0/46
DS1(config-if-range)# no switchport
DS1(config-if-range)# channel-group 2 mode active
```

### How LACP exchanges information

Each side sends LACP data units (LACPDUs) on every member port, by default every 30 seconds (slow) or every 1 second (fast). A LACPDU carries the system priority and MAC of the sender, the port priority and number, and flags such as "in sync" and "collecting". A port joins the bundle when both sides agree on the partner's identity, which is why all members must connect to the same neighbor. If the LACPDUs stop, the port is removed after three missed intervals, and traffic moves to the other members.

The system with the lower system priority decides which ports are active when there are more than eight candidates. Normally you leave the priorities alone. When you do need to control it, `lacp system-priority` sets the system value and `lacp port-priority` the port value, and a lower number wins.

### Typical failure patterns

| Symptom in `show etherchannel summary` | Likely cause |
|---|---|
| Member flag `(I)` stand-alone | The other end sent no LACPDU: not configured, passive/`on` mismatch, or a cable that goes to a different switch |
| Member flag `(s)` suspended | Its speed, duplex, VLAN or trunk setting differs from the other members or from the bundle |
| Port channel flag `(SD)` | Layer 2 and down: all members are down or not bundled |
| Port channel flag `(RU)` | Layer 3 and in use, as expected for a routed bundle |
| `Po1(SU)` but only one member `(P)` | Second link down, or its partner port is not in the bundle |

Another cause of silent trouble is **spanning tree with an inconsistent channel**. If the switches disagree about which ports are bundled, spanning tree sees the links as separate and blocks one, or a loop may form. This is why the `on` mode is risky. Use `show spanning-tree interface Port-channel1` to confirm that spanning tree sees a single port.

### Edge hosts

Servers and appliances with two NICs can also use LACP. The switch side uses `channel-group` on the host-facing ports with the same VLAN settings. The host must be configured for LACP (802.3ad) as well.

## Common pitfalls

- **Mismatched member settings.** One port with a different VLAN list gets suspended and the bundle runs short on bandwidth.
- **Passive on both sides.** The channel never forms.
- **Using `on` on one side and LACP on the other.** The bundle does not form, and a loop may appear when only one side bundles.
- **Configuring the members after the bundle forms.** Changes should go on the port-channel interface.
- **Expecting one flow to use all links.** A single flow stays on one member. Add flows or change the hash.
- **Mixing speeds.** Members must run the same speed.

## Exam focus

- Configure LACP and choose compatible modes.
- List the settings that must match across members.
- Read `show etherchannel summary` flags (SU, P, s, D, I).
- Explain why one flow does not use all members and how the load-balancing method affects distribution.

## Summary

- EtherChannel bundles links into one logical link and one spanning tree port.
- LACP (IEEE 802.1AX) uses active and passive. PAgP uses desirable and auto. `on` is static.
- Members must match in speed, duplex and switchport settings.
- Traffic is balanced per flow with a hash chosen globally.
- `show etherchannel summary` shows whether each member is bundled.
