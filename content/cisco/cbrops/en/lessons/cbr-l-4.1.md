---
id: cbr-l-4.1
exam: cbrops
exam_version: "v1.2 (200-201 CCNACBR)"
objective_ids: [cbr-4.1]
lang: en
title: "Mapping events to the technology that produced them"
summary: "How to recognize which source technology produced an event (IDS/IPS, firewall, network application control, proxy logs, antivirus and EDR, NetFlow transaction data) from its fields and wording, and what each source can and cannot tell you."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/pubs/sp/800/94/final
    title: "NIST SP 800-94, Guide to Intrusion Detection and Prevention Systems"
    checked: 2026-11-25
    expect: ["intrusion detection"]
  - url: https://csrc.nist.gov/pubs/sp/800/41/r1/final
    title: "NIST SP 800-41 Rev. 1, Guidelines on Firewalls and Firewall Policy"
    checked: 2026-11-25
    expect: ["firewall"]
  - url: https://datatracker.ietf.org/doc/html/rfc3954
    title: "RFC 3954, Cisco Systems NetFlow Services Export Version 9"
    checked: 2026-11-25
    expect: ["netflow"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A new analyst joins a managed security service provider. The SIEM shows events from hundreds of customers' devices, and the normalized view sometimes drops the "source device" field. On her first shift, the team lead gives her six raw events and asks her to say which technology produced each one, because the source determines how far the event can be trusted, what it can see, and where to look next. This skill also matters when a customer sends a single pasted log line in a ticket without saying where it came from.
:::

## What you need to know

### Why the source matters

Each security technology sees a different part of the traffic and logs it differently. A firewall knows whether a connection was allowed; it does not know what was inside. An antivirus event knows a file's verdict; it does not know the network path. Mapping an event to its source tells you what the event can prove, what it cannot, and which other sources to check.

### Source technologies and their fingerprints

**IDS/IPS**: inspects packets against signatures and anomaly rules. Events contain a **signature ID and name**, classification, priority, the 5-tuple, sometimes a packet excerpt, and for an IPS an action (dropped, blocked). Wording: "ET TROJAN", "SQL injection attempt", "sid:", "priority 1", "classification: attempted-admin".

**Firewall**: allows or denies connections by rule. Events contain **action (permit/deny, allow/drop)**, rule or ACL name, interfaces or zones, 5-tuple, NAT translation, bytes and duration on teardown. Wording: "Deny tcp src outside:...", "Built outbound TCP connection", "Teardown TCP connection", "access-group", "rule=".

**Network application control (AVC, NGFW app ID)**: identifies applications regardless of port. Events contain an **application name** (BitTorrent, Dropbox, SSH over 443), category, risk level, user, bytes, and policy action.

**Proxy logs (web proxy / secure web gateway)**: record each HTTP or HTTPS request. Events contain **user, URL or domain, HTTP method, status code, user agent, URL category, bytes, action**. Wording: "GET http://...", "TCP_MISS/200", "category=Malware", "blocked by policy".

**Antivirus / antimalware / EDR**: runs on the host. Events contain **host name, file path, file hash, threat or detection name, process, user, action (quarantined, deleted, blocked)**. Wording: "Trojan:Win32/...", "quarantined", "detected in C:\Users\...", "process tree".

**Transaction data (NetFlow / IPFIX)**: summarizes flows. Records contain **5-tuple, start and end times, bytes, packets, TCP flags, input and output interfaces**, and no verdict or payload.

### Comparison

| Source | Key fields | Can tell you | Cannot tell you |
|---|---|---|---|
| IDS/IPS | Signature, priority, 5-tuple | A known attack pattern was seen (or blocked) | Whether the attack succeeded on the host |
| Firewall | Action, rule, 5-tuple, NAT | Connection permitted or denied | Content or application details |
| App control | Application, user, risk | Which application was used | Malicious content inside it |
| Proxy | User, URL, category, status | Which URL a user requested, and result | What happened after the download on the host |
| Antivirus / EDR | Host, file, hash, detection, action | Malware found on host and what was done | The network path that delivered it |
| NetFlow | 5-tuple, bytes, times | Who talked to whom and how much | Content, verdicts, application |

### Normalized events still carry clues

In a SIEM, normalized events share field names, but the original source usually survives in fields such as the device vendor, product, log source type or the raw message. Learn to read raw messages, because a pasted log line in a ticket will not have the SIEM's labels. Message prefixes are good clues: Cisco ASA firewall messages start with `%ASA-` followed by a severity level and a message number; Snort-style IDS alerts show `[generator:signature:revision]`; Squid-style proxy logs begin with a Unix timestamp and an elapsed time in milliseconds, followed by a result code such as `TCP_MISS/200`.

### Reliability and trust

Sources differ in how much they can be trusted for a given fact. A firewall is authoritative for "was this connection allowed?" A proxy is authoritative for "which URL did this user request?" An endpoint agent is authoritative for "which process made this connection?" When sources seem to disagree, ask which one is in the best position to know the fact in question. Also remember that a compromised host can tamper with its own local logs, while a network device's view of that host is harder for the attacker to change.

## How it works in practice

The team lead's six events and the analyst's answers:

```text
Event 1
  [1:2027865:3] ET MALWARE Possible Beacon Activity [Classification: A Network Trojan was detected]
  [Priority: 1] {TCP} 10.4.2.19:51244 -> 203.0.113.12:443
  Source: IDS/IPS (signature ID, classification, priority)

Event 2
  %ASA-4-106023: Deny tcp src outside:198.51.100.7/44120 dst inside:10.4.1.10/3389
  by access-group "OUTSIDE_IN"
  Source: firewall (deny action, ACL name, interfaces)

Event 3
  1732501231.442 120 10.4.2.19 TCP_MISS/200 812544 GET http://cdn-files.example/inv.exe
  jdoe DIRECT/203.0.113.40 application/x-msdownload
  Source: web proxy (user, URL, status, content type)

Event 4
  Host: WS-019  Detection: Trojan:Win32/AgentTesla  File: C:\Users\jdoe\Downloads\inv.exe
  SHA-256: 3c7f...a01e  Action: Quarantined  Process: explorer.exe
  Source: antivirus / EDR (host, file path, detection name, action)

Event 5
  app=BitTorrent category=file-sharing risk=4 user=mlee src=10.4.3.88 action=block bytes=4,210
  Source: network application control (application name, category, risk)

Event 6
  10.4.2.19 52011 203.0.113.12 443 6 start=09:01:02 end=09:01:03 pkts=14 bytes=3,120 flags=0x1b
  Source: NetFlow (5-tuple, counters, flags, no verdict)
```

### Building the story from sources

Events 1, 3, 4 and 6 involve the same host, 10.4.2.19 (WS-019). The proxy shows jdoe downloaded `inv.exe`; antivirus quarantined it, but the IDS shows beacon activity to 203.0.113.12, and NetFlow confirms repeated small connections to the same address. Because antivirus acts on the file but the beaconing continues, something else may already be running. The analyst checks EDR process history next.

### Count independent observations
A help desk ticket includes three notifications. The endpoint console raised an event at 08:15, the SIEM received its event identifier at 08:16, and an automation workflow copied the SIEM description into a ticket at 08:17. All three messages quote the same process identifier and original event. Count one underlying endpoint observation when judging corroboration.

A separate identity provider record can add context if it identifies the account, device and session during the relevant interval. Verify those fields before joining the records. The same account may have several active sessions. In the handoff, list the producer of each observation and the systems that forwarded it. If a notification went missing, that map also identifies which delivery boundary to check before reopening the endpoint investigation.

:::predict The endpoint records Excel spawning PowerShell, the SIEM correlates a matching alert, and the firewall records outbound HTTPS to the report domain. Which source best establishes the process behavior, and how should the other records be used?
Endpoint telemetry establishes the process chain; the SIEM and firewall records corroborate alert correlation and network activity.
:::

:::warning Common pitfalls
- **Treating an IDS alert as proof of compromise.** It shows a pattern on the wire, not success on the host.
- **Expecting verdicts in NetFlow.** Flow records have no signature or content.
- **Confusing firewall and proxy logs.** Firewalls log connections and rules; proxies log URLs and users.
- **Assuming quarantine ends the incident.** Network evidence may show activity that started before the quarantine.
- **Ignoring application control.** It reveals tools tunneled over allowed ports.
:::

:::exam-lens Exam focus
- Identify whether an event came from an IDS/IPS, firewall, application control, proxy, antivirus or NetFlow.
- State what each source can and cannot show.
- Combine events from several sources to describe an incident.
:::

## Summary

- IDS/IPS events have signatures, classifications and priorities.
- Firewall events show allow or deny, the rule and NAT.
- Proxy events show users, URLs, status codes and categories.
- Antivirus and EDR events show hosts, files, hashes, detections and actions.
- NetFlow shows flows and volumes only; application control shows which application.
