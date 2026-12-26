---
id: encor-l-2.3
exam: encor
exam_version: "v1.2 (blueprint PDF footer 2025 Cisco Systems, Inc.; the Cisco exam page still titles it 'Implementing Cisco Enterprise Network Core Technologies')"
objective_ids: [encor-2.3]
lang: en
title: "LISP network virtualization: separating identity from location"
summary: "LISP separates endpoint identity from endpoint location. EIDs stay stable while RLOCs point to the current site. Tunnel routers encapsulate traffic toward the resolved locator. Mapping registration and cache freshness control remote delivery. Address stability is gained without stretching broadcast domains."
origin: ai-draft
sources:
  - url: https://www.rfc-editor.org/rfc/rfc6830.txt
    title: "RFC 6830, The Locator/ID Separation Protocol (IETF)"
    checked: 2026-12-10
    expect: ["Locator/ID Separation Protocol"]
  - url: https://www.rfc-editor.org/rfc/rfc9302.txt
    title: "RFC 9302, LISP Deployment and Use (IETF)"
    checked: 2026-12-10
    expect: ["Locator/ID Separation Protocol"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
A data center group wants to move tenant workloads between sites without renumbering every virtual machine. Current VLAN extensions force the same subnets across distant buildings and spanning tree faults travel with the workloads. The architect proposes LISP mapping between endpoint identifiers and routing locators, with tunnel routers at the edges. The review must explain what an EID is, what an RLOC is, why a mapping system replaces flooding and where LISP stops being the right answer for a small campus.
:::

:::predict A moved workload retains EID 10.80.20.15, the underlay reaches both edge RLOCs, but remote traffic still targets the old site; what should the operator verify?
Verify the authoritative mapping registration and the ingress tunnel router cache entry for the EID. Underlay reachability to both RLOCs does not refresh stale endpoint location state.
:::

## What you need to know

### Identity and location are different facts

The Locator/ID Separation Protocol, LISP, splits an endpoint address into an endpoint identifier, EID, which names the host or workload, and a routing locator, RLOC, which names where that endpoint currently attaches to the network. Traditional IP merges both jobs into one address, so moving a workload to another site often forces a new address or a stretched Layer 2 domain. LISP keeps the EID stable for the workload identity while the mapping system records which RLOC currently reaches it. The exam phrase to recognize is identity to location mapping. A server can keep the same EID after a move, and edge devices update the mapping to the new site locator. That separation is also the conceptual bridge to SD-Access host mobility, although the products and policy features differ. When a stem emphasizes moving without renumbering, stretched subnets causing problems or a central mapping database, think LISP. When a stem emphasizes group based campus policy, think SD-Access. The shared principle is separation. The exam still tests the vocabulary of each objective separately, so naming EID and RLOC roles precisely matters more than naming a vendor feature

### Mapping system and tunnel routers

LISP edge devices are tunnel routers. An ingress tunnel router receives traffic for an EID, asks the mapping system which RLOC currently serves that EID and encapsulates the packet toward the egress tunnel router at that locator. The egress device decapsulates and delivers the native packet to the endpoint. Mapping information can be registered by the authoritative edge for an EID range and resolved on demand by other edges, with caching and time to live values controlling freshness. A map server collects registrations, and a map resolver answers queries in common deployment models. The data plane encapsulation is UDP based LISP header insertion between provider addresses. The exam usually stays at principle level rather than packet field level, but the operational consequence matters: the first packet to an unknown EID may trigger resolution, and stale cache entries can send traffic to a moved endpoint until the mapping updates. Troubleshooting therefore checks registration state, cache entries and resolver reachability before blaming the underlay routing protocol. The underlay still routes RLOC to RLOC. LISP does not replace underlay reachability. It replaces endpoint location discovery that flooding and stretched VLANs used to perform

### Why LISP reduces stretching pressure

Stretching a VLAN or subnet across sites preserves addresses by extending broadcast domains over distance. The cost appears as large spanning tree domains, flooded unknown traffic and slow convergence when links fail. LISP offers the same address stability without extending the broadcast domain, because remote edges reach the EID through encapsulated tunnels toward the current RLOC. Local delivery at the site that owns the endpoint stays local, and remote delivery crosses the underlay as encapsulated traffic between tunnel routers. That model suits workload mobility, multitenancy and site separation where address stability matters more than local broadcast extension. It also introduces dependencies: mapping availability, registration discipline and cache freshness become part of availability design. A small single building network gains little from that machinery because local switching already delivers stable addressing at lower complexity. Exam stems test that judgment by scale. References to multiple sites, workload movement, tenant separation and avoiding VLAN stretching point toward LISP benefits. References to a single Layer 2 domain with a spanning tree loop point toward traditional troubleshooting, not a mapping protocol redesign

### LISP in the curriculum neighborhood

Students meet LISP under network virtualization concepts beside VXLAN. VXLAN also separates tenant traffic from the underlay, but it carries Layer 2 segments over UDP and traditionally learns endpoint locations with flooding unless a control plane is added. LISP starts from an IP mapping model and can carry IP traffic with identity preservation as the central idea. EVPN controlled VXLAN, covered in the next lesson, adds a BGP control plane that advertises endpoint reachability, which narrows the practical gap for data center fabrics. The exam still expects the conceptual contrast: LISP equals EID to RLOC mapping, VXLAN equals segment encapsulation over an IP underlay. SD-Access uses related mapping ideas inside a campus product with policy features. Answering each stem with the vocabulary it presents avoids the trap of blending all overlay technologies into one answer. If the stem names EID, RLOC, map server or map resolver, answer LISP. If the stem names VNI, VXLAN header or flood and learn, answer VXLAN. If the stem names SGT and virtual networks with Catalyst Center roles, answer SD-Access. Precision about the named mechanism is a scoring skill in this objective family

## How it works in practice

The pilot places tunnel routers at two data center edges. The IOS XE style output below shows mapping registration and cache state so the team can prove that a moved workload keeps its EID while its locator changes.

```text
DC1-TR# show lisp site
Site name       EID prefix        RLOC
SITE-A          10.80.10.0/24     198.51.100.11
DC1-TR# show lisp mapping-cache 10.80.20.15
Mapping-cache entry: 10.80.20.15/32
  Locator          Priority  Weight  State
  198.51.100.22  1         100     up
  Map-cache TTL: 3600  Positive cache hits: 412
DC1-TR# show lisp database
Instance ID 4096, Site SITE-A
  10.80.10.0/24, uptime 3d02h, RLOC 198.51.100.11
```

The output proves the identity decision separately from the underlay. The site registration shows which edge owns the EID prefix, and the mapping cache shows the current RLOC that ingress tunnel routers will use. When the workload moves in the test, the EID prefix stays in the database while the locator changes to the receiving site. Traffic from the remote edge follows the new mapping after cache refresh, without any host renumbering and without extending a broadcast domain between buildings. The verification commands also expose the operational dependency: if registration stops, stale cache entries eventually expire and remote delivery fails even though the underlay between sites remains healthy.

The pilot report records that boundary as a design limit rather than a product flaw. Mapping servers need redundant registration paths, cache timers need review for mobile workloads and monitoring needs to alarm on registration age. Those controls replace the spanning tree and flooding controls that a stretched design would have required. The exam expects the same trade statement: LISP preserves identity across locations at the cost of a mapping system that must itself be operated carefully.

### Comparison

| LISP term | Meaning in one line | Wrong pairing to avoid |
| --- | --- | --- |
| EID | Endpoint identifier that stays with the workload | Calling the site RLOC an EID |
| RLOC | Routing locator for current attachment site | Treating the RLOC as the tenant identity |
| Map server | Collects registrations from edges | Forwarding user packets between sites |
| Tunnel router | Encapsulates toward the resolved RLOC | Making the final routing decision for the underlay |

:::warning Common pitfalls
- Calling the EID a locator because packets are addressed to it inside the tunnel.
- Blaming underlay routing when a stale mapping cache sends traffic to the old site.
- Proposing LISP for a single switch fault that spanning tree troubleshooting would solve.
- Assuming mapping eliminates the need for reachable provider addresses between edges.
- Blending LISP answers with VXLAN segment identifiers when the stem names EIDs and RLOCs.
:::

:::exam-lens Exam focus
- Define EID as stable identity and RLOC as current locator.
- Describe map registration, resolution, caching and encapsulation by tunnel routers.
- Explain workload movement without renumbering or VLAN stretching.
- Name the mapping system as an availability dependency to operate and monitor.
:::

## Summary

- LISP separates endpoint identity from endpoint location.
- EIDs stay stable while RLOCs point to the current site.
- Tunnel routers encapsulate traffic toward the resolved locator.
- Mapping registration and cache freshness control remote delivery.
- Address stability is gained without stretching broadcast domains.
