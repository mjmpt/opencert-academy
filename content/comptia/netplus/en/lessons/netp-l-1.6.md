---
id: netp-l-1.6
exam: netplus
exam_version: "V9 (N10-009), launched 2024-06-20"
objective_ids: [netp-1.6]
lang: en
title: "Network topologies, architectures and types"
summary: "Physical and logical topologies, three-tier and spine-leaf designs, traffic flow and the common network types from PAN to WAN."
origin: ai-draft
sources:
  - url: https://www.rfc-editor.org/rfc/rfc7348
    title: "RFC 7348, VXLAN (IETF)"
    checked: 2026-11-23
    expect: ["virtual extensible"]
  - url: https://www.ieee802.org/1/pages/802.1w.html
    title: "IEEE 802.1w Rapid Spanning Tree (IEEE)"
    checked: 2026-11-23
    expect: ["spanning"]
  - url: https://csrc.nist.gov/glossary/term/software_defined_networking
    title: "Software-defined networking (NIST CSRC glossary)"
    checked: 2026-11-23
    expect: ["software"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Core switch outage isolates three buildings in a legacy star
A company has outgrown its single closet switch. It now has three floors, a data center with 40 servers and two remote sites. The CIO asks for a design that survives the failure of any one switch, adds capacity without redesign and keeps east-west server traffic fast. The engineer weighs a hierarchical campus design for users against a spine-leaf fabric for servers, and needs to explain the physical and logical layout in terms the board can follow.
:::

## Compare star, mesh, ring, bus, spine-leaf, and WAN topologies

### Physical versus logical topology

The **physical topology** is how devices are cabled. The **logical topology** is how data flows. A star-wired network using a hub is physically a star but logically a bus, because every frame reaches every port. Modern switched Ethernet is a physical and logical star.

| Topology | Description | Strength | Weakness |
|---|---|---|---|
| Star | Every device connects to a central switch | Easy to manage, one failure affects one device | The center is a single point of failure |
| Bus | One shared cable | Cheap, obsolete | One break stops all, collisions |
| Ring | Each device connects to two neighbours | Predictable access (token ring, FDDI, SONET) | A break can isolate nodes unless dual ring |
| Mesh (full) | Every node connects to every other | Highly redundant | Cost and cable count grow as n(n-1)/2 |
| Partial mesh | Some links redundant | Balance of cost and resilience | More planning |
| Hub and spoke | Branches connect to a central site | Simple WAN, central control | Branch traffic crosses the hub, hub is a bottleneck |
| Point to point | Two devices directly | Simple | Not scalable |

A full mesh of 5 sites needs 5 x 4 / 2 = 10 links, and 10 sites need 45.

### Three-tier hierarchical design

Campus networks traditionally use three layers.

- **Access**: connects end devices, provides PoE, VLANs and port security.
- **Distribution**: aggregates access switches, applies policy, routes between VLANs, and connects to the core.
- **Core**: high-speed backbone with no policy, fast and redundant.

A **collapsed core** (two-tier) merges distribution and core for small and medium sites, which is common. Each access switch connects to two distribution switches to remove single points of failure.

### Spine-leaf architecture

Data centers favour a two-tier fabric. Every **leaf** switch connects to every **spine** switch, and servers connect to leaves.

```
        [Spine1]   [Spine2]
        /  |   \  /   |   \
   [Leaf1] [Leaf2] [Leaf3] [Leaf4]
     servers  servers servers servers
```

Any server reaches any other in the same number of hops (leaf, spine, leaf). It scales by adding spines for bandwidth and leaves for ports, and uses equal-cost multipath (ECMP) routing across all spines. Overlays such as VXLAN (RFC 7348) stretch Layer 2 segments over this routed underlay.

### Traffic flows

- **North-south** traffic moves between clients and the data center or Internet (in or out of the site).
- **East-west** traffic moves between servers inside the data center. Virtualization and microservices increased it greatly, which is why spine-leaf (equal path length) replaced three-tier in data centers.

### Network types by scale

| Type | Scope | Example |
|---|---|---|
| PAN | A person's devices | Bluetooth headset |
| LAN | One building or campus | Office Ethernet and Wi-Fi |
| WLAN | Wireless LAN | Office Wi-Fi |
| CAN | Campus | University buildings |
| MAN | A city | Municipal fiber ring |
| WAN | Across cities and countries | MPLS, Internet VPN, SD-WAN |
| SAN | Storage network | Fibre Channel or iSCSI |
| SDWAN | Software-controlled WAN overlay | Branch connections over broadband and MPLS |

Other categories to recognize: **SD-WAN** chooses paths per application over several links, **SASE** combines SD-WAN and cloud security, and **MPLS** is a provider service that forwards by labels with guaranteed paths. A **VPN overlay** runs across the Internet. **Data center interconnect (DCI)** links data centers.

### Redundancy and loops

Redundant links in a Layer 2 network create loops. Spanning Tree (IEEE 802.1D, rapid version 802.1w) blocks some ports to leave a loop-free tree and unblocks them on failure. Routed designs avoid loops with the routing protocol and TTL.

## Select architectures that eliminate single points of failure

For the CIO's requirement the engineer chooses:

1. **Campus (users):** each floor has two access switches in a stack. Each stack has one uplink to each of two distribution switches (a collapsed core). Layer 3 is on the distribution pair with a first hop redundancy protocol.
2. **Data center (servers):** two spines and four leaves. Every leaf has two uplinks (one per spine) at 40 Gbps. Servers dual-connect to two leaves with link aggregation.
3. **Remote sites:** a hub-and-spoke SD-WAN to the head office with two Internet links per site and a path to the cloud.

The spanning tree state shows which uplink is idle on a campus access switch:

```
Switch# show spanning-tree vlan 10
Interface   Role  Sts   Cost  Prio.Nbr Type
Gi1/0/49    Root  FWD   4     128.49   P2p
Gi1/0/50    Altn  BLK   4     128.50   P2p
```

`Gi1/0/50` is blocked (alternate port), so the loop is prevented but the second link is idle until the first fails. In the spine-leaf fabric both uplinks carry traffic at once, which is an advantage of routing over bridging.

Capacity maths for the fabric: with four leaves each having two 40 Gbps uplinks, the leaf has 80 Gbps of uplink. If a leaf has 24 servers at 10 Gbps (240 Gbps), the oversubscription ratio is 240:80 = 3:1. A ratio of 3:1 is acceptable for general workloads, while storage fabrics often aim for 1:1.

### Choosing a design

| Situation | Use |
|---|---|
| Small office, one switch | Star |
| Campus with many floors | Three-tier or collapsed core |
| Data center, heavy server to server traffic | Spine-leaf |
| Many branches, central services | Hub and spoke or SD-WAN |
| Maximum resilience between a few critical sites | Full or partial mesh |

Pair topology diagrams with explicit failover paths and link speeds. A dual-star diagram looks redundant on paper yet fails instantly if both distribution links terminate on the same chassis or power circuit.

:::predict Why do modern data centers favor spine-leaf over classic three-tier trees?
Spine-leaf keeps east-west latency predictable (at most two hops between any two leaves) and scales bandwidth horizontally by adding spine switches.
:::

:::warning Avoid overlooking east-west traffic patterns in virtualized clusters
- **Confusing physical and logical topology.** A hub makes a star behave as a bus.
- **Leaving a single point of failure.** One distribution switch or one WAN link defeats the redundancy elsewhere.
- **Using Layer 2 loops without spanning tree.** A broadcast storm can take down the network in seconds.
- **Ignoring oversubscription.** Too many access ports per uplink causes congestion.
- **Applying three-tier to a data center.** Server-to-server traffic crossing the core creates uneven delay.
- **Using a full mesh for large networks.** The link count rises with the square of the node count.
:::

:::exam-lens Match physical and logical topologies to resilience and traffic flow
- Identify topologies and their failure behaviour from a diagram or description.
- Describe access, distribution and core roles and a collapsed core.
- Explain spine-leaf and why it suits east-west traffic.
- Distinguish LAN, WAN, MAN, PAN, SAN and WLAN, and recognize SD-WAN and MPLS.
- Calculate the number of links in a full mesh.

Key takeaways:

- Star topologies dominate wired LANs and mesh adds resilience at a price.
- Three-tier designs serve campuses, and spine-leaf serves data centers.
- East-west traffic prefers equal-length paths, and north-south traffic crosses the edge.
- Spanning tree blocks redundant Layer 2 paths, routing uses all of them.
- Network types are named by scope, from PAN to WAN.
:::
