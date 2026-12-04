---
id: ccna-l-2.5b
exam: ccna-v2
exam_version: "v2.0, first test date 2027-02-03"
objective_ids: [ccna2-2.5]
lang: en
title: "Rapid PVST+ port roles and states: root, designated, alternate and backup ports"
summary: "How each port gets a role, how RSTP states differ from classic 802.1D, how link types speed convergence, and how to read the roles in show spanning-tree output."
origin: ai-draft
sources:
  - url: https://learningcontent.cisco.com/documents/marketing/exam-topics/200-301_CCNA_v2.0_Exam_Topics_PDF.pdf
    title: "200-301 CCNA v2.0 exam topics (Cisco, PDF)"
    checked: 2026-11-23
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

Two distribution switches connect to each of 30 access switches. When a fiber is cut, voice calls drop for several seconds on one floor and not on another. You need to know which port takes over, why it takes seconds and not milliseconds on one floor, and how to read the port roles to see the intended failover path.

## What you need to know

### Port roles

Rapid spanning tree assigns each port a role. The role describes the port's job in the tree, and the state describes what it is doing right now.

| Role | Where | Meaning |
|---|---|---|
| **Root port** | Every non-root switch, one per switch | The port with the lowest cost path to the root bridge |
| **Designated port** | Every segment, one per link | The port that forwards toward the segment. All ports on the root bridge are designated |
| **Alternate port** | Non-root switch | A different path to the root. It receives better BPDUs from another switch. It is the backup for the root port |
| **Backup port** | A switch connected to the same segment twice | A backup for a designated port on the same segment. Rare |
| **Disabled** | Any | Administratively down |

How roles are chosen:

1. The root bridge is elected. All its ports are designated.
2. Each other switch picks one **root port**, based on the lowest total cost to the root. Tie breakers: lowest sender bridge ID, lowest sender port priority, lowest sender port number.
3. On each link, one end becomes the **designated port**, the one with the lowest root path cost advertised. The other end becomes an alternate (or root) port.
4. Ports that remain are alternate or backup, in discarding state.

### Port states

| State (802.1D) | State (802.1w / Rapid PVST+) | Forwards frames | Learns MACs |
|---|---|---|---|
| Disabled | Discarding | No | No |
| Blocking | Discarding | No | No |
| Listening | Discarding | No | No |
| Learning | Learning | No | Yes |
| Forwarding | Forwarding | Yes | Yes |

Rapid PVST+ has three states. In classic spanning tree, a port waits 15 seconds in listening and 15 in learning (forward delay) before forwarding, so convergence takes 30 to 50 seconds. RSTP avoids these timers on point-to-point links with a **proposal and agreement** handshake between two neighbors: the new designated port proposes, the other switch blocks its non-edge ports (synchronization) and agrees, and the port goes to forwarding at once.

### Link types

| Link type | How it is detected | Behavior |
|---|---|---|
| **Point-to-point** | Full duplex ports | Fast handshake |
| **Shared** | Half duplex | Falls back to timers |
| **Edge** | PortFast (host port) | Forwards immediately, no handshake |

A full-duplex link is treated as point-to-point by default. A link forced to half duplex converges slowly. This is why the floor with a duplex setting left over from an old design takes seconds to recover.

### Failure behavior

When a root port fails, an alternate port can become the new root port immediately without waiting. When a link on a designated port fails, the neighbor uses the proposal and agreement exchange. Topology changes flush MAC entries so traffic learns the new path.

BPDUs are sent by every switch on its designated ports every 2 seconds. A switch that misses three BPDUs (6 seconds) in a row from a neighbor assumes the path to the root is lost.

## How it works in practice

Look at an access switch with two uplinks:

```
SW-F2# show spanning-tree vlan 10
VLAN0010
  Spanning tree enabled protocol rstp
  Root ID    Priority    4106
             Address     0cd2.9a41.1100
             Cost        4
             Port        49 (GigabitEthernet1/0/49)
             Hello Time   2 sec  Max Age 20 sec  Forward Delay 15 sec

  Bridge ID  Priority    32778  (priority 32768 sys-id-ext 10)
             Address     a0b4.3911.7a00

Interface           Role Sts Cost      Prio.Nbr Type
------------------- ---- --- --------- -------- --------------------
Gi1/0/1             Desg FWD 4         128.1    P2p Edge
Gi1/0/2             Desg FWD 4         128.2    P2p Edge
Gi1/0/49            Root FWD 4         128.49   P2p
Gi1/0/50            Altn BLK 4         128.50   P2p
```

Read it:

- `Root FWD` on Gi1/0/49: the root port, forwarding. The uplink to DS1.
- `Altn BLK` on Gi1/0/50: the alternate port, discarding. The uplink to DS2, ready to take over.
- `Desg FWD ... Edge` on Gi1/0/1 and 2: host ports with PortFast.
- Output shows `BLK` for discarding. In RSTP the state is discarding, and the display may show BLK for compatibility.

Cut the fiber on Gi1/0/49. The switch logs the event and Gi1/0/50 becomes the root port in well under a second:

```
SW-F2# show logging | include SPANTREE
%SPANTREE-5-TOPOTRAP: Topology Change Trap for vlan 10
SW-F2# show spanning-tree vlan 10 | include Root FWD
Gi1/0/50            Root FWD 4         128.50   P2p
```

For the floor with slow recovery, check the duplex and link type:

```
SW-F5# show spanning-tree interface GigabitEthernet1/0/49 detail | include link type
   The port is in the portfast mode by default?
SW-F5# show spanning-tree vlan 10 | include Shr
Gi1/0/49            Root FWD 4         128.49   Shr
```

`Shr` means shared. The port is half duplex (or forced), so RSTP uses timers. Fix the duplex mismatch (see the interface lessons) or force the link type: `spanning-tree link-type point-to-point` on the interface.

### Influencing the roles

Change the cost to prefer one uplink, or the port priority to break ties:

```
SW-F2(config)# interface GigabitEthernet1/0/50
SW-F2(config-if)# spanning-tree vlan 10 cost 2000
SW-F2(config-if)# spanning-tree vlan 10 port-priority 64
```

Use the cost on the port that receives BPDUs from the upstream switch to change the root port choice. Use port priority on the upstream switch's port to break a tie where the same neighbor is on two parallel links. Prefer an EtherChannel for parallel links.

## Common pitfalls

- **Reading `BLK` as the old blocking state.** In RSTP it means discarding.
- **Confusing role and state.** A designated port can be discarding briefly during synchronization.
- **Ignoring Shr links.** They indicate half duplex and slow convergence.
- **Changing cost on the wrong end.** Cost is applied on the receiving port toward the root.
- **Forgetting PortFast on host ports.** They go through a handshake and may flap the topology.
- **Assuming the root bridge has any root port.** The root bridge has none. All its ports are designated.

## Exam focus

- Name the port roles and decide which port is root, designated or alternate from a topology and costs.
- State the RSTP port states and compare them with the 802.1D states.
- Read `show spanning-tree` output and find the role and state of each port.
- Know what triggers fast convergence and what slows it (shared links).

## Summary

- Roles: root, designated, alternate, backup. The root bridge has only designated ports.
- States: discarding, learning, forwarding.
- Proposal and agreement gives fast convergence on point-to-point links.
- Edge (PortFast) ports forward at once. Half-duplex links fall back to timers.
- `show spanning-tree vlan <id>` shows each port's role, state, cost and link type.
