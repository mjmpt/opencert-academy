---
id: cbr-l-2.4
exam: cbrops
exam_version: "v1.2 (200-201 CCNACBR)"
objective_ids: [cbr-2.4]
lang: en
title: "Using data types in security monitoring: full packet, session, transaction, statistical, metadata, alert"
summary: "The six data types used in network security monitoring (full packet capture, session data, transaction data, statistical data, metadata and alert data), what each contains, its cost and retention, and how analysts move between them during an investigation."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/pubs/sp/800/94/final
    title: "NIST SP 800-94, Guide to Intrusion Detection and Prevention Systems"
    checked: 2026-11-25
    expect: ["intrusion detection"]
  - url: https://datatracker.ietf.org/doc/html/rfc7011
    title: "RFC 7011, IP Flow Information Export (IPFIX) protocol"
    checked: 2026-11-25
    expect: ["ipfix"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A manufacturing company's SOC receives an IDS alert at 10:14: "possible SQL injection attempt against the supplier portal." The junior analyst wants to open the full packet capture immediately, but the capture system only keeps 72 hours, and the shift lead points out the alert may be part of something that started weeks ago. The lead asks the analyst to work through the data types in a sensible order: start from the alert, widen to sessions and statistics to see the scope, then drill into transactions and packets to confirm exactly what happened.
:::

## What you need to know

### The six data types

**Full packet capture (FPC)**: every packet, headers and payload, stored in pcap files. It is the most complete record: you can rebuild sessions, extract files and see exact commands. It is also the most expensive: large storage, short retention (hours or days on busy links), and payloads are often encrypted.

**Session data**: a summary of each conversation between two endpoints: the 5-tuple, start and end times, duration, bytes and packets each way, and sometimes TCP flags. NetFlow and IPFIX records are the classic example. Session data is compact, so it can be kept for months, and it answers "who talked to whom, when and how much".

**Transaction data**: records of the requests and responses within a session at the application layer, such as each HTTP request (method, host, URL, status code, user agent), each DNS query and answer, or each SMTP message transfer. Proxy logs and DNS logs are transaction data. It sits between session data and full packets in detail and cost.

**Statistical data**: calculations over other data: counts, averages, distributions and trends, such as bytes per hour per host, top talkers, top destinations, or the number of DNS queries per domain. It shows what is normal and highlights outliers over long periods.

**Metadata**: data about data: information derived from traffic or logs that describes it without the full content, such as file names and hashes, TLS certificate details, server names, user agents, geolocation and ASN of addresses, or the application identified. Metadata enriches the other types and survives encryption better than payload.

**Alert data**: notifications produced by detection tools when traffic or events match a rule, signature or anomaly model, for example IDS alerts, firewall threat events, or SIEM correlation alerts. Alerts contain the rule that fired, the time, the 5-tuple and often a short excerpt. They point to where to look but are not proof on their own.

### Comparison

| Data type | Detail | Typical retention | Main use |
|---|---|---|---|
| Full packet capture | Highest (payload) | Hours to days | Confirm exactly what happened, extract files |
| Transaction data | Application requests and responses | Weeks to months | What was requested and returned |
| Session data | Conversation summaries | Months | Who, when, how long, how much |
| Statistical data | Aggregates and trends | Months to years | Baselines, anomalies, trends |
| Metadata | Descriptive attributes | Months | Enrichment, encrypted traffic analysis |
| Alert data | Detection results | Months to years | Starting points for investigation |

### How analysts use them together

A typical investigation moves from broad to narrow and back again:

1. **Alert data** starts the investigation.
2. **Session data** shows the attacker's other connections and the time span.
3. **Statistical data** shows whether behavior is unusual compared with normal.
4. **Transaction data** shows the actual requests and responses.
5. **Full packet capture** confirms details and extracts payloads or files, if still within retention.
6. **Metadata** enriches every step (who owns this IP, which certificate, which file hash).

### Retention planning

Because the data types differ so much in size, most SOCs use tiered retention. Full packet capture stays on fast storage for a few days. Transaction and session data stay searchable for months. Statistical summaries and alerts are kept for a year or more, because they are small and show long-term trends. When an alert fires, the analyst can ask the capture system to keep the related packets longer, so the evidence survives the normal rollover. Write the retention periods down: an investigator who knows packets are only kept for three days will check that source first, before it disappears.

## How it works in practice

The analyst works the supplier portal alert step by step.

```text
1. Alert data (IDS)
   10:14:03 SQL injection attempt, src 203.0.113.45:51822 -> 10.20.1.15:443 (decrypted at load balancer sensor)
   rule: "SQLi UNION SELECT in URI"

2. Session data (flow records, 30 days, filter src 203.0.113.45)
   First seen 21 days ago. 1,240 sessions to the portal. Daily 09:00 to 11:00.
   Bytes out of portal per session: avg 6 KB until yesterday; today 3 sessions with 2 to 4 MB

3. Statistical data
   Portal outbound bytes per client per day: 99th percentile = 1.1 MB
   203.0.113.45 today: 9.6 MB -> outlier

4. Transaction data (web server and WAF logs)
   10:14:03 GET /supplier/search?q=1' UNION SELECT user,pass FROM accounts-- status 200 size 3,912,550
   10:16:40 GET /supplier/search?q=1' UNION SELECT * FROM invoices-- status 200 size 4,103,221

5. Full packet capture (within 72 h)
   Rebuild 10:14:03 response: HTML table with 2,300 rows of supplier usernames and password hashes

6. Metadata
   203.0.113.45: hosting provider, first seen in TI feed 3 days ago, tagged "scanning"
   User agent: sqlmap-style string
```

### What the sequence proved

The alert alone said "attempt". Session and statistical data showed months of reconnaissance and a sudden jump in data leaving the portal. Transaction data showed the successful injection queries with large responses. Full packet capture proved what data was returned. Metadata tied the address to known scanning infrastructure. The incident moves from "possible attempt" to "confirmed data theft", with evidence from each layer.

### Why the order matters

Had the analyst started with full packet capture, only the last 72 hours would have been visible, and the 21 days of earlier probing would have been missed. Starting broad, with long-retention data, sets the time range before the expensive detail.

:::warning Common pitfalls
- **Treating an alert as proof.** Alerts are leads; confirm with transaction or packet data.
- **Relying only on full packet capture.** Short retention hides the start of long attacks.
- **Confusing session and transaction data.** Sessions summarize conversations; transactions record requests and responses inside them.
- **Ignoring statistics.** Without baselines, you cannot say what is abnormal.
- **Underusing metadata.** Hashes, certificates and server names help most when payload is encrypted.
:::

:::predict SUP-219 has a SQL injection alert, three weeks of routine sessions, and a 9.6 MB outbound spike today. Transaction logs show report requests by the scheduled service account, but packet capture has expired. Can the analyst claim the response body contained stolen records?
No. The available evidence supports an unusual volume and a report operation, but not the exact response body. Preserve the flow and transaction records, compare them with the approved job schedule and expected report size, and state the packet retention gap in the case. Escalate the anomaly without overstating what was observed.
:::

:::exam-lens Exam focus
- Define full packet capture, session, transaction, statistical, metadata and alert data.
- Compare their detail, cost and retention.
- Choose the right data type for an investigation question.
- Describe how analysts move between data types during an investigation.
:::

### Evidence review and competing explanations

In case SUP-219, an IDS alert at 10:14 is the starting point, not the conclusion. Session records show that the same source contacted the portal for three weeks, which argues against treating every prior connection as part of a new compromise. Statistical records then show an exceptional outbound byte count on the alert date. Transaction records reveal repeated requests to a report endpoint, but a reporting job is a plausible competing explanation. The analyst compares the request identity, response codes, job schedule, and account owner before deciding whether the pattern matches the authorized export. A packet capture has only 72 hours of retention and is already outside the window for the first sessions. That gap does not erase the longer-lived flow and transaction evidence. It does limit claims about exact payload content. Metadata such as certificate name, user agent, and file hash can enrich the timeline, but metadata may be missing or shared across clients. Keep the evidence types distinct in notes: the alert says a rule matched, the flow says how much moved, the transaction log says what operation was requested, and packet data might show exact bytes only if available and visible. A sound conclusion explains both the strongest indicator and the benign hypothesis tested against it.

## Summary

- Full packet capture is complete but costly and short-lived.
- Session data summarizes conversations and lasts for months.
- Transaction data records application-level requests and responses.
- Statistical data shows baselines and outliers; metadata enriches everything.
- Alert data starts investigations but needs confirmation from the other types.
