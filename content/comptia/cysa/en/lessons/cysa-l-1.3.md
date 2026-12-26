---
id: cysa-l-1.3
exam: cysa
exam_version: "V4 (CS0-004), launched 2026-06-23"
objective_ids: [cysa-1.3]
lang: en
title: "Tools that help determine malicious activity"
summary: "Packet capture, flow data, SIEM, SOAR, EDR, sandboxes, reputation services and email header analysis, and when to use each."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/glossary/term/security_orchestration_automation_and_response
    title: "Security orchestration, automation, and response (NIST CSRC glossary)"
    checked: 2026-11-23
    expect: ["orchestration"]
  - url: https://csrc.nist.gov/glossary/term/endpoint_detection_and_response
    title: "Endpoint detection and response (NIST CSRC glossary)"
    checked: 2026-11-23
    expect: ["endpoint"]
  - url: https://csrc.nist.gov/glossary/term/sandbox
    title: "Sandbox (NIST CSRC glossary)"
    checked: 2026-11-23
    expect: ["sandbox"]
  - url: https://www.rfc-editor.org/rfc/rfc7011
    title: "RFC 7011, IP Flow Information Export (IPFIX) protocol"
    checked: 2026-11-23
    expect: ["ipfix"]
  - url: https://www.rfc-editor.org/rfc/rfc7489
    title: "RFC 7489, Domain-based Message Authentication, Reporting, and Conformance (DMARC)"
    checked: 2026-11-23
    expect: ["dmarc"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
The SOC receives an alert about a suspicious attachment reported by a user. In the same hour the DNS team sees queries to a domain registered two days ago, and the network team has a packet capture from a switch mirror port. Three analysts reach for three different tools. A good analyst chooses a tool because of the question, not because it is familiar. This lesson sorts the main tool families: what question each answers, what it cannot tell you, and how they combine.
:::

## What you need to know

### Packet and flow analysis

- **Packet capture (PCAP).** Full content of traffic. Tools: Wireshark (graphical), tcpdump and tshark (command line). Best for protocol detail, payload inspection and proving what crossed the wire. Costly to store, and useless for encrypted payloads unless you hold keys.
- **Flow data.** NetFlow, IPFIX (RFC 7011 defines IPFIX) and sFlow summarize conversations: source, destination, ports, bytes, packets and times. They have no payload but are cheap, long-retained, and ideal for beaconing, exfiltration volume and lateral movement.
- **Network IDS/IPS.** Suricata and Snort match signatures and protocol anomalies in traffic. Zeek (formerly Bro) produces structured logs for connections, DNS, HTTP and TLS. Zeek is good for hunting because every connection becomes a searchable row.

A short capture filter and a Wireshark display filter, side by side:

```text
tcpdump -i eth0 -w case417.pcap host 10.20.14.37 and port 443
tshark -r case417.pcap -Y "dns.qry.name contains \"parcel-track\"" -T fields -e frame.time -e ip.src -e dns.qry.name
```

### Endpoint and host tools

- **EDR and XDR.** Endpoint detection and response records process starts, file and registry activity and network connections, and lets you isolate a host remotely. XDR extends this across email, identity and cloud. NIST's glossary describes EDR as tools that record and store endpoint-system-level behaviors and use data analytics to detect suspicious system behavior.
- **Antivirus and anti-malware.** Signature and heuristic detection. Necessary, not sufficient.
- **Sysmon.** A free Microsoft driver that adds detailed process, network, image-load and DNS events to the Windows log.
- **Memory and disk forensics tools** for deeper work (Volatility for memory images, Autopsy for disk images).

### Email and web tools

- **Secure email gateways** score messages, detonate attachments and rewrite links.
- **Header analysis** by hand or with a tool reveals the real sending path and the SPF, DKIM and DMARC results (RFC 7489 describes DMARC).
- **Web proxies and secure web gateways** log URLs, categories and downloads.

### Analysis and enrichment

- **Sandboxes.** A sandbox is an isolated environment where a suspicious file runs so its behavior can be observed: files dropped, registry changes, network calls. Sandbox evasion exists (long sleeps, checks for virtual hardware), so a clean result is not proof of safety.
- **Hash and reputation lookups.** Compute a SHA-256 and check threat intelligence services. A file that no one has seen before is itself a signal.
- **WHOIS and passive DNS.** Registration date, registrar and historical resolutions of a domain. Domains younger than a month deserve suspicion.
- **URL and file analysis services** in your TIP or via open services.

### SIEM and SOAR

A SIEM aggregates logs, normalizes them and runs correlation searches. A SOAR platform (NIST glossary: security orchestration, automation and response) runs playbooks that gather context and take action: enrich an IP, query the EDR, open a ticket, block a URL. The pair is how a small team handles thousands of alerts.

## How it works in practice

You work the three leads with the right tool for each.

**1. The attachment.** Compute the hash and submit to the sandbox.

```text
$ sha256sum invoice_4471.xlsm
9b74c9897bac770ffc029102a200c5de3a1ffb5a1f1a6c4c5d4a1e0f0c2b3a77  invoice_4471.xlsm
$ olevba invoice_4471.xlsm | grep -i -E "AutoOpen|Shell|powershell|URLDownloadToFile"
AutoOpen   | Runs when the document is opened
Shell      | May run an executable file or a system command
```

The sandbox report shows `winword.exe` spawning `powershell.exe`, a connection to `parcel-track.example`, and a dropped file in `%TEMP%`. Verdict: malicious.

**2. The DNS lead.** Query passive DNS and your own resolver logs.

```text
index=dns query="*.parcel-track.example" earliest=-2d
| stats count dc(src_ip) as hosts values(src_ip) as sources by query
```

Four internal hosts queried it. WHOIS says the domain was created 48 hours ago.

**3. The packet capture.** Open the PCAP filtered to the first infected host and follow the TCP stream of the HTTP download. You confirm the payload hash equals the sandbox dropped file. The capture also shows a TLS handshake whose certificate is self-signed and whose subject is `localhost`, a typical sign of malware infrastructure.

**4. Contain and scale.** Use EDR to isolate the four hosts, and a SOAR playbook to block the domain at the proxy and the DNS resolver, open a ticket and notify the owners. The playbook records each step, so the evidence trail is built as you act.

### Choosing the tool

| Question | Best tool | Limit |
| --- | --- | --- |
| Is this beacon regular? | Flow data or Zeek conn log | No payload |
| What was in the download? | PCAP, proxy log with file hash | Encrypted traffic opaque |
| What did the process do on the host? | EDR, Sysmon | Only what the sensor records |
| What does this file do? | Sandbox, static analysis | Evasion possible |
| Is this domain new or known bad? | WHOIS, passive DNS, TI feed | New infrastructure has no history |
| How many hosts are affected? | SIEM search | Depends on log coverage |
| How do I act fast at scale? | SOAR playbook | Bad playbooks automate mistakes |

### Worked example: selecting tools and controlling response

An analyst receives a suspicious attachment and a report that several users opened it. First, compute and record the file hash from the preserved copy. Static inspection can identify document features without running the file. If behavior needs review, submit it to an isolated sandbox approved for that purpose and capture the report identifier and time. Then query resolver logs for the domain and compare the results with endpoint process records. DNS answers which hosts looked up the name; EDR helps determine which process made the request and what happened on the host. A packet capture may add detail if it exists for the relevant interval, but encrypted content may remain unavailable. Before asking SOAR to block a domain or isolate systems, validate the indicator and identify possible business impact. A shared hosting address can serve unrelated services. Require the playbook to record the evidence, target list, approval, and action result. If one sensor has a gap, state that limit when reporting the number of affected hosts. The selected tools should each answer a defined question and leave a reproducible record.

:::predict Evidence: a sandbox observed a document start PowerShell and contact a new domain, resolver records show four internal hosts queried it, and an endpoint file hash matches the sandbox artifact. What is the next operational decision?
Confirm the four hosts and evidence in EDR and SIEM, then use the approved response process for isolation and scoped blocking. Have a person review any high impact automated action. The matching evidence supports a shared incident while preserving a reviewable action trail.
:::

:::warning Common pitfalls
- **Using PCAP when flows would do.** Full capture eats storage. Start with flows and DNS, capture only for targeted questions.
- **Trusting a clean sandbox run.** Time-delayed and environment-aware malware may stay quiet. Combine with static analysis and reputation.
- **Detonating samples on a production network.** Use isolated analysis systems with controlled egress.
- **Running unreviewed SOAR automation on production blocks.** A wrong block on a CDN address can take down a business service. Add approval steps for impactful actions.
- **Forgetting to preserve evidence.** Hash and store files and captures with a record of who handled them.
- **Collecting data nobody searches.** Every source should answer a defined question.
:::

:::exam-lens Exam focus
- Match a question to the right tool family: packets, flows, endpoint, email, sandbox, SIEM, SOAR.
- Interpret simple tool output such as a tcpdump filter, a hash lookup or a sandbox verdict.
- Explain what a sandbox can and cannot prove.
- Describe how automation (SOAR) speeds triage and where human approval stays.
- Recognize the limits of each data source against encryption and evasion.
:::

## Summary

- Flows show who talked and how much, packets show what was said, endpoints show what ran.
- Sandboxes reveal behavior but can be evaded; reputation and passive DNS add context.
- A SIEM correlates logs and a SOAR runs the repeatable steps.
- Choose the cheapest tool that answers the question, and escalate to deeper tools when needed.
- Protect and document every artifact you collect.
