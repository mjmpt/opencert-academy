---
id: cbr-l-2.2
exam: cbrops
exam_version: "v1.2 (200-201 CCNACBR)"
objective_ids: [cbr-2.2]
lang: en
title: "Data types from security technologies: tcpdump, NetFlow, firewalls, filtering"
summary: "What data each technology provides (tcpdump packet captures, NetFlow records, next-generation and traditional stateful firewalls, application visibility and control, web content filtering and email content filtering) and what questions each type of data can answer."
origin: ai-draft
sources:
  - url: https://www.tcpdump.org/manpages/tcpdump.1.html
    title: "tcpdump manual page (tcpdump.org)"
    checked: 2026-11-25
    expect: ["tcpdump"]
  - url: https://datatracker.ietf.org/doc/html/rfc3954
    title: "RFC 3954, Cisco Systems NetFlow Services Export Version 9"
    checked: 2026-11-25
    expect: ["netflow"]
  - url: https://csrc.nist.gov/pubs/sp/800/41/r1/final
    title: "NIST SP 800-41 Rev. 1, Guidelines on Firewalls and Firewall Policy"
    checked: 2026-11-25
    expect: ["firewall"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A SOC analyst at a logistics company receives an alert: a warehouse PC may have downloaded malware from a website. The SOC has six data sources available: a tcpdump capture from a sensor on the warehouse VLAN, NetFlow from the core switches, logs from a next-generation firewall at the internet edge, logs from an older stateful firewall between the warehouse and the data center, web proxy filtering logs, and email security logs. The shift lead asks: "Which source answers which question? Do not pull everything; tell me where to look first."
:::

## What you need to know

### tcpdump (packet capture)

**tcpdump** is a command-line packet analyzer. It captures packets from an interface and prints them, or writes them to a pcap file for later analysis in Wireshark. It provides **full packet data**: headers at every layer and the payload.

```text
tcpdump -i eth1 -nn host 10.50.2.17 and port 80 -w ws17.pcap
```

- Answers: exactly what was sent and received, the full HTTP request and response, the downloaded file itself, protocol anomalies.
- Limits: huge storage needs, short retention, payloads hidden by encryption, capture only where the sensor sits.

### NetFlow (flow records)

**NetFlow** (and the IETF standard IPFIX) exports **flow records** from routers, switches and firewalls. A flow groups packets that share key fields such as source and destination IP, ports and protocol. Each record holds the 5-tuple, start and end times, byte and packet counts, TCP flags, and interfaces. No payload.

- Answers: who talked to whom, when, how long, how much; scans; beaconing; data volume trends; lateral movement.
- Limits: no content; sampled NetFlow may miss short flows.

### Traditional stateful firewall

A **stateful firewall** tracks connection state and allows or denies traffic by addresses, ports, protocol and session state. Its logs record allowed and denied connections, NAT translations and session teardown with byte counts.

- Answers: was this connection permitted or blocked, which rule applied, NAT mapping.
- Limits: no application awareness; "TCP 443 allowed" says nothing about which application or URL.

### Next-generation firewall (NGFW)

An **NGFW** adds application identification, user identity, intrusion prevention, URL filtering and often malware inspection and TLS decryption. Its logs include the application name (not just the port), the user, URL category, threat events and file verdicts.

- Answers: which application and user, which threat signature matched, which file type was transferred, whether a file was judged malicious.

### Application visibility and control (AVC)

**AVC** identifies applications by deep packet inspection and behavior, regardless of port, and reports bandwidth and usage per application. It lets you control applications (block file sharing, limit streaming).

- Answers: which applications run on the network, who uses them, how much bandwidth; detects tunneled or non-standard use of ports.

### Web content filtering

**Web content filtering** (proxy or secure web gateway) records each web request: user, client IP, full URL (if decrypted or for HTTP), domain category, action (allowed, blocked), bytes and file types, user agent.

- Answers: which site and URL, which category, whether a download was blocked, which user.

### Email content filtering

**Email content filtering** (email security gateway) records sender, recipients, subject, attachments and their hashes and verdicts, URL rewriting, spam and phishing scores, and the delivery action (delivered, quarantined, rejected).

- Answers: how a phishing email or malicious attachment arrived, who else received it, whether it was blocked.

#### Evidence review and competing explanations

For ticket WH-418, the endpoint alert says a workstation contacted a newly registered domain and transferred 18 MB, but the alert does not establish what crossed the link. The analyst starts with the web filter record to identify the account, URL category, and action, then correlates its timestamp and client address with the firewall session. The firewall confirms that the connection was permitted and records the translated address, while NetFlow shows the byte increase and a second connection to the same destination. These records narrow the question but cannot establish file contents. A short packet capture exists at the warehouse sensor, yet TLS prevents reading the payload. The competing explanation is an approved cloud backup client uploading a project archive. The application control log identifies the process as the backup agent, and the change ticket confirms a scheduled migration. Those facts lower concern, but the unusual domain and volume still warrant checking the proxy category and destination ownership through approved internal records. The lesson is to match each source to a question and state the limit of the evidence. A flow is not a file, and an alert is not a verdict.

## Summary table

| Source | Data type | Content visible | Best question |
|---|---|---|---|
| tcpdump | Full packet capture | Yes (if not encrypted) | Exactly what was transferred? |
| NetFlow | Flow (transaction) records | No | Who talked to whom, how much, when? |
| Stateful firewall | Connection logs | No | Was it allowed, which rule, which NAT? |
| NGFW | Application, user, threat logs | Partial | Which app, user, threat, file verdict? |
| AVC | Application usage | Partial | Which applications and how much? |
| Web filter | URL request logs | URL level | Which site, URL, category, user? |
| Email filter | Message logs and verdicts | Message metadata, attachments | How did it arrive, who else got it? |

### Choosing where to collect

Each source has a cost. Packet capture is placed at a few chokepoints, such as the internet edge or in front of critical servers. NetFlow can be enabled on most routers and switches at low cost, so it is the usual choice for broad coverage. Firewall, proxy and email logs already exist on those devices; the work is to send them to the SIEM and keep them long enough.

## How it works in practice

The analyst plans the investigation in order.

```text
Alert: possible malware download, warehouse PC WH-PC-17 (10.50.2.17)

1. Web filter logs (fast, user + URL)
   09:41:12 user=wh_shift3 src=10.50.2.17 url=http://cdn-files[.]example/inv_scan.exe
            category=Uncategorized action=ALLOWED bytes=812,544 filetype=exe
2. NGFW logs (threat and file verdict)
   09:41:13 app=web-browsing file=inv_scan.exe verdict=malicious threat=Trojan.GenericKD
            action=alert (policy was alert-only for this category)
3. tcpdump capture on warehouse VLAN (content)
   Extract inv_scan.exe from the HTTP stream, hash it, send to sandbox
4. NetFlow (what happened after)
   10.50.2.17 -> 198.51.100.140:443 every 60 s from 09:43 (possible C2)
   10.50.2.17 -> 10.50.2.0/24:445 at 10:02 (possible spreading)
5. Stateful firewall (warehouse -> data center)
   10:05 DENY 10.50.2.17 -> 10.10.5.20:445 rule "warehouse-to-dc-smb-deny"
6. Email filter
   Search for "inv_scan" or the URL in messages: link found in an email to 3 users at 09:30
```

### What each source added

The web filter gave the user and URL in seconds. The NGFW confirmed the file was malicious and showed the policy only alerted. The packet capture provided the file itself for sandboxing. NetFlow revealed the beaconing and the scanning that followed, without any payload. The stateful firewall proved the spread to the data center was blocked. The email filter showed the delivery path and two more users to check. No single source told the whole story.

:::warning Common pitfalls
- **Expecting payload in NetFlow.** Flow records carry metadata and counters only.
- **Treating a stateful firewall log as application data.** It knows ports and states, not applications.
- **Capturing packets everywhere.** Full capture is expensive; place it where content matters.
- **Forgetting email logs in a web incident.** Many malicious downloads start with a link in an email.
- **Assuming filters see HTTPS URLs.** Without decryption, a web filter sees mainly the domain.
:::

:::predict WH-418 shows a permitted 18 MB TLS session from a workstation to a new domain, while proxy logs name the signed backup client and a migration ticket covers that host. Is there enough evidence to call this confirmed malware exfiltration?
No. The session volume is a triage signal, not proof of content or intent. Correlate the domain and exact time with approved change records and endpoint process telemetry, then document that packet payload was unavailable under TLS. Escalate only if those records conflict or the destination lacks an authorized business purpose.
:::

:::exam-lens Exam focus
- Identify the data provided by tcpdump, NetFlow, NGFW, stateful firewalls, AVC, web content filtering and email content filtering.
- Match an investigation question to the source that answers it best.
- Recognize which sources include payload and which only metadata.
:::

## Summary

- tcpdump gives full packets, including payload, at high storage cost.
- NetFlow gives who, when, how long and how much, without content.
- Stateful firewalls log allowed and denied connections and NAT; NGFWs add application, user and threat data.
- AVC shows application usage; web and email filters show URLs, categories, messages and verdicts.
- Combine sources: each answers a different part of the investigation.
