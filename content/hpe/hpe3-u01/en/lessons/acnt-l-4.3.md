---
id: acnt-l-4.3
exam: hpe3-u01
exam_version: "Exam Preparation Guide Revision 6 (date shown as 'January 0001' in the PDF footer, to confirm)"
objective_ids: [u01-4.3]
lang: en
title: "MAC tables, ARP and address resolution"
summary: "Switches learn MAC to port mappings per VLAN. Hosts use ARP to map IP to MAC on the local link. Both artefacts are timed caches and can go stale. Remote traffic needs the gateway MAC, not the server MAC. Verify host resolution first, then switch forwarding."
origin: ai-draft
sources:
  - url: https://www.rfc-editor.org/rfc/rfc826.txt
    title: "RFC 826, Ethernet Address Resolution Protocol (IETF)"
    checked: 2026-12-09
    expect: ["Ethernet Address Resolution Protocol"]
  - url: https://standards.ieee.org/ieee/802.3/6047/
    title: "IEEE 802.3, Ethernet (IEEE)"
    checked: 2026-12-09
    expect: ["Ethernet"]
  - url: https://www.rfc-editor.org/rfc/rfc4861.txt
    title: "RFC 4861, Neighbor Discovery for IP Version 6 (IETF)"
    checked: 2026-12-09
    expect: ["Neighbor Discovery"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
After a desk move, a PC cannot reach the printer that worked yesterday, although the link light is on. The MAC table on the access switch still points the printer address at the old port, while the PC ARP cache holds a stale entry built before the move. Two small tables, one on the switch and one on the host, explain a fault that looks physical but is really about learned addresses going stale.
:::

## What you need to know

### MAC address tables on switches

Each switch maintains a MAC address table, also called a forwarding table or CAM table, mapping MAC address plus VLAN to outgoing port. Entries are learned dynamically from source addresses of arriving frames and aged out after an inactivity timer, commonly five minutes by default on many platforms, though exact values vary. Static entries can pin a critical server to a port where policy demands it. The table is per switch, so the same host appears in different tables with different port views. Reading the table answers where the switch believes a host lives. A missing entry means the next frame to that host floods. A wrong port entry after a move means frames go to the empty port until ageing or a new source frame corrects the entry. Exam stems use the table to ask forwarding outcomes. Given a table showing a MAC on port 5, a frame to that MAC exits port 5. Given no entry, the frame floods in the VLAN. Given an entry on the ingress port, the frame is filtered.

### ARP: mapping IP to MAC on a link

ARP resolves an IPv4 address to a MAC address on the local link. A host that needs the MAC for a target IP first checks its ARP cache. On a miss, it broadcasts an ARP request asking who owns that IP and telling its own IP and MAC. The owner replies with a unicast ARP reply carrying its MAC address. The requester caches the pair with a timer and can then frame packets to that host. ARP is layer 2 and 3 glue: broadcast at layer 2, IP based at layer 3, and strictly link local. The default gateway is the usual ARP target for off subnet traffic, because the host only needs the MAC of the next hop, not of the distant server. Gratuitous ARP announces a changed address or failover. IPv6 replaces ARP with Neighbor Discovery, using ICMPv6 neighbour solicitation and advertisement messages plus link local multicast instead of broadcast. Exam stems pair the two tables naturally: ARP cache on the host, MAC table on the switch.

### Caches, timers and stale entries

Both tables are caches, and caches go stale. Switch MAC entries age out when a host goes quiet, then relearn from the next frame it sources. Host ARP entries expire sooner, often minutes, then revalidate. Stale entries cause characteristic faults. A moved printer keeps an old switch entry until relearned. A failed interface replaced with a new MAC leaves hosts ARPing for a dead address. Duplicate IP addresses produce duelling ARP replies and flapping reachability. Clearing caches is a legitimate diagnostic step: clear the ARP cache on the host or wait out the timer, then watch fresh requests and learn the correct mapping. Security features such as dynamic ARP inspection exist because ARP itself trusts replies blindly. For the exam, the durable facts are request broadcast, reply unicast, cache with timer, link local scope, and gateway MAC used for remote destinations. A stem showing an incomplete ARP entry usually means no reply arrived, pointing at layer 2 or VLAN trouble.

### Reading a table like an engineer

Treat every table row as a claim to verify. In a MAC table, check the VLAN, the MAC and the port together. A correct MAC on the wrong VLAN port still fails delivery. In an ARP cache, check the IP, the MAC, the interface and the entry type. A gateway MAC that matches no switch port suggests a wrong gateway setting. Cross check with show commands: the switch MAC table, the host ARP cache, and LLDP neighbours for physical truth. Worked exam style: host 192.168.20.10 has ARP entry for gateway 192.168.20.1 mapping to MAC G. The switch table shows MAC G on the uplink port. Conclusion: resolution and forwarding agree, so any failure sits higher. Reverse the facts, the uplink port shows a different MAC, and the gateway setting becomes the prime suspect. Tables let you prove or refute a layer before touching higher layers, which is why fundamentals questions feature them so heavily.

## How it works in practice

The desk move fault is traced through both tables. The output below is the evidence the technician collects before touching the printer.

```text
Host ARP cache (before fix)
 192.168.20.1  -> MAC G1  (gateway, correct)
 192.168.20.45 -> MAC P1  (printer at old desk)

Switch MAC table (before fix)
 VLAN 20  MAC P1  port 4   (printer old port, stale)
 VLAN 20  MAC G1  port 24  (gateway uplink)

Checks and results
 ping gateway        -> works (ARP and MAC agree)
 ping printer by IP  -> ARP correct, switch floods
 move printer, send one frame -> switch relearns P1 on port 9
 ping printer again  -> works
Rule: verify IP to MAC on the host,
then MAC to port on the switch
```

The gateway worked throughout, which cleared routing and the uplink. The printer fault lived in the switch table pointing at an empty port. One outbound frame from the moved printer retaught the switch and the fault cleared without any reconfiguration. That is cache behaviour working as designed, and recognising stale learned entries prevents needless hardware swaps during moves.

### Comparison

| Item | Lives on | Maps | Expiry behaviour |
| --- | --- | --- | --- |
| MAC address table | Switch | MAC plus VLAN to port | Ages after inactivity, relearns on frames |
| ARP cache | Host | IPv4 address to MAC | Times out in minutes, re ARPs on demand |
| Neighbor cache | IPv6 host | IPv6 address to MAC | Reachable then stale states per RFC 4861 |
| Static entry | Switch or host, manually set | Fixed mapping by policy | Stays until changed or cleared |

Two stage resolution: host converts IP to MAC, switch converts MAC to port. Faults can hide in either stage.

### Two caches, two different claims
A warehouse handheld can reach its gateway but not a label printer after an address reservation change. The host ARP table maps printer IP to MAC P-old. On the access switch, P-old is absent, while P-new is learned on the printer port in the correct VLAN. One technician suspects the switch has forgotten the printer. Another suspects an IP conflict. The switch evidence shows the new physical address is arriving on the expected port. The host cache still claims the printer IP belongs to the old address, so stale ARP is the leading explanation. An IP conflict remains possible if another device is answering, but there is no second MAC reply in the capture.

The two tables answer different questions. ARP maps a local IPv4 address to a MAC address. The switch forwarding table maps a source MAC plus VLAN to an outgoing port. Neither table alone proves end-to-end application health. For an off-subnet destination, the host resolves the gateway IP to the gateway MAC, then sends the IP packet toward that next hop. It does not ARP for a distant printer address. This is why a correct route can still fail if local gateway mapping or VLAN forwarding is wrong.

The technician records old and new mappings, clears the stale host entry using the supported endpoint procedure, and triggers a new request. The reply maps printer IP to P-new. A switch lookup now shows P-new on the expected port, and a print test succeeds. If the host received replies from both P-old and P-new, the next investigation would focus on duplicate IP ownership or intentional failover, not repeated cache clearing. For IPv6, Neighbor Discovery provides neighbor mapping and reachability state rather than ARP. Capture request and response, check VLAN, and compare the host cache with the switch table. Preserve timestamps because dynamic entries can age or change during the test.

:::warning Common pitfalls
- Blaming routing when the ARP cache or MAC table holds the stale entry.
- Expecting ARP to resolve addresses on remote subnets instead of via the gateway MAC.
- Forgetting that unknown MAC entries cause flooding, not drops.
- Ignoring VLAN in MAC table rows while checking ports.
- Replacing a moved printer before checking what the switch learned.
:::

:::predict A handheld cannot reach a printer. Its ARP cache maps the printer IP to P-old, while the switch learns P-new on the correct printer port and a capture shows only P-new replying to fresh ARP requests. Which cache should be refreshed first?
Refresh the handheld ARP cache using the supported endpoint procedure, then confirm a fresh reply maps the printer IP to P-new. The switch already learns the new source MAC on the correct port. Clearing or rebuilding the switch table would not correct the host stale IP-to-MAC mapping.
:::

:::exam-lens Exam focus
- Explain MAC learning, ageing and table based forwarding.
- Walk the ARP request and reply exchange on a link.
- Contrast IPv4 ARP with IPv6 Neighbor Discovery.
- Use both tables to isolate stale entry faults.
:::

## Summary

- Switches learn MAC to port mappings per VLAN.
- Hosts use ARP to map IP to MAC on the local link.
- Both artefacts are timed caches and can go stale.
- Remote traffic needs the gateway MAC, not the server MAC.
- Verify host resolution first, then switch forwarding.
