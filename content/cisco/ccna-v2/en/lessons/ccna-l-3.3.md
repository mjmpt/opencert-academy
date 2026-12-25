---
id: ccna-l-3.3
exam: ccna-v2
exam_version: "v2.0, first test date 2027-02-03"
objective_ids: [ccna2-3.3]
lang: en
title: "Single-area OSPFv2 and OSPFv3: adjacencies, network types, DR/BDR and router ID"
summary: "Configuring OSPF in one area for IPv4 and IPv6, what must match for neighbors to form, point-to-point versus broadcast networks, how the router ID and DR are chosen, and how to verify it all."
origin: ai-draft
sources:
  - url: https://learningcontent.cisco.com/documents/marketing/exam-topics/200-301_CCNA_v2.0_Exam_Topics_PDF.pdf
    title: "200-301 CCNA v2.0 exam topics (Cisco, PDF)"
    checked: 2026-11-24
  - url: https://www.rfc-editor.org/rfc/rfc2328
    title: "RFC 2328, OSPF Version 2 (IETF)"
    checked: 2026-11-24
    expect: ["OSPF Version 2", "Designated Router"]
  - url: https://www.rfc-editor.org/rfc/rfc5340
    title: "RFC 5340, OSPF for IPv6 (IETF)"
    checked: 2026-11-24
    expect: ["OSPF for IPv6"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Backbone Rollout Ticket: Missing Branch4 Neighbor and Non-Deterministic DR Election
Three branch routers share an Ethernet VLAN with `HQ` in OSPF Area 0 (dual-stack OSPFv2 + OSPFv3), while `Branch2` and `Branch3` also share a direct point-to-point Ethernet link. After rollout, `Branch4` never appears in `HQ`'s OSPF neighbor table, and `Branch3` accidentally won Designated Router (DR) instead of `HQ`. Troubleshooting OSPF means verifying the exact Hello match criteria, Router ID precedence, DR/BDR non-preemption, and point-to-point network types.
:::

## Enabling single-area OSPFv2 (IPv4) and OSPFv3 (IPv6)

OSPF is a **link-state** IGP (AD `110`): every router in Area 0 builds an identical Link-State Database (LSDB) from LSAs and runs Dijkstra's SPF algorithm to pick lowest-cost routes (`Cost = Reference BW / Interface BW`, default Reference BW `100 Mbps`, adjustable globally with `auto-cost reference-bandwidth`).

```text
! OSPFv2 (interface method - crisp and exact; process ID 1 is locally significant)
router ospf 1
 router-id 1.1.1.1
 passive-interface GigabitEthernet0/0/2
interface GigabitEthernet0/0/0
 ip ospf 1 area 0

! OSPFv3 (IPv6 - runs over FE80:: link-local; STILL requires a 32-bit IPv4-style router-id)
ipv6 unicast-routing
ipv6 router ospf 1
 router-id 1.1.1.1
interface GigabitEthernet0/0/0
 ipv6 ospf 1 area 0
```

You can also enable OSPFv2 with `network 10.0.0.0 0.0.0.255 area 0` (wildcard mask) under `router ospf 1`. Marking a LAN interface **`passive-interface`** suppresses OSPF Hellos (preventing rogue adjacencies) while **still advertising that subnet** into OSPF.

### Router ID selection precedence (evaluated at process startup)

1. Explicit **`router-id A.B.C.D`** command (recommended; requires `clear ip ospf process` or reload if changed later).
2. Highest IPv4 address on an **up loopback** interface.
3. Highest IPv4 address on an **up physical** interface.
(On an **IPv6-only** router with no IPv4 interfaces, OSPFv3 **will not start** until you manually configure `router-id`.)

### Reference bandwidth tuning and network-type mismatches

Two subtle OSPF rules explain strange path selection and broken adjacencies in real Catalyst/IOS XE deployments:
- **Default `auto-cost reference-bandwidth 100` math**: because `Cost = Reference BW / Interface BW` rounds down to a minimum of `1`, a 100 Mbps FastEthernet link (`100 / 100 = 1`), a 1 Gbps link (`100 / 1000 -> 1`), and a 10 Gbps link (`100 / 10000 -> 1`) **all share identical OSPF cost `1`**. Raising **`auto-cost reference-bandwidth 100000`** (100 Gbps, applied identically on **every** router in the area) separates `10G = 10`, `1G = 100`, and `100M = 1000` cleanly so traffic stops crossing slow 1G backups alongside 10G cores.
- **Broadcast vs Point-to-Point network-type mismatch**: if `HQ`'s `Gi0/0/1` uses `ip ospf network point-to-point` (no DR/BDR, Hello `10` / Dead `40`) while `Branch2` was left at default `BROADCAST` (elects a DR, Hello `10` / Dead `40`), the neighbor actually reaches `FULL` because timers match, yet **neither router installs routes** from the other's LSAs because their Router LSAs disagree on whether the link is a transit network (Type 2 LSA) or a point-to-point link. Always match `ip ospf network point-to-point` on both ends of a dedicated two-router link.
- **Comparing `default-information originate` and OSPFv3**: injecting a branch Internet default route from an edge router into OSPF uses `default-information originate` (advertising `O*E2 0.0.0.0/0` only if a default route already exists in the edge RIB, or adding `always` to advertise unconditionally). Meanwhile, OSPFv3 still authenticates or protects neighbors cleanly, transports IPv6 prefixes natively over `FE80::` next hops, and verifies adjacencies with `show ipv6 ospf neighbor` and `show ipv6 route ospf`.

### Change-window verification and exam-option differentiation

During an Area 0 rollout window, confirm four checkpoints across `HQ` and every branch: `show ip ospf neighbor` (and `show ipv6 ospf neighbor`) shows **`FULL`** with expected DR/BDR/DROTHER roles (`2WAY/DROTHER` is healthy between two non-DR routers), `show ip ospf interface brief` confirms `P2P` on dedicated links and `passive` status on user LAN SVIs, `show ip route ospf` confirms expected `O` subnets and next hops, and `show ip ospf database` shows identical Router/Network LSAs across the area. On CCNA exam questions, immediately reject choices claiming OSPF process IDs must match between neighbors, claiming `priority 255` preempts an active DR without clearing the OSPF process, or attributing an `EXSTART` stall to area mismatch (area mismatch drops Hellos before `Init`, whereas MTU mismatch stalls in `EXSTART`/`EXCHANGE`).

## Adjacency match criteria, states, and DR/BDR election

OSPF routers exchange Hellos every **10 s** (Dead interval **40 s**) on broadcast and point-to-point links to multicast `224.0.0.5` (`FF02::5` in OSPFv3; DR/BDR listen on `224.0.0.6` / `FF02::6`):

| Parameter | Must match? | Failure symptom if mismatched |
|---|---|---|
| **Area ID** | **Yes** | Hellos dropped; neighbor never appears |
| **Subnet & Mask** (OSPFv2) | **Yes** | Neighbor never appears (e.g., `/24` vs `/25`) |
| **Hello & Dead timers** | **Yes** | Neighbor never appears |
| **Authentication type & key** | **Yes** | Neighbor never appears |
| **Stub area flags** | **Yes** | Neighbor never appears |
| **Interface MTU** | **Yes** (unless ignored) | Neighbor stuck cycling in **`EXSTART` / `EXCHANGE`** |
| **Router ID** | Must be **UNIQUE** | Duplicate RIDs corrupt adjacencies and LSDB |
| **Process ID** | **No** (local only) | Adjacency forms fine (`ospf 1` <-> `ospf 99`) |

Neighbor state progression: `Down -> Init -> 2-Way -> ExStart -> Exchange -> Loading -> FULL`. On a multi-access **Broadcast** Ethernet segment, routers elect a **DR** and **BDR** using:
1. **Highest interface OSPF priority** (default `1`; **`ip ospf priority 0`** means **never** become DR or BDR).
2. **Highest Router ID** as tie-breaker.
- **No preemption**: adding a router with `priority 255` later does **not** overthrow an existing DR until the DR fails or OSPF resets on the segment.
- **DROTHER to DROTHER**: stays cleanly in **`2WAY/DROTHER`** (completely normal; full LSDB sync happens only with DR and BDR).
- **Point-to-point Ethernet (`ip ospf network point-to-point`)**: skips the 40-second Wait timer and DR/BDR election on two-router Ethernet links, speeding up convergence cleanly.

## Interactive Cisco IOS XE CLI console: diagnose missing `Branch4` and verify DR/P2P on `HQ#`

Inspect OSPFv2/OSPFv3 adjacencies and interface roles on `HQ#`:

```oca-lab
{
  "id": "ccna-l-3-3-ospf-cli",
  "type": "terminal",
  "title": "Verify OSPF Neighbors, DR/BDR Election, and Interface Parameters on HQ",
  "prompt": "HQ#",
  "welcome": "Cisco IOS XE 17.9 Router HQ (lab console)\nArea 0 broadcast segment on Gi0/0/0 (10.0.0.1/24); P2P link on Gi0/0/1.\nTry real IOS XE commands: show ip ospf neighbor, show ip ospf interface brief, show ip ospf interface Gi0/0/0, show ipv6 ospf neighbor",
  "trademark": "Simulated Cisco IOS XE CLI exercise. Cisco, IOS XE, and CCNA are registered trademarks of Cisco Systems, Inc. OpenCert Academy is not affiliated with or endorsed by Cisco Systems, Inc.",
  "commands": {
    "show ip ospf neighbor": "Neighbor ID     Pri   State           Dead Time   Address         Interface\n2.2.2.2           0   FULL/DROTHER    00:00:35    10.0.0.2        GigabitEthernet0/0/0\n3.3.3.3           0   FULL/DROTHER    00:00:31    10.0.0.3        GigabitEthernet0/0/0\n4.4.4.4           0   FULL/DROTHER    00:00:38    10.0.0.4        GigabitEthernet0/0/0",
    "show ip ospf interface brief": "Interface    PID   Area            IP Address/Mask    Cost  State Nbrs F/C\nLo0          1     0               1.1.1.1/32         1     LOOP  0/0\nGi0/0/0      1     0               10.0.0.1/24        1     DR    3/3\nGi0/0/1      1     0               10.1.12.1/30       1     P2P   1/1",
    "show ip ospf int brief": "Interface    PID   Area            IP Address/Mask    Cost  State Nbrs F/C\nLo0          1     0               1.1.1.1/32         1     LOOP  0/0\nGi0/0/0      1     0               10.0.0.1/24        1     DR    3/3\nGi0/0/1      1     0               10.1.12.1/30       1     P2P   1/1",
    "show ip ospf interface Gi0/0/0": "GigabitEthernet0/0/0 is up, line protocol is up\n  Internet Address 10.0.0.1/24, Area 0, Attached via Interface Enable\n  Process ID 1, Router ID 1.1.1.1, Network Type BROADCAST, Cost: 1\n  Transmit Delay is 1 sec, State DR, Priority 255\n  Timer intervals configured, Hello 10, Dead 40, Wait 40, Retransmit 5",
    "show ip ospf interface GigabitEthernet0/0/0": "GigabitEthernet0/0/0 is up, line protocol is up\n  Internet Address 10.0.0.1/24, Area 0, Attached via Interface Enable\n  Process ID 1, Router ID 1.1.1.1, Network Type BROADCAST, Cost: 1\n  Transmit Delay is 1 sec, State DR, Priority 255\n  Timer intervals configured, Hello 10, Dead 40, Wait 40, Retransmit 5",
    "show ipv6 ospf neighbor": "OSPFv3 Router with ID (1.1.1.1) (Process ID 1)\nNeighbor ID     Pri   State           Dead Time   Interface ID    Interface\n2.2.2.2           0   FULL/DROTHER    00:00:34    4               GigabitEthernet0/0/0\n3.3.3.3           0   FULL/DROTHER    00:00:37    4               GigabitEthernet0/0/0",
    "show ip ospf int Gi0/0/0": "GigabitEthernet0/0/0 is up, line protocol is up\n  Internet Address 10.0.0.1/24, Area 0, Attached via Interface Enable\n  Process ID 1, Router ID 1.1.1.1, Network Type BROADCAST, Cost: 1\n  Transmit Delay is 1 sec, State DR, Priority 255\n  Timer intervals configured, Hello 10, Dead 40, Wait 40, Retransmit 5",
    "show ip ospf int GigabitEthernet0/0/0": "GigabitEthernet0/0/0 is up, line protocol is up\n  Internet Address 10.0.0.1/24, Area 0, Attached via Interface Enable\n  Process ID 1, Router ID 1.1.1.1, Network Type BROADCAST, Cost: 1\n  Transmit Delay is 1 sec, State DR, Priority 255\n  Timer intervals configured, Hello 10, Dead 40, Wait 40, Retransmit 5"
  },
  "tasks": [
    {
      "prompt": "Check active OSPFv2 adjacencies and states with show ip ospf neighbor",
      "accept": [
        "^show\\s+ip\\s+ospf\\s+neighbor$"
      ],
      "hint": "Run: show ip ospf neighbor",
      "success": "Verified all three branches (2.2.2.2, 3.3.3.3, 4.4.4.4) are FULL/DROTHER with Pri 0 after fixing Branch4's /25 mask mismatch."
    },
    {
      "prompt": "Confirm HQ's interface states (DR on Gi0/0/0, P2P on Gi0/0/1) with show ip ospf interface brief",
      "accept": [
        "^show\\s+ip\\s+ospf\\s+int(erface)?\\s+brief$"
      ],
      "hint": "Run: show ip ospf interface brief",
      "success": "Confirmed Gi0/0/0 is State DR (3/3 Full neighbors) and Gi0/0/1 runs Network Type P2P with no DR overhead."
    },
    {
      "prompt": "Verify Hello/Dead timers (10/40), Area 0, and Priority 255 on Gi0/0/0 with show ip ospf interface Gi0/0/0",
      "accept": [
        "^show\\s+ip\\s+ospf\\s+int(erface)?\\s+(GigabitEthernet|Gi)0/0/0$"
      ],
      "hint": "Run: show ip ospf interface Gi0/0/0",
      "success": "Confirmed Hello 10, Dead 40, Area 0, Subnet /24, Priority 255, and State DR."
    }
  ]
}
```

Two Ethernet-connected routers have matching Area 0, matching `/30` subnet, matching 10/40 timers, and unique Router IDs, yet `show ip ospf neighbor` never progresses past `EXSTART`.

:::predict Diagnose before checking: why is an OSPF neighbor stuck permanently in `EXSTART/BDR`?
The two interfaces have an **IP MTU mismatch** (for example `1500` on one router and `1400` or `9000` on the other). Hello packets are tiny and pass (`2-Way`), yet Database Description (DBD) packets compare MTU values during **`ExStart`/`Exchange`** and stall until the MTUs match.
:::

:::warning Common OSPF configuration and troubleshooting pitfalls
- **Expecting a newly configured `ip ospf priority 255` to seize DR immediately**: DR/BDR election is **non-preemptive**; run `clear ip ospf process` during a maintenance window to trigger a fresh election.
- **Panicking over `2WAY/DROTHER` in `show ip ospf neighbor`**: two DROTHER routers on the same broadcast VLAN intentionally stay in `2-Way` with each other while forming `FULL` with DR and BDR.
- **Configuring `passive-interface` on a router-to-router link**: stops OSPF Hellos and tears down the neighbor adjacency immediately.
- **Thinking OSPF process IDs (`router ospf 1` vs `router ospf 50`) must match between neighbors**: process ID is strictly local to each router.
- **Forgetting a manual `router-id` on an IPv6-only OSPFv3 router**: OSPFv3 refuses to start without a 32-bit router ID.
:::

:::exam-lens CCNA 200-301 v2.0 objective 3.3 OSPF checklist
- Configure single-area OSPFv2 (interface `ip ospf <pid> area 0` or `network ... wildcard`) and OSPFv3 (`ipv6 ospf <pid> area 0`), `passive-interface`, and `ip ospf network point-to-point`.
- Apply Router ID precedence (`router-id` > highest up loopback > highest up physical) and DR/BDR election rules (highest priority, `0` = never, highest RID, **non-preemptive**).
- Diagnose adjacency failures from mismatched area, mask, Hello/Dead timers, authentication, duplicate RIDs, and MTU mismatch (`EXSTART`/`EXCHANGE`) via `show ip ospf neighbor`, `show ip ospf interface [brief]`, and `show ipv6 ospf neighbor`.
:::
