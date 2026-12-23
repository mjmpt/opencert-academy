---
id: netp-l-1.2b
exam: netplus
exam_version: "V9 (N10-009), launched 2024-06-20"
objective_ids: [netp-1.2]
lang: en
title: "Network functions: VPN, QoS, NTP, caching and other services"
summary: "The applications and functions that run on or beside network devices, from VPN and QoS to content delivery and traffic shaping."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/glossary/term/virtual_private_network
    title: "Virtual private network (NIST CSRC glossary)"
    checked: 2026-11-23
    expect: ["virtual private network"]
  - url: https://www.rfc-editor.org/rfc/rfc2474
    title: "RFC 2474, Differentiated Services Field (IETF)"
    checked: 2026-11-23
    expect: ["differentiated services"]
  - url: https://www.rfc-editor.org/rfc/rfc5905
    title: "RFC 5905, Network Time Protocol Version 4 (IETF)"
    checked: 2026-11-23
    expect: ["stratum"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Voice calls clip until QoS prioritizes real-time traffic
After a move to IP telephony, users complain that calls sound choppy at 10:00 when the finance team uploads backups to a cloud provider. The uplink is not down. It is full. The network team has to decide whether to buy more bandwidth or to apply quality of service. At the same time, a remote worker needs secure access, and the logs from two switches show timestamps that are three minutes apart. All three problems belong to the same objective: the functions that network devices provide beyond simple forwarding.
:::

## Compare VPN, QoS, NTP, proxy, caching, and CDN services

### Virtual private networks

A VPN creates a protected logical connection across an untrusted network. NIST defines a VPN as a virtual network built on top of existing networks that provides secure communications.

- **Site-to-site VPN** joins two networks, for example a branch and the head office, using gateways at each end. Users do not notice it.
- **Client-to-site (remote access) VPN** lets one device connect to the corporate network. It uses a client or the operating system.
- **Clientless VPN** gives access through a web browser, usually to selected applications.
- **Full tunnel** sends all traffic through the VPN, **split tunnel** only sends corporate traffic and lets Internet traffic go direct.
- Common technologies are IPsec (Layer 3, defined in RFC 4301) and TLS-based VPNs. IPsec uses ESP to encrypt and authenticate.

### Quality of service

QoS decides which traffic gets priority when a link is congested. It does not create bandwidth.

1. **Classify** traffic, for example voice as high priority, video conferencing as medium, backup as low.
2. **Mark** it, typically with a DSCP value in the IP header. RFC 2474 defines the Differentiated Services field. Voice is commonly marked EF (Expedited Forwarding, DSCP 46).
3. **Queue** it so that high priority queues are served first.
4. **Police or shape** it. Policing drops traffic above a rate. Shaping buffers it and sends at a steady rate.

Voice is sensitive to **latency**, **jitter** (variation in delay) and **packet loss**. Backups are not.

### Time to live (TTL)

TTL is an IPv4 header field (hop limit in IPv6). Every router decrements it by one. When it reaches zero the packet is dropped and an ICMP "time exceeded" message is returned. TTL stops loops from circulating forever, and `traceroute` abuses it to map the path. In DNS, a different TTL controls how long a record may be cached.

### Network Time Protocol

NTP (RFC 5905) synchronizes clocks. It uses a hierarchy of **strata**: stratum 0 are reference clocks such as GPS or atomic clocks, stratum 1 servers are directly connected to them, and each further hop adds one. Accurate time is required for log correlation, Kerberos authentication and certificate validity. NTP uses UDP port 123.

### Content delivery networks and caching

A **CDN** places copies of static content on edge servers close to users. It reduces latency and shields the origin server. Caching proxies and browser caches follow the same principle.

### Traffic shaping, bandwidth and rate limiting

Shaping is deliberately delaying packets to match a contracted rate. ISPs commonly police at the contracted rate. Rate limiting also helps protect services from abuse.

### Other functions you should recognize

| Function | What it does |
|---|---|
| NAT / PAT | Translates private addresses to public ones, many hosts to one address using ports |
| DHCP relay | Forwards DHCP broadcasts to a server on another network |
| Port mirroring (SPAN) | Copies traffic from one port to an analyzer |
| Link aggregation | Bundles several links into one logical link |
| Load balancing | Spreads sessions over servers or links |
| Content filtering | Blocks categories of web content |
| Geofencing | Allows or blocks by geography or location |
| Wake on LAN | Powers a PC on by a magic packet |

## Tune supporting network functions for reliability

**Fixing the call quality.** The team classifies SIP and RTP voice traffic and marks it EF at the access switch, then trusts the marking only from the phones' VLAN. On the WAN edge router they create a priority queue for EF and a smaller queue for backup traffic. A simplified Cisco-style policy looks like this:

```
class-map match-any VOICE
 match dscp ef
policy-map WAN-OUT
 class VOICE
  priority percent 20
 class class-default
  fair-queue
interface GigabitEthernet0/0
 service-policy output WAN-OUT
```

The voice queue is now served first and limited to 20 percent so it cannot starve other traffic. Verification uses `show policy-map interface`, where drops should appear in the default class and not in VOICE.

**Giving the remote worker access.** A client-to-site VPN lets the worker authenticate with a certificate or MFA and receive an address from the VPN pool. With split tunnelling, a ping to a corporate server goes through the tunnel while video calls to the public Internet do not.

```
C:\> route print 10.*
Network Destination  Netmask         Gateway        Interface
10.0.0.0             255.0.0.0       172.16.99.1    172.16.99.2
```

The corporate range `10.0.0.0/8` has a route through the VPN adapter (`172.16.99.2`), which is the sign of split tunnelling.

**Fixing the clocks.** Both switches are pointed at the same internal NTP servers, which sync to two external stratum 1 or 2 sources:

```
ntp server 10.0.0.10
ntp server 10.0.0.11
show ntp status
Clock is synchronized, stratum 3, reference is 10.0.0.10
```

After this, syslog from all devices sorts correctly in the SIEM.

### VPN types compared

| Type | Connects | Typical use |
|---|---|---|
| Site-to-site IPsec | Network to network | Branch to head office |
| Client-to-site | One user device to a network | Remote workers |
| Clientless SSL/TLS | Browser to selected apps | Contractor portal |
| Always-on | Device auto-connects | Managed laptops |

Document DSCP queues end to end across switches, routers, and WAN handoffs. Marking VoIP traffic EF at the access port helps little if an upstream queue ignores or remarks those bits.

:::predict Why do Kerberos authentication and security log correlation both fail when NTP drifts by more than five minutes?
Kerberos rejects tickets outside its clock-skew window, and drifted timestamps break cross-device timeline reconstruction in SIEM logs.
:::

:::warning Avoid applying QoS marking without trusting it across trunks
- **Treating QoS as extra bandwidth.** It only chooses who waits. If the link is chronically full, buy capacity.
- **Marking without trust boundaries.** Users can mark their own packets as EF. Re-mark at the edge.
- **Using full tunnel for everything.** It overloads the VPN concentrator and slows video calls. Use split tunnel where policy allows.
- **Ignoring time sync.** Kerberos tolerates only small skew (five minutes by default) and log correlation fails otherwise.
- **Confusing the two TTLs.** IP TTL counts hops, DNS TTL counts seconds of caching.
- **Shaping and policing mixed up.** Shaping delays, policing drops.
:::

:::exam-lens Select the network service that solves each operational gap
- Match a requirement (secure remote access, priority for voice, synchronized logs, offloading static content) to the right function.
- Explain the difference between site-to-site, client-to-site, full tunnel and split tunnel VPNs.
- Describe what QoS classification, marking and queuing do and which metrics voice needs.
- Explain TTL and the NTP stratum hierarchy.
- Identify the function of NAT, port mirroring and link aggregation in a scenario.

Key takeaways:

- VPNs protect traffic across untrusted networks, in site-to-site or client-to-site form.
- QoS classifies, marks and queues traffic so latency-sensitive flows go first during congestion.
- TTL stops loops and enables traceroute, while NTP strata distribute accurate time.
- CDNs and caches put content near users and reduce load on the origin.
- Port mirroring, link aggregation and NAT are common supporting functions to recognize.
:::
