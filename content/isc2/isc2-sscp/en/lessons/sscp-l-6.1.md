---
id: sscp-l-6.1
exam: isc2-sscp
exam_version: "exam outline effective October 1, 2025 (English PDF labeled MAR-EXAMS-SSCP-Exam_Outline-English---10012025---FINAL)"
objective_ids: [sscp-6.1]
lang: en
title: "Networking fundamentals: layers, addressing and switching"
summary: "Layered models separate physical transport, framing, routing and application services. IP addressing and subnetting decide which hosts share a local network and which need routing. Switches forward by MAC address within a broadcast domain, routers forward by IP between networks. Name, address and time services such as DNS, DHCP and NTP make networks usable. Packet captures and address plans turn vague connectivity complaints into located faults."
origin: ai-draft
sources:
  - url: https://www.rfc-editor.org/rfc/rfc791.txt
    title: "RFC 791, Internet Protocol (IETF)"
    checked: 2026-12-10
    expect: ["Internet Protocol"]
  - url: https://www.rfc-editor.org/rfc/rfc8200.txt
    title: "RFC 8200, Internet Protocol Version 6 (IETF)"
    checked: 2026-12-10
    expect: ["Internet Protocol, Version 6"]
  - url: https://www.rfc-editor.org/rfc/rfc1035.txt
    title: "RFC 1035, Domain Names (IETF)"
    checked: 2026-12-10
    expect: ["Domain names"]
  - url: https://www.rfc-editor.org/rfc/rfc2131.txt
    title: "RFC 2131, Dynamic Host Configuration Protocol (IETF)"
    checked: 2026-12-10
    expect: ["Dynamic Host Configuration Protocol"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
A new branch office has forty desks, printers that vanish from the network list, and laptops that can reach the internet but not the file server in the next room. The cabling contractor insists everything is patched correctly, and the manager asks whether the fault is wireless, addressing or the new switch. This lesson gives the layered method that locates the fault: physical link first, then switching and addressing, then routing and services, with each layer proven before the next is blamed.
:::

## What you need to know

### Layers and encapsulation

Networking models divide communication into layers so each problem has a home. The OSI model names seven layers from physical signals through data link framing, network routing, transport sessions, presentation and application services. TCP IP practice usually collapses the top layers into application services over transport over internet over link. Encapsulation wraps data at each layer with headers carrying control information for that layer, such as MAC addresses on frames, IP addresses on packets, ports on segments and application headers on messages. Layer discipline speeds fault finding. No link light means physical media, connectors or power. Link without traffic switching points to VLAN or port settings. Correct switching without routed reachability points to IP addressing or gateways. Exam stems signal layers with symptoms: cable damage, MAC learning, subnet boundaries, TCP sessions or application errors. Name the lowest faulty layer first, because upper layers cannot compensate for broken lower ones. Models are maps for diagnosis, not marketing diagrams.

### IPv4, subnetting and private ranges

IPv4 addresses split hosts into a network portion and a host portion, with subnet masks marking the boundary. Two hosts on the same subnet can exchange traffic directly at layer two. Hosts on different subnets need a router to forward packets between networks. Subnetting divides blocks for departments, sites and security zones, trading address space against broadcast scope and routing clarity. Private ranges defined for internal use, including the well known ten, seventeen twenty and nineteen twenty blocks in RFC 1918 documentation, must be translated at internet edges through network address translation. Broadcast and multicast addresses serve group delivery inside defined scopes. IPv6 redesigns addressing with far larger space, neighbour discovery replacing ARP habits, and headers streamlined for routing. Practitioners must calculate usable hosts, network and broadcast values, and gateway placement confidently, because misaddressed clients present as mysterious application failures. Exam questions may request a subnet range or a gateway judgement. Work the mask arithmetic slowly and name network, host range and broadcast before choosing.

### Switching, VLANs and routing

Switches learn which MAC addresses live on which ports and forward frames only toward the needed port inside one broadcast domain. VLANs split one physical switch into separate broadcast domains, containing broadcast traffic and separating departments or security zones at layer two. Trunk links carry multiple VLANs between switches with tagging, while access ports hand one untagged VLAN to an endpoint. Routers forward packets between IP networks using routing tables built from connected routes, static entries and dynamic protocols. Default gateways attract traffic for destinations outside the local subnet. Spanning tree or modern equivalents prevent switching loops that melt broadcast domains. The branch symptoms point here: printers vanishing suggests VLAN mismatch or port isolation, internet without local server suggests gateway or subnet errors masquerading as application faults. Exam stems distinguishing same subnet from routed paths decide whether switch or router behaviour is expected. Keep forwarding keys straight: MAC inside the domain, IP between domains.

### Transport and supporting services

TCP provides a reliable, ordered byte stream with connection setup, flow control and retransmission, suited to web, email and file transfer. UDP sends datagrams without connection guarantees, suiting DNS lookups, streaming, voice and time services where speed and simplicity beat delivery promises. Ports identify application endpoints on hosts, with well known assignments such as DNS on 53, DHCP server and client on 67 and 68, and NTP on 123. Supporting services make addressing usable. DHCP assigns addresses, gateways and DNS servers automatically. DNS translates names to addresses through a distributed hierarchy with caching resolvers. NTP keeps clocks aligned for logs, certificates and authentication windows. ARP maps IPv4 addresses to MAC addresses locally, while IPv6 neighbour discovery handles the equivalent role. Faults in any supporting service mimic application outages, so tests should query each service directly. Exam answers that isolate the failing service, rather than reinstalling applications, demonstrate layered diagnosis.

## How it works in practice

The technician tests layer by layer at the branch. The extract below shows address checks and packet observations recorded on the ticket.

```text
Branch fault isolation notes
Layer 1 and 2 checks:
  Link lights agree on switch and desks, cables tested good
  Printer MAC learned on switch port 12 in VLAN 20, expected VLAN 30
  Correcting the access port VLAN restored printer visibility
Layer 3 checks:
  Laptop address 192.168.30.44 mask 255.255.255.0 gateway 192.168.30.1
  File server is 192.168.20.10, different subnet, routing required
  Gateway route to server subnet was missing, added by network change
Service checks:
  DHCP gave correct gateway and DNS server to the laptop
  DNS lookup for fileserver.branch.local returned 192.168.20.10
  Ping by address and by name both succeeded after the route fix
```

Two faults hid behind one complaint. The printer sat in the wrong VLAN at layer two, while laptops needed a missing route at layer three. Service checks then cleared DHCP and DNS, preventing a needless application rebuild. The method matters more than the specific fixes: prove the lowest layer, move up one step at a time, and record observations that point to the next test. For the exam, calculate subnets carefully, separate switching from routing by address type, and test supporting services directly. Connectivity stories are layer stories wearing application clothing.

### Comparison

| Layer concern | Forwarding key | Typical fault symptom |
| --- | --- | --- |
| Physical link | Signals over media and ports | No link light, errors after cable damage |
| Switching and VLAN | MAC address inside one broadcast domain | Printer in wrong VLAN vanishes from users |
| Routing | IP address between networks | Internet works, local server on another subnet does not |
| Transport | TCP or UDP ports for applications | Host reachable, service port refused or silent |
| Name and address services | DNS names, DHCP leases, NTP time | Names fail while addresses work, clocks drift |

Diagnose from the lowest layer upward. MAC forwarding stays inside a broadcast domain, IP forwarding crosses networks through routers and gateways.

:::predict A workstation can reach a printer on its own subnet but cannot reach a server on another subnet. Another workstation on the same switch reaches both. Which host settings should be compared first?
Compare the address, prefix length and default gateway with the approved settings. Local delivery can succeed without using the gateway. A working peer gives a useful comparison when checking how the affected device selects a route.
:::

:::warning Common pitfalls
- Blaming applications before link, VLAN, addressing and gateway checks are proven.
- Confusing switch forwarding by MAC address with router forwarding by IP address.
- Miscalculating subnet boundaries so gateways sit on the wrong network.
- Treating DNS or DHCP failures as server outages without testing the services.
- Placing endpoints on the wrong VLAN and hunting routed faults that do not exist.
:::

:::exam-lens Exam focus
- Use layered models to locate faults from physical signals to application services.
- Calculate IPv4 subnets, gateways, private ranges and routed versus local paths.
- Distinguish switching, VLANs and routing by MAC and IP forwarding behaviour.
- Compare TCP and UDP guarantees and well known service ports.
- Test DNS, DHCP, ARP or neighbour discovery and NTP as separate services.
:::

## Summary

- Layered models separate physical transport, framing, routing and application services.
- IP addressing and subnetting decide which hosts share a local network and which need routing.
- Switches forward by MAC address within a broadcast domain, routers forward by IP between networks.
- Name, address and time services such as DNS, DHCP and NTP make networks usable.
- Packet captures and address plans turn vague connectivity complaints into located faults.
