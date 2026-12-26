---
id: jncis-l-8.1
exam: jncis-ent
exam_version: "Junos 23.1 (software version listed on the page); news list shows a JNCIS-ENT exam update on 2026-04-13"
objective_ids: [ent-8.1]
lang: en
title: "IP tunneling concepts: GRE and IP-in-IP applications and considerations"
summary: "Explain when GRE and IPIP tunnels fit, how encapsulation changes headers and MTU, and the security and routing considerations for each."
origin: ai-draft
sources:
  - url: https://www.juniper.net/documentation/us/en/software/junos/interfaces-encryption/topics/topic-map/configuring-gre-tunnel-interfaces.html
    title: "Configuring GRE Tunnel Interfaces (Juniper Networks)"
    checked: 2026-12-10
    expect: ["Configuring GRE Tunnel Interfaces"]
  - url: https://www.rfc-editor.org/rfc/rfc2784
    title: "RFC 2784, Generic Routing Encapsulation (IETF)"
    checked: 2026-12-10
    expect: ["Generic Routing Encapsulation"]
  - url: https://www.rfc-editor.org/rfc/rfc2003
    title: "RFC 2003, IP Encapsulation within IP (IETF)"
    checked: 2026-12-10
    expect: ["IP Encapsulation"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A branch must reach headquarters servers across the public internet and a partner network must exchange routing over a link with no physical path. The engineer must choose between GRE and IPIP, explain what each tunnel does to packet size and headers, and name the limits: no encryption, MTU and fragmentation behaviour, and the need for routing over the tunnel.
:::

## What you need to know

### Core ideas for this ticket

**GRE fundamentals**: Generic Routing Encapsulation, RFC 2784, wraps a packet in a GRE header plus a new outer IP header, protocol 47. The GRE header carries a protocol type field identifying the inner payload. Junos GRE tunnel interfaces are gr- logical interfaces with tunnel source and destination statements, addressed like ordinary routed interfaces once up. GRE keepalives on Junos detect dead tunnel endpoints, because a tunnel interface otherwise stays up while the far end is silent. GRE adds GRE header plus outer IP, protocol 47.

**IPIP fundamentals**: IP encapsulation within IP, RFC 2003, wraps an IP packet in a new outer IP header with protocol 4 and no extra GRE header. Junos expresses IPIP as tunnel encapsulation ipip on a logical tunnel interface, typically an lt, mt, or gr style logical interface depending on platform, with source and destination endpoint addresses. The design is leaner than GRE and carries IP only. IPIP adds outer IP only, protocol 4.

**Applications**: Tunnels join networks across underlays that cannot carry the inner traffic directly: branch to headquarters over internet transit, routing protocol exchange between sites with no physical link, carrying multicast or non routed protocols inside GRE, and lab or migration overlays. The tunnel makes two routers neighbours at the logical layer while the underlay handles physical transport. Tunnel endpoints must be reachable in the underlay before any inner routing works. Tunnel endpoints first, inner routing second.

### How the pieces fit together

**MTU and fragmentation**: Every encapsulation byte reduces the inner MTU budget. GRE overhead is commonly budgeted at 24 bytes for outer IP plus GRE header without options, IPIP at 20 bytes for outer IP, and operators leave headroom or set tunnel interface MTU deliberately. Inner packets larger than the budget fragment at the tunnel ingress or drop when DF is set and PMTUD fails. Exam arithmetic questions add header sizes to inner packet sizes against path MTU. Overhead eats inner MTU; budget it.

**Security considerations**: GRE and IPIP provide no confidentiality, integrity, or authentication by themselves. Anyone on the underlay path can read inner payloads and inject packets toward tunnel endpoints where filters allow. Junos designs pair tunnels with IPsec for protected transport, or restrict tunnel endpoint reachability and filter by protocol 47 or 4 at borders. inner routing protocols over tunnels inherit the exposure unless protected. Tunnels encapsulate; they do not encrypt.

**Routing over tunnels**: Once the tunnel logical interface is addressed, normal routing runs over it: static routes for simple designs, IGP adjacencies for dynamic designs, BGP for policy control. Point to point tunnel links suit /30 addressing, Junos tunnel interfaces support keepalive detection for GRE, and route preference decides tunnel versus underlay paths for the same prefix. A tunnel that passes ping but carries no routes has an addressing or routing layer fault, not an encapsulation fault. Address the tunnel, then route over it.

### Reading output and choosing safely

Push one packet through each tunnel design and the differences stop being vocabulary. With GRE, the router inserts a new outer IP header and a GRE header carrying protocol type, then forwards the inner packet across the underlay. With IPIP, the router inserts only a new outer IP header with protocol 4, because the inner packet already is IP. Both designs shrink the effective MTU for inner traffic by the encapsulation overhead, so inner packets near the path MTU fragment or drop when the DF bit and tunnel MTU interact badly. GRE adds keepalive and key options on Junos and can carry non IP protocols in principle, which suits multiprotocol or legacy designs. IPIP is leaner and simpler where only IP rides. Neither tunnel encrypts or authenticates by itself, so application data crosses the underlay in clear inside a header, and security sensitive designs pair tunnels with IPsec or accept the exposure deliberately. Routing still runs over the tunnel logical interface: static routes, OSPF, IS-IS, or BGP sessions form across the tunnel addresses, and underlay reachability to tunnel endpoints must exist first. In the ticket, state inner protocol, outer endpoints, MTU budget, and the routing protocol on the tunnel. Exam options swap GRE header, IPIP protocol number, and encryption claims, so separate encapsulation from security every time.

Apply the distinctions in this order. GRE adds GRE header plus outer IP, protocol 47. IPIP adds outer IP only, protocol 4. Tunnel endpoints first, inner routing second. Overhead eats inner MTU; budget it. When output disagrees with the configuration, trust the layer closest to the symptom and change only that hierarchy, then re-run the same read only command. A committed statement proves intent, protocol state proves operation, and forwarding behaviour proves the user visible result, and the three are not interchangeable.

## How it works in practice

Configure a GRE tunnel interface with local and remote endpoints and a /30 inner address, address the underlay interface, then read tunnel state.

```text
set interfaces gr-0/0/0 unit 0 tunnel source 192.0.2.1
set interfaces gr-0/0/0 unit 0 tunnel destination 192.0.2.2
set interfaces gr-0/0/0 unit 0 family inet address 198.51.100.1/30
set interfaces ge-0/0/0 unit 0 family inet address 192.0.2.1/30
show interfaces gr-0/0/0
show interfaces terse | match gr-0
```

The gr-0/0/0 logical interface exists only when the tunnel source address is valid and reachable, which is why the underlay interface addressing matters in the same change. The inner /30 gives the two tunnel ends a routed link for static routes or an IGP adjacency. MTU for inner traffic must allow for outer IP plus GRE overhead, commonly budgeted at 24 bytes, and test packets sized near the path MTU prove the budget during the window. show interfaces gr-0/0/0 reports tunnel state, input and output packet counts, and drops that reveal fragmentation or endpoint faults. IPIP follows the same endpoint logic with tunnel encapsulation ipip on its logical interface and protocol 4 overhead of 20 bytes. In the ticket, separate underlay reachability, tunnel state, inner routing, and payload tests as four proofs. Exam options credit only the proof matching the symptom layer.

### Comparison

| Item | GRE | IPIP |
|---|---|---|
| Outer protocol | 47 with GRE header | 4 with outer IP only |
| Inner payload | IP and other protocols | IP only |
| Junos interface | gr- tunnel interface | Logical tunnel interface |
| Encryption | None by itself | None by itself |

:::warning Common pitfalls
- **Expecting GRE or IPIP to encrypt.** Both expose inner payloads on the underlay path.
- **Forgetting MTU headroom.** Large inner packets fragment or drop while small pings pass.
- **Routing before tunnel endpoints resolve.** Inner adjacencies cannot form over an unreachable tunnel.
- **Confusing protocol 47 with protocol 4.** GRE is 47; IPIP encapsulation is 4.
- **Leaving keepalives off GRE where dead peers matter.** The interface stays up into a silent far end.
:::

:::exam-lens Exam focus
- Decide which Junos hierarchy owns the symptom in this ticket: GRE adds GRE header plus outer IP, protocol 47.
- Use the evidence field that proves the step you changed: Tunnel endpoints first, inner routing second.
- Reject options that fix the wrong layer when the output points here: Overhead eats inner MTU; budget it.
- Sequence observation, one change, commit, and fresh verification: Address the tunnel, then route over it.
:::

## Summary

- GRE fundamentals: GRE adds GRE header plus outer IP, protocol 47.
- IPIP fundamentals: IPIP adds outer IP only, protocol 4.
- Applications: Tunnel endpoints first, inner routing second.
- MTU and fragmentation: Overhead eats inner MTU; budget it.
- Security considerations: Tunnels encapsulate; they do not encrypt.
- Routing over tunnels: Address the tunnel, then route over it.

:::predict An IP payload of 1472 bytes crosses the underlay, but the same payload stalls inside a GRE tunnel. The outer path MTU is 1500, the outer IPv4 header is 20 bytes, and the GRE header is 4 bytes with no options. What is the tunnel payload ceiling, and what evidence distinguishes this from a missing inner route?
The nominal inner packet ceiling is 1476 bytes, so a 1500 byte inner packet cannot fit without fragmentation or a smaller configured tunnel MTU. Check route installation separately, then use a DF sized probe and interface counters or ICMP fragmentation-needed evidence. A valid route does not remove encapsulation overhead.
:::
