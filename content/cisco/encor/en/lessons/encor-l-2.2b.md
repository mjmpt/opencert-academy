---
id: encor-l-2.2b
exam: encor
exam_version: "v1.2 (blueprint PDF footer 2025 Cisco Systems, Inc.; the Cisco exam page still titles it 'Implementing Cisco Enterprise Network Core Technologies')"
objective_ids: [encor-2.2]
lang: en
title: "GRE and IPsec tunnels for data path virtualization"
summary: "GRE encapsulates inner packets for carriage across an underlay network. IPsec adds confidentiality, integrity and authentication on top of carriage. Tunnel interfaces join a VRF while sources resolve in the underlay. Tunnel MTU must budget for GRE, IPsec and outer IP overhead. Verification proceeds from underlay path to tunnel to tenant routes."
origin: ai-draft
sources:
  - url: https://www.rfc-editor.org/rfc/rfc2784.txt
    title: "RFC 2784, Generic Routing Encapsulation (IETF)"
    checked: 2026-12-10
    expect: ["Generic Routing Encapsulation"]
  - url: https://www.rfc-editor.org/rfc/rfc4301.txt
    title: "RFC 4301, Security Architecture for the Internet Protocol (IETF)"
    checked: 2026-12-10
    expect: ["Security Architecture for the Internet Protocol"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
A manufacturer must carry a private operations segment between two plants over a provider network that the company does not control. A VRF alone cannot cross the provider, and a leased circuit for the segment is too slow to approve. The engineer proposes a GRE tunnel for encapsulation inside an operations VRF, protected where required by IPsec, with keepalive and MTU settings documented for both plants. The review asks how GRE differs from IPsec, how routing runs over the tunnel and what breaks when packet size and fragmentation are ignored.
:::

:::predict Plant A reaches Plant B tunnel source in the underlay and Tunnel10 is up, but a 1470 byte operations packet fails while small pings and the tenant route succeed; which fault domain is best supported?
The tunnel MTU and encapsulation overhead are the leading explanation. Test the effective path MTU and adjust tunnel MTU or TCP MSS deliberately. The working underlay, tunnel state and tenant route make basic reachability a weaker explanation.
:::

## What you need to know

### GRE carries packets inside packets

Generic Routing Encapsulation, GRE, wraps a native packet inside an IP packet so the outer packet can cross networks that do not understand the inner addressing. The tunnel interface on each router owns the inner side, with a source and destination address in the underlay. Routing protocols run over the tunnel interface as if it were a normal point to point link, so the plants exchange routes for the operations segment through the tunnel while the provider sees only outer GRE traffic. GRE by itself provides no encryption and no peer authentication. That plain statement is a frequent exam discriminator: a stem that needs confidentiality must add IPsec or another protection mechanism, while a stem that needs simple any protocol carriage can mark GRE. GRE also supports multicast carriage, which makes it useful for routing protocols that require multicast adjacencies across a unicast provider. The cost is overhead and fragmentation risk, because every inner packet grows by the GRE and outer IP headers. A design that ignores that growth eventually meets packets that fit the LAN and fail on the tunnel path

### IPsec protects the tunnel and the path

IPsec is a framework of security associations that can provide confidentiality, integrity and peer authentication for IP traffic. In tunnel mode, an entire inner IP packet is carried inside an outer IPsec packet, which matches the GRE over IPsec pattern used when a private protocol must also be encrypted. Internet Key Exchange establishes security associations, encryption algorithms transform the payload and integrity algorithms protect it in transit. ESP is the encapsulation security payload normally used for data confidentiality, while AH protects integrity without encryption and sees little modern use for tunnel designs. Exam answers that call IPsec a routing protocol are wrong in an instructive way: IPsec secures packets, and routing protocols still run inside the protected adjacency to exchange prefixes. The pairing order is therefore GRE for carriage semantics, IPsec for protection, routing protocol for reachability and VRF attachment for tenant separation. Removing any layer leaves a named gap: no carriage, no confidentiality, no routes or no tenant isolation

### Tunnel interfaces inside a VRF

A tunnel interface can join a VRF just as a physical interface can. The tunnel source usually sits in the global underlay or in a transport VRF, while the tunnel interface itself forwards inner traffic in the operations VRF. That split is the core of the design and the source of most configuration errors. If the tunnel interface joins the wrong VRF, routes for the operations segment never exchange. If the tunnel source address belongs to the operations VRF, the router may try to resolve the remote tunnel endpoint through the tunnel itself, creating a recursive routing failure. IOS XE configurations avoid recursion by resolving the remote endpoint through the underlay table while inner routes use the tunnel VRF table. Exam output questions test exactly that distinction with show commands for tunnel peers, per VRF routes and interface status. The operational habit is to verify in underlay first order: can each router reach the remote tunnel source through the provider, is the tunnel up with keepalives passing and do inner routes appear in the tenant VRF. Skipping to the inner ping without the underlay checks produces long outages dressed as routing faults

### MTU, fragmentation and keepalives

Outer headers consume MTU budget. A 1500 byte Ethernet path carrying GRE plus IPsec plus outer IP can deliver noticeably less than 1500 bytes of inner payload before fragmentation or drops occur. Designs set the tunnel MTU and TCP maximum segment size deliberately, commonly by reducing tunnel MTU into the mid 1400 byte range for protected tunnels and by using path MTU discovery where the application supports it. Fragmentation is not a free solution: fragments consume router resources, complicate IPsec processing and can fail at firewalls that drop fragments. Keepalives on the tunnel interface detect a silent remote failure faster than a routing adjacency timeout in many designs, at the cost of occasional probe packets. Exam stems signal MTU trouble with large packets failing while small pings succeed, or with application sessions hanging at a consistent size. The correct response adjusts tunnel MTU or MSS and verifies with large packet tests, rather than blaming the routing protocol. Tunnel status up with incorrect MTU is a data path violation, and the objective wording for data path virtualization expects that layer to be named

## How it works in practice

Plant A builds a GRE tunnel toward Plant B, places the tunnel interface in the OPS VRF and protects the provider crossing with an IPsec profile. The fragments below show tunnel addressing, VRF attachment and the verification order used in the change window.

```text
PLANT-A(config)# interface Tunnel10
PLANT-A(config-if)# description OPS to Plant B over provider
PLANT-A(config-if)# ip vrf forwarding OPS
PLANT-A(config-if)# ip address 10.255.10.1 255.255.255.252
PLANT-A(config-if)# tunnel source GigabitEthernet0/0/1
PLANT-A(config-if)# tunnel destination 203.0.113.20
PLANT-A(config-if)# tunnel mode gre ip
PLANT-A(config-if)# ip mtu 1400
PLANT-A# show interfaces Tunnel10 | include line protocol
Tunnel10 is up, line protocol is up
PLANT-A# show ip route vrf OPS 10.70.0.0
Routing entry for 10.70.0.0/24
  Known via "ospf 10", distance 110
  * 10.255.10.2, via Tunnel10
```

The verification order proves each layer separately. The provider path to 203.0.113.20 resolves in the underlay, the tunnel interface reports up in the OPS VRF and the Plant B operations network appears as an OSPF route through Tunnel10. Testing a large ping across the tunnel then validates the MTU setting, while a normal ping alone would have hidden a fragmentation fault. The IPsec protection state is checked on the crypto map or profile counters before user traffic is migrated, because an up GRE tunnel with a failed security association would still expose traffic expectations the design promised to protect.

The rollback note records the dependency chain for the next operator. Removing the tunnel interface from OPS breaks inner routing even though the provider path stays healthy. Changing the tunnel source to an OPS address creates the recursion fault described in the lesson. Raising the tunnel MTU to the physical interface value reintroduces fragmentation during backup traffic. Writing those three warnings beside the configuration converts a copy paste template into a maintainable design, which is the professional habit the exam scenario is testing.

### Comparison

| Layer | Provides | Missing layer symptom |
| --- | --- | --- |
| GRE tunnel | Carriage of inner packets across provider | Inner protocols cannot cross the provider |
| IPsec protection | Encryption, integrity and peer authentication | Traffic crosses the provider unprotected |
| Routing protocol | Exchange of operations prefixes | Tunnel up with no remote routes |
| VRF attachment | Tenant separation inside the router | Operations routes leak to office users |

```oca-lab
{
  "id": "encor-22b-tunnel-mtu-triage",
  "title": "Triage the plant tunnel packet-size fault",
  "type": "branch",
  "start": "path",
  "nodes": {
    "path": {
      "prompt": "Plant A reaches the remote tunnel source, Tunnel10 is up, and the operations route is present. Small pings pass but a 1470 byte packet fails. What should be tested next?",
      "choices": [
        {
          "label": "Reset the tenant routing adjacency",
          "verdict": "avoid",
          "outcome": "An adjacency reset does not explain why only larger packets fail.",
          "explain": "The tenant route is already present and small traffic passes. Preserve routing state while measuring the packet-size limit."
        },
        {
          "label": "Measure the usable tunnel path MTU with controlled packet sizes",
          "next": "adjustment",
          "verdict": "best",
          "outcome": "The evidence isolates packet size across an encapsulated path.",
          "explain": "Underlay reachability, tunnel state and route presence reduce the likelihood of a basic routing failure. Controlled sizing tests confirm the MTU boundary."
        }
      ]
    },
    "adjustment": {
      "prompt": "The measured path limit is below the current tunnel MTU after GRE and IPsec overhead. Which change best addresses the evidence?",
      "choices": [
        {
          "label": "Set a validated lower tunnel MTU and suitable TCP MSS, then repeat large-packet tests",
          "verdict": "best",
          "outcome": "The configured payload budget now accounts for encapsulation overhead.",
          "explain": "Validate with application-relevant packet sizes and confirm that the adjustment works in both directions before the change closes."
        },
        {
          "label": "Raise the tunnel MTU to match the Ethernet interface",
          "verdict": "avoid",
          "outcome": "A larger inner MTU increases the chance of fragmentation or drops.",
          "explain": "The measured path is already below the configured value. Raising it widens the mismatch that produced the observed failure."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- Describing GRE as encryption because the outer packet hides inner addresses from casual inspection.
- Pointing the tunnel source into the same VRF and creating recursive route resolution.
- Leaving tunnel MTU at the physical value and blaming OSPF for large packet failures.
- Running routing over the provider without a tunnel when the inner protocol needs multicast adjacency.
- Verifying only a small ping and never testing a full size packet across the protected tunnel.
:::

:::exam-lens Exam focus
- Assign GRE to carriage, IPsec to protection, routing to reachability and VRF to separation.
- Place tunnel interfaces in a VRF while resolving sources in the underlay.
- Recognize MTU symptoms: small packets pass and large packets fail.
- Verify underlay reachability, tunnel state, tenant routes and large packet delivery in order.
:::

## Case decision lab

## Summary

- GRE encapsulates inner packets for carriage across an underlay network.
- IPsec adds confidentiality, integrity and authentication on top of carriage.
- Tunnel interfaces join a VRF while sources resolve in the underlay.
- Tunnel MTU must budget for GRE, IPsec and outer IP overhead.
- Verification proceeds from underlay path to tunnel to tenant routes.
