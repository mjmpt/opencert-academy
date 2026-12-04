---
id: netp-l-5.4
exam: netplus
exam_version: "V9 (N10-009), launched 2024-06-20"
objective_ids: [netp-5.4]
lang: en
title: "Troubleshooting performance issues: congestion, latency, wireless and QoS"
summary: "How to diagnose slow networks: bandwidth saturation, latency, jitter and packet loss, bottlenecks, duplex and MTU issues, wireless interference, roaming and coverage, and QoS to protect voice and video."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/glossary/term/latency
    title: "Latency (NIST CSRC glossary)"
    checked: 2026-11-24
    expect: ["latency"]
  - url: https://csrc.nist.gov/glossary/term/jitter
    title: "Jitter (NIST CSRC glossary)"
    checked: 2026-11-24
    expect: ["jitter"]
  - url: https://www.rfc-editor.org/rfc/rfc2474
    title: "RFC 2474, Definition of the Differentiated Services Field (DS Field)"
    checked: 2026-11-24
    expect: ["differentiated services"]
  - url: https://www.wi-fi.org/discover-wi-fi
    title: "Discover Wi-Fi (Wi-Fi Alliance)"
    checked: 2026-11-24
    expect: ["wi-fi"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A design agency moved to a new office. Since the move, video calls freeze in the afternoon, large file uploads to the cloud storage provider crawl, and users on the far side of the open floor say Wi-Fi is "unusable". The managing director asks whether they need a faster internet plan. The network engineer must measure before buying and find where the performance is lost.

## What you need to know

### The four numbers of performance

- **Bandwidth**: capacity of a link (for example 500 Mbps).
- **Throughput**: what you actually get, which is always lower because of overhead, congestion and protocol behavior.
- **Latency**: delay. Measured as round-trip time with ping; affects interactive apps and TCP throughput over long distances.
- **Jitter**: variation in latency; hurts voice and video.
- **Packet loss**: lost packets cause retransmissions in TCP and gaps in voice and video.

### Common causes

| Cause | Symptom | Check |
|---|---|---|
| Congestion (saturated link) | Slowness at busy times, drops in output queues | Interface utilization and output drops |
| Bottleneck | One slow segment (a 100 Mbps link in a 1 Gbps path) | Speed of each hop |
| Duplex mismatch | Slow transfers, late collisions | Interface duplex and errors |
| MTU mismatch | Large transfers hang, small ones work | Ping with don't-fragment and large sizes |
| Broadcast storm or loop | Everything slow, high CPU on switches | Broadcast counters, spanning tree |
| Wireless interference | Slow and unstable Wi-Fi | Spectrum and channel utilization |
| Weak signal or wrong band | Low data rates far from APs | Signal strength, band used |
| Too many clients per AP | Slow at peak times | Clients per AP, airtime |
| Sticky clients and roaming | Devices stay on a distant AP | Roaming logs, minimum data rates |
| Bufferbloat | Latency spikes during uploads | Latency under load |

### Wireless performance

- **Interference**: other Wi-Fi networks on the same channels (co-channel and adjacent-channel), and non-Wi-Fi sources (microwaves, Bluetooth, some cameras) in 2.4 GHz.
- **Signal and SNR**: aim for strong signal (around -67 dBm or better for real-time apps) and good signal-to-noise ratio.
- **Channel utilization and airtime**: slow legacy clients use more airtime.
- **Antenna placement and AP density**: APs behind metal cabinets or concrete pillars leave dead zones.
- **Roaming**: APs with power set too high keep clients attached far away; 802.11k, v and r help clients roam.

### Quality of service

**QoS** gives priority to traffic that needs it when a link is congested:

- **Classification and marking**: tag packets, for example with **DSCP** values in the IP header (Expedited Forwarding, EF = 46, for voice; Assured Forwarding classes for business data). At layer 2, 802.1p **CoS** values in VLAN tags.
- **Queuing**: priority queues for voice, weighted queues for other classes.
- **Policing and shaping**: limit traffic to a rate (policing drops excess; shaping buffers it).
- QoS works only where it is configured end to end and does not create bandwidth that does not exist.

### Quick tests for performance tickets

A short set of tests separates network problems from application problems: ping the gateway and a nearby server (latency inside the site), ping a public address (latency to the internet), run iperf3 between two of your own hosts (real throughput on the path), check interface utilization and drops on each hop, and compare results at quiet and busy times. If all of these are good, the slowness is likely in the application or the server.

## How it works in practice

The engineer measures for one week:

1. **WAN utilization**: graphs show the 300 Mbps internet link at 98 percent from 14:00 to 17:00. Flow data shows the cause: cloud backup of the render server, scheduled at 14:00 after the move.
2. **Latency under load**:

```
Idle:   ping 1.1.1.1  avg 9 ms   jitter 1 ms
14:30:  ping 1.1.1.1  avg 212 ms jitter 65 ms  loss 3 %
```

Video calls freeze because voice and video packets wait behind the backup traffic.

3. **MTU**: uploads to the storage provider hang on large files. A test with the don't-fragment bit:

```
C:\> ping -f -l 1472 storage.example.net
Packet needs to be fragmented but DF set.
C:\> ping -f -l 1400 storage.example.net
Reply from 203.0.113.50: bytes=1400 time=22ms
```

The new provider's link has a lower MTU (PPPoE), and ICMP "fragmentation needed" messages are blocked by the firewall, which breaks path MTU discovery. **Fix**: allow the ICMP type and set TCP MSS clamping on the firewall.

4. **Wi-Fi far side**: a survey shows -79 dBm and two APs from the neighbor's office on the same 5 GHz channel. **Fix**: add one AP, move another away from a metal cabinet, use 40 MHz channels on non-overlapping frequencies, and lower transmit power on the AP near the entrance to improve roaming.
5. **QoS**: the firewall marks Teams and Zoom media with DSCP EF and gives it a priority queue on the WAN; the backup is shaped to 150 Mbps during working hours and moved to 20:00.

After the changes, afternoon latency stays under 25 ms, calls are clean, and the director keeps the current internet plan.

## Common pitfalls

- **Buying bandwidth before measuring.** The problem may be a scheduled job, MTU or Wi-Fi.
- **Measuring at idle only.** Problems appear under load; test then.
- **Blocking all ICMP.** Path MTU discovery breaks and large transfers hang.
- **QoS on one device only.** Priority must be applied on the congested link.
- **Maximum AP power.** Clients roam poorly. Tune power with a survey.
- **Ignoring legacy clients.** Old devices slow the whole cell.
- **Blaming Wi-Fi for every slowness.** Wired tests from the same place tell you whether the problem is the radio or the network behind it. Test both before changing channels or buying access points.

## Exam focus

- Distinguish bandwidth, throughput, latency, jitter and packet loss, and how each affects applications.
- Identify congestion, bottlenecks, duplex and MTU mismatches, loops and bufferbloat.
- Diagnose wireless performance issues: interference, signal, SNR, channel overlap, client density, roaming.
- Explain QoS: classification, DSCP and CoS marking, queuing, policing and shaping.

## Summary

- Measure utilization, latency, jitter and loss, especially under load.
- Congestion and bottlenecks are the most common causes of slowness.
- MTU problems make large transfers hang; keep path MTU discovery working.
- Wi-Fi performance depends on signal, channels, interference and client density.
- QoS protects real-time traffic on congested links but does not add capacity.
