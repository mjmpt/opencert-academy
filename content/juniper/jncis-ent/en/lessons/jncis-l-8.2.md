---
id: jncis-l-8.2
exam: jncis-ent
exam_version: "Junos 23.1 (software version listed on the page); news list shows a JNCIS-ENT exam update on 2026-04-13"
objective_ids: [ent-8.2]
lang: en
title: "Configuring and troubleshooting GRE and IP-IP tunnels"
summary: "Configure GRE and IPIP tunnel interfaces in Junos, run routing over them, and troubleshoot endpoint, MTU, and keepalive faults."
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
After the branch tunnel is built, headquarters traffic passes small tests but large transfers stall, and a second tunnel stays up after the far router is powered off. The engineer must configure both tunnel types cleanly, add routing over the tunnels, enable GRE keepalives, and work the fault order from underlay reachability to MTU to route installation.
:::

## What you need to know

### Core ideas for this ticket

**GRE configuration**: GRE uses a gr- physical style tunnel interface with unit, tunnel source, tunnel destination, and family inet addressing, as configured in the concepts lesson. The source is normally a underlay interface address or loopback that stays reachable. Destination is the far tunnel endpoint IP. Junos brings the interface up when a valid source exists, and each logical unit can be a separate tunnel endpoint pair. Source valid, destination reachable, interface up.

**IPIP configuration**: IPIP uses tunnel encapsulation ipip on a logical tunnel interface, with tunnel source and destination statements in the same hierarchy style and family inet addressing on the unit. The outer protocol is 4, overhead is the outer IP header only, and forwarding behaviour mirrors GRE at the routing layer. Platform support for logical tunnel interfaces varies, so the interface style follows the device family in the design. Encapsulation ipip, protocol 4, same routing.

**Keepalive detection**: GRE keepalives under protocols oam gre tunnel interface set keepalive time and hold time, hold at least twice keepalive, sending keepalives to the far endpoint and marking the interface down when replies stop. Default JUNOS keepalive behaviour without configuration leaves dead peers undetected. IPIP has no equivalent keepalive in the base protocol, so designs detect failure through routing protocol hellos over the tunnel instead. GRE keepalives detect dead peers; routing hellos detect IPIP loss.

### How the pieces fit together

**MTU troubleshooting**: Sized pings across the tunnel inner interface, interface MTU settings, and drop counters separate MTU faults from routing faults. Fragmentation at tunnel ingress raises output drops and ICMP fragment needed messages. Lowering inner interface MTU or raising path support fixes payload tests without any routing change. Test with the largest application packet size, not with default pings. Size the test to the application packet.

**Routing over tunnels**: Static routes through tunnel next hops suit fixed branch designs. OSPF, IS-IS, or BGP over the tunnel suit dynamic designs, with the usual adjacency proofs on the tunnel logical interface. Preference decides tunnel paths versus underlay defaults for the same prefix, and recursive resolution depends on underlay routes to endpoints staying installed. A route through the tunnel with no forwarding entry points at endpoint reachability. Routes over tunnels need underlay endpoints first.

**Monitoring commands**: show interfaces gr-0/0/0 and the terse view report tunnel state and counters. show route checks inner prefixes. show protocols oam gre tunnel status, where supported, reports keepalive state. Sized ping with do not fragment options across the inner link proves MTU. Border ACL counters for protocols 47 and 4 prove encapsulation leaves the site as designed. Counters, routes, sized pings close it.

### Reading output and choosing safely

Troubleshoot tunnels in packet order: underlay, encapsulation, inner routing, payload size. Underlay reachability to the tunnel source and destination addresses comes first, because the tunnel logical interface depends on a valid source and a reachable destination before any inner packet moves. Encapsulation proof is interface counters on the gr- interface input and output, plus a packet capture or flow record showing protocol 47 for GRE or protocol 4 for IPIP leaving the underlay. Inner routing proof is show route for the far inner prefix through the tunnel interface or next hop. Payload size proof is a sized ping series across the inner /30, which exposes MTU budgets that small pings hide. Keepalive faults invert the symptom: the interface reports up with zero traffic because GRE without keepalives has no dead peer detection, and Junos keepalive configuration under protocols oam gre tunnel restores detection with keepalive time and hold time values where hold is at least twice keepalive. Record underlay ping, tunnel counters, inner route, and sized ping results in the ticket. Exam options place each symptom at its layer, and the order above matches them.

Apply the distinctions in this order. Source valid, destination reachable, interface up. Encapsulation ipip, protocol 4, same routing. GRE keepalives detect dead peers; routing hellos detect IPIP loss. Size the test to the application packet. When output disagrees with the configuration, trust the layer closest to the symptom and change only that hierarchy, then re-run the same read only command. A committed statement proves intent, protocol state proves operation, and forwarding behaviour proves the user visible result, and the three are not interchangeable.

## How it works in practice

Build the GRE tunnel with a /30 inner link, enable keepalives at 5 seconds with a 15 second hold, add the far inner route, then read tunnel state and the route.

```text
set interfaces gr-0/0/0 unit 0 tunnel source 192.0.2.1
set interfaces gr-0/0/0 unit 0 tunnel destination 192.0.2.2
set interfaces gr-0/0/0 unit 0 family inet address 198.51.100.1/30
set protocols oam gre tunnel interface gr-0/0/0 keepalive-time 5
set protocols oam gre tunnel interface gr-0/0/0 hold-time 15
set routing-options static route 198.51.100.0/30 next-hop 198.51.100.2
show interfaces gr-0/0/0
show route 198.51.100.2 detail
```

Keepalive time 5 with hold time 15 satisfies the hold at least twice keepalive rule and marks the tunnel down promptly when the far router stops answering, which fixes the silent peer symptom without touching routing. The static route through 198.51.100.2 proves inner routing separately from tunnel state: interface up plus route active plus sized ping pass closes all three layers. MTU verification uses sized pings across the /30 and interface drop counters, because small pings pass through tunnels with broken MTU budgets. IPIP designs replace the gr- interface with a logical tunnel interface carrying tunnel encapsulation ipip and rely on routing hellos for failure detection. In the ticket, quote underlay ping, tunnel counters, keepalive state, inner route, and sized ping result. Exam options match each symptom to exactly one of those reads.

### Comparison

| Fault layer | Symptom | First command |
|---|---|---|
| Underlay | Tunnel interface down | Ping endpoint addresses |
| Encapsulation | No counters moving | show interfaces gr- detail |
| MTU | Small pass, large stall | Sized ping across tunnel |
| Dead peer | Up with no traffic | GRE keepalive status |

:::warning Common pitfalls
- **Debugging inner routing while endpoints are unreachable.** Underlay first, always.
- **Testing tunnels with default ping size only.** MTU faults hide under small packets.
- **Enabling keepalive hold below twice keepalive time.** Junos rejects the relationship by design guidance.
- **Expecting IPIP keepalives.** IPIP failure detection comes from routing hellos over the tunnel.
- **Adding tunnel routes with no underlay protection.** Endpoint loss then recurses into the tunnel itself.
:::

:::exam-lens Exam focus
- Decide which Junos hierarchy owns the symptom in this ticket: Source valid, destination reachable, interface up.
- Use the evidence field that proves the step you changed: GRE keepalives detect dead peers; routing hellos detect IPIP loss.
- Reject options that fix the wrong layer when the output points here: Size the test to the application packet.
- Sequence observation, one change, commit, and fresh verification: Counters, routes, sized pings close it.
:::

## Summary

- GRE configuration: Source valid, destination reachable, interface up.
- IPIP configuration: Encapsulation ipip, protocol 4, same routing.
- Keepalive detection: GRE keepalives detect dead peers; routing hellos detect IPIP loss.
- MTU troubleshooting: Size the test to the application packet.
- Routing over tunnels: Routes over tunnels need underlay endpoints first.
- Monitoring commands: Counters, routes, sized pings close it.

:::predict A branch can reach the GRE endpoint and the gr interface is up, yet a 1480 byte inner DF probe fails while a 1200 byte probe succeeds. The route table contains the headquarters subnet through gr-0/0/0. What should the operator test before changing routing?
Treat MTU or path-MTU handling as the leading explanation. Keep the route unchanged while checking tunnel and underlay MTUs, counters, and any ICMP fragmentation-needed response with progressively sized DF probes. The endpoint and installed route evidence already make a missing route less likely.
:::

```oca-lab
{
  "id": "jncis-ent-tunnel-mtu-proof",
  "type": "branch",
  "title": "Separate tunnel MTU from routing",
  "prompt": "Small packets pass through the branch tunnel, but a large application transfer stalls. Use the existing route and probe evidence to isolate the fault.",
  "start": "evidence-first",
  "nodes": {
    "evidence-first": {
      "prompt": "The headquarters route points through gr-0/0/0. A 1200 byte DF probe succeeds, while a 1480 byte DF probe fails and increments tunnel output drops. What should be checked first?",
      "choices": [
        {
          "label": "Replace the headquarters route with a static route to the remote endpoint.",
          "verdict": "avoid",
          "outcome": "The replacement can bypass the intended tunnel.",
          "explain": "A different next hop changes the path under test. It gives no measurement of the effective payload size."
        },
        {
          "label": "Compare inner tunnel MTU and underlay path MTU, then use sized DF probes and counters to set a supported payload size.",
          "next": "resolution",
          "verdict": "best",
          "outcome": "You can locate the packet-size threshold.",
          "explain": "The working small probe and failing large probe follow the same route. Compare measured limits with the extra outer headers."
        }
      ]
    },
    "resolution": {
      "prompt": "The path MTU is 1476 bytes after outer IPv4 and GRE overhead. The application requires 1480 byte inner packets. What is the safe operational resolution?",
      "choices": [
        {
          "label": "Coordinate a supported MTU or application packet-size adjustment, account for encapsulation overhead, then repeat the same sized probe and verify counters.",
          "verdict": "best",
          "outcome": "You can verify a corrected size at the application boundary.",
          "explain": "The required packet is four bytes too large. Test both sides of the measured threshold after the approved adjustment."
        },
        {
          "label": "Enable GRE keepalives because they increase the tunnel payload ceiling.",
          "verdict": "avoid",
          "outcome": "The 1480-byte packet still exceeds the limit.",
          "explain": "A keepalive tests reachability and adds no room for payload inside a GRE packet."
        }
      ]
    }
  },
  "trademark": "Illustrative Junos administration exercise. Juniper and Junos are trademarks of Juniper Networks, Inc. OpenCert Academy is not affiliated with or endorsed by Juniper Networks."
}
```
