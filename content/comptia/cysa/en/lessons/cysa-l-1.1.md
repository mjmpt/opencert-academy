---
id: cysa-l-1.1
exam: cysa
exam_version: "V4 (CS0-004), launched 2026-06-23"
objective_ids: [cysa-1.1]
lang: en
title: "System and network architecture for security operations"
summary: "How logging, operating systems, cloud and container platforms, identity, encryption and segmentation shape what an analyst can see and stop."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/pubs/sp/800/92/final
    title: "Guide to Computer Security Log Management (NIST SP 800-92)"
    checked: 2026-12-13
    expect: ["Guide to Computer Security Log Management"]
  - url: https://csrc.nist.gov/pubs/sp/800/92/r1/ipd
    title: "SP 800-92 Rev. 1 (initial public draft), Cybersecurity Log Management Planning Guide (NIST)"
    checked: 2026-11-23
    expect: ["log management"]
  - url: https://csrc.nist.gov/pubs/sp/800/207/final
    title: "SP 800-207, Zero Trust Architecture (NIST)"
    checked: 2026-11-23
    expect: ["zero trust"]
  - url: https://csrc.nist.gov/glossary/term/attack_surface
    title: "Attack surface (NIST CSRC glossary)"
    checked: 2026-11-23
    expect: ["attack surface"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A payroll fraud ticket lands on your desk. Someone changed the bank details of 14 employees on a Friday night. The HR application says the change came from a manager account. The VPN gateway shows that account logged in from Lisbon at 21:58. The domain controller shows the same account authenticating from the office at 21:55. Your analyst colleague says the logs prove nothing, because the application server clock is seven minutes ahead of the others. You have three log sources, one clock running fast, and a manager who wants a timeline by Monday. This lesson is about the plumbing that makes that timeline possible: where logs come from, how they are collected, and what makes them trustworthy.
:::

## What you need to know

### Why architecture is a security operations topic

A SOC analyst does not work on a blank page. Every alert you triage depends on what the environment records, how long it keeps it, and how those records reach a place where you can search them. If a system does not log, you cannot detect on it. If logs are stored only on the host that was compromised, an attacker deletes them. Architecture decisions made months earlier decide whether an investigation takes twenty minutes or never finishes.

NIST's log management guidance (SP 800-92, with a Rev. 1 planning guide in draft) describes log management as the process of generating, transmitting, storing, accessing and disposing of log data. Treat it as a pipeline with five stages and look for the weakest stage.

### The log pipeline

1. **Generation.** Operating systems, applications, network devices and cloud services write events. What they write is a configuration choice, not a given. A default Windows install does not record process command lines in event 4688 unless you enable that audit policy and the extra command-line setting.
2. **Collection and transport.** Agents (Windows Event Forwarding, Beats, syslog daemons) or agentless pulls (API polling for SaaS) move events to a collector. Transport should be reliable and protected: syslog over TLS (RFC 5425) rather than plain UDP 514 where loss or tampering matters.
3. **Normalization and parsing.** A firewall says `src=10.1.4.22`, a Windows event says `IpAddress`, a cloud trail says `sourceIPAddress`. The SIEM maps these to common fields so one query finds all of them.
4. **Storage and retention.** Hot storage for recent searches, cheaper cold storage for the compliance window. Retention comes from policy and regulation, not from disk size.
5. **Analysis and response.** Correlation rules, dashboards, hunts and case management.

### Time and identity are the glue

Correlation needs two things in every event: an accurate timestamp and a stable identity.

- **Time.** Every system should sync to the same trusted source using NTP, and logs should be stored in UTC. A 7-minute skew, as in the scenario, makes ordering unreliable: did the VPN login happen before or after the change? Record the original timezone offset when a source cannot emit UTC.
- **Identity.** A username in one system is `jsmith`, in another `jsmith@corp.example`, in a third a numeric SID. Good normalization resolves them to one person. Without it you miss that three alerts belong to the same account.

### Where logs come from

| Source | Typical events | Why the analyst cares |
| --- | --- | --- |
| Domain controller | Logons (4624, 4625), Kerberos tickets (4768, 4769), group changes (4728, 4732) | Account abuse and lateral movement |
| Endpoint (EDR, Sysmon) | Process creation, network connections, file writes | What actually ran and what it touched |
| Firewall and proxy | Allowed and denied connections, URL categories | Command and control, exfiltration |
| DNS server | Queries and responses | Beaconing, tunneling, newly registered domains |
| Email gateway | Message trace, attachment verdicts, DMARC results | Phishing delivery and spoofing |
| Cloud control plane | API calls, sign-ins, policy changes | Account takeover, misconfiguration |
| Web server and WAF | Requests, status codes, rule hits | Injection attempts, scanning |

### Architecture concepts the exam expects you to place

- **Segmentation.** Dividing the network into zones with filtered paths between them (user VLAN, server VLAN, management, guest, OT). It limits lateral movement and gives you choke points where logs are rich. A flat network makes every host a neighbor of every other.
- **Zero Trust.** NIST SP 800-207 describes an approach in which no network location is trusted by default and every access request is evaluated on identity, device state and context. For operations it means more telemetry per request: policy decision logs, device posture, per-session authorization.
- **Defense in depth.** Layered controls so one failure does not mean compromise. Your logs should show each layer, so a failed layer is visible.
- **Attack surface.** The sum of places where an attacker can try to enter or extract data: exposed services, accounts, APIs, third-party links. NIST defines it as the set of points on the boundary of a system where an attacker can try to get in or get data out. Shrinking it is cheaper than detecting every attempt.
- **Hybrid and cloud logging.** Cloud services log through a control plane (API activity) separate from guest operating systems. You need both. Shared responsibility decides who logs what: the provider records its platform, you turn on and keep the records for your tenant.

## How it works in practice

Back to the payroll case. You build the timeline in four moves.

**1. Normalize time.** Query each source and convert to UTC. The VPN export uses UTC, the domain controller exports local time (UTC+0 in winter, so the same here), and the HR application reports UTC+0 with an obvious offset. You measure the skew with a known event: a scheduled job that appears in both the app and the domain controller logs every night at 02:00:00 shows the app clock as 02:07:04. The offset is +7 minutes 4 seconds. After correction, the HR change happened at 21:56:12 UTC, after the office logon (21:55:03) and before the VPN login (21:58:20 UTC, unchanged).

```text
# Domain controller, Security log (event 4624, logon type 3), UTC
2026-11-20T21:55:03Z EventID=4624 TargetUserName=mrodrigues LogonType=3 IpAddress=10.20.5.14 WorkstationName=PC-0412

# VPN gateway, UTC
2026-11-20T21:58:20Z user=mrodrigues action=login src_ip=89.115.40.77 geo=PT result=success

# HR app audit log, raw (clock ahead by 00:07:04)
2026-11-20T22:03:16Z user=mrodrigues action=UpdateBankDetails target=emp_00871
```

After clock correction, the HR event occurred at 21:56:12Z, 2 minutes and 8 seconds before the Lisbon VPN login. The domain controller recorded an earlier logon from PC-0412. That makes the workstation worth checking. These records alone cannot identify the device that submitted the change or establish that PC-0412 was compromised.

**2. Pivot on identity.** Keep the original logs. Export the incident window from all three sources to a working table named `events`. Map both `TargetUserName` and `user` to `account`. Label each `source` as `dc`, `vpn` or `hr`. Store the recorded timestamps as Unix seconds in `raw_utc`. This SQL query subtracts 424 seconds only from the HR records in this window. Verify the skew again before applying that adjustment to another period.

```sql
SELECT source, raw_utc, raw_utc - CASE WHEN source = 'hr' THEN 424 ELSE 0 END AS corrected_utc
FROM events
WHERE account = 'mrodrigues'
ORDER BY corrected_utc
```

**3. Check coverage.** The endpoint agent on PC-0412 reported nothing between 21:30 and 22:30. Is the host quiet, or is it not logging? Look for the last heartbeat. If the agent stopped at 21:29, that gap is itself a finding.

**4. Fix the pipeline.** Record recommendations: enforce NTP with alerting on skew above 1 second, forward application audit logs to the SIEM within a minute rather than nightly, and send logs to a collector the application admin cannot modify.

### Retention and integrity

Keep logs long enough for the slowest detection you realistically have. Many intrusions are found months after entry. Protect integrity with write-once storage or hash chaining, restrict who can delete, and forward off-host immediately so an attacker with root on the server cannot rewrite history. Log what policy requires but avoid sensitive payloads: passwords in URL query strings, full card numbers, tokens. Logging them creates a new data store to protect.

## Comparing architecture choices

| Choice | Security operations benefit | Cost or risk |
| --- | --- | --- |
| Central SIEM with agents | One search across sources, correlation | Agent upkeep, ingestion cost, one high-value target |
| Agentless API collection | No software on SaaS or network gear | Rate limits, delayed events |
| Local-only logs | Cheap | Lost on compromise or disk failure |
| UDP syslog | Simple, light | Loss and spoofing possible |
| TLS syslog or encrypted agent channel | Reliable, confidential | Certificate management |
| Segmented network | Choke points, smaller blast radius | Rule sprawl to maintain |
| Flat network | Easy to run | Fast lateral movement, noisy flows |

:::predict Evidence: the HR application clock is 7 minutes 4 seconds fast, the workstation logon precedes the corrected bank change, and the VPN login follows it. What can the timeline establish?
It establishes the event order after correction and makes PC-0412 a useful host to investigate. It does not prove that the workstation submitted the change or was compromised; check endpoint coverage and the application's session or request records before making that claim.
:::

:::warning Common pitfalls
- **Trusting timestamps without checking the clock.** Always confirm skew with a shared event before you build a timeline. Check the time zone separately from clock skew.
- **Assuming a log source exists because the product supports it.** Verify that the audit policy is on, the agent is running and events arrive. A silent source looks the same as a quiet one.
- **Collecting everything and tuning nothing.** Terabytes of debug logs hide the six events you need. Decide what each log source answers, then collect for that purpose.
- **Letting admins edit their own logs.** If the person who administers a server can also purge its audit trail, you lack separation of duties.
- **Ignoring cloud control plane logs.** Guest OS logs do not show someone creating an access key through the API.
- **Storing secrets in logs.** A debug line with a bearer token is a credential leak waiting for a search.
:::

:::exam-lens Exam focus
- Decide which log source answers a given question, and what to do when sources disagree (check time sync first).
- Recognize why central, protected, time-synchronized logging is a prerequisite for detection and forensics.
- Place concepts such as segmentation, Zero Trust, defense in depth and attack surface in an operations scenario.
- Explain the difference between agent-based and agentless collection, and between reliable and best-effort transport.
- Know that retention and integrity are policy decisions with legal and investigative consequences.
:::

## Summary

- Detection depends on what is logged, how it is transported and how long it is kept.
- Use NTP everywhere and store UTC so events from different systems can be ordered.
- Normalize fields and identities so one query follows one person or one host across sources.
- Forward logs off the originating host quickly and protect their integrity.
- Segmentation and Zero Trust reduce blast radius and add telemetry at each decision point.
- A silent log source is a finding until you prove the host is simply quiet.
