---
id: cbr-l-1.10
exam: cbrops
exam_version: "v1.2 (200-201 CCNACBR)"
objective_ids: [cbr-1.10]
lang: en
title: "Isolating a compromised host with the 5-tuple"
summary: "What the 5-tuple is (source IP, destination IP, source port, destination port, protocol), how it identifies a connection in flow and firewall logs, and how to use it step by step to isolate a compromised host in a grouped set of logs, including NAT."
origin: ai-draft
sources:
  - url: https://datatracker.ietf.org/doc/html/rfc7011
    title: "RFC 7011, IP Flow Information Export (IPFIX) protocol"
    checked: 2026-11-25
    expect: ["ipfix"]
  - url: https://csrc.nist.gov/glossary/term/indicator_of_compromise
    title: "Indicator of compromise (NIST CSRC glossary)"
    checked: 2026-11-25
    expect: ["indicator"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A threat intelligence partner warns a university that one of its addresses contacted a known command and control server at 14:32 UTC yesterday. The partner can only see the university's public address, 198.51.100.20, and the destination 192.0.2.77 on port 8443. Behind that public address sit 12,000 students and staff, all sharing it through port address translation. The analyst has firewall logs, NAT logs and flow records from the campus core. The task: find the single internal host that made the connection, so it can be isolated before it does more harm.

## What you need to know

### The 5-tuple

A network connection is identified by five values, the **5-tuple**:

1. **Source IP address**
2. **Destination IP address**
3. **Source port**
4. **Destination port**
5. **Protocol** (for example TCP 6, UDP 17, ICMP 1)

Together they uniquely identify a flow at a given time. Flow export protocols such as NetFlow and IPFIX (RFC 7011) use these key fields to group packets into flow records, adding counters such as bytes, packets, start and end times, and TCP flags.

### Why each element matters

- **Source and destination IP** tell you who talked to whom. Alone they are often not enough, because many hosts share an address behind NAT, and one host has many connections.
- **Destination port** suggests the service (443 HTTPS, 53 DNS, 3389 RDP), though attackers can use any port.
- **Source port** is usually an ephemeral port chosen by the client for each connection. It is the key that ties one specific connection together across devices, especially across NAT.
- **Protocol** separates TCP from UDP connections with the same addresses and ports.

### The 5-tuple and NAT

With **PAT** (port address translation), the firewall rewrites the internal source IP and source port to the public IP and a new source port. The **NAT translation log** records the mapping: inside IP and port to outside IP and port, with a timestamp. To find the internal host, you match the outside 5-tuple and time in the NAT log, then read the inside address.

### Working with grouped logs

When logs from many devices are grouped together, the 5-tuple and the timestamp let you join records that describe the same connection: the firewall allow entry, the NAT translation, the flow record and the proxy log. Time must be aligned, ideally all in UTC with NTP-synchronized clocks. Allow a small time tolerance, because devices log at slightly different moments.

### From one connection to the host's full activity

Once you know the internal host, pivot on its IP address (and, through DHCP logs, its MAC address and hostname) to see everything else it did: other destinations, DNS queries, lateral connections. That defines the scope of the compromise and the right isolation action.

### The 5-tuple beyond firewalls

The same five values appear in many other tools, which is what makes the 5-tuple so useful for correlation. An IDS alert lists the source and destination addresses and ports of the packet that matched a signature. A proxy log lists the client address and port. A packet capture can be filtered on the exact 5-tuple to show only that conversation; in Wireshark, the Conversations view and the "Follow TCP Stream" feature both work on it. EDR tools record the local and remote address and port for each network connection a process makes, so the 5-tuple from a network alert can be matched to the process that owned the socket. When you hand an investigation to another team, quoting the full 5-tuple and the UTC time removes any doubt about which connection you mean.

### Common traps in grouped logs

Grouped logs often mix pre-NAT and post-NAT views of the same connection: an internal firewall logs the private address, the internet edge logs the public one. Check which side of the translation each device sits on. Also remember that a connection has two directions. A reply from server to client swaps the source and destination fields, so search for both orders when you filter. Finally, long-lived connections can appear as several flow records, because exporters cut active flows into pieces at a configured timeout; add them together before you judge the volume.

## How it works in practice

The analyst starts from the partner's report and works inward.

```text
Step 1: external view (from threat intelligence partner)
  time 14:32:07 UTC  src 198.51.100.20  dst 192.0.2.77  dport 8443  proto TCP  sport ?

Step 2: perimeter firewall log, filter dst=192.0.2.77 dport=8443, 14:31 to 14:34
  14:32:07 ALLOW TCP 198.51.100.20:40121 -> 192.0.2.77:8443 (post-NAT)

Step 3: NAT translation log, match outside 198.51.100.20:40121 at 14:32:07
  14:32:07 TRANSLATE inside 10.44.8.143:52344 -> outside 198.51.100.20:40121 proto TCP

Step 4: core flow record, match the inside 5-tuple
  start 14:32:07 src 10.44.8.143 sport 52344 dst 192.0.2.77 dport 8443 proto 6
  bytes out 4,812  bytes in 1,206  packets 18  flags SYN,ACK,PSH,FIN

Step 5: DHCP log, 10.44.8.143 at 14:32
  lease to MAC 3c:52:82:aa:19:0e  hostname LIB-PC-031 (library public workstation)
```

### Scoping the host's activity

The analyst pivots on 10.44.8.143 in the flow records for the last 48 hours:

```text
src 10.44.8.143 -> 192.0.2.77:8443   every 300 s since 09:10 yesterday (beaconing)
src 10.44.8.143 -> 10.44.0.0/16:445  attempts to 37 internal hosts at 15:05 (SMB scanning)
DNS from 10.44.8.143: update-check[.]example-cdn[.]net resolved to 192.0.2.77
```

Regular five-minute connections to the same destination look like command and control beaconing, and the SMB attempts suggest the malware tried to spread. The analyst recommends isolating LIB-PC-031 at the switch port, blocking 192.0.2.77, and checking the 37 internal hosts for successful SMB sessions.

### Why the source port mattered

Without the source port, step 3 would return hundreds of translations from 198.51.100.20 at 14:32. The outside source port 40121 narrowed it to exactly one internal host.

## Common pitfalls

- **Ignoring the source port.** Behind PAT, it is the only way to separate hosts sharing one public IP.
- **Unsynchronized clocks.** Use UTC and NTP, and allow a small time window when joining logs.
- **Stopping at the IP address.** Use DHCP or asset data to find the device and user, since IPs change.
- **Isolating without scoping.** Check the host's other connections for lateral movement first, or at the same time.
- **Forgetting the protocol.** TCP and UDP flows with the same addresses and ports are different connections.

## Exam focus

- Name the five elements of the 5-tuple.
- Use the 5-tuple and timestamps to correlate firewall, NAT, flow and proxy logs.
- Explain why the source port is critical behind PAT.
- Isolate a compromised host from a grouped set of logs and scope its activity.

## Summary

- The 5-tuple is source IP, destination IP, source port, destination port and protocol.
- Flow records are built on the 5-tuple plus counters and times.
- NAT logs map outside 5-tuples back to inside hosts; the source port is the key.
- Join logs on 5-tuple and time, then pivot on the internal host to scope the incident.
- Use DHCP and asset data to turn an IP address into a device to isolate.
