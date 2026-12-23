---
id: netp-l-3.4
exam: netplus
exam_version: "V9 (N10-009), launched 2024-06-20"
objective_ids: [netp-3.4]
lang: en
title: "IPv4 and IPv6 network services: DHCP, DNS, NTP and address assignment"
summary: "How to implement core network services: DHCP scopes, options, reservations and relay, SLAAC and DHCPv6, DNS records, zones and security, and NTP time synchronization."
origin: ai-draft
sources:
  - url: https://www.rfc-editor.org/rfc/rfc2131
    title: "RFC 2131, Dynamic Host Configuration Protocol"
    checked: 2026-11-24
    expect: ["dynamic host configuration protocol"]
  - url: https://www.rfc-editor.org/rfc/rfc4862
    title: "RFC 4862, IPv6 Stateless Address Autoconfiguration"
    checked: 2026-11-24
    expect: ["stateless address autoconfiguration"]
  - url: https://www.rfc-editor.org/rfc/rfc1035
    title: "RFC 1035, Domain names: implementation and specification"
    checked: 2026-11-24
    expect: ["domain names"]
  - url: https://www.rfc-editor.org/rfc/rfc5905
    title: "RFC 5905, Network Time Protocol Version 4"
    checked: 2026-11-24
    expect: ["network time protocol"]
  - url: https://www.rfc-editor.org/rfc/rfc8415
    title: "RFC 8415, Dynamic Host Configuration Protocol for IPv6 (DHCPv6)"
    checked: 2026-11-24
    expect: ["dhcpv6"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Remote branch clients pull 169.254.x.x APIPA addresses
A company opens a new office floor with 150 users, 40 IP phones, 20 printers and a guest Wi-Fi network. On day one, new laptops get addresses in the 169.254 range, phones cannot find their call server, users on one VLAN cannot resolve internal names, and the domain controller logs authentication errors because the switches show the wrong time. Each symptom points to a core network service. The technician must set up DHCP, DNS and NTP properly for IPv4 and IPv6.
:::

## Operate DHCP DORA, DNS records, NTP sync, and IPv6 SLAAC

### DHCP for IPv4

The **Dynamic Host Configuration Protocol** assigns IP settings automatically. The exchange is **DORA**: **Discover** (client broadcast), **Offer** (server proposes an address), **Request** (client asks for it), **Acknowledge** (server confirms). Clients use UDP 68, servers UDP 67.

- A **scope** is a range of addresses for one subnet, with **exclusions** for static devices.
- A **reservation** always gives one device (identified by MAC address) the same address, useful for printers.
- **Lease time** controls how long a client keeps the address; clients renew at half the lease. Short leases suit guest networks; longer leases suit stable offices.
- **Options** deliver settings: default gateway (option 3), DNS servers (option 6), domain name (option 15), NTP servers (option 42), and vendor options such as a call server or TFTP server for phones (for example option 150 on some phone systems, or option 66).
- A client that cannot reach a DHCP server gives itself an **APIPA** (link-local) address in **169.254.0.0/16**, which works only on the local segment.

**DHCP relay**: DHCP Discover is a broadcast and does not cross routers. A router or layer 3 switch with a **relay agent** (often configured as an "IP helper" address) forwards it as unicast to a central DHCP server and tells the server which subnet the request came from.

### IPv6 address assignment

- **SLAAC** (stateless address autoconfiguration): the router sends **Router Advertisements** with the prefix; the host builds its own address (with a random or privacy-based interface ID) and uses the router as gateway.
- **Stateless DHCPv6**: SLAAC for the address, DHCPv6 for extra options such as DNS servers.
- **Stateful DHCPv6**: the server assigns addresses, like DHCP for IPv4.
- Router Advertisement flags (M and O) tell hosts which method to use. Every IPv6 interface also has a **link-local** address in **fe80::/10**.

### DNS

The **Domain Name System** maps names to addresses and more, on UDP and TCP port **53**.

| Record | Purpose |
|---|---|
| A / AAAA | Name to IPv4 / IPv6 address |
| CNAME | Alias to another name |
| MX | Mail servers for a domain |
| TXT | Text, used for SPF, DKIM and domain verification |
| PTR | Address to name (reverse lookup) |
| NS | Name servers for a zone |
| SOA | Start of authority: zone serial and timers |
| SRV | Location of a service (host and port), used by Active Directory and VoIP |

**Zones**: **forward** zones (names to addresses) and **reverse** zones (addresses to names). A **primary** server holds the writable copy; **secondary** servers get copies by **zone transfer**. **Recursive** resolvers look up answers on behalf of clients; **authoritative** servers answer for their own zones. **TTL** sets how long answers are cached. **Split-horizon DNS** gives internal users internal answers. Security features: **DNSSEC** signs records so resolvers can check authenticity; **DNS over HTTPS (DoH)** and **DNS over TLS (DoT, port 853)** encrypt queries.

### NTP

The **Network Time Protocol** (UDP **123**) synchronizes clocks. **Stratum** describes distance from a reference clock: stratum 0 is the clock (GPS, atomic), stratum 1 servers connect to it directly, and so on. Correct time matters for authentication (Kerberos rejects large clock differences), log correlation, certificates and scheduled tasks. Use at least two or three internal NTP sources that sync to trusted upstream servers; **NTS** (Network Time Security) adds authentication.

### IP address management

As networks grow, spreadsheets of addresses go out of date. An **IPAM** tool tracks subnets, DHCP scopes, reservations and DNS records in one place, often by integrating with the DHCP and DNS servers, and shows which addresses are free. It helps avoid conflicts and speeds up planning new VLANs.

```oca-walkthrough
{
  "id": "netp-l-3-4-dhcp-dora",
  "mode": "flow",
  "platform": "DHCPv4 Lease Workflow",
  "title": "DHCP DORA four-step address assignment",
  "caption": "Clients move from no IP address to a leased configuration in four packets.",
  "trademark": "Illustrative schematic aligned to the CompTIA Network+ (N10-009) exam domain topics. CompTIA and Network+ are registered trademarks of CompTIA, Inc. OpenCert Academy is not affiliated with CompTIA.",
  "nodes": [
    {
      "id": "disc",
      "label": "D: Discover",
      "sub": "Client broadcast"
    },
    {
      "id": "off",
      "label": "O: Offer",
      "sub": "Server IP proposal"
    },
    {
      "id": "req",
      "label": "R: Request",
      "sub": "Client confirms"
    },
    {
      "id": "ack",
      "label": "A: Acknowledge",
      "sub": "Lease active"
    }
  ],
  "steps": [
    {
      "label": "1. DHCPDISCOVER",
      "note": "Client broadcasts to 255.255.255.255 on UDP 67 asking for a DHCP server (relays forward unicast across routers).",
      "activeNodes": [
        "disc"
      ]
    },
    {
      "label": "2. DHCPOFFER",
      "note": "Server offers an available IP, mask, lease duration, and options on UDP 68.",
      "activeNodes": [
        "off"
      ]
    },
    {
      "label": "3. DHCPREQUEST",
      "note": "Client formally requests the chosen offer so other DHCP servers withdraw theirs.",
      "activeNodes": [
        "req"
      ]
    },
    {
      "label": "4. DHCPACK",
      "note": "Server confirms the lease along with default gateway and DNS server addresses.",
      "activeNodes": [
        "ack"
      ]
    }
  ]
}
```

## Deploy relay agents and redundant service infrastructure

The technician sets up services for the new floor (VLAN 10 users, VLAN 20 phones, VLAN 30 printers, VLAN 40 guests):

1. **DHCP scopes** on the central server, one per VLAN, with exclusions for the first 20 addresses. Lease 8 days for users, 4 hours for guests. Printer reservations by MAC address. Phone scope with the call server option.
2. **Relay** on the layer 3 switch, because the DHCP server is in the data center:

```
interface Vlan10
 ip address 10.10.10.1 255.255.255.0
 ip helper-address 10.0.5.10
interface Vlan20
 ip address 10.10.20.1 255.255.255.0
 ip helper-address 10.0.5.10
```

The missing relay on VLAN 10 was the cause of the 169.254 addresses.

3. **IPv6**: Router Advertisements with the prefix `2001:db8:10:10::/64`, the O flag set, and stateless DHCPv6 handing out DNS servers.
4. **DNS**: internal zone `corp.example` with A and AAAA records for servers, PTR records in the reverse zones, SRV records created by Active Directory. The guest VLAN uses public resolvers only.
5. **NTP**: two internal NTP servers sync to public stratum 1 and 2 sources; all switches and servers point to them:

```
ntp server 10.0.5.20
ntp server 10.0.5.21
clock timezone UTC 0
```

Testing from a client:

```
ipconfig /all          (address, gateway, DNS from DHCP)
nslookup fileserver.corp.example
nslookup 10.0.5.30     (reverse lookup)
w32tm /query /status   (time source and offset)
```

When DHCP servers live in a central data center, configure a DHCP relay (`ip helper-address`) on every remote router interface so broadcast Discover packets convert to unicast.

:::predict Which four messages complete a standard IPv4 DHCP lease negotiation in order?
Discover, Offer, Request, and Acknowledge (DORA).
:::

:::warning Avoid configuring DHCP pools without excluding static infrastructure IPs
- **No DHCP relay on a new VLAN.** Clients fall back to APIPA addresses. Configure the helper address.
- **Scopes that overlap static addresses.** Address conflicts appear. Exclude static ranges.
- **Missing PTR records.** Some applications and logs depend on reverse lookups. Create reverse zones.
- **Long DNS TTLs before a migration.** Clients keep old addresses for hours. Lower TTLs in advance.
- **Devices without NTP.** Authentication fails and logs cannot be correlated. Point everything to the same time sources.
- **Rogue DHCP servers.** A home router plugged in hands out wrong addresses. Enable DHCP snooping on switches.
:::

:::exam-lens Troubleshoot DHCP relays, DNS record types, and IPv6 assignment
- Configure DHCP scopes, exclusions, reservations, lease times, options and relay.
- Explain SLAAC, stateless and stateful DHCPv6 and link-local addressing.
- Choose DNS record types, zone types and DNS security options (DNSSEC, DoH, DoT).
- Explain NTP, stratum levels and why time synchronization matters.
- Recognize symptoms such as APIPA addresses and name resolution failures.

Key takeaways:

- DHCP assigns IPv4 settings through DORA; relay agents carry requests across routers.
- IPv6 hosts use SLAAC, stateless DHCPv6 or stateful DHCPv6.
- DNS records map names to addresses and services; zones, TTLs and DNSSEC control behavior and trust.
- NTP keeps clocks aligned for authentication, logs and certificates.
- Many day-one problems are missing relays, records or time sources.
:::
