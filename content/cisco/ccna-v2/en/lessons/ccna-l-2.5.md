---
id: ccna-l-2.5
exam: ccna-v2
exam_version: "v2.0, first test date 2027-02-03"
objective_ids: [ccna2-2.5]
lang: en
title: "Spanning tree basics: why loops happen, root bridge election and Rapid PVST+ configuration"
summary: "What a Layer 2 loop does to a network, how a switch becomes the root bridge, how path cost and priority decide the topology, and how to configure and verify Rapid PVST+."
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

A school network melted down when a teacher connected a small unmanaged switch to two wall ports. Separately, the root bridge turned out to be an old access switch in a closet, because it had the lowest MAC address. You redesign spanning tree so that the core is always the root and the topology is predictable.

## What you need to know

### Why spanning tree exists

Redundant Layer 2 links create loops. Ethernet frames have no TTL, so a broadcast circulates forever, multiplies at every switch and fills every link: a **broadcast storm**. MAC address tables also flap because the same source appears on two ports. Spanning tree builds a loop-free logical tree by blocking redundant ports and unblocking them if the active path fails.

### Spanning tree versions

| Version | Standard | Instances | Convergence |
|---|---|---|---|
| **PVST+** | Cisco, based on 802.1D | One per VLAN | 30 to 50 seconds |
| **Rapid PVST+** | Cisco, based on 802.1w (RSTP) | One per VLAN | A few seconds |
| **MSTP** | IEEE 802.1s | Several VLANs per instance | Fast |

Rapid PVST+ is the version the exam covers and the default recommendation on Cisco campus networks. Set it with `spanning-tree mode rapid-pvst`. The newer Catalyst software ships with Rapid PVST+ as the default, but check with `show spanning-tree summary`.

### The bridge ID and root election

Each switch has a **bridge ID** per VLAN, made of a 16-bit priority and the switch MAC address. In PVST+ the priority field contains the configured priority plus the VLAN number (the system ID extension), which is why the default shows as 32769 for VLAN 1 (32768 plus 1) and 32778 for VLAN 10. Priority is configured in steps of 4096.

All switches send **BPDUs** (bridge protocol data units) every 2 seconds (hello time). The switch with the **lowest bridge ID** wins and becomes the **root bridge** for that VLAN. Priority is compared first, then the MAC address. With default priorities, the switch with the lowest MAC address wins, which is often the oldest hardware. That is what happened in the school.

### Controlling the root

```
spanning-tree vlan 10,20,30 root primary
spanning-tree vlan 10,20,30 root secondary
spanning-tree vlan 10 priority 4096
```

`root primary` sets the priority to 24576 (or lower than the current root if it needs to), and `root secondary` sets 28672. Setting an explicit priority such as 4096 for the core and 8192 for the backup core is clearer and does not change by itself.

### Path cost

Each non-root switch finds the best path to the root by the lowest **root path cost**, the sum of the port costs along the path. Catalyst switches use the **short** path cost method by default. The **long** method (spanning-tree pathcost method long) gives finer values for fast links.

| Link speed | Short (default) | Long |
|---|---|---|
| 10 Mbps | 100 | 2,000,000 |
| 100 Mbps | 19 | 200,000 |
| 1 Gbps | 4 | 20,000 |
| 10 Gbps | 2 | 2,000 |

All switches in a domain should use the same method.

Ties are broken by the lowest sender bridge ID, then by lowest sender port priority, then by lowest port number. You can change the cost per VLAN with `spanning-tree vlan 10 cost 10000` on a port to steer traffic, and you can balance VLANs across two uplinks by making different switches root for different VLANs.

## How it works in practice

Design for the school: DS1 is the root for VLANs 10 and 20, DS2 for VLAN 30 and the backup for the others.

```
DS1(config)# spanning-tree mode rapid-pvst
DS1(config)# spanning-tree vlan 10,20 priority 4096
DS1(config)# spanning-tree vlan 30 priority 8192

DS2(config)# spanning-tree mode rapid-pvst
DS2(config)# spanning-tree vlan 30 priority 4096
DS2(config)# spanning-tree vlan 10,20 priority 8192
```

Verify:

```
DS1# show spanning-tree vlan 10
VLAN0010
  Spanning tree enabled protocol rstp
  Root ID    Priority    4106
             Address     0cd2.9a41.1100
             This bridge is the root
             Hello Time   2 sec  Max Age 20 sec  Forward Delay 15 sec

  Bridge ID  Priority    4106   (priority 4096 sys-id-ext 10)
             Address     0cd2.9a41.1100
             Hello Time   2 sec  Max Age 20 sec  Forward Delay 15 sec
             Aging Time  300 sec

Interface           Role Sts Cost      Prio.Nbr Type
------------------- ---- --- --------- -------- --------------------
Gi1/0/1             Desg FWD 4         128.1    P2p
Te1/1/1             Desg FWD 2         128.25   P2p
Po1                 Desg FWD 3         128.4096 P2p
```

The key lines: "This bridge is the root" and priority 4106 (4096 plus VLAN 10). On an access switch the same command shows the root's address and the port that leads to it (the root port), with the cost.

```
SW-F2# show spanning-tree vlan 10
  Root ID    Priority    4106
             Address     0cd2.9a41.1100
             Cost        4
             Port        49 (GigabitEthernet1/0/49)
```

The access switch is not the root and its path to the root is through Gi1/0/49. Summary for all VLANs:

```
SW-F2# show spanning-tree summary
Switch is in rapid-pvst mode
Root bridge for: none
```

If an access switch shows itself as root for a VLAN, someone changed the priority, or a rogue switch appeared. The next lesson explains the port roles and states, and the one after that covers protection.

### Reading a topology change

A frequent complaint is that the MAC table is flushed and connectivity drops briefly. Check `show spanning-tree detail | include occurr|from`: it lists how many topology changes occurred and the port from which the last one came. A flapping host port without PortFast is the usual source.

## Common pitfalls

- **Leaving the default priority.** The oldest, lowest-MAC switch becomes root and traffic takes poor paths.
- **Different roots for different VLANs by accident.** Check each VLAN, not only VLAN 1.
- **Mixing modes.** Rapid PVST+ falls back to slower PVST+ behavior on links to switches that run the old mode.
- **Setting priority that is not a multiple of 4096.** IOS rejects it.
- **Blocking a VLAN with an allowed list and then wondering why spanning tree treats the port differently.** Spanning tree runs per VLAN on the trunk.
- **Using root primary on two switches and assuming it is a pair.** Use `root primary` on one and `root secondary` on the other.

## Exam focus

- Explain loop effects and the role of spanning tree.
- Identify the root bridge from bridge IDs, with priority first and MAC second.
- Calculate the effect of the system ID extension and path cost.
- Configure `spanning-tree mode rapid-pvst`, priority, root primary and secondary, and read `show spanning-tree`.

## Summary

- Layer 2 loops cause broadcast storms and MAC flapping. Spanning tree blocks redundant paths.
- Rapid PVST+ runs 802.1w per VLAN and converges in seconds.
- The lowest bridge ID (priority, then MAC) is the root. Priority moves in steps of 4096 and includes the VLAN number.
- Path cost is the sum of port costs. Faster links cost less.
- Set the root on purpose, one primary and one secondary.
