---
id: ccst-l-2.1
exam: ccst-net
exam_version: "objective domain PDF 'CCST Networking Objective Domain' (version and date not stated in the PDF)"
objective_ids: [ccst-2.1]
lang: en
title: "Private and public IPv4 addresses and NAT"
summary: "Compare private and public IPv4 addresses, address classes, and NAT concepts including translation scope and port mapping."
origin: ai-draft
sources:
  - url: https://www.rfc-editor.org/rfc/rfc1918.txt
    title: "Address Allocation for Private Internets (RFC 1918)"
    checked: 2026-12-09
    expect: ["private address space"]
  - url: https://learn.microsoft.com/en-us/windows-server/administration/windows-commands/ipconfig
    title: "ipconfig (Windows Commands)"
    checked: 2026-12-09
    expect: ["subnet mask", "default gateway", "Dynamic Host Configuration Protocol (DHCP)"]
  - url: https://www.rfc-editor.org/rfc/rfc1035.txt
    title: "Domain Names Implementation and Specification (RFC 1035)"
    checked: 2026-12-09
    expect: ["Domain Name System", "resource records"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A home office has twelve staff laptops behind one broadband router. Only one public IPv4 address belongs to the router on its internet side. Every laptop shows a 192.168 address to the internal network, and a vendor asks for the public address of one specific laptop for a licence check. The technician must explain that laptops do not each own a public address. Their private addresses are translated at the router, many to one, using port numbers to keep reply traffic separated. That single idea explains home internet sharing, branch VPN addressing, and why two sites can both use the same private ranges internally.

## What you need to know

### Public addresses are globally routed, private addresses are local

Public IPv4 addresses are allocated from global unicast space and are routable across the internet. Internet providers obtain blocks through regional registries and assign addresses or larger blocks to customers. A public address should be unique worldwide. Private IPv4 addresses from RFC 1918 are reserved for local use and are never routed across the public internet as such. Organisations may reuse the same private ranges at many sites because private space is free to allocate locally without registration.

The three private IPv4 blocks are 10.0.0.0/8 covering 10.0.0.0 to 10.255.255.255, 172.16.0.0/12 covering 172.16.0.0 to 172.31.255.255, and 192.168.0.0/16 covering 192.168.0.0 to 192.168.255.255. Note the middle block stops at 172.31, so 172.32.0.0 is public. Loopback space 127.0.0.0/8 is neither private nor public internet space. Link local 169.254.0.0/16 is for autoconfiguration on one link. Exam items plant near miss addresses such as 172.32.1.1 to test range precision.

Address classes are a historical teaching frame. Class A originally meant a leading 0 bit and a default /8 network part, Class B a leading 10 pattern with /16, Class C a leading 110 pattern with /24, Class D multicast, and Class E reserved. Modern routing uses classless interdomain routing with prefix lengths, so class words survive mainly as exam vocabulary and defaults for old questions. Never let a class label override an explicit subnet mask. A 192.168 address with a /25 mask is two subnets, whatever its class history suggests.

### NAT translates private inside addresses to public outside addresses

Network address translation at a home or office router maps inside private addresses and ports to the router public address and temporary port numbers. The common form is NAT overload, also called PAT, port address translation. Twenty laptops can share one public address because each outgoing flow receives a distinct public source port. Return traffic matches the translation table entry by protocol, address, and port, then the router rewrites the destination back to the correct private host. The translation table is state kept in router memory and cleared when flows end or the router reboots.

Static NAT maps one private address to one public address permanently, typically to publish an internal server. Dynamic NAT draws from a pool of public addresses, one per inside host at a time. NAPT overloads many inside hosts onto fewer public addresses with ports. Double NAT occurs when two routers apply NAT in series, common when a provider router fronts a customer router. Double NAT still passes ordinary outbound traffic, but incoming port forwarding and some VPN or gaming traffic need extra entries on both layers.

NAT also rewrites checksums and tracks sessions for TCP and UDP. Some protocols embed IP addresses inside their payloads, such as older FTP active mode and certain voice protocols. Ordinary NAT can break those embedded addresses unless an application layer gateway assists. That fragility explains why modern designs prefer protocols that tolerate NAT, IPv6 without NAT, or explicit proxies. Entry level items usually test the shared address idea and the port distinction rather than protocol payload rewriting.

### Implications for support work

When a vendor asks for the public address of a laptop behind office NAT, the honest answer is the office egress public address at that moment, shared with every other host. Public address checking services show the router translation address, not the laptop. For inbound access to one internal host, the choices are port forwarding on the router, a VPN into the LAN, or a tunnel service. Each choice has security consequences that must be documented in the ticket.

Private ranges at two branch sites must differ when sites interconnect over VPN or leased lines. If head office uses 192.168.1.0/24 and a branch copied the same range, routed traffic cannot distinguish the two networks. Support staff then see local success at each site and cross site failure everywhere. The fix is renumbering one site to a planned block such as 192.168.31.0/24, not firewall tweaks. Address plans prevent whole fault classes.

NAT events belong in tickets. Note inside address, inside port when relevant, public address, protocol, destination, and timestamp. Without the port and timestamp, provider logs cannot identify which internal host generated a complaint. Clock synchronisation therefore supports NAT accountability. Unsolicited inbound scans that never match a translation entry are dropped by stateful NAT behaviour, which is one reason home routers feel protective even though NAT was designed for address sharing rather than security policy.

## How it works in practice

On the office PC, record the private address and the router public address shown by an external check page. On the router, the translation table concept is proven by outbound flows succeeding.

```
Windows inside address check
ipconfig

Router translation concept shown as text
inside local 192.168.1.45 ports 51234 to 51290
public address on WAN interface: one provider IPv4
Destination web server port 443
Return traffic matched by protocol, address, and port
```

The laptop owns only the private address. Outbound web flows succeed because the router creates translation entries keyed by inside address and port. Replies return to the shared public address and are rewritten to the correct laptop. A vendor licence bound to a public address sees the office as one host. Inbound access to the laptop from the internet fails by default because no entry exists. Port forwarding, VPN, or an outbound tunnel changes that behaviour deliberately.

| Range | Private block | Size hint | Typical use |
| --- | --- | --- | --- |
| 10.0.0.0/8 | 10.0.0.0 to 10.255.255.255 | About 16 million | Large corporate networks |
| 172.16.0.0/12 | 172.16.0.0 to 172.31.255.255 | About 1 million | Medium networks |
| 192.168.0.0/16 | 192.168.0.0 to 192.168.255.255 | 65536 addresses | Home and small office |
| 169.254.0.0/16 | Link local autoconfiguration | One link only | DHCP failure fallback |

## Common pitfalls

- Calling 172.32.0.0 private. The private block ends at 172.31.255.255.
- Assuming every laptop behind NAT owns a public address.
- Routed private addresses across the public internet. Providers drop them.
- Letting class defaults override an explicit subnet mask in a scenario.
- Omitting ports and timestamps when reporting NAT translation abuse.

## Exam focus

- Know the three RFC 1918 blocks and the 172.16/12 boundary precisely.
- NAT overload shares one public address using distinct source ports.
- The translation table state matches replies to inside hosts.
- Static NAT publishes one host. Dynamic NAT uses a pool. Overload uses ports.
- Classful labels are history. Prefix length decides in modern items.

## Summary

- Private space is reusable locally and unrouted on the internet.
- Public space is globally unique and routable.
- NAT overload is the default home and office pattern.
- Overlapping private ranges break site to site routing and require renumbering.
- Log address, port, protocol, and time for NAT accountability.
