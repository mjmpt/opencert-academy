---
id: jncis-l-7.1
exam: jncis-ent
exam_version: "Junos 23.1 (software version listed on the page); news list shows a JNCIS-ENT exam update on 2026-04-13"
objective_ids: [ent-7.1]
lang: en
title: "BGP concepts: operation, message types, attributes overview, and IBGP with EBGP"
summary: "Explain BGP operation between autonomous systems, its message types, the attribute families, and the difference between IBGP and EBGP sessions."
origin: ai-draft
sources:
  - url: https://www.juniper.net/documentation/us/en/software/junos/bgp/topics/topic-map/bgp-peering-sessions.html
    title: "BGP Peering Sessions (Juniper Networks)"
    checked: 2026-12-10
    expect: ["BGP Peering Sessions"]
  - url: https://www.rfc-editor.org/rfc/rfc4271
    title: "RFC 4271, A Border Gateway Protocol 4 (IETF)"
    checked: 2026-12-10
    expect: ["Border Gateway Protocol"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
Two enterprise networks exchange routes over two provider links and the engineer must explain why BGP replaced a static route design, what each BGP message does during session setup and steady state, and how IBGP inside the enterprise differs from EBGP toward providers in header, TTL, next hop, and policy handling.
:::

## What you need to know

### Core ideas for this ticket

**Basic operation**: BGP exchanges network layer reachability information between autonomous systems over TCP port 179. Each speaker advertises prefixes with path attributes, stores multiple paths per prefix, and selects one best path per destination for installation. BGP runs between border routers and, for IBGP, between routers inside one AS that need external routes. Its policy controls make it the inter domain protocol, not a faster IGP. TCP 179 carries path vectors between ASs.

**Message types**: BGP messages are OPEN for session parameters and capabilities, UPDATE for reachability and withdrawals, NOTIFICATION for errors that close the session, and KEEPALIVE for hold timer refresh. OPEN negotiates hold time and capabilities such as route refresh and address families. UPDATE messages bundle NLRI with attributes or list withdrawn prefixes. A notification in logs often names the exact small mismatch that closed a session. Open negotiates, update carries, keepalive sustains.

**Attribute families**: Well known attributes include ORIGIN, AS_PATH, and NEXT_HOP, which every implementation must recognise. Optional transitive attributes such as LOCAL_PREF and MED travel across sessions in defined ways, while optional non transitive attributes such as ATOMIC_AGGREGATE stop at boundaries. Attributes are path metadata, not just route tags, and selection reads them in a fixed order in the next lesson. Attributes carry the path decision data.

### How the pieces fit together

**IBGP operation**: IBGP peers share one AS number. Routes learned from EBGP or redistributed into IBGP keep their AS path unchanged inside the AS, and next hop remains the advertising border address unless policy changes it. IBGP speakers need IGP reachability to next hops and, in the simple model, a full mesh or route reflectors and confederations to avoid loops. Junos groups IBGP peers by cluster and local address for scale. IBGP preserves path inside one AS.

**EBGP operation**: EBGP peers sit in different ASs, usually on directly connected links with TTL 1 externally unless multihop is configured. Routers prepend their own AS number to AS_PATH toward the EBGP peer. Import and export policy at the border filters and sets attributes. Neighbour AS mismatch is the most common setup fault and appears immediately in the OPEN exchange. EBGP crosses AS boundaries and rebuilds path.

**Sessions and hold time**: A BGP session needs TCP reachability to port 179, matching AS configuration for the peer type, and a negotiated hold time from the smaller OPEN value. Keepalives at one third of hold time, by default 60 seconds with a 180 second hold, keep the timer alive. MD5 authentication, TTL security, and maximum prefix limits protect control plane sessions on Junos borders. Hold time is negotiated; keepalives sustain it.

### Reading output and choosing safely

BGP is a path vector protocol that carries reachability plus the attributes needed to judge paths between autonomous systems, and that sentence separates it from every IGP in this course. Inside an AS, IBGP peers distribute provider and external routes to border routers without changing AS path, and the next hop stays the EBGP peer address on a directly connected border link, which is why IGP reachability to that next hop matters. Between ASs, EBGP peers strip and rebuild path attributes at the border, decrement TTL from the familiar 255 initial value at the first hop, and apply import and export policy at the boundary. Session setup is TCP based: BGP listens on port 179, exchanges OPEN messages carrying AS number, hold time, and capabilities, then moves through keepalive and update exchange. Hold timer negotiation takes the smaller value, and keepalive messages keep the session from expiring without carrying routes. Updates carry withdrawn routes and reachable NLRI with attributes, never periodic full table refreshes after the initial exchange. In the ticket, name session type, AS numbers, hold time result, and TCP reachability before debating attributes, because no attribute discussion matters on a blocked session.

Apply the distinctions in this order. TCP 179 carries path vectors between ASs. Open negotiates, update carries, keepalive sustains. Attributes carry the path decision data. IBGP preserves path inside one AS. When output disagrees with the configuration, trust the layer closest to the symptom and change only that hierarchy, then re-run the same read only command. A committed statement proves intent, protocol state proves operation, and forwarding behaviour proves the user visible result, and the three are not interchangeable.

## How it works in practice

Set the local AS, create an internal group with a loopback local address and one IBGP neighbour, create an external group for the provider AS, then read session summaries.

```text
set routing-options autonomous-system 65001
set protocols bgp group ibgp type internal
set protocols bgp group ibgp local-address 192.0.2.1
set protocols bgp group ibgp neighbor 192.0.2.2
set protocols bgp group ebgp-peers type external
set protocols bgp group ebgp-peers peer-as 64500
set protocols bgp group ebgp-peers neighbor 198.51.100.2
show bgp summary
show bgp neighbor
```

The local-address statement on the IBGP group pins the TCP source to the stable loopback 192.0.2.1, so the session survives interface changes, while the EBGP group uses its directly connected neighbour address with peer-as 64500. show bgp summary lists per neighbour state, prefixes received, and hold time, and Established is the only state that carries routes. A mismatch in peer-as for the EBGP side fails the OPEN exchange and appears as a notification or a repeated Idle to Active cycle. Keepalive and hold values in the neighbour detail prove timer negotiation. In the ticket, quote session type, peer AS, state, and prefix counts before discussing selection. Exam scenarios often hide an AS number or local address fault under attribute language, and the summary read exposes it in seconds.

### Comparison

| Item | IBGP | EBGP |
|---|---|---|
| AS numbers | Same AS on both sides | Different AS on each side |
| AS_PATH | Unchanged inside AS | Own AS prepended at border |
| Typical TTL | 255 with IGP paths | 1 on direct links |
| Next hop | Border or policy value | Peer link address by default |

:::warning Common pitfalls
- **Debating attributes on an Idle session.** TCP, AS, and authentication faults clear first.
- **Expecting IBGP to change AS_PATH.** Only the EBGP border prepends the local AS.
- **Forgetting next hop reachability inside the AS.** IBGP routes without IGP paths to next hops stay inactive.
- **Using interface addresses for IBGP locals.** Loopback locals survive link changes.
- **Confusing hold time with keepalive interval.** Keepalives run at a third of the negotiated hold.
:::

:::exam-lens Exam focus
- Decide which Junos hierarchy owns the symptom in this ticket: TCP 179 carries path vectors between ASs.
- Use the evidence field that proves the step you changed: Attributes carry the path decision data.
- Reject options that fix the wrong layer when the output points here: IBGP preserves path inside one AS.
- Sequence observation, one change, commit, and fresh verification: Hold time is negotiated; keepalives sustain it.
:::

:::predict A provider BGP session is Established and receives the expected prefix, but the enterprise route remains inactive because its next hop cannot be resolved. Should you reset the BGP session?
No. Preserve the established session and investigate next-hop reachability in the local routing table, then verify the route becomes active and is installed in forwarding. Established state and a received prefix prove session and UPDATE exchange, while unresolved next hop blocks route usability at a later layer. A reset would repeat healthy session setup without restoring the missing reachability.
:::

## Summary

- Basic operation: TCP 179 carries path vectors between ASs.
- Message types: Open negotiates, update carries, keepalive sustains.
- Attribute families: Attributes carry the path decision data.
- IBGP operation: IBGP preserves path inside one AS.
- EBGP operation: EBGP crosses AS boundaries and rebuilds path.
- Sessions and hold time: Hold time is negotiated; keepalives sustain it.
