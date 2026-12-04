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

## Scenario

Three branch routers share an Ethernet segment with the HQ router, and two of the branches also have a direct Ethernet link to each other. The network must run OSPF in area 0 for IPv4 and IPv6. After the first configuration change, one branch never becomes a neighbor of HQ, and the team lead wants HQ to be the designated router on the shared segment every time. The change ticket asks you to find the adjacency fault, set the DR behavior, make the branch-to-branch link efficient, and leave verification output in the ticket.

## What you need to know

### Why OSPF

OSPF is a link-state routing protocol. Each router learns the topology of its area from link-state advertisements, builds the same map, and runs the shortest path first (SPF) algorithm to find the lowest-cost path to every network. In a single-area design all routers are in area 0, the backbone. OSPFv2 carries IPv4; OSPFv3 carries IPv6 and works the same way for the topics in this lesson.

### Enabling OSPFv2

The interface method is clear and precise:

```text
router ospf 1
 router-id 1.1.1.1
 passive-interface GigabitEthernet0/0/2
interface GigabitEthernet0/0/0
 ip ospf 1 area 0
```

The older method uses `network` statements under the process, with a wildcard mask: `network 10.0.0.0 0.0.0.255 area 0` enables OSPF on every interface whose address falls in that range. The process ID (here 1) is local to the router and does not need to match between neighbors.

### Enabling OSPFv3 for IPv6

```text
ipv6 unicast-routing
ipv6 router ospf 1
 router-id 1.1.1.1
interface GigabitEthernet0/0/0
 ipv6 ospf 1 area 0
```

OSPFv3 runs over the interfaces' link-local addresses. It still uses a 32-bit router ID written like an IPv4 address. On a router with no IPv4 addresses you must set the router ID by hand, or the process does not start.

### Router ID

Each router needs a unique 32-bit router ID. IOS chooses it in this order:

1. The `router-id` command.
2. The highest IPv4 address on an up loopback interface.
3. The highest IPv4 address on an up physical interface.

The ID is chosen when the process starts. A new `router-id` takes effect after `clear ip ospf process` or a reload. Duplicate router IDs cause adjacency and database problems.

### Hellos and what must match

OSPF routers discover neighbors with hello packets, sent every 10 seconds by default on broadcast and point-to-point networks, with a dead interval of 40 seconds. Two routers become neighbors only if these match on the link:

| Must match | Why |
|---|---|
| Area ID | Both ends must be in the same area |
| Subnet and mask | Both interfaces must be on the same IP subnet |
| Hello and dead timers | Mismatched timers stop the adjacency |
| Authentication settings | If used, type and key must match |
| Stub area flags | Area type must agree |
| MTU | A mismatch lets the adjacency start but stops it in ExStart or Exchange |

Router IDs must be **different**. A **passive interface** sends no hellos, so no neighbor forms on it, but its network is still advertised.

### Neighbor states

Down, Init, 2-Way, ExStart, Exchange, Loading, **Full**. Full means the databases are synchronized. 2-Way between two DROthers on a broadcast segment is normal. A neighbor stuck in ExStart or Exchange often points to an MTU mismatch.

### Network types

| Type | Default on | DR/BDR | Typical use |
|---|---|---|---|
| **Broadcast** | Ethernet | Elected | Shared segments with several routers |
| **Point-to-point** | Serial links, or set by command | None | Links with exactly two routers |

On an Ethernet link that only ever has two routers, `ip ospf network point-to-point` removes the DR election and speeds up adjacency.

### DR and BDR election

On a broadcast segment, routers elect a **designated router (DR)** and a **backup designated router (BDR)**. Other routers are DROthers: Full with the DR and BDR, 2-Way with each other. The election uses:

1. Highest interface **OSPF priority** (default 1; priority 0 means never DR or BDR).
2. Highest router ID as the tie-breaker.

The election is **not preemptive**. A router with a higher priority that joins later does not take over until the DR fails or OSPF is restarted on the segment.

### Cost

OSPF cost per interface is the reference bandwidth divided by interface bandwidth, 100 Mbps by default. Set it directly with `ip ospf cost`, or raise the reference on every router with `auto-cost reference-bandwidth` so faster links get lower costs.

## How it works in practice

You check neighbors on HQ:

```text
HQ# show ip ospf neighbor
Neighbor ID     Pri   State           Dead Time   Address         Interface
2.2.2.2           1   FULL/DROTHER    00:00:35    10.0.0.2        Gi0/0/0
3.3.3.3           1   FULL/BDR        00:00:31    10.0.0.3        Gi0/0/0
```

Branch 4 (10.0.0.4) is missing. On Branch 4:

```text
Branch4# show ip ospf interface GigabitEthernet0/0/0
  Internet Address 10.0.0.4/25, Area 0
  Timer intervals configured, Hello 10, Dead 40
```

The segment is 10.0.0.0/24 everywhere else, but Branch 4 has a /25 mask. The subnets do not match, so hellos are ignored.

### The changes

```text
Branch4(config)# interface GigabitEthernet0/0/0
Branch4(config-if)# ip address 10.0.0.4 255.255.255.0
HQ(config)# interface GigabitEthernet0/0/0
HQ(config-if)# ip ospf priority 255
Branch2(config)# interface GigabitEthernet0/0/0
Branch2(config-if)# ip ospf priority 0
Branch2(config)# interface GigabitEthernet0/0/1
Branch2(config-if)# ip ospf network point-to-point
Branch3(config)# interface GigabitEthernet0/0/1
Branch3(config-if)# ip ospf network point-to-point
```

Branch 3 and Branch 4 also get priority 0 on the shared segment. Because the election does not preempt, the team clears the OSPF process on the segment routers inside the change window so HQ becomes DR.

### Verification for the ticket

```text
show ip ospf neighbor
show ip ospf interface brief
show ipv6 ospf neighbor
show ip route ospf
```

`show ip ospf interface brief` shows the state column as DR on HQ's segment interface and P2P on the branch-to-branch link. `show ipv6 ospf neighbor` shows the same neighbors for OSPFv3, identified by router ID.

## Common pitfalls

- **Mismatched masks or timers.** The neighbor never appears; compare `show ip ospf interface` on both ends.
- **Duplicate router IDs**, often after cloning a configuration.
- **Expecting a new DR to take over at once.** The election is not preemptive.
- **Passive interface on a link that needs a neighbor.** No hellos are sent there.
- **OSPFv3 on an IPv6-only router without a router ID.** The process cannot start.

## Exam focus

- Configure single-area OSPFv2 and OSPFv3 with interface commands or network statements.
- List what must match for an adjacency and recognize symptoms of mismatches.
- Explain router ID selection and DR/BDR election, including priority 0 and no preemption.
- Choose between broadcast and point-to-point network types.
- Verify OSPF with neighbor, interface and route commands.

## Summary

- OSPF builds a map of the area and picks lowest-cost paths with SPF.
- Neighbors need matching area, subnet, timers, authentication and MTU, and unique router IDs.
- Router ID: configured value, then highest loopback, then highest interface address.
- On broadcast segments the highest priority, then highest router ID, becomes DR, without preemption.
- Point-to-point network type skips the DR election on two-router links.
