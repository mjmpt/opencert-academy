---
id: ccst-l-5.2
exam: ccst-net
exam_version: "objective domain PDF 'CCST Networking Objective Domain' (version and date not stated in the PDF)"
objective_ids: [ccst-5.2]
lang: en
title: "Capturing packets with Wireshark"
summary: "Perform a packet capture with Wireshark, apply capture and display filters, and save captures to a file for analysis."
origin: ai-draft
sources:
  - url: https://www.wireshark.org/docs/wsug_html_chunked/ChapterCapture.html
    title: "Capturing Live Network Data (Wireshark User Guide)"
    checked: 2026-12-09
    expect: ["Capturing live network data", "capture engine", "network interfaces"]
  - url: https://man7.org/linux/man-pages/man8/tcpdump.8.html
    title: "tcpdump(8) Linux manual page"
    checked: 2026-12-09
    expect: ["capture file", "network interface"]
  - url: https://www.rfc-editor.org/rfc/rfc792.txt
    title: "Internet Control Message Protocol (RFC 792)"
    checked: 2026-12-09
    expect: ["Internet Control Message Protocol", "Echo Request"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A remote desktop session stutters for exactly ten seconds every hour. Ping losses look random and every reboot seems to help until the next cycle. Network staff suspect retransmissions and resets that ordinary ping summaries hide. The decisive evidence lives one level down, in the actual frames. Wireshark records live traffic from a chosen interface, decodes protocols, and saves the session for inspection. Entry level skill means starting the right capture, reproducing the fault, stopping cleanly, saving the file, and writing down capture host, interface, filters, and time window so the evidence remains interpretable.
:::

## What you need to know

### Capture filters versus display filters

A capture filter decides which packets are recorded at all. It uses Berkeley Packet Filter syntax in Wireshark capture options and applies before storage, reducing file size and noise. Examples include host address filters such as host 192.168.20.25, port filters such as port 443, and compound forms joined by and or or operators. A capture filter that is too broad drowns a busy interface in irrelevant frames. A filter that is too narrow can exclude the failing conversation entirely. Choose based on the fault: host and service port usually suffice.

A display filter decides which already captured packets are shown after the fact. It uses Wireshark display syntax such as ip.addr, tcp.port, http.request, dns.flags.response, and comparison operators. Display filters are reversible and safe to experiment with during analysis. Capture filters are irreversible once a packet class was never recorded. Record both filter texts in the ticket. When the fault vanishes during capture, the filters and interface start time explain whether the test even covered the failing path.

Promiscuous mode and capture location govern completeness. A switch port normally delivers only traffic destined to the attached host plus broadcasts. Capturing on an endpoint host sees that host conversations clearly. Capturing on a network tap or switch mirror port sees chosen flows more broadly. Wireless capture needs monitor mode support for management frames. State the capture point honestly in notes. Absence of a packet class on an endpoint capture proves little about other segments.

### Running a disciplined capture session

Select the correct interface in the welcome screen or capture options. The interface graph shows live packet rates helping confirm that the chosen adapter carries the traffic of interest. Enter a capture filter when the fault class is known. Start capture. Reproduce the fault using the original user action, ideally with an assistant timing the event. Stop capture promptly after success or failure. Long captures on busy interfaces grow quickly and privacy rules restrict retention, so short targeted files win.

Packet list, packet details, and packet bytes panes decode each frame by protocol layer. The protocols column in the packet list shows the stacked protocols for every frame, such as Ethernet, IP, TCP, and TLS. Conversations and endpoints statistics summarise hosts and flows. Follow TCP stream reconstructs a selected conversation for content inspection within policy bounds. Exported object views recover files transferred in clear protocols. None of those views matter until the capture actually contains the fault window.

Reproduction quality decides evidential value. Note wall clock start and stop times, host name, interface, IP address, filter text, capture point, and the exact user action with timestamps. Synchronise clocks before arguing about ordering between two captures. Save with a descriptive name that includes date, time, and fault reference. Store the file in the approved evidence location, never on unmanaged personal drives. Packet captures contain payload data and credentials in clear protocols, so handling follows privacy policy.

### Saving, reopening, and reading the file

Save captures in pcapng format by default during interactive work, which preserves interface metadata and comments, or use pcap when tooling requires the older container. File then Save As records the session for later reopening without a live interface. Ring buffer options rotate capture files for long observations with size limits. Stop conditions by elapsed time or packet count suit unattended tests. The saved file is the deliverable. A screenshot of stopped packets without the underlying file cannot be re-filtered by the next analyst.

After reopening, display filters find retransmissions, resets, duplicate acknowledgements, DNS responses, and handshake timing. tcp.analysis flags mark retransmission and window updates visually. Expert information aggregates protocol problems by severity. Time delta columns expose stalls between request and reply. Comparing a failing capture with a healthy baseline capture from the same host removes speculation about normal background chatter. Healthy baselines are gold in support work and cheap to collect during quiet periods.

tcpdump offers the same discipline from the command line on Linux and similar systems. A filtered terminal capture written to a file, inspected later in Wireshark, suits servers without graphical interfaces. Command options select interface, count, packet size limits, and output file. Privacy and permission rules apply identically. Graphical or textual, the method is one method: right interface, right filter, reproduced fault, clean stop, saved file, documented context.

## How it works in practice

Capture the failing share open from a Windows host. Filter at capture time to the server host, reproduce the open action, stop, and save the session.

```
Wireshark capture filter
host 192.168.20.25

Display filters used after saving
dns
tcp.port == 445
tcp.analysis.retransmission

Linux terminal capture equivalent
tcpdump -i eth0 -w share-test.pcap host 192.168.20.25
```

The host filter limits recording to the file server conversation, keeping the file usable. Display filters then isolate name lookups, share service traffic on port 445, and retransmissions inside one saved evidence set. The tcpdump equivalent produces a file Wireshark can open anywhere. Capture notes record interface, start time, user action, and file name. A later analyst can reopen, refilter, and verify every claim instead of trusting a verbal summary.

| Filter kind | When applied | Syntax style | Risk |
| --- | --- | --- | --- |
| Capture filter | Before recording | BPF forms such as host and port | Too narrow excludes the fault |
| Display filter | After capture, on screen | Wireshark fields and operators | None, fully reversible |
| Endpoint capture | On the affected host | Sees host flows plus broadcasts | Misses other segment traffic |
| Mirror or tap capture | Switch SPAN or hardware tap | Sees chosen flows broadly | Port setup needs engineer help |

### Plan a short capture around the hourly stall

The ticket should state which workstation experienced the stall, which remote host it contacted, the interface used, the user action, and the local clock time. If the workstation has Wi-Fi, dock Ethernet, and a VPN adapter, capture on the interface that actually carries the remote desktop flow. The route and interface evidence helps the next analyst avoid interpreting a capture from an idle adapter. Capture point matters too. An endpoint capture can show the host's conversations, but it does not prove what a switch or another segment observed.

Use a short capture around the known hourly event. A host filter can reduce unrelated traffic, but the service port should be included only after confirming the application's actual transport. If the filter is too narrow, packets needed to explain setup or name resolution may never be recorded. Save the original capture before trying display filters. Display filters can be changed later because they hide packets only from the current view. A capture filter permanently excludes packets from the saved evidence.

When reviewing the file, compare the affected minute with a healthy session from the same workstation if policy permits. Look for whether the delay occurs before a request, while awaiting a response, or during repeated retransmission. Note packet times and direction, but do not claim a firewall block from silence alone. The peer may not answer a diagnostic packet, or the capture point may not see the return path. Record what the file proves and what it cannot prove. Packet payloads may contain sensitive content, so transfer the file to the approved evidence store and restrict access to support staff who need it.

:::predict A remote desktop session stutters for ten seconds at the top of each hour, and a short ping test shows no consistent loss. Which capture plan is most likely to preserve useful evidence without collecting unrelated traffic?
Capture on the affected endpoint during the expected window, use a host and service-port capture filter only if it includes the full conversation, reproduce the stall, and save the original file with timestamps and interface details. Then use reversible display filters to inspect retransmissions, resets, and timing. A clean ping summary does not exclude a transport stall or application exchange problem.
:::

:::warning Common pitfalls
- Starting capture after the fault already passed.
- Filtering so narrowly that the failing host conversation is excluded.
- Saving only a screenshot instead of the capture file.
- Recording for hours on a busy interface without rotation or stops.
- Sharing capture files outside approved evidence handling.
:::

:::exam-lens Exam focus
- Capture filters BPF style decide recording. Display filters decide viewing.
- Select the interface that carries the fault traffic.
- Reproduce the original action during the capture window.
- Save the file with documented context.
- tcpdump produces portable files for later Wireshark analysis.
:::

## Summary

- Evidence quality is set before analysis begins.
- Reproducibility beats packet volume.
- File format preserves metadata for reopening.
- Baselines turn anomalies into provable deviations.
- Privacy handling applies to every capture.
