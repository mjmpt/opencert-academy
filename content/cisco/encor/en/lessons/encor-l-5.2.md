---
id: encor-l-5.2
exam: encor
exam_version: "v1.2 (blueprint PDF footer 2025 Cisco Systems, Inc.; the Cisco exam page still titles it 'Implementing Cisco Enterprise Network Core Technologies')"
objective_ids: [encor-5.2]
lang: en
title: "Infrastructure ACLs: filtering traffic with ordered statements"
summary: "ACL evaluation stops at the first matching statement in list order. Standard ACLs match source only and extended ACLs match service fields. Inbound and outbound placement decide which packets a list can see. Implicit deny drops unmatched traffic unless an explicit log deny ends the list. Hit counters prove order and placement against live test flows."
origin: ai-draft
sources:
  - url: https://www.rfc-editor.org/rfc/rfc8519.txt
    title: "RFC 8519, YANG Data Model for Access Control Lists (IETF)"
    checked: 2026-12-10
    expect: ["Access Control"]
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
A branch router currently forwards traffic from a guest wireless segment directly to an internal file server because no filter sits between them. The security team asks for infrastructure ACLs that block guest access to management networks, permit return traffic for approved user services and log denied probes. The engineer must write standard and extended ACLs in correct order, place them inbound or outbound with direction in mind and prove the result with hit counters rather than assumptions.
:::

## What you need to know

### ACL statements are evaluated in order until a match

An access control list is an ordered set of permit and deny statements evaluated from top to bottom. The first statement that matches a packet decides its fate and later statements are not consulted for that packet. Every ACL ends with an implicit deny that discards unmatched packets, which is why an explicit deny any at the end is often added for logging clarity. Standard ACLs match source address only and suit coarse source based decisions. Extended ACLs match source, destination, protocol and port fields and suit service specific policy. Named ACLs are easier to maintain than numbered ranges because names state purpose. Exam reading questions reward order discipline: a broad permit placed before a specific deny makes the deny unreachable. The design habit is most specific statements first, general permits next and explicit logging deny last. Hit counters per statement then prove which rule actually governs production traffic. A rule with zero hits during a known test flow is misplaced, misdirected or shadowed by an earlier match

### Placement and direction decide what the ACL sees

An ACL applied inbound on an interface filters packets arriving from that interface before routing. An ACL applied outbound filters packets after the routing decision on the egress interface. The same ACL text therefore produces different coverage in different placements. Infrastructure designs often place extended ACLs inbound on user facing interfaces to discard unauthorized traffic early and outbound near sensitive destinations to catch return paths that bypassed the first filter. Routed ACLs on routers filter Layer 3 packets, while port ACLs on switches can filter Layer 2 frames in VLAN contexts. Exam stems signal placement errors with symptoms such as a rule that should block guest to server traffic but counts no hits because it sits outbound on the guest interface where guest packets leave toward the router rather than arrive. Students should trace one packet through interfaces and directions before writing a single statement. The return traffic question follows immediately: a stateless ACL that permits outbound user requests must also permit return traffic inbound from servers, which is why reflexive ACLs or zone based firewall features exist for stateful return handling in larger designs

### Standard, extended and reflexive filters have different jobs

Standard ACLs answer only which source gets through. They are appropriate for restricting management sources to a VTY line or denying one talkative host, and inappropriate when destination service must be distinguished. Extended ACLs answer source, destination, protocol and port together, which matches infrastructure policy such as permit approved user subnets to the file server on TCP 445 and deny guest traffic to management subnets on all protocols. Time range entries can activate statements during business hours in some designs. Remarks inside named ACLs document business purpose beside groups of statements. Reflexive ACL design creates temporary return entries for outbound sessions, addressing the stateless return problem without opening broad inbound permits. The exam objective wording for infrastructure security at this level centers on ACLs and CoPP, so students should recognize reflexive behavior as a related filtering concept while keeping ordered permit and deny evaluation as the core skill. Output reading connects each concept: show access lists displays per statement hit counts that validate design intent against live flows

### Logging denied traffic without flooding the CPU

Log keywords on deny statements send syslog messages for matching packets, which helps detect scans and policy probes. Unrestricted logging of busy deny traffic can flood syslog servers and consume router resources, so production designs log selected denies at sensitive boundaries and count the rest. The implicit deny cannot log by itself, which is why an explicit final deny with logging appears in auditable templates where volume allows. Exam stems that ask for evidence of blocked probes expect a logging deny statement plus syslog review. Stems that ask only for forwarding behavior expect permit and deny order without logging side effects. Verification generates one packet for each path class: permitted user flow, denied guest flow and denied management probe from an unauthorized source. Hit counters and syslog lines then confirm each class separately. That three flow test is the operational equivalent of reading the ACL as the device evaluates it, top down, in a stated direction

## How it works in practice

The guest segment must lose access to management and file services while office users keep approved access. The IOS XE fragments create a named extended ACL, place it inbound on the guest routed interface and verify hit counters.

```text
BR1(config)# ip access-list extended GUEST-EDGE
BR1(config-ext-nacl)# remark Block management and internal services
BR1(config-ext-nacl)# deny ip 10.90.90.0 0.0.0.255 10.60.0.0 0.0.255.255
BR1(config-ext-nacl)# deny ip 10.90.90.0 0.0.0.255 any eq snmp
BR1(config-ext-nacl)# permit ip 10.90.90.0 0.0.0.255 any
BR1(config-ext-nacl)# deny ip any any log
BR1(config)# interface Vlan90
BR1(config-if)# ip access-group GUEST-EDGE in
BR1# show access-lists GUEST-EDGE
Extended IP access list GUEST-EDGE
 30 permit ip 10.90.90.0 0.0.0.255 any (214 hits)
```

The counter evidence validates placement and order together. Guest internet traffic increments the general permit statement because returns from the internet for guest web sessions follow the permitted any destination path after internal destinations were denied earlier in the list. A guest attempt toward the management network increments the specific deny statement and produces a syslog log line from the explicit final deny only when traffic escapes earlier statements. That distinction lets operators separate expected guest internet use from blocked internal probes during the first week of enforcement.

Office users are tested from their own segment to prove that the guest inbound ACL did not become a global internal block. Their file server sessions show no guest ACL hits because their traffic enters through a different routed interface. The ticket records the directional reasoning in words: the ACL sits inbound on Vlan90 because guest packets arrive there first. That sentence is the documentation future editors need when they later copy the ACL to an outbound interface and quietly break the design.

### Comparison

| ACL element | Decision it controls | Reading proof |
| --- | --- | --- |
| Statement order | First match wins, later statements skipped | Specific deny before general permit |
| Implicit deny | Unmatched packets dropped at list end | Explicit final deny added when logging matters |
| Interface direction | Inbound sees arrivals, outbound sees routed departures | Hit counters appear only in correct placement |
| Log keyword | Denied matches reported to syslog | Probe test creates a timestamped log line |

:::warning Common pitfalls
- Writing a broad permit first and wondering why a later specific deny never counts hits.
- Using a standard source only ACL for a policy that must distinguish destination services.
- Placing an inbound guest filter outbound on the guest interface where packets never arrive.
- Blocking outbound user requests while forgetting stateless return traffic inbound.
- Logging every deny on a busy interface until syslog becomes the incident.
:::

:::exam-lens Exam focus
- Evaluate ACLs from first match through implicit deny in statement order.
- Select standard versus extended fields from the policy requirement in a stem.
- Place ACLs inbound or outbound by tracing one packet through the device.
- Verify with per statement hit counters and a logged explicit final deny.
:::

:::predict A guest portal becomes unreachable after an ACL change. The broad deny precedes the portal permit and its counter increments. What explains the failure?
The deny is the first matching statement. Place a verified narrow permit before it and test the flow.
:::

## Case review and decision evidence

A change ticket requests blocking TCP/22 from a guest subnet while preserving HTTPS access to a management portal. After an ACL update, the portal also becomes unreachable. The ACL has a broad deny before a permit for the portal subnet, and counters increment on that deny. A competing cause is a failed portal service, but a successful connection from a trusted source and the matching deny counter make ordering the stronger explanation. Read the ACL from top to bottom and identify the first matching statement for each flow, including protocol, source, destination, and destination port. Confirm whether the ACL is applied inbound or outbound and on which interface, because direction changes the packet fields observed at that point. Check the implicit deny and test expected allowed flows from the guest network without weakening unrelated restrictions. Add a narrow permit before the broad deny only after confirming the portal destination and required protocol. Keep logging selective because excessive per-packet logging can burden the device. Validate counters and application reachability after the change, then remove temporary diagnostics.

An ACL counter is meaningful only when the matching rule, interface, and direction align with the observed flow. The permit placed after a matching deny cannot restore access.

## Summary

- ACL evaluation stops at the first matching statement in list order.
- Standard ACLs match source only and extended ACLs match service fields.
- Inbound and outbound placement decide which packets a list can see.
- Implicit deny drops unmatched traffic unless an explicit log deny ends the list.
- Hit counters prove order and placement against live test flows.
