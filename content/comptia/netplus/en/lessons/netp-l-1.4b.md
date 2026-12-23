---
id: netp-l-1.4b
exam: netplus
exam_version: "V9 (N10-009), launched 2024-06-20"
objective_ids: [netp-1.4]
lang: en
title: "Service protocols and traffic types"
summary: "Directory, file, mail, remote access and database protocols in context, and the unicast, multicast, broadcast and anycast traffic types."
origin: ai-draft
sources:
  - url: https://www.rfc-editor.org/rfc/rfc2131
    title: "RFC 2131, Dynamic Host Configuration Protocol (IETF)"
    checked: 2026-11-23
    expect: ["lease"]
  - url: https://www.rfc-editor.org/rfc/rfc4291
    title: "RFC 4291, IP Version 6 Addressing Architecture (IETF)"
    checked: 2026-11-23
    expect: ["link-local"]
  - url: https://www.rfc-editor.org/rfc/rfc5424
    title: "RFC 5424, The Syslog Protocol (IETF)"
    checked: 2026-11-23
    expect: ["severity"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Broadcast storm traced to misconfigured multicast video stream
Three tickets arrive in one morning. A printer cannot be found by a new laptop even though it works on the old one. A video stream to a training room sends the same data to 40 receivers and saturates the access switch. A DNS provider's name servers answer from different data centers depending on where users are. The causes are different traffic types: broadcast discovery that stops at a router, multicast that is flooded because no one is managing it, and anycast routing. This lesson places services into their protocols and explains the four traffic types.
:::

## Compare unicast, broadcast, multicast, and anycast traffic

### Traffic types

| Type | Sent to | Examples | Notes |
|---|---|---|---|
| Unicast | One specific host | Web browsing, SSH | Most traffic |
| Broadcast | Every host on the local network | ARP request, DHCP discover | IPv4 only. IPv6 has no broadcast. Stops at routers |
| Multicast | A group of interested hosts | Video distribution, routing protocol hellos | IPv4 `224.0.0.0/4`, IPv6 `ff00::/8` |
| Anycast | The nearest of several hosts sharing one address | Public DNS resolvers, CDNs | Routing chooses the closest instance |

The Ethernet broadcast address is `ff:ff:ff:ff:ff:ff`. A multicast group such as `224.0.0.5` (all OSPF routers) maps to a MAC starting `01:00:5e`. Switches flood multicast to every port unless **IGMP snooping** lets them forward only to ports with interested receivers. IPv6 uses multicast heavily, for example `ff02::1` for all nodes and `ff02::2` for all routers, and RFC 4291 defines the multicast and link-local scopes.

### Service protocols in context

**Addressing and naming**
- **DHCP** (UDP 67/68) leases an address, mask, gateway and DNS server for a period (RFC 2131). The sequence is Discover, Offer, Request, Acknowledge (DORA).
- **DNS** (UDP/TCP 53) resolves names to addresses.
- **NTP** (UDP 123) distributes time.

**Remote access and files**
- **SSH** (TCP 22) for secure shell, with SFTP and SCP riding on it.
- **Telnet** (TCP 23) and **FTP** (TCP 20, 21) send credentials in clear text.
- **RDP** (TCP 3389) for Windows remote desktop.
- **SMB** (TCP 445) for Windows file and printer sharing. **NFS** (TCP/UDP 2049) for Unix file shares.
- **TFTP** (UDP 69) to boot and load firmware without authentication.

**Mail**
- **SMTP** (25, or 587 for submission) sends. **POP3** (110) downloads and normally deletes. **IMAP** (143) keeps mail on the server and syncs folders. Secure versions use 465 or 587 with TLS, 995 and 993.

**Directory and authentication**
- **LDAP** (389) queries a directory and **LDAPS** (636) encrypts it. **Kerberos** (88) provides ticket-based authentication. **RADIUS** (UDP 1812/1813) and **TACACS+** (TCP 49) authenticate administrators and network access.

**Management and logging**
- **SNMP** (UDP 161 for polling, 162 for traps) monitors devices. **Syslog** (UDP 514) forwards logs, with severity levels from 0 (emergency) to 7 (debug) as defined in RFC 5424.

**Voice and real time**
- **SIP** (5060/5061) sets up calls, **RTP** carries the audio and video. Both are sensitive to jitter.

### Common database ports
Microsoft SQL Server 1433, Oracle 1521, MySQL 3306, PostgreSQL 5432.

### Layer 3 services and discovery
ICMP provides diagnostics (echo request and reply, destination unreachable, time exceeded). ARP maps IPv4 to MAC. In IPv6, Neighbor Discovery (ICMPv6) replaces ARP and also announces routers.

## Map enterprise service protocols to traffic patterns

**Ticket 1: the printer.** The old laptop discovers the printer through a broadcast-based protocol (such as NetBIOS name lookup or mDNS multicast). The new laptop is on a different VLAN. Broadcasts and link-local multicast do not cross the router, so discovery fails. The fix is to use the printer's IP or DNS name, or to configure a discovery relay.

```
C:\> arp -a
Interface: 10.10.10.55 --- 0x7
  Internet Address      Physical Address      Type
  10.10.10.1            00-aa-bb-11-22-33     dynamic
  10.10.10.255          ff-ff-ff-ff-ff-ff     static
  224.0.0.22            01-00-5e-00-00-16     static
```

The last two lines show the broadcast address and an IGMP multicast group mapping to the `01-00-5e` MAC prefix.

**Ticket 2: the stream.** Unicasting 4 Mbps to 40 receivers needs 160 Mbps from the sender. Multicast needs only 4 Mbps from the sender because the network replicates the stream. But without IGMP snooping the switch treats unknown multicast like broadcast and floods it into every port, including the PCs that did not subscribe. Enabling snooping and an IGMP querier fixes it:

```
ip igmp snooping
ip igmp snooping vlan 40
show ip igmp snooping groups
Vlan  Group          Type  Ports
40    239.10.10.10   igmp  Gi1/0/12, Gi1/0/14
```

**Ticket 3: anycast.** Several data centers announce the same address, for example `192.0.2.53`, from different locations using BGP. Each user's traffic follows the shortest route to a nearby instance. If one data center goes down, its announcement is withdrawn and users move automatically. Anycast serves stateless, short exchanges such as DNS very well.

A dig query confirms the answering server's identity if the provider supports a diagnostic name, and `traceroute` shows different last hops from different cities.

### Reading a DHCP exchange

On a client that has just joined the network, the four DORA steps look like this in a capture. Notice that the first two messages are broadcasts, because the client has no address yet:

```
1 0.0.0.0        > 255.255.255.255  DHCP Discover  (client MAC aa:bb:cc:00:11:22)
2 10.10.10.2     > 255.255.255.255  DHCP Offer     (offers 10.10.10.55, lease 8 hours)
3 0.0.0.0        > 255.255.255.255  DHCP Request   (asks for 10.10.10.55)
4 10.10.10.2     > 255.255.255.255  DHCP ACK       (gateway 10.10.10.1, DNS 10.10.10.2)
```

If the DHCP server sits on another network, the router needs a **DHCP relay** (`ip helper-address` on Cisco-style devices) that converts the broadcast into a unicast to the server. Without it, clients on that VLAN fall back to an automatic private address in `169.254.0.0/16` and cannot reach anything outside their segment.

### Choosing the traffic type

| Goal | Use |
|---|---|
| Talk to one host | Unicast |
| Discover hosts on a segment | Broadcast (IPv4) or multicast (IPv6) |
| Send one stream to many | Multicast |
| Reach the closest of many replicas | Anycast |

When troubleshooting sluggish wireless segments, check for chatty broadcast and multicast protocols (mDNS, NetBIOS, SSDP) consuming airtime at low basic data rates across crowded access points.

:::predict Why do IPv6 networks replace IPv4 broadcasts with multicast groups?
Multicast delivers packets only to subscribed nodes instead of forcing every host on the subnet to interrupt its CPU to inspect broadcast frames.
:::

:::warning Avoid forwarding unrestricted multicast across low-bandwidth WAN links
- **Expecting broadcasts across VLANs.** Each VLAN is a broadcast domain. Routers stop broadcasts.
- **Multicast without IGMP snooping.** It behaves like broadcast on switches.
- **Looking for IPv6 broadcast.** IPv6 replaced it with multicast.
- **Choosing POP3 for multi-device users.** IMAP keeps one view across devices.
- **Sending credentials over Telnet, FTP or HTTP.** Use SSH, SFTP or FTPS, and HTTPS.
- **Treating anycast as load balancing for sessions.** A route change mid-session can move a TCP connection to another instance, so anycast suits short, stateless exchanges.
:::

:::exam-lens Distinguish traffic delivery types and core network services
- Identify unicast, broadcast, multicast and anycast from a description and give an example.
- Match a protocol to its purpose and port, including secure alternatives.
- Explain what DHCP DORA, IGMP snooping and ARP do.
- Predict whether broadcast or multicast discovery works across VLANs and routers.
- Choose between POP3 and IMAP, or between RADIUS and TACACS+, from a requirement.

Key takeaways:

- Unicast is one to one, broadcast one to all on the segment, multicast one to a group and anycast one to the nearest.
- IPv6 uses multicast and has no broadcast.
- DHCP uses DORA, DNS resolves names, NTP syncs time, SNMP monitors and syslog collects logs.
- Secure protocols (SSH, HTTPS, LDAPS, SNMPv3, IMAPS) replace clear text ones.
- IGMP snooping stops multicast from flooding every switch port.
:::
