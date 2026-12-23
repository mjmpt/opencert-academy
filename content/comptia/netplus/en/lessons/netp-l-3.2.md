---
id: netp-l-3.2
exam: netplus
exam_version: "V9 (N10-009), launched 2024-06-20"
objective_ids: [netp-3.2]
lang: en
title: "Network monitoring: SNMP, logs, flow data and performance metrics"
summary: "How to monitor networks: SNMP versions, MIBs and traps, syslog and SIEM, NetFlow and IPFIX, packet capture, port mirroring, and the metrics that matter (utilization, errors, latency, jitter, availability)."
origin: ai-draft
sources:
  - url: https://www.rfc-editor.org/rfc/rfc3411
    title: "RFC 3411, An Architecture for Describing SNMP Management Frameworks"
    checked: 2026-12-23
    expect: ["snmp"]
  - url: https://www.rfc-editor.org/rfc/rfc5424
    title: "RFC 5424, The Syslog Protocol"
    checked: 2026-12-23
    expect: ["syslog"]
  - url: https://www.rfc-editor.org/rfc/rfc7011
    title: "RFC 7011, IPFIX Protocol Specification"
    checked: 2026-12-23
    expect: ["ipfix"]
  - url: https://csrc.nist.gov/glossary/term/jitter
    title: "Jitter (NIST CSRC glossary)"
    checked: 2026-12-23
    expect: ["jitter"]
  - url: https://csrc.nist.gov/glossary/term/siem
    title: "SIEM (NIST CSRC glossary)"
    checked: 2026-12-23
    expect: ["security information and event management"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Silent fiber flap escapes notice until users call the help desk
A call center reports "choppy voice every morning between 09:00 and 10:00". The network team has no monitoring beyond ping checks that show everything "up". The manager asks the team to find the cause and set up monitoring so they hear about problems before agents do. This lesson covers the tools that make a network observable and the numbers that explain user complaints.
:::

## Collect SNMP metrics, Syslog events, flow records, and baselines

### What to measure

| Metric | Meaning | Typical warning sign |
|---|---|---|
| Availability (uptime) | Is the device or link up and answering | Below SLA target |
| Bandwidth utilization | Percentage of link capacity used | Sustained above 70 to 80 % |
| Throughput | Actual data delivered per second | Lower than expected for the link |
| Latency | Delay for a packet to cross the network | Above about 150 ms one way for voice |
| Jitter | Variation in latency between packets | Above about 30 ms for voice |
| Packet loss | Packets that never arrive | Above about 1 % hurts voice and video |
| Interface errors | CRC errors, runts, giants, discards | Any steady growth |
| CPU and memory | Device resources | Sustained high use |
| Temperature and power | Environmental | Above vendor thresholds |

### SNMP

The **Simple Network Management Protocol** lets a **manager** (the monitoring system) read data from **agents** on devices. Data is organized in a **Management Information Base (MIB)**, and each value has an **object identifier (OID)**. Operations: **Get** (read a value), **Set** (change one), **Walk** (read a tree) and **Trap** or **Inform** (the agent alerts the manager). SNMP uses UDP **161** for queries and **162** for traps.

- **SNMPv1 and v2c** use **community strings** sent in clear text. v2c added bulk retrieval.
- **SNMPv3** adds the **User-based Security Model** with authentication and encryption (authPriv). Use v3 wherever possible.

### Logs: syslog and SIEM

Devices send event messages with **syslog** (UDP or TCP **514**, TLS on 6514) to a central server. Each message has a **facility** and a **severity** from 0 (emergency) to 7 (debug). Central collection lets you search events across devices and keep them after a device reboots. A **SIEM** collects logs from many sources, correlates them, raises alerts and keeps records for investigations.

### Flow data

**NetFlow** (Cisco) and the standard **IPFIX** export summaries of traffic flows: source and destination addresses and ports, protocol, bytes and packets, timestamps. A flow collector shows **who talks to whom and how much**, without capturing payloads. sFlow samples packets for similar insight.

### Packet capture and mirroring

**Packet analyzers** (Wireshark, tcpdump) record and decode packets for detailed troubleshooting. To capture traffic that is not addressed to your machine, use **port mirroring** (SPAN) on a switch, which copies a port's or VLAN's traffic to a monitoring port, or a network **TAP**, a hardware device that copies traffic in-line.

### Other monitoring tools

- **API-based monitoring** and **streaming telemetry** from modern devices.
- **Synthetic tests** (scheduled probes that measure response time from different sites).
- **Network discovery** tools that map devices and links.
- **Alerting** with thresholds and escalation, plus dashboards for trends.

### Choosing what to alert on

Monitoring creates far more data than people can read, so decide what deserves an alert:

- **Availability**: a core device, uplink or internet circuit down.
- **Saturation**: utilization above a threshold for a sustained time (for example 80 percent for 10 minutes), not single spikes.
- **Errors**: interface error counters that keep rising.
- **Quality**: latency, jitter or loss above the targets for voice and video.
- **Environment**: temperature, power supply or fan failures.
- **Security events**: configuration changes, failed logins, port security violations.

Every alert needs an owner and a documented first action. Alerts that nobody acts on should be tuned or removed, because they teach people to ignore the alerting system. Dashboards, reports and capacity trends cover everything that is useful but not urgent.

## Distinguish normal utilization spikes from anomalies

The team sets up monitoring and investigates:

1. **SNMPv3** on all switches and routers, polled every minute for interface counters, CPU and memory:

```
snmp-server group MON v3 priv
snmp-server user nms MON v3 auth sha <auth-pass> priv aes 128 <priv-pass>
snmp-server host 10.0.99.20 version 3 priv nms
```

2. **Syslog** to a central server at severity 6 (informational) and above.
3. **IPFIX** export from the internet router to a flow collector.
4. **Synthetic voice tests** between the call center and the VoIP provider every minute, measuring latency, jitter and loss.

The next morning the graphs show:

```
09:00-10:00  WAN link utilization 96 %   jitter 48 ms   loss 2.1 %
Top flow:    10.1.20.33 -> update CDN, 410 Mbps, TCP 443
```

The flow data shows a software update server pulling large updates for all agent PCs at 09:00, saturating the WAN link. Voice packets queue behind them, causing jitter and loss. The fix: move the update schedule to 02:00, and add a **QoS** policy that prioritizes voice. Alerts now fire when WAN utilization stays above 80 percent for 10 minutes or jitter exceeds 30 ms.

Enforce SNMPv3 with authentication and encryption, synchronize Syslog timestamps with NTP, and alert on interface CRC errors and packet discards before users report slow applications.

### Turn a symptom into a bounded monitoring test

For the call-center ticket, keep the reported window, site, application, and user impact together. Compare a five-minute baseline from a quiet period with the 09:00 to 10:00 interval. The flow collector identifies the update server and destination CDN, while interface counters show sustained WAN utilization and increasing discards. Synthetic voice probes provide the jitter and loss measurements that match the callers’ reports. A single high graph point is not enough to page someone; the agreed threshold is sustained utilization above 80 percent for ten minutes or jitter above 30 ms, and the alert names the on-call owner and first action. After the schedule change, compare the same metrics for the same time window on the next business day. Confirm the software distribution job completed, voice quality returned to baseline, and the alert cleared. Keep SNMP polling and notifications on a protected management path with SNMPv3 authPriv; restrict read/write access to the monitoring role. Store logs centrally with synchronized time and protect packet captures because they may contain user or application data. If a link flap repeats, use a short SPAN capture only on the approved monitoring port and stop when the evidence is sufficient. Attach the graph, flow record, configuration change, and post-change comparison to the ticket.

:::predict Which SNMP mechanism allows a switch to alert a monitoring server immediately on link down?
An SNMP trap (or inform) pushes an event proactively to the NMS instead of waiting for the next periodic poll.
:::

:::warning Avoid using SNMPv1 or SNMPv2c community strings on routed networks
- **Only ping monitoring.** A device can answer ping while its links are saturated or erroring. Monitor utilization, errors, latency and jitter.
- **SNMPv2c with the default "public" community.** Anyone on the network can read device data. Use SNMPv3 with authentication and privacy.
- **Logs kept only on devices.** They are lost on reboot and hard to search. Send them to a central server.
- **Capturing on the wrong port.** Without a SPAN or TAP, you see only your own traffic.
- **Alerts on every spike.** Teams start ignoring them. Alert on sustained thresholds and important events.
- **No baseline.** Without history you cannot tell whether 60 percent utilization is normal.
- **Monitoring the monitoring system from itself.** If the monitoring server or its network path fails, nobody gets alerts. Add an external heartbeat check, such as a cloud service that expects a message every few minutes and alerts when it stops arriving.
:::

:::exam-lens Pick monitoring protocols and metrics for proactive visibility
- Choose monitoring tools for a scenario: SNMP (versions, MIB, OID, traps), syslog, SIEM, flow data, packet capture, port mirroring.
- Know ports: SNMP 161/162, syslog 514.
- Interpret metrics: utilization, throughput, latency, jitter, loss and interface errors.
- Explain alerting, baselines and dashboards.

Key takeaways:

- Monitor availability, utilization, errors, latency, jitter and loss, not just ping.
- SNMPv3 reads device data securely; traps send alerts.
- Syslog and SIEM centralize and correlate events.
- NetFlow and IPFIX show who talks to whom; packet capture with SPAN or TAP shows the details.
- Baselines and sensible alert thresholds turn data into early warnings.
:::
