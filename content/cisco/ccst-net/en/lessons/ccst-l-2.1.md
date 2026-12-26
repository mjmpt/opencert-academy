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

:::brief Scenario
A home office has twelve staff laptops behind one broadband router. Only one public IPv4 address belongs to the router on its internet side. Every laptop shows a 192.168 address to the internal network, and a vendor asks for the public address of one specific laptop for a licence check. The technician must explain that laptops do not each own a public address. Their private addresses are translated at the router, many to one, using port numbers to keep reply traffic separated. That single idea explains home internet sharing, branch VPN addressing, and why two sites can both use the same private ranges internally.
:::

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

### Worked ticket review: answer the vendor without exposing a laptop

The router owns the single public IPv4 address seen on its internet-facing side; the laptops use private 192.168 addresses inside the home office. NAT translates outbound flows and tracks port information so replies return to the correct internal client. Therefore, the vendor asking for a public address is asking for the shared router-side address, not a unique globally routed address for one laptop. Before sharing it, confirm that the licence check needs the site's observed public address and record the time, because an address supplied by an ISP may change. Do not create a port-forwarding rule merely to make one laptop appear individually public. If the vendor truly requires inbound reachability, clarify the supported service and security requirements with the network owner before any change. Also note that two offices can use the same private ranges internally, which may cause overlap when they later connect by VPN; plan non-overlapping ranges before building that route. This explanation answers the immediate ticket while preserving the boundary between private addressing, translation, and intentionally published services.

:::predict Twelve laptops use 192.168 addresses behind a router with one public IPv4 address, and a vendor asks for the public address of one laptop; what should support provide?
Provide the router's observed internet-side public address after confirming the vendor's request, and explain that NAT shares it across private clients using translation state. Do not invent a unique public laptop address or add a port forward without an approved inbound-service requirement.
:::
```oca-lab
{
  "id": "ccst-21-home-office-public-address",
  "type": "branch",
  "title": "Answer the licence address request safely",
  "start": "address",
  "nodes": {
    "address": {
      "prompt": "The vendor asks for one laptop's public IPv4 address. Twelve laptops show 192.168 addresses behind a router with one public address. What should support explain?",
      "choices": [
        {
          "label": "The laptops have private addresses; confirm and provide the router’s observed public-side address if that is what the licence check needs.",
          "verdict": "best",
          "outcome": "The vendor receives the address visible from the office while the technician accurately explains its shared use.",
          "explain": "NAT translates private client flows through the router’s public address and tracks return traffic. The laptop does not individually own that public address.",
          "next": "followup"
        },
        {
          "label": "Choose any laptop’s 192.168 address and label it as its unique public address.",
          "verdict": "avoid",
          "outcome": "The vendor receives a private address that is not globally routed as the office’s internet-side identity.",
          "explain": "Private addresses are used within local networks and can be reused elsewhere. They are distinct from the router’s public address."
        }
      ]
    },
    "followup": {
      "prompt": "The vendor says it needs an inbound connection to a service on that laptop. What should happen before any router change?",
      "choices": [
        {
          "label": "Clarify the supported service and requirement, then obtain network-owner approval and review the exposure controls.",
          "verdict": "best",
          "outcome": "The team identifies whether inbound reachability is truly required before publishing any service.",
          "explain": "The immediate address question does not authorize an inbound path. A documented service need and approved security review are prerequisites to a change."
        },
        {
          "label": "Add a port-forwarding rule immediately because NAT currently shares the public address.",
          "verdict": "avoid",
          "outcome": "An unreviewed inbound path is created without confirming the service, owner, or exposure needs.",
          "explain": "NAT for outbound sharing does not imply that inbound access should be enabled. Clarify and approve the requirement first."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- Calling 172.32.0.0 private. The private block ends at 172.31.255.255.
- Assuming every laptop behind NAT owns a public address.
- Routed private addresses across the public internet. Providers drop them.
- Letting class defaults override an explicit subnet mask in a scenario.
- Omitting ports and timestamps when reporting NAT translation abuse.
:::

:::exam-lens Exam focus
- Know the three RFC 1918 blocks and the 172.16/12 boundary precisely.
- NAT overload shares one public address using distinct source ports.
- The translation table state matches replies to inside hosts.
- Static NAT publishes one host. Dynamic NAT uses a pool. Overload uses ports.
- Classful labels are history. Prefix length decides in modern items.
:::

## Summary

- Private space is reusable locally and unrouted on the internet.
- Public space is globally unique and routable.
- NAT overload is the default home and office pattern.
- Overlapping private ranges break site to site routing and require renumbering.
- Log address, port, protocol, and time for NAT accountability.
