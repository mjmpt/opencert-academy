---
id: ccst-l-6.1
exam: ccst-net
exam_version: "objective domain PDF 'CCST Networking Objective Domain' (version and date not stated in the PDF)"
objective_ids: [ccst-6.1]
lang: en
title: "How firewalls filter traffic"
summary: "Describe how firewalls operate to filter traffic using deny and permit rules, blocked ports and protocols, and stateful inspection."
origin: ai-draft
sources:
  - url: https://www.rfc-editor.org/rfc/rfc4251.txt
    title: "SSH Protocol Architecture (RFC 4251)"
    checked: 2026-12-09
    expect: ["Secure Shell", "transport layer"]
  - url: https://www.rfc-editor.org/rfc/rfc8446.txt
    title: "Transport Layer Security Protocol Version 1.3 (RFC 8446)"
    checked: 2026-12-09
    expect: ["Transport Layer Security", "TLS 1.3"]
  - url: https://learn.microsoft.com/en-us/windows-server/administration/windows-commands/ping
    title: "ping (Windows Commands)"
    checked: 2026-12-09
    expect: ["Internet Control Message Protocol", "ping"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A branch office can browse vendor sites and receive mail, yet a technician cannot open the file server share and an internet scan reports a silent host. One firewall explains all three behaviours through lists of permits and denials applied to addresses, ports, and protocols. Firewalls are policy engines sitting on paths. Understanding rule order, stateful return handling, and common blocked ports turns mysterious partial connectivity into a readable policy conversation. Entry level staff rarely write production rules, but every ticket needs firewall evidence gathered cleanly.

## What you need to know

### Rules, order, and default posture

A firewall evaluates packets or flows against an ordered rule list. Each rule matches conditions such as source and destination addresses, ports, protocols, applications, time schedules, and user identity in modern platforms. The first matching rule decides permit or deny unless later logging rules also fire. An implicit deny at the end refuses everything unmatched. Explicit deny rules placed before permits can shadow intended allows, a classic configuration error where a broad deny silently wins over a narrow permit written below it.

Rule design follows least privilege. Permit only required flows between named zones for named services. Log denies at the perimeter during incidents. Review rules for unused objects and any to any permits that accumulated during emergencies. Change records name business purpose, owner, and expiry for temporary openings. Shadowed rules, overlapping objects, and forgotten test permits are audit staples. Entry level evidence includes rule numbers when a firewall administrator asks, never guessed ports offered as facts.

Zones describe trust levels. Internet facing interfaces sit in untrusted zones. User LANs sit in inside zones. Server segments sit in protected zones with narrower permits. Management networks sit apart again. A packet crossing zones meets policy. A packet inside one zone on one switch meets no firewall at all. Firewall blame therefore requires path knowledge. Intra VLAN traffic that never crosses a routed boundary cannot be a firewall decision.

### Ports, protocols, and stateful return traffic

Transport ports name services. Blocking outbound TCP port 25 breaks direct mail submission from workstations while browser traffic on port 443 flows. Blocking inbound TCP port 3389 stops internet RDP attempts while VPN carried RDP inside the tunnel works. Protocol blocks go beyond ports. IPsec protocol numbers, ICMP types, and ESP or AH carefully encapsulated traffic each need explicit handling in older designs. UDP based VPNs and voice media suffer when only TCP habits shape the rule set.

Stateful firewalls track conversations. An outbound permitted request creates state that admits reply packets matching the flow even though no inbound rule opens the server. Unsolicited inbound packets without state meet the implicit deny and vanish. NAT state often lives beside firewall state on edge devices. Stateful behaviour explains home network safety illusions and the need for port forwarding or VPN for inbound services. Stateless packet filters forward each packet on its own headers and struggle with return traffic policy.

Application layer firewalls and next generation platforms inspect deeper payloads, identities, and threat signals. They can permit port 443 only for approved web categories, apply intrusion prevention signatures, and log user identity from directory integration. Depth increases policy power and false positive risk. Entry level interpretation still starts with addresses, ports, direction, and rule order before application verdicts. Most partial connectivity stories resolve at that shallow layer.

### Reading blocked evidence without superstition

Symptoms separate by service. One application fails while others pass suggests port or protocol policy. Everything remote fails while local traffic works suggests gateway, tunnel, or upstream path policy. Name resolution failure with address success suggests DNS port or resolver policy. Ping silence with working services suggests ICMP filtering by design. Each pattern routes the ticket to the firewall administrator with precise flow tuples: source, destination, protocol, port, direction, and time.

Logs beat opinions. Firewall session logs record permits and denies with rule identifiers. A deny log line naming the exact rule closes arguments about which device blocked a flow. Absence of any log line for a flow suggests the path never crossed that firewall. NAT translation logs add address mapping evidence at edges. Clock synchronisation across devices makes log correlation through time possible. Paste tuples and timestamps into escalations verbatim.

Temporary test permits follow change discipline. Open the narrowest flow for the shortest window with an owner and expiry. Retest the original flow. Remove the permit and confirm removal in logs. Permanent any any openings installed during outages return as tomorrow vulnerabilities when nobody owns their removal. Exam answers reward narrow, logged, expiring rules over broad permanent holes in every scenario wording that permits a choice.

## How it works in practice

Prove rule behaviour with bounded echo tests and service tests from Windows. Echo silence beside working web traffic demonstrates ICMP policy rather than server death.

```
Windows flow tests
ping 192.168.20.1
ping 10.30.5.25
nslookup fileserver

Flow tuple for escalation
Source PC 192.168.20.44 to server 10.30.5.25
TCP destination port 445 at incident time
Result: timeout, gateway replies normal
Request: firewall log line for tuple
```

Gateway echo success proves local path. Remote echo silence is weak evidence under ICMP filtering traditions. The escalation tuple names protocol and port so logs can confirm a deny or absence of routing. nslookup success clears DNS from suspicion. The browser or share retest after a ruled permit closes the loop. Evidence order respects every layer the firewall might inhabit.

| Rule element | Example | Effect | Ticket clue |
| --- | --- | --- | --- |
| Permit narrow flow | LAN to server TCP 445 | Named service opens | Works after ruled change |
| Deny before permit | Broad deny shadows narrow allow | Intended flow stays blocked | Rule number in logs |
| Implicit deny | No match at list end | Unsolicited inbound drops | State covers replies only |
| Zone crossing | Internet to server segment | Policy applies at boundary | Intra VLAN flow exempt |

## Common pitfalls

- Blaming a firewall for intra VLAN traffic that never crosses it.
- Opening any to any permits during outages without expiry.
- Reading ping silence as total path failure.
- Writing broad denies above narrow permits and hunting ghosts.
- Escalating without source, destination, protocol, port tuple.

## Exam focus

- First match wins in ordered rule lists.
- Implicit deny closes unmatched traffic.
- Stateful firewalls admit replies to permitted flows.
- Ports name services in policy tuples.
- Zones define where policy applies.

## Summary

- Partial failures usually mean partial permits.
- Log lines identify decisive rules by number.
- Narrow expiring test permits beat permanent holes.
- ICMP silence is policy compatible evidence.
- Tuples and timestamps make escalations actionable.
