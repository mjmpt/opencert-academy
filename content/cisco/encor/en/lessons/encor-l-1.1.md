---
id: encor-l-1.1
exam: encor
exam_version: "v1.2 (blueprint PDF footer 2025 Cisco Systems, Inc.; the Cisco exam page still titles it 'Implementing Cisco Enterprise Network Core Technologies')"
objective_ids: [encor-1.1]
lang: en
title: "Enterprise design principles: tiers, fabric and cloud patterns"
summary: "Two tier designs collapse roles for small sites while three tier designs separate access, distribution and core. Fabric designs automate policy and provisioning but do not remove Layer 2 and Layer 3 forwarding rules. Cloud connected design selects egress per application instead of forcing all traffic to headquarters. Gateway ownership defines the broadcast domain and the Layer 3 boundary. Size, growth and staff skill decide which pattern fits a stem."
origin: ai-draft
sources:
  - url: https://standards.ieee.org/ieee/802.1Q/10323
    title: "IEEE 802.1Q-2022, Bridges and Bridged Networks (IEEE)"
    checked: 2026-12-10
    expect: ["802.1Q-2022"]
  - url: https://www.rfc-editor.org/rfc/rfc791.txt
    title: "RFC 791, Internet Protocol (IETF)"
    checked: 2026-12-10
    expect: ["Internet Protocol"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
A regional retailer with three warehouses and a head office asks why its flat network keeps slowing down whenever a new branch is added. Every site was built as one large routed network with VLANs stretched across buildings, and the help desk tickets mention broadcast storms, slow spanning tree convergence and routers that carry traffic between desktops in the same warehouse. The network lead must propose a design model that separates access, distribution and core roles, explains where switches and routers belong, and shows how a fabric or a cloud managed edge changes the same decisions. The proposal has to be defensible in a change board meeting, not only in an exam answer.
:::

:::predict The retailer has three warehouses, rising east west traffic, repeated broadcast complaints and a small network team; which design choice best bounds failure domains while keeping operations supportable?
A three tier campus is justified if the warehouse blocks and growth require distinct aggregation and core roles; keep gateways and policy at distribution, and validate uplink capacity and operations staffing before rollout. A two tier design remains reasonable for a compact site, but the stated multi-site growth and symptoms make the present flat design a poor fit.
:::

## What you need to know

### Two tier and three tier designs

A two tier design places access switches closest to endpoints and collapses distribution and core functions into a small number of high capacity devices. It suits small campuses because cable runs stay short, the number of routed hops is low and the failure domain is easy to reason about. A three tier design adds a distinct distribution layer between access and core. Distribution devices aggregate access switches, terminate VLANs, apply policy and route between local networks, while core devices focus on fast transit between sites and between distribution blocks. The classic campus teaching point is role separation: access connects hosts, distribution controls traffic and routing policy, core forwards quickly and should not be the place for access lists that inspect every user flow. Neither model is automatically better. The deciding factors are building count, uplink capacity, convergence speed after a failure and the skill level of the team that will operate the result. A two tier answer can fail an exam scenario if the stem adds multiple buildings, east west traffic growth or a requirement for local survivable routing. A three tier answer can also be wrong if the site is tiny and the extra layer adds cost, latency and a second spanning tree boundary without benefit. Fabric designs keep the same physical roles but add a controller and policy model on top, so the engineer describes intent rather than configuring every VLAN by hand

### Fabric and automation aware design

A fabric replaces manually matched VLAN and spanning tree decisions with a control plane that advertises endpoints and applies policy from a central point. The familiar campus example is a software defined access fabric with a control plane node, policy functions and fabric edge, border and control nodes. The exam wording often stays at principle level: a fabric simplifies provisioning, supports segmentation with virtual networks, carries endpoint identity through the network and reduces the need for spanning tree blocking links. That does not remove the underlying Ethernet and IP rules. VLANs still bound broadcast domains, routed uplinks still carry traffic between subnets and physical redundancy still needs a loop free or loop controlled design. The gain is operational: templates push consistent configuration, the controller inventories devices and policy follows a user or device group instead of a single switch port. The risk is concentration: if the controller, its certificates or its database are wrong, many devices inherit the same error at once. Good design answers therefore name both the data path and the management path. When a stem mentions Cisco Catalyst Center, templates or zero touch provisioning, think fabric management. When a stem mentions only fast forwarding and no controller, think traditional tiers and spanning tree

### Cloud connected enterprise design

Modern enterprise design rarely ends at the campus wall. Branches reach applications in public cloud regions, software as a service platforms and central data centers, often over broadband internet circuits rather than private MPLS lines. The design question becomes path selection per application: which traffic goes directly to the internet near the branch, which traffic must return to a central firewall, and which traffic needs a private tunnel for predictable latency or compliance. Two tier and three tier language still describes the local campus, while the wide area edge describes egress choice, tunnel termination and performance monitoring. A direct internet egress reduces latency and backhaul cost for cloud applications but creates new firewall, DNS and identity requirements at every branch. Centralized egress simplifies policy but can add delay and a single traffic choke point. Exam stems signal cloud patterns with words such as software as a service, direct internet access, regional breakout and application aware routing. The correct principle is rarely to force all traffic through headquarters. Instead, match egress to application sensitivity, regulatory needs and measured path quality, then protect the chosen path with authentication, encryption and monitoring

### Design decisions that exam stems test

Most architecture questions reduce to four decisions. First, where does forwarding stay at Layer 2 and where does it become routed at Layer 3. Second, which device owns a broadcast domain and a default gateway. Third, where redundancy sits and what fails over when a link or node fails. Fourth, how policy and management scale when devices are added. A stretched VLAN across buildings keeps one broadcast domain alive across distance, so a loop or broadcast problem gains a larger blast radius. A routed access design ends the broadcast domain at the access switch, gives faster convergence and clearer fault isolation, but needs IP addressing discipline at the edge. A collapsed core can be correct for a small site because fewer devices mean fewer failure points to manage, yet the same design becomes a bottleneck when a distribution failure isolates many access switches. Read every stem for hints about size, growth, failure tolerance and operational staff. The phrase high availability points toward redundant nodes and first hop protocols. The phrase simplified operations points toward a fabric or controller. The phrase local internet breakout points toward cloud egress design. Naming the hint before looking at the options prevents the common trap of choosing the fanciest technology for a simple topology

## How it works in practice

The retailer redesign uses a small campus block at headquarters and a cloud breakout at each warehouse. The IOS XE style checks below show the role checks an engineer runs before drawing the new design: confirm VLAN boundaries, confirm which box is the gateway and confirm that uplinks are routed or trunked on purpose.

```text
HQ-CORE# show vlan brief
VLAN Name   Status    Ports
10   USERS  active    Gi1/0/1 to Gi1/0/12
20   VOICE  active    Gi1/0/13 to Gi1/0/20
99   MGMT   active    Gi1/0/48
HQ-CORE# show ip interface brief
Interface              IP-Address      OK?  Method  Status
Vlan10                 10.10.10.1      YES  manual  up
Vlan20                 10.10.20.1      YES  manual  up
GigabitEthernet1/1     10.255.0.1      YES  manual  up
HQ-DIST# show spanning-tree vlan 10
VLAN0010 is executing the rstp compatible Spanning Tree protocol
Bridge Identifier has priority 4096, sys-id-ext 10
Root Port: Gi1/0/49, Cost 19, Fwd Time 15
HQ-DIST# show ip route 10.40.0.0
Routing entry for 10.40.0.0/24
  Known via "ospf 10", distance 110
  * 10.255.0.2, via GigabitEthernet1/1
```

The output settles the role question. VLAN 10 and VLAN 20 terminate on the core or distribution device that owns 10.10.10.1 and 10.10.20.1, so those addresses are the gateways for their broadcast domains. The warehouse network 10.40.0.0 appears as a routed OSPF entry, which means warehouse traffic crosses a Layer 3 boundary and does not extend the headquarters broadcast domain. That single distinction answers most follow up questions: broadcasts from headquarters users stop at the gateway, warehouse faults stay local, and the wide area design can choose a direct cloud egress per site without stretching Layer 2.

In the change proposal the engineer keeps a collapsed core at headquarters because the building is small, adds routed distribution at the largest warehouse, and places a cloud managed edge router at each branch for direct internet access to approved software as a service applications. The same Layer 2 rules still apply inside each building, and the same Layer 3 rules still apply between buildings. The fabric option is recorded as a future step: a controller would later automate VLAN and policy assignment, but the addressing plan and gateway ownership decided here remain valid after that change. Writing the decisions in that order gives the change board a clear boundary between present work and later automation work.

### Comparison

| Design choice | Where it fits | Main risk to name |
| --- | --- | --- |
| Two tier, collapsed core | One small building or one wiring closet block | Core becomes a bottleneck as access count grows |
| Three tier campus | Multiple buildings with clear distribution blocks | Extra layer adds cost and another failure boundary |
| Fabric campus | Sites that need controller based policy and templates | Controller errors propagate to many devices quickly |
| Cloud breakout edge | Branches using software as a service daily | Local egress needs local firewall and DNS control |

:::warning Common pitfalls
- Stretching one VLAN across buildings because an application was once installed that way, then blaming the application for broadcast problems.
- Placing detailed user access lists on core devices and slowing the transit path that every building shares.
- Choosing a fabric answer for a stem that describes a tiny site with no controller, no policy requirement and no automation goal.
- Forcing all branch internet traffic through headquarters after the stem states that applications now run in regional cloud services.
- Confusing a routed uplink with a trunk because both use Ethernet cables and both can carry many VLANs upstream.
:::

:::exam-lens Exam focus
- Match a site size and failure requirement to a two tier, three tier, fabric or cloud connected pattern.
- Name the device that owns a broadcast domain, a gateway address and a routing boundary in a diagram.
- Decide whether traffic stays local, crosses a router or breaks out directly to a cloud service.
- Recognize controller and template language as fabric design signals rather than traditional tier signals.
:::

## Summary

- Two tier designs collapse roles for small sites while three tier designs separate access, distribution and core.
- Fabric designs automate policy and provisioning but do not remove Layer 2 and Layer 3 forwarding rules.
- Cloud connected design selects egress per application instead of forcing all traffic to headquarters.
- Gateway ownership defines the broadcast domain and the Layer 3 boundary.
- Size, growth and staff skill decide which pattern fits a stem.
