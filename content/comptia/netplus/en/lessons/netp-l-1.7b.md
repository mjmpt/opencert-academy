---
id: netp-l-1.7b
exam: netplus
exam_version: "V9 (N10-009), launched 2024-06-20"
objective_ids: [netp-1.7]
lang: en
title: "IPv4 in practice: NAT, subnet planning and IPv6 addressing"
summary: "Practical address planning with NAT and summarization, then the IPv6 address types, notation and autoconfiguration the exam expects."
origin: ai-draft
sources:
  - url: https://www.rfc-editor.org/rfc/rfc4291
    title: "RFC 4291, IP Version 6 Addressing Architecture (IETF)"
    checked: 2026-11-23
    expect: ["link-local"]
  - url: https://www.rfc-editor.org/rfc/rfc4862
    title: "RFC 4862, IPv6 Stateless Address Autoconfiguration (IETF)"
    checked: 2026-11-23
    expect: ["stateless address autoconfiguration"]
  - url: https://www.rfc-editor.org/rfc/rfc3022
    title: "RFC 3022, Traditional IP Network Address Translator (IETF)"
    checked: 2026-11-23
    expect: ["network address translator"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Acquisition merge creates overlapping RFC 1918 subnets
The company from the previous lesson has been told that its ISP now offers IPv6 and that a partner will only connect over IPv6. The engineer has to produce an IPv6 plan alongside the existing IPv4 design, explain why the IPv4 hosts still reach the Internet with private addresses, and decide how hosts will get their IPv6 addresses. Along the way a colleague asks why two branch offices cannot be linked: both use `192.168.1.0/24`.
:::

## Plan VLSM allocations, NAT translation, and IPv6 addressing

### NAT and PAT

Network Address Translation (RFC 3022) rewrites addresses in packet headers as they cross a border device, so private hosts can use a smaller number of public addresses.

| Type | Mapping | Use |
|---|---|---|
| Static NAT | One private to one public, permanent | Publish an internal server |
| Dynamic NAT | Private to a pool of public addresses | Rare today |
| PAT (NAT overload) | Many private to one public, separated by port | Almost all home and office Internet |
| Port forwarding | Public port to an internal host and port | Publish a service behind PAT |

A PAT translation table might look like this:

```
Router# show ip nat translations
Pro  Inside global         Inside local          Outside global
tcp  203.0.113.5:40001     192.168.10.37:51514   93.184.216.34:443
tcp  203.0.113.5:40002     192.168.10.40:49722   93.184.216.34:443
```

Both inside hosts appear as `203.0.113.5` but with different source ports. NAT breaks true end-to-end addressing and complicates protocols that embed addresses, but it also hides internal structure. It is not a security control by itself.

### Planning and summarizing

- Overlapping private ranges between sites or merged companies require renumbering or NAT between them. Choose different parts of RFC 1918 space for each site from the start, for example `10.1.0.0/16` for site 1 and `10.2.0.0/16` for site 2.
- **Route summarization** (supernetting) represents several contiguous subnets by one prefix. The four networks `192.168.4.0/24` to `192.168.7.0/24` summarize to `192.168.4.0/22`, since the first 22 bits are common. Summaries shrink routing tables and hide instability.
- A **/31** is allowed on point-to-point links (RFC 3021), and a **/32** identifies a single host such as a loopback.
- **Documentation ranges** for examples are `192.0.2.0/24`, `198.51.100.0/24` and `203.0.113.0/24`.

### IPv6 basics

IPv6 uses 128-bit addresses written as eight groups of four hexadecimal digits, for example `2001:0db8:0000:0000:0000:ff00:0042:8329`. Two shortening rules apply:

1. Leading zeros in a group may be dropped: `2001:db8:0:0:0:ff00:42:8329`.
2. One run of consecutive all-zero groups may be replaced by `::`, once only: `2001:db8::ff00:42:8329`.

An IPv6 prefix length works like CIDR, for example `2001:db8:1::/48`. A normal LAN subnet is a `/64`: 64 bits of network prefix and 64 bits of interface identifier. There is no broadcast and no need to conserve addresses inside a subnet.

### IPv6 address types

| Type | Prefix | Purpose |
|---|---|---|
| Global unicast | `2000::/3` | Routable on the Internet |
| Unique local (ULA) | `fc00::/7` (used as `fd00::/8`) | Private, like RFC 1918 |
| Link-local | `fe80::/10` | Valid on one link only, always present, used for neighbour discovery and routing protocol next hops |
| Loopback | `::1/128` | The local host |
| Unspecified | `::/128` | No address yet |
| Multicast | `ff00::/8` | One to many, for example `ff02::1` all nodes |
| Anycast | Allocated from unicast space | Nearest of several |

Documentation prefix is `2001:db8::/32`.

### How hosts get IPv6 addresses

- **SLAAC** (stateless address autoconfiguration, RFC 4862): a router sends a Router Advertisement with a prefix and the host builds its own interface identifier, either from the MAC address (EUI-64) or randomly for privacy.
- **DHCPv6 stateful**: a server assigns addresses and options.
- **DHCPv6 stateless**: SLAAC for the address, DHCPv6 for options such as DNS.
- **Static** configuration for servers and routers.

Neighbor Discovery (using ICMPv6) replaces ARP: a Neighbor Solicitation asks "who has this address?" and a Neighbor Advertisement replies.

### Coexistence mechanisms

| Mechanism | Idea |
|---|---|
| Dual stack | Hosts run IPv4 and IPv6 at the same time |
| Tunneling | IPv6 packets wrapped inside IPv4 across an IPv4-only path |
| NAT64 / DNS64 | IPv6-only clients reach IPv4-only servers |

```oca-lab
{
  "id": "netp-l-1-7b-subnet-28",
  "type": "subnet",
  "title": "Calculate a VLSM /28 point-to-point server block",
  "prompt": "Verify the exact address boundaries for a small 14-host DMZ subnet before updating firewall NAT rules.",
  "trademark": "Simulated browser lab aligned to the CompTIA Network+ (N10-009) exam domain topics. CompTIA and Network+ are registered trademarks of CompTIA, Inc. OpenCert Academy is not affiliated with CompTIA.",
  "cidr": "10.20.30.16/28",
  "questions": [
    {
      "field": "mask",
      "label": "Subnet mask (dotted decimal)",
      "answer": "255.255.255.240",
      "explain": "28 network bits leave 4 host bits (block size 16): 256 minus 16 = 240."
    },
    {
      "field": "first",
      "label": "First usable host IP",
      "answer": "10.20.30.17",
      "explain": "One address above network ID 10.20.30.16."
    },
    {
      "field": "last",
      "label": "Last usable host IP",
      "answer": "10.20.30.30",
      "explain": "One address below broadcast 10.20.30.31."
    },
    {
      "field": "broadcast",
      "label": "Broadcast address",
      "answer": "10.20.30.31",
      "explain": "Next /28 block begins at .32, so broadcast is .31."
    }
  ]
}
```

## Compare private ranges, PAT, and IPv6 prefix structure

**Solving the overlap.** Both branches use `192.168.1.0/24`. The permanent fix is to renumber one branch to `192.168.2.0/24`. If renumbering is not possible, the head office can run NAT between them, so branch B appears as `10.99.2.0/24` to branch A. The engineer picks renumbering and plans a change window.

**Showing IPv6 on a client.** After the ISP delegates `2001:db8:a100::/48`, the engineer assigns `2001:db8:a100:10::/64` to the staff VLAN. A host on that VLAN shows:

```
C:\> ipconfig
Ethernet adapter Ethernet:
   IPv6 Address. . . . . . . . . . . : 2001:db8:a100:10:5c3f:1b2a:9e44:7d10
   Temporary IPv6 Address. . . . . . : 2001:db8:a100:10:a1b2:c3d4:e5f6:0718
   Link-local IPv6 Address . . . . . : fe80::5c3f:1b2a:9e44:7d10%7
   Default Gateway . . . . . . . . . : fe80::1%7
```

Observations. The global address shares the `/64` prefix. The temporary address is a privacy address that changes and is used for outgoing connections. The link-local address begins with `fe80` and the zone `%7` identifies the interface. The default gateway is a link-local address, which is normal.

On Linux:

```
$ ip -6 addr show dev eth0
inet6 2001:db8:a100:10:5c3f:1b2a:9e44:7d10/64 scope global dynamic mngtmpaddr
inet6 fe80::5c3f:1b2a:9e44:7d10/64 scope link
$ ping -6 -c 2 2001:db8:a100:10::1
```

**Summarization check.** Subnets `10.1.0.0/24`, `10.1.1.0/24`, `10.1.2.0/24` and `10.1.3.0/24` convert to `10.1.0.0/22`, because 4 subnets of 256 addresses make 1024 addresses, and 1024 corresponds to 10 host bits, so 32 minus 10 equals /22. The branch router advertises one route instead of four.

### IPv4 and IPv6 compared

| Feature | IPv4 | IPv6 |
|---|---|---|
| Address length | 32 bits | 128 bits |
| Notation | Dotted decimal | Hex, colon separated |
| Broadcast | Yes | No, multicast instead |
| Resolution | ARP | Neighbor Discovery |
| Configuration | DHCP, static | SLAAC, DHCPv6, static |
| Header | Variable, has checksum | Fixed 40 bytes, no checksum |
| NAT need | High | Not needed |

Maintain a single IPAM spreadsheet or tool tracking every allocated CIDR block, reservation, and NAT pool so acquisitions and branch turn-ups never collide on RFC 1918 space.

:::predict What is the shortest valid compressed representation of IPv6 address `2001:0db8:0000:0000:0000:ff00:0042:8329`?
Compressing leading zeros and collapsing one longest run of all-zero hextets gives `2001:db8::ff00:42:8329`.
:::

:::warning Avoid using `::` twice in the same IPv6 address
- **Using `::` twice.** It may appear only once in an address.
- **Using a prefix other than /64 on a LAN.** SLAAC requires /64.
- **Thinking NAT is a firewall.** Add a stateful firewall in IPv6 as well, since hosts get global addresses.
- **Forgetting that link-local addresses need a zone.** On a multi-interface host, specify the interface (`%7`, `%eth0`).
- **Disabling IPv6 to "fix" a problem.** It can break features and hides the real fault. Troubleshoot it properly.
- **Overlapping branch ranges.** Keep an IP address management (IPAM) register of every allocated prefix.
:::

:::exam-lens Apply VLSM sizing, NAT/PAT translation, and IPv6 notation rules
- Identify an IPv6 address type from its prefix.
- Shorten or expand an IPv6 address correctly.
- Explain SLAAC, DHCPv6 and the role of Router Advertisements.
- Distinguish static NAT, dynamic NAT and PAT.
- Summarize contiguous subnets and recognize dual stack, tunneling and NAT64.

Key takeaways:

- PAT lets many private hosts share one public address by using different source ports.
- Summarizing contiguous subnets gives smaller routing tables.
- IPv6 has 128-bit addresses, no broadcast, and a /64 as the normal subnet.
- Link-local, unique local and global unicast are the address types to know.
- Hosts configure with SLAAC or DHCPv6, and Neighbor Discovery replaces ARP.
:::
