---
id: cbr-l-4.5
exam: cbrops
exam_version: "v1.2 (200-201 CCNACBR)"
objective_ids: [cbr-4.5]
lang: en
title: "Full packet data from taps versus transactional data such as NetFlow"
summary: "How full packet data captured from taps and monitoring compares with transactional flow data such as NetFlow and IPFIX: content, size, retention, privacy, the questions each answers, and how they are used together in network traffic analysis."
origin: ai-draft
sources:
  - url: https://datatracker.ietf.org/doc/html/rfc7011
    title: "RFC 7011, IP Flow Information Export (IPFIX) protocol"
    checked: 2026-11-25
    expect: ["ipfix"]
  - url: https://www.tcpdump.org/manpages/tcpdump.1.html
    title: "tcpdump manual page (tcpdump.org)"
    checked: 2026-11-25
    expect: ["tcpdump"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A university's network security team has a limited budget for monitoring storage. The internet link runs at 10 Gbps on average during the day. One proposal is to capture every packet on the link and keep it for 30 days. Another is to export NetFlow from the border routers and keep it for a year. The CIO asks the SOC lead what the SOC would gain and lose with each choice, using last term's incident, a compromised research server that sent data out for three months, as the test case.
:::

## What you need to know

### Full packet data

**Full packet data** (full packet capture, FPC) is a copy of every packet, including all headers and the **payload**, captured from a tap or SPAN port with tools such as tcpdump and stored in pcap files.

- **Content**: everything on the wire: application data, file transfers, commands, credentials in clear-text protocols.
- **Strengths**: the most complete evidence; you can reconstruct sessions, extract files, read commands, see exact exploit payloads, and re-analyze old traffic with new signatures.
- **Weaknesses**: enormous storage needs; short retention on busy links; payload is often encrypted; privacy and legal concerns because it contains user content; slower to search.

Storage estimate: 10 Gbps average is about 1.25 GB per second, or about 108 TB per day. Thirty days is over 3 PB, before indexing.

### Transactional data: NetFlow and IPFIX

**NetFlow** and the IETF standard **IPFIX** (RFC 7011) export **flow records**: one record per flow, where a flow is a set of packets sharing key fields (the 5-tuple and often interface and type of service) during a time period.

- **Content**: source and destination IP and port, protocol, start and end time, packet and byte counts, TCP flags, input and output interfaces, sometimes next hop, VLAN and application ID. **No payload**.
- **Strengths**: small (often well under 1% of traffic volume), so it can be kept for months or years; quick to search; covers the whole network cheaply because routers and switches export it; shows communication patterns, volumes, scans, beaconing and lateral movement.
- **Weaknesses**: no content; cannot show what was transferred or prove what was said; **sampled** NetFlow (for example 1 in 1,000 packets) misses short flows and gives estimates; long flows may be split into several records by active timeouts.

### Comparison

| Aspect | Full packet data | NetFlow / IPFIX |
|---|---|---|
| Payload | Yes | No |
| Size | Same as traffic | A small fraction of traffic |
| Typical retention | Hours to days | Months to years |
| Coverage | Where taps are placed | Every exporting router or switch |
| Answers | What exactly was sent? | Who talked to whom, when, how much? |
| Encrypted traffic | Payload unreadable, headers visible | Same metadata as for clear traffic |
| Privacy impact | High | Lower |
| Search speed | Slower | Fast |

### Using them together

The common pattern is: **NetFlow for breadth and history, packet capture for depth at key points**. Flow data finds the suspicious host and time window over months; packet capture, if it still exists for that window, shows exactly what happened. Many SOCs keep rolling packet capture for a few days at the internet edge and in front of critical servers, plus flow data everywhere for a year.

### Retention and cost in numbers

The size difference drives what a SOC can keep. A 1 Gbps link at 40% average use produces roughly 4 TB of full packet data per day, while flow records for the same traffic usually fit in a few gigabytes. That is why many SOCs keep full packets for days and flow data for months or a year. When an incident is found weeks after it started, flow records are often the only network evidence left, so analysts must be comfortable answering questions such as "which internal hosts talked to this IP, when, and how much data moved" from flows alone.

## How it works in practice

The SOC lead tests both options against last term's incident.

```text
Incident replay: research server RS-12 (10.70.4.12), data theft over 3 months

Question                                      FPC 30 days            NetFlow 1 year
When did the outbound transfers start?        Not available (>30 d)  Yes: first flow to 203.0.113.150 on Aug 14
How much data left in total?                  Last 30 days only      Yes: 412 GB over 91 days
Which destinations?                           Last 30 days           Yes: 2 external IPs
Did RS-12 connect to other internal hosts?    Last 30 days           Yes: SSH to 3 lab servers in August
What exactly was sent?                        Yes, if not encrypted  No
                                              (traffic was SFTP: encrypted -> no)
Which credentials were used?                  No (encrypted)         No

NetFlow sample for RS-12
  2026-08-14 02:10:03  10.70.4.12:40122 -> 203.0.113.150:22  TCP  dur 3h12m  bytes_out 6.1 GB  bytes_in 41 MB
  2026-08-15 02:09:58  10.70.4.12:40190 -> 203.0.113.150:22  TCP  dur 3h05m  bytes_out 5.8 GB  bytes_in 39 MB
```

### Conclusion for the CIO

For this incident, a year of NetFlow answered almost every question that mattered: when it started, how much left, where it went and which internal hosts were involved. Thirty days of full capture would have missed the start, and since the transfers used SFTP, the payload would have been encrypted anyway. The SOC lead recommends NetFlow on all border and core routers kept for 13 months, plus seven days of full packet capture at the internet edge and in front of the research data center, where clear-text protocols and exploit payloads still give useful evidence.

### Capture filters to save space

Packet capture can be narrowed to what matters. A tcpdump capture filter limits what is written to disk:

```text
tcpdump -i eth2 -nn -s 0 -w edge-%Y%m%d%H.pcap -G 3600 'not (host 10.0.0.50 and port 443)'
```

This rotates files every hour and excludes a high-volume backup flow, saving space for traffic that matters.

### Compare an export with a transfer record
A flow collector reports 6.1 GB sent by a server. An approved transfer job lists a 5.8 GB archive during the same hour. Before treating the difference as a second transfer, check whether both reports use the same units, direction, time window and accounting layer. A flow total may include other sessions, and a job summary may describe only the archive contents.

Ask the service owner for the job identifier, destination, completion status and recorded file size. Compare them with the relevant flow intervals. If the archive transfer accounts for only part of the window, report what remains unexplained. The flow record can justify follow-up without claiming to identify the contents of encrypted traffic.

:::predict NetFlow shows RS-12 sent 6.1 GB to an external address over SFTP, but the payload is encrypted. What can the analyst establish from this record?
The analyst can establish timing, endpoints, protocol, duration, and byte counts, but cannot identify the transferred file contents from NetFlow.
:::

:::warning Common pitfalls
- **Expecting payload in NetFlow.** Flow records have metadata and counters only.
- **Planning long retention of full packets on fast links.** The storage cost is huge; size it first.
- **Ignoring sampling.** Sampled NetFlow gives estimates and can miss short connections.
- **Assuming capture shows content.** Most traffic is encrypted; capture then gives mostly metadata.
- **Forgetting privacy.** Packet capture holds user content; restrict access and retention.
:::

:::exam-lens Exam focus
- Compare full packet data with NetFlow and IPFIX transactional data.
- Explain content, size, retention and the questions each answers.
- Recognize NetFlow record fields and what they reveal.
- Describe how the two are combined in network traffic analysis.
:::

## Summary

- Full packet capture holds everything, including payload, but is large and short-lived.
- NetFlow and IPFIX hold flow summaries without payload, small enough for long retention.
- Flows answer who, when and how much; packets answer exactly what.
- Encryption reduces the extra value of packet capture.
- Use flow data for breadth and history, packet capture for depth at key points.
