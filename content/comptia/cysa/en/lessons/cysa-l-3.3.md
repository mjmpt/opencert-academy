---
id: cysa-l-3.3
exam: cysa
exam_version: "V4 (CS0-004), launched 2026-06-23"
objective_ids: [cysa-3.3]
lang: en
title: "Incident response techniques: scoping, evidence acquisition and chain of custody"
summary: "How analysts scope a live incident, acquire volatile and non-volatile evidence in the right order, verify integrity with hashes, keep chain of custody, and preserve logs and cloud evidence for later analysis."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/pubs/sp/800/86/final
    title: "SP 800-86, Guide to Integrating Forensic Techniques into Incident Response (NIST)"
    checked: 2026-11-24
    expect: ["forensic"]
  - url: https://csrc.nist.gov/glossary/term/chain_of_custody
    title: "Chain of custody (NIST CSRC glossary)"
    checked: 2026-11-24
    expect: ["chain of custody"]
  - url: https://csrc.nist.gov/pubs/sp/800/61/r3/final
    title: "SP 800-61 Rev. 3, Incident Response Recommendations and Considerations for Cybersecurity Risk Management (NIST)"
    checked: 2026-11-24
    expect: ["incident response"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
An engineering firm's EDR flags credential dumping on a file server at 14:05. Within minutes, the analyst sees the same administrator account logging in to three other servers. Management wants the servers wiped and rebuilt immediately "to be safe". The analyst knows that doing so would destroy the evidence needed to understand how the attacker got in, which data was touched, and whether other systems are affected. This lesson covers the techniques that let responders act fast while keeping evidence usable.
:::

## What you need to know

### Scoping

Scoping answers: which systems, accounts, data and time window are involved? Techniques:

- **Pivot on indicators**: search the SIEM and EDR for the same account, hash, IP, domain or command line across all systems.
- **Timeline building**: order events from all sources by time to find the first known malicious activity (patient zero) and the latest.
- **Account activity review**: sign-ins, privilege changes, new accounts, mailbox rules, API keys.
- **Network review**: flows to and from affected hosts, unusual internal connections, data volumes leaving.
- **Asset context**: what each affected system does and what data it holds.

Scope changes as evidence arrives; revisit it regularly.

### Order of volatility

Collect the most volatile evidence first, because it disappears soonest:

1. CPU registers and cache (rarely practical to collect).
2. **Memory (RAM)**: running processes, network connections, injected code, decrypted data, credentials in use.
3. **Network state**: active connections, routing and ARP tables.
4. **Running processes and logged-on users.**
5. **Temporary files** and swap or page files.
6. **Disk** contents.
7. **Remote logs** and monitoring data.
8. **Backups and archives.**

Shutting down a machine before capturing memory loses the most volatile evidence.

### Acquisition methods

- **Memory capture** with trusted tools run from external media or deployed by EDR.
- **Disk imaging**: bit-for-bit images with write blockers for physical drives; for VMs and cloud instances, **snapshots** of disks.
- **Live response** collection: scripted gathering of processes, services, autoruns, network connections and logs through EDR.
- **Log preservation**: export SIEM data, firewall, proxy, DNS and cloud audit logs before retention deletes them.
- **Cloud evidence**: snapshot volumes, preserve object storage versions, export control-plane audit logs, and record instance metadata.

### Integrity and chain of custody

- Compute **cryptographic hashes** (SHA-256) of every image and file at acquisition and again before analysis. Matching hashes show the evidence did not change.
- Work on **copies**, never the original.
- **Chain of custody** records who collected each item, when, where, how, who handled it afterward and where it is stored. Breaks in the chain can make evidence unusable in legal proceedings.
- Use secure, access-controlled storage for evidence.

### Legal and privacy considerations

Involve legal counsel early when an incident might lead to litigation, regulatory reporting or law enforcement. **Legal hold** instructions may require preserving data beyond normal retention. Respect privacy rules when collecting employee data.

### Comparison: quick decisions

| Situation | Better choice | Why |
|---|---|---|
| Host actively exfiltrating data | Network-isolate via EDR, keep powered on | Stops damage, keeps memory |
| Need evidence from a cloud VM | Snapshot volumes, export logs, then isolate with security group | Preserves state |
| Management wants immediate wipe | Capture memory and image first, then rebuild | Keeps root cause evidence |
| Logs roll over in 7 days | Export now to evidence storage | Prevents loss |

### Common artifacts to collect

Beyond memory and disk images, responders often collect targeted artifacts that answer specific questions quickly: Windows event logs (Security, System, PowerShell Operational, Sysmon if deployed), prefetch files and shimcache showing program execution, scheduled tasks and services, browser history, shell history on Linux (`~/.bash_history`), web server access logs, authentication logs from identity providers, and cloud audit logs such as management-plane API calls. EDR live response can collect many of these from dozens of hosts at once, which helps scoping before full imaging decisions are made.

### Documenting as you go

Keep a running case log with each action, the exact command or tool used, the system, the time and the person. Screenshots of key findings and exported query results belong in the evidence store with hashes. This log is the backbone of the final report and of any legal process.

## How it works in practice

```text
14:05 EDR alert: LSASS access on FS-01 by unknown process
14:08 Pivot: same admin account (svc-backup) signed in to FS-02, APP-01, DC-02 since 13:40
14:12 Incident commander approves: isolate FS-01, FS-02, APP-01 via EDR network containment
      (DC-02 cannot be isolated without impact -> monitor closely, restrict svc-backup)
14:15 Disable svc-backup; reset its password; revoke Kerberos tickets (later krbtgt plan)
14:20 Memory capture on FS-01, FS-02, APP-01 through EDR; hashes recorded
14:50 VM snapshots of all three; SIEM export 7 days back for svc-backup and the hosts
15:30 Chain of custody form for each item:
      Item: FS-01 memory image | SHA-256: 9f2c...e1 | Collected by: A. Analyst 14:22
      Stored: evidence share \\ev01\case-2211 (restricted) | Transfers: none yet
```

Hash an image on Windows and Linux:

```text
PS> Get-FileHash .\FS-01-mem.raw -Algorithm SHA256
$ sha256sum fs01-disk.img
```

The timeline shows the first malicious activity was a VPN login with svc-backup at 13:36 from an unusual country. The scope now includes the VPN, and the root cause investigation focuses on how the service account password leaked.

### Working with limited resources

Small teams cannot image every system. Prioritize: systems with confirmed malicious activity, systems holding sensitive data, and systems that may show the entry point. Use EDR live response to collect targeted artifacts from many hosts quickly, and full images only where needed. If skills or tools are missing, call the IR retainer early rather than late.

Review the case log at each shift handover, so the next analyst knows exactly what has been collected and what is still pending.

### Worked example: preserving a narrow evidence set

A help desk ticket says a finance workstation displayed an unexpected sign-in prompt at 09:10. The endpoint remains powered on, and the assigned analyst sees a central identity log retention warning for the next morning. The analyst opens a case and records the hostname, assigned user, time zone, ticket number, and the clock source used by the monitoring system. These details let later reviewers compare records without silently mixing local and central times.

The analyst first exports the relevant identity and endpoint alert records through approved tools, preserving the original exports and noting the query window. Because volatile information may be lost at shutdown, the analyst contacts the incident lead and follows the organization's approved collection procedure. The analyst does not reboot the device to make it easier to work on. A qualified responder collects the authorized volatile data, records the tool and start and end times, and stores the result in the restricted evidence location.

For each evidence item, the custody record identifies who collected it, when, from which source, where it was stored, and every later transfer. A cryptographic hash can help show that a stored copy has not changed since acquisition, but it does not prove that the original source was accurate or that collection was complete. The case notes should therefore include both the hash and the method used to acquire the item.

The scope remains limited to the workstation and the identified account until related evidence supports expansion. The analyst checks whether the same account has authentication activity on other managed assets and records the results. If a second device appears, it becomes a documented scope update with its own evidence record. This disciplined boundary keeps the investigation useful and prevents unsupported claims.

:::predict A workstation is still powered on, the user reports a suspicious login, and the central log store will rotate records overnight; what evidence should the analyst prioritize?
Record the incident time and system identity, preserve the available central logs immediately, then coordinate volatile collection before shutdown or reboot if authorized and within the team's capability. The analyst should capture collection time, collector, source, method, and destination for every item. Scope can use the user report, authentication records, endpoint alerts, and asset ownership data, but avoid treating one indicator as proof of all affected devices. Hash acquired files where appropriate, retain originals read-only, and maintain a custody record for each transfer. If collection cannot be completed safely, document the limitation and escalate rather than improvising.
:::

:::warning Common pitfalls
- **Rebooting or wiping before collecting memory.**
- **Analyzing original evidence** instead of verified copies.
- **No hashes or chain of custody records.**
- **Narrow scoping** that misses accounts and cloud services.
- **Letting logs expire** during a long investigation.
:::

:::exam-lens Exam focus
- Scope an incident using pivoting, timelines and account and network review.
- Apply the order of volatility when collecting evidence.
- Use hashing and chain of custody to protect evidence integrity.
- Choose acquisition methods for physical, virtual and cloud systems.
:::

## Summary

- Scope broadly and revisit as evidence arrives.
- Collect memory and network state before disk and logs.
- Hash everything at acquisition and analyze copies.
- Keep chain of custody records for every item.
- Preserve logs and cloud evidence before they expire.
