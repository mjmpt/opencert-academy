---
id: encor-l-2.3b
exam: encor
exam_version: "v1.2 (blueprint PDF footer 2025 Cisco Systems, Inc.; the Cisco exam page still titles it 'Implementing Cisco Enterprise Network Core Technologies')"
objective_ids: [encor-2.3]
lang: en
title: "VXLAN overlays: segments, flood and learn and control planes"
summary: "VXLAN carries tenant Ethernet frames inside UDP over an IP underlay. The 24 bit VNI separates tenant segments beyond VLAN scale. Flood and learn discovers endpoints from data plane traffic. EVPN advertises MAC and IP reachability through BGP routes. MTU and underlay reachability remain design prerequisites."
origin: ai-draft
sources:
  - url: https://www.rfc-editor.org/rfc/rfc7348.txt
    title: "RFC 7348, VXLAN (IETF)"
    checked: 2026-12-10
    expect: ["Virtual eXtensible Local Area Network"]
  - url: https://www.rfc-editor.org/rfc/rfc7432.txt
    title: "RFC 7432, BGP MPLS-Based Ethernet VPN (IETF)"
    checked: 2026-12-10
    expect: ["BGP MPLS-Based Ethernet VPN"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
A cloud operations group runs tenant networks across four data center rooms. The rooms share a routed IP underlay, yet tenant broadcast domains must remain separate and virtual machines must move between rooms. The team evaluates VXLAN with a 24 bit segment identifier and asks how endpoint learning works without a control plane, what changes when EVPN carries reachability and how loop prevention differs from spanning tree in a routed fabric.
:::

## What you need to know

### VXLAN carries Layer 2 segments over an IP underlay

VXLAN encapsulates Ethernet frames inside UDP packets so a tenant segment can cross an IP routed underlay between tunnel endpoints, called VTEPs. Each segment carries a VXLAN Network Identifier, VNI, with 24 bits of space, far beyond the 4096 VLAN limit that constrained traditional designs. The underlay routes between VTEP addresses and knows nothing about tenant MAC addresses. Frames enter a VTEP on a local port, receive VXLAN encapsulation tagged with the VNI and exit at the remote VTEP toward the destination port. The exam essentials are those three fields: tenant frame, VNI segment and underlay VTEP address. Multicast or replication mechanisms deliver broadcast, unknown unicast and multicast traffic inside a segment when no better information exists. That flooding behavior explains the limits of the basic design. A loop in the underlay is prevented by routed design rather than spanning tree, because the underlay is Layer 3 between VTEPs. Tenant loops inside a segment still need local controls, and the design must state where those controls live

### Flood and learn endpoint discovery

In the classic flood and learn model, a VTEP learns remote MAC addresses from source addresses seen in encapsulated frames and floods traffic when the destination location is unknown. ARP requests for an unknown host are replicated to peer VTEPs in the segment, and the reply teaches the learning bridge which VTEP owns that host. The model works with no additional control plane and matches the RFC description of VXLAN. Its costs are broadcast replication traffic, ARP suppression absence and slower discovery for quiet hosts. Exam stems that mention unknown unicast flooding, replicated broadcast or learning from data plane frames describe flood and learn. Those stems often contrast it with a control plane that advertises reachability before traffic arrives. Operationally, the learning table on each VTEP resembles a MAC table with VNI context: the same MAC address in two VNIs is two different entries. Naming the VNI as part of the key prevents the error of declaring a MAC move when a host simply exists in another tenant segment. Mobility works because the new VTEP learns the address after the move, and old entries age out or are updated by new traffic

### Control plane VXLAN with EVPN

BGP EVPN adds a control plane to VXLAN fabrics by advertising MAC addresses, IP bindings and segment reachability through BGP route types. Edge devices learn endpoint reachability from EVPN routes instead of waiting for local data plane learning, which supports ARP suppression, better multihoming and faster convergence for moved workloads. Type 2 routes advertise MAC and IP reachability. Type 5 routes advertise IP prefixes over the overlay. Type 1 routes advertise Ethernet segment redundancy information. The exam for this objective stays at concept level, yet the contrast matters: flood and learn discovers by traffic, EVPN discovers by routing advertisements. Data center designs at scale prefer the control plane model because replication lists stay precise and duplicate address detection becomes visible in routing telemetry. Answer selection follows the signal words. A stem that names BGP, route targets or EVPN tenancy points to the control plane model. A stem that names simple learning VTEPs with flooded ARP points to flood and learn. Both carry tenant frames in VXLAN encapsulation, so the encapsulation answer remains VXLAN even when the discovery mechanism differs

### Overlays still need underlay discipline

An overlay does not repeal underlay engineering. VTEP reachability, equal cost routing, MTU budget for the VXLAN and UDP overhead and loop free Layer 3 forwarding remain prerequisites. Encapsulation adds roughly fifty bytes of headers on Ethernet paths, so a design that forwards 1500 byte tenant frames over a 1500 byte underlay without MTU adjustment creates fragmentation or drop faults that look like tenant application failures. Spanning tree has a limited role: tenant segments that extend to legacy access may still need it locally, while the fabric underlay between VTEPs should be routed and loop free by design. Exam traps include calling the underlay a spanning tree domain, forgetting VNI scope when the same MAC appears twice or assuming VXLAN encrypts traffic. VXLAN encapsulation is not encryption. Security separation comes from segment design and the surrounding fabric policy, not from the UDP header. Stating those limits separates a concept answer from a sales answer, and this objective asks for concepts with their working principles

## How it works in practice

Room B hosts a VTEP pair for tenant segment 10010 while the underlay routes between rooms. The checks below confirm VTEP peers, MTU headroom and a learned endpoint entry before a workload migration test.

```text
VTEP-B1# show vxlan vtep
VTEP address 10.255.10.11, state up
NVE interface Tunnel1, source 10.255.10.11
VTEP-B1# show vxlan tunnel
Tunnel to 10.255.10.21 dport 4789 up, encap vxlan
VTEP-B1# show l2vpn evpn vpn instance BLUE
VPN instance BLUE, rd 65001:10010
  VNI 10010, encapsulation vxlan
VTEP-B1# show mac address-table | include 0050.5698.3a10
  vlan 10010  0050.5698.3a10  DYNAMIC 00a0.7101.0101  Gi1/0/5
```

The output separates underlay health from tenant learning. The VTEP state and tunnel line prove that Room B can reach the remote VTEP over UDP port 4789, which is the standard VXLAN destination port in the RFC model. The VPN instance line ties segment identity to VNI 10010, so the MAC entry is read inside that tenant context rather than as a global address. During the migration test the same workload address appears first behind the old VTEP and then behind the new VTEP, and the learning or EVPN advertisement update explains the move without any underlay renegotiation.

The team also verifies MTU with a large tenant frame test before declaring success. Small frames passed during initial tunnel checks, and only the large frame test would have exposed an underlay budget error. That sequence mirrors the GRE lesson while the mechanism differs: encapsulation overhead must be budgeted in every overlay. Recording VNI, VTEP pair, EVPN mode and MTU in the run book gives the next engineer the four facts needed to troubleshoot a tenant segment without rediscovering the design.

### Comparison

| Model | Endpoint discovery | Typical exam signal |
| --- | --- | --- |
| Flood and learn VXLAN | Data plane learning plus broadcast replication | Unknown unicast flooding mentioned |
| EVPN controlled VXLAN | BGP route advertisements for MAC and IP reachability | BGP or route target language in stem |
| Underlay routing | VTEP to VTEP IP reachability | Encapsulation overhead and MTU symptoms |
| Tenant segment | VNI separates Layer 2 domains | Same MAC address valid in two VNIs |

:::warning Common pitfalls
- Treating the VNI as a VLAN value limited to 4096 instead of a 24 bit segment identifier.
- Calling VXLAN encapsulation encryption because tenant frames are not visible in plain form.
- Blaming spanning tree in the routed underlay for a VTEP reachability fault.
- Ignoring encapsulation overhead until large tenant frames fragment across rooms.
- Declaring a MAC conflict when the same address legitimately exists in two VNIs.
:::

:::exam-lens Exam focus
- Describe VTEP encapsulation, VNI segmentation and underlay VTEP reachability.
- Contrast flood and learn discovery with EVPN control plane advertisements.
- Budget MTU for VXLAN and UDP overhead across the underlay.
- Keep tenant segment state separate from underlay routing state during verification.
:::

:::predict A remote site reports that one VLAN cannot reach a shared service after an EVPN change. Route-type output shows the MAC route at one leaf, while the affected host remains silent. Which evidence should you compare next to distinguish a missing remote MAC advertisement from a local access-port learning issue?
Compare the affected leaf MAC table and EVPN MAC/IP route for the exact VLAN and MAC, then check the remote VTEP and route-target import state. A local MAC entry without the remote EVPN route points toward advertisement or import; absence of both points first toward local learning.
:::

## Summary

- VXLAN carries tenant Ethernet frames inside UDP over an IP underlay.
- The 24 bit VNI separates tenant segments beyond VLAN scale.
- Flood and learn discovers endpoints from data plane traffic.
- EVPN advertises MAC and IP reachability through BGP routes.
- MTU and underlay reachability remain design prerequisites.
