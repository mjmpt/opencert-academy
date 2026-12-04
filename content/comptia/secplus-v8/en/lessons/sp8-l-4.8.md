---
id: sp8-l-4.8
exam: secplus-v8
exam_version: "V8, launched 2026-11-17, retirement estimated 3 years after launch"
objective_ids: [sp8-4.8]
lang: en
title: "\"Supporting an investigation: log types, data sources, integrity, system images and stakeholders\""
summary: "Which logs and artifacts answer which questions, how to keep them trustworthy, and who outside IT joins an investigation."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/pubs/sp/800/86/final
    title: "SP 800-86, Guide to Integrating Forensic Techniques into Incident Response (NIST)"
    checked: 2026-11-24
    expect: ["forensic"]
  - url: https://csrc.nist.gov/pubs/sp/800/92/final
    title: "SP 800-92, Guide to Computer Security Log Management (NIST)"
    checked: 2026-11-24
    expect: ["log management"]
  - url: https://www.rfc-editor.org/rfc/rfc7011
    title: "RFC 7011, IP Flow Information Export (IPFIX) (IETF)"
    checked: 2026-11-24
    expect: ["IP Flow Information Export"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

An HR manager at a manufacturing company reports that a confidential salary spreadsheet appeared on a public forum. Only six people had access to the folder. The security analyst must find out who copied the file, how it left the company, and whether other files went with it. Legal wants the findings to be usable if the company goes to court, HR wants to know whether an employee is involved, and the works council must be informed before any employee's mailbox is searched. The analyst has the SIEM, EDR, the file server, the proxy and the firewall to work with.

## What you need to know

### Why the data source matters

Each log answers some questions and not others. An investigation is faster when you know which source holds which answer, and stronger when the evidence from several sources agrees. NIST SP 800-92 covers how organizations generate, collect and keep logs so that they are available when needed.

### Log types

- **Firewall logs**: allowed and denied connections with source, destination, port and time. They show whether a host talked to a given address.
- **Application logs**: what users did inside an application, such as opening, sharing or exporting a file.
- **Endpoint logs**: EDR and OS records of processes, file operations, USB use and network connections per device.
- **OS-specific security logs**: for example Windows Security event logs with logon events and object access auditing, or Linux auth logs.
- **IDS/IPS logs**: alerts on known attack patterns or anomalies.
- **Network logs**: proxy logs (URLs visited, uploads), DNS logs (names looked up), DHCP logs (which device had which IP and when).
- **Metadata**: data about data: file author, timestamps, email headers, document properties, photo location data.

### Other data sources

- **Vulnerability scans**: show whether the entry point was a known weakness.
- **Automated reports** and **dashboards**: show trends and summaries, useful to spot when activity started.
- **Packet captures**: full content of traffic, the most detailed source, but large and short-lived. Useful only if captured during the event.
- **Flow records**: NetFlow or IPFIX summaries of conversations. RFC 7011 defines IPFIX. They show who talked to whom and how much, without content, and are often kept far longer than packet captures.

### Integrity of evidence

Evidence must be shown to be unchanged since collection:

- **Hashing**: compute a hash (such as SHA-256) of every collected file or image at collection time and again before analysis. Matching hashes prove integrity.
- **Write blockers**: hardware or software that prevents any write to the original media while it is copied.
- **Chain of custody**: who held the evidence, when and why.
- **Time synchronization**: logs from systems with wrong clocks mislead the timeline. Note clock offsets.

### System images

A **forensic image** is a bit-for-bit copy of a disk or of memory. SP 800-86 describes collecting data with methods that preserve its integrity and examining copies rather than originals. Memory images capture running processes and connections. Disk images capture deleted files and slack space that a normal file copy misses.

### Stakeholders

Investigations involve more than IT:

- **Legal**: privilege, admissibility, notification duties, legal hold.
- **HR**: if an employee is involved, employment law and process.
- **Privacy or data protection officer**: personal data rules, including limits on searching staff mailboxes.
- **Employee representatives** where local law requires them to be informed.
- **Management** and **communications**: decisions and public statements.
- **Law enforcement** and **insurers**, depending on the case.

| Question | Best source |
|---|---|
| Who opened the spreadsheet? | File server object access logs, application logs |
| Did it go to a USB drive? | EDR or endpoint device control logs |
| Was it uploaded to a website? | Proxy logs, DLP, firewall logs |
| Which device had IP 10.4.2.17 at 14:03? | DHCP logs |
| How much data left that host? | NetFlow or IPFIX records |
| When was the file created and by whom? | File metadata |

### Building the timeline

A timeline is the backbone of every investigation report. Put every relevant event from every source into one table with a normalized time (UTC is the usual choice), the source, the host, the account and a short description. Sort by time and look for gaps and for events that do not fit. Note the clock offset of any source that was not synchronized. A clear timeline lets Legal and management follow the story without reading raw logs, and it shows quickly where evidence is missing.

## How it works in practice

The analyst's investigation notes:

```text
1. Scope approval: Legal + DPO approve search of logs for 6 named users;
   works council informed; mailbox search not yet approved.
2. File server audit log (event 4663, object access):
   salaries_2026.xlsx read by 6 users in last 30 days; user jdoe at
   2026-11-18 19:42 from host PC-ENG-114
3. EDR timeline PC-ENG-114: excel.exe opened file 19:42; at 19:47
   browser process uploaded 2.1 MB to filedrop.example
4. Proxy log: PC-ENG-114 -> https://filedrop.example/upload, POST, 2.1 MB, 19:47
5. DHCP: PC-ENG-114 held 10.4.2.17 that evening (matches proxy source IP)
6. NetFlow: 10.4.2.17 -> 198.51.100.23:443, 2.2 MB total, 19:47
7. Badge system: jdoe badge in at 19:30 (consistent with presence)
Evidence: exported logs hashed (SHA-256) and listed on custody form;
disk image of PC-ENG-114 taken with write blocker, hash recorded.
```

### Corroboration

No single log proves the case. The file server shows who read the file, the EDR shows the upload process, the proxy shows the destination, DHCP links the IP to the device, NetFlow confirms the size, and the badge system places the person in the building. Together they tell a consistent story that does not depend on one source.

### Caution before conclusions

The evidence points to an account and a device, not yet to a person. The account may have been compromised. The analyst reports facts and lets HR and Legal decide on next steps with the employee.

## Common pitfalls

- **Using one source as proof.** Corroborate across sources.
- **Forgetting DHCP and time sync.** IP addresses change owners, and clocks drift.
- **Analyzing original evidence.** Work on hashed copies.
- **Searching employee data without approval.** Involve Legal, HR and the privacy officer first.
- **Expecting packet captures after the fact.** They are rarely kept long. Flows and proxy logs usually are.
- **Stating that a person did it** when the evidence only shows an account.

## Exam focus

- Match an investigation question to the right log type or data source.
- Explain the value of metadata, packet captures and flow records.
- Describe integrity measures: hashing, write blockers, chain of custody, time sync.
- Identify the stakeholders who must be involved and why.

## Summary

- Firewall, application, endpoint, OS, IDS/IPS and network logs each answer different questions.
- Metadata, scans, dashboards, packet captures and flow records add context.
- Hash evidence and use write blockers to prove integrity.
- System images capture memory and disk for deeper analysis.
- Legal, HR, privacy and management are part of the investigation.
