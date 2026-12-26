---
id: encor-l-3.3
exam: encor
exam_version: "v1.2 (blueprint PDF footer 2025 Cisco Systems, Inc.; the Cisco exam page still titles it 'Implementing Cisco Enterprise Network Core Technologies')"
objective_ids: [encor-3.3]
lang: en
title: "IP services: NTP and PTP time, NAT and PAT, and first hop redundancy"
summary: "NTP aligns enterprise clocks and offsets prove log correlation quality. PTP pursues precision synchronization under a grandmaster clock. Static NAT publishes one host and PAT overloads many hosts on few addresses. Translation direction follows inside local to inside global outbound. HSRP and VRRP keep one virtual gateway address across Layer 3 devices."
origin: ai-draft
sources:
  - url: https://www.rfc-editor.org/rfc/rfc5905.txt
    title: "RFC 5905, Network Time Protocol Version 4 (IETF)"
    checked: 2026-12-10
    expect: ["Network Time Protocol Version 4"]
  - url: https://standards.ieee.org/ieee/1588/6825/
    title: "IEEE 1588-2019, Precision Clock Synchronization Protocol (IEEE)"
    checked: 2026-12-10
    expect: ["Precision Clock Synchronization Protocol"]
  - url: https://www.rfc-editor.org/rfc/rfc3022.txt
    title: "RFC 3022, Traditional IP Network Address Translator (IETF)"
    checked: 2026-12-10
    expect: ["Network Address Translator"]
  - url: https://www.rfc-editor.org/rfc/rfc5798.txt
    title: "RFC 5798, Virtual Router Redundancy Protocol for IPv6 (IETF)"
    checked: 2026-12-10
    expect: ["Virtual Router Redundancy Protocol"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
A security audit finds three unrelated findings in one week. Switch logs carry timestamps three minutes apart, an outside partner cannot reach a published test server behind the edge router and a closet gateway failure requires readdressing forty hosts by hand. The network lead must interpret NTP and PTP from device output, configure NAT and PAT with a clear inside and outside view and set HSRP or VRRP so hosts survive a gateway failure without changing their addressing. Each finding looks administrative and each one can stop an investigation or a customer connection.
:::

## What you need to know

### NTP keeps device clocks credible for logs and authentication

Network Time Protocol keeps clocks synchronized across devices so syslog timestamps, certificate validity checks, Kerberos style authentication windows and troubleshooting timelines align. NTP operates in a client and server hierarchy with strata describing distance from a reference clock. Configuration sets server addresses, optionally an authentication key and a source interface, while verification reads association state, offset, delay and jitter. A clock that is synchronized but offset by seconds still breaks correlation during an incident, so offset is the value operators watch. PTP, the Precision Time Protocol from IEEE 1588, pursues much finer accuracy for measurement and control systems through a grandmaster clock, best master clock selection and timestamp corrections for path delay. The exam contrast is purpose and precision: NTP is the general enterprise time service, PTP is the precision synchronization protocol for demanding timing domains. IOS XE output for NTP shows peers and offsets. PTP output shows grandmaster identity, port state and clock accuracy information on supporting platforms. A stem that mentions log correlation across many devices points toward NTP. A stem that mentions sub microsecond synchronization or a grandmaster points toward PTP

### NAT translates private addresses at a boundary

Network Address Translation rewrites IP addresses as packets cross a designated inside and outside boundary. Static NAT maps one private address to one public address persistently, which suits a published server. Dynamic NAT maps inside local addresses to a pool of inside global addresses as traffic flows. PAT, port address translation, overloads many inside local senders onto one or a few inside global addresses by distinguishing flows with translated port numbers. The configuration therefore has four objects students must keep straight: inside local, outside local, inside global and outside global. Inside and outside succeed the address in every IOS XE nat command, and the nat and global routing table decides which prefixes gain translation. Exam output reading follows packet direction. An outbound user flow begins inside local and becomes inside global. An inbound connection to a published server begins outside global and becomes inside local. Reversing those labels in an answer is the most common NAT error. NAT also interacts with routing: the inside global address must be routable in the outside network, and the return path must cross the same translation device for stateful mappings

### PAT and static publication solve different problems

PAT economizes public addresses for outbound sessions from many private hosts. A shopping checkout, a polling application and a guest network can all share one public address because port numbers separate the return flows. Static NAT does the opposite job: it publishes one inside host at one outside address permanently so external partners can initiate connections. Many exam scenarios fail by recommending PAT for a server that must receive inbound connections, because a particular inbound port can be forwarded with PAT static port mapping on some platforms but the clean concept answer for a dedicated published host is static NAT. Dynamic NAT with a pool suits a larger inside group that needs address translation without port overload, a pattern that appears when public address conservation is not the constraint. Verification uses translation tables that show protocol, inside local, inside global, outside local and outside global tuples. Creating traffic first and then reading the table is the reliable method, because an idle PAT device shows no entries. Logging translations helps audits but can consume resources on busy edges, so production policy states logging expectations explicitly

### First hop redundancy protects the default gateway

Hosts configure one default gateway address for leaving the subnet. HSRP and VRRP turn that address into a virtual address shared by two or more Layer 3 devices. The active router answers for the virtual gateway and forwards host traffic, while standby routers monitor hellos and take over when the active fails. Priority, hello and hold timers, tracking and preempt settings decide takeover speed and recovery behavior. On IOS XE, HSRP groups carry a group number and a virtual IP address, with standby priority and preempt configured per interface. VRRP carries a virtual router identifier and follows the same host logic with IETF terminology. GLBP can load balance forwarding members, which appears in stems that ask for gateway redundancy with traffic sharing. The exam skill is placement: first hop protocols live on the Layer 3 interfaces that serve user VLANs, usually distribution switches or core routers with SVIs. They do not replace access switch redundancy, uplink redundancy or routed convergence. A stem that removes the gateway device calls for a first hop protocol. A stem that removes an access uplink calls for spanning tree or EtherChannel behavior. Naming the failed layer again prevents the familiar swap

## How it works in practice

The audit fixes cover all three findings on the edge and distribution devices. The IOS XE fragments below show NTP association state, a NAT translation entry created by test traffic and the HSRP group that protects the office gateway.

```text
DIST1# show ntp associations
address         ref clock       st  when  poll delay  offset  disp
*198.51.100.10  198.51.100.1    2    42   1024  0.412   0.003   0.182
DIST1# show ip nat translations
Pro Inside global     Inside local        Outside local
tcp 203.0.113.5:443    10.60.0.15:443      198.51.100.77:51000
EDGE1(config)# ip nat inside source static 10.60.0.15 203.0.113.5
DIST1# show standby brief
P   Group 20  Priority 110  State Active  Virtual IP 10.60.0.254
```

The three outputs close the three audit findings separately. The NTP association marked with an asterisk is the synchronized peer, and the offset near zero means syslog timestamps from DIST1 can now be correlated with the server and the edge router during the next incident. The NAT translation table shows the static publication for the test server: outside clients reach 203.0.113.5 at port 443 and the router translates to the private server at 10.60.0.15. The standby brief shows the office VLAN gateway virtual address owned by the distribution switch with priority 110, so a gateway failure moves the role to the peer without host changes.

Verification traffic is planned per mechanism instead of one generic ping. The team generates an outside connection to the published server and reads the translation tuple. The team shuts the active gateway interface in a window and confirms that hosts keep using 10.60.0.254 through the standby. The team rechecks NTP associations after the changes because interface work can disturb source selection. That disciplined sequence is the operational form of the lesson: time credibility, address translation state and gateway role each have a named proof.

### Comparison

| Service | Job in one line | First verification |
| --- | --- | --- |
| NTP | Synchronize device clocks for logs and security windows | Association state with small offset |
| PTP | Precision synchronization to a grandmaster clock | Grandmaster identity and port state |
| Static NAT | Publish one inside host at one outside address | Translation tuple after inbound test |
| HSRP or VRRP | Keep one virtual gateway across routers | Active and standby state with virtual IP |

:::warning Common pitfalls
- Reading NTP output for the word synchronized while ignoring a large offset value.
- Recommending PAT overload as the clean answer for a dedicated published server.
- Reversing inside local and inside global when reading a translation table.
- Installing a gateway protocol on access switches that own no Layer 3 VLAN interface.
- Testing NAT with no generated flow and concluding that an empty table proves failure.
:::

:::exam-lens Exam focus
- Interpret NTP associations, offsets and strata, and contrast PTP grandmaster synchronization.
- Configure static NAT, dynamic NAT and PAT with correct inside and outside direction.
- Configure HSRP or VRRP groups with priority, timers, tracking and preempt knowledge.
- Verify each service with its own output: associations, translations and standby state.
:::

:::predict A branch application works by IP address but fails by hostname following a network change. NTP is synchronized and the default route is present. Which targeted evidence should be gathered before modifying NAT?
Compare resolver configuration and query results from the affected client with a working client, including the returned address and search suffix. A correct direct-IP path with failed or incorrect name resolution isolates the issue above forwarding and does not justify a NAT change.
:::

## Summary

- NTP aligns enterprise clocks and offsets prove log correlation quality.
- PTP pursues precision synchronization under a grandmaster clock.
- Static NAT publishes one host and PAT overloads many hosts on few addresses.
- Translation direction follows inside local to inside global outbound.
- HSRP and VRRP keep one virtual gateway address across Layer 3 devices.
