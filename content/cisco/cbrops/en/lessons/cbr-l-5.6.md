---
id: cbr-l-5.6
exam: cbrops
exam_version: "v1.2 (200-201 CCNACBR)"
objective_ids: [cbr-5.6]
lang: en
title: "Forensic concepts from NIST SP 800-86"
summary: "The four forensic phases (collection, examination, analysis, reporting), order of volatility, data integrity with hashes and write blockers, chain of custody, and how forensic work fits into incident response."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/pubs/sp/800/86/final
    title: "SP 800-86, Guide to Integrating Forensic Techniques into Incident Response (NIST)"
    checked: 2026-11-25
    expect: ["forensic"]
  - url: https://csrc.nist.gov/glossary/term/chain_of_custody
    title: "Chain of custody (NIST CSRC glossary)"
    checked: 2026-11-25
    expect: ["chain of custody"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A finance employee at a logistics company resigns and joins a competitor. Two weeks later, a customer says the competitor quoted them prices that match the company's confidential pricing model. Legal asks the security team to examine the employee's returned laptop, the file server logs and the email system, and warns that the results may end up in court. The analyst who takes the laptop has done many malware investigations, but never one where evidence handling will be challenged by a lawyer. Every step now needs to follow forensic practice.
:::

## What you need to know

### The forensic process

SP 800-86 describes four phases:

1. **Collection.** Identifying, labeling, recording and acquiring data from possible sources while preserving its integrity.
2. **Examination.** Processing the collected data with automated and manual methods to extract the data of interest, while preserving integrity. Examples are recovering deleted files, filtering by date and parsing logs.
3. **Analysis.** Using legally justifiable methods to derive useful information that answers the questions that started the investigation.
4. **Reporting.** Presenting the results: actions taken, tools and methods used, findings, and recommendations for improving controls or procedures.

The process turns media into data, data into information, and information into evidence.

### Order of volatility

Some data disappears quickly, so collection follows the order of volatility, from most to least volatile:

```text
1. CPU registers and cache
2. Routing table, ARP cache, process table, kernel statistics, memory
3. Temporary file systems
4. Disk
5. Remote logging and monitoring data
6. Physical configuration and network topology
7. Archival media (backups)
```

On a running system, memory is captured before the system is shut down. Pulling the power loses memory contents but avoids shutdown scripts that might change disk data; the choice depends on the case and should be documented.

### Data integrity

Investigators must show that evidence was not changed:

- **Write blockers** prevent any writes to the original media when it is connected for imaging.
- **Bit-for-bit images** copy every sector, including deleted and unallocated space.
- **Hashes** (SHA-256 today) are calculated for the original and the image. Matching hashes show the copy is exact. Analysis is done on a working copy, never on the original.

### Chain of custody

Chain of custody is the record of who had the evidence, when, where and why, from collection until it is no longer needed. Each transfer is signed. Evidence is stored in sealed, labeled bags in a locked area. A gap in the chain lets the other side argue that the evidence may have been tampered with.

### Evidence types and best evidence

Evidence can be direct (proves a fact by itself), corroborating (supports other evidence), or indirect and circumstantial (implies a fact). Best evidence is the original or an exact duplicate; courts prefer it. Logs from systems that keep accurate, synchronized time and are protected from change carry more weight.

### Considerations

SP 800-86 also stresses: having a forensic capability and policy in place before it is needed, involving legal counsel, respecting privacy, knowing when to bring in outside experts, and understanding anti-forensic techniques such as wiping tools, timestamp changes and encryption.

### Live response and memory analysis

Sometimes a system cannot be taken offline, for example a production server that runs a hospital service. Live response collects volatile data from the running system using trusted tools from external media: running processes, network connections, logged-in users, loaded modules and a memory image. Every command changes the system a little, so the analyst records each tool, its version, the command and the time, and hashes the output. Memory analysis can reveal malware that never touches the disk, encryption keys, command history and network connections that have already closed.

### Network and cloud sources

Forensic evidence is not only on hard drives. Packet captures, flow records, proxy and DNS logs, and cloud provider audit logs can show how data left and where it went. Cloud evidence is collected through the provider's tools and APIs, often by taking snapshots of virtual disks and exporting logs. The same rules apply: record the method, hash the result, and keep the chain of custody.

### Tools and their validation

Forensic tools must be trusted to give correct results. Teams keep a list of approved tools with their versions, test them on known data sets before use, and record the version used in each case. When two tools give the same result from the same image, the finding is stronger. If a tool is updated during a long case, the change is noted in the report.

## How it works in practice

### Collection

The laptop is powered off when returned. The analyst photographs it, records the serial number, and fills in a chain-of-custody form. The drive is removed and connected through a hardware write blocker, and a bit-for-bit image is created.

```text
Evidence ID:   LT-2026-117   Item: laptop drive, 512 GB NVMe, S/N 4K3...
Acquired:      2026-11-25 10:14 UTC by A. Mensah, write blocker WB-02
Image hash:    SHA-256 7c0e...a91f (source and image match)
Transfer:      2026-11-25 12:30 UTC to evidence locker 3, sealed bag 0451
```

File server and email logs are exported with their own hashes, and the export method is recorded.

### Examination and analysis

On a working copy of the image, the analyst filters for files in the last 30 days of employment, recovers deleted items and parses the USB device history. Findings: a USB storage device was connected on the employee's last day; the pricing workbook was opened and a file with the same name and size was written to the USB drive; and the file server log shows the workbook downloaded at the same time. Email shows the workbook sent to a personal address one week earlier.

### Reporting

The report states the questions asked, the evidence collected with hashes, the tools and versions used, each finding with the supporting artifact and timestamp, and the limits (the USB device itself was not recovered). It is written so a non-technical reader, such as a judge, can follow it. Legal decides next steps.

:::warning Common pitfalls
- **Working on the original.** Always analyze a verified copy.
- **Skipping the chain of custody.** One unrecorded transfer weakens all the evidence.
- **Ignoring volatility.** Shutting down first loses memory evidence.
- **Unsynchronized clocks.** Timelines across sources do not line up.
- **Overstating findings.** Report what the evidence shows, and its limits.
:::

:::exam-lens Exam focus
- Name the four phases of SP 800-86: collection, examination, analysis, reporting.
- Order data sources by volatility.
- Explain write blockers, bit-for-bit images and hash verification.
- Define chain of custody and best evidence.
- Distinguish direct, corroborating and indirect evidence.
:::

## Case review: evidence, alternatives, and resolution

A profile describes expected behavior by segment, direction, time, volume, ports, duration, and critical assets. The spike is a real deviation from the current baseline, but a deviation is not automatically malicious. The approved destination supports a backup explanation, while the timing mismatch may indicate a changed schedule, a delayed job, or unauthorized use of a trusted service. Check the backup console’s job ID, change records, server process, destination identity, and flow byte counts. Compare both directions and session duration. Confirm that the cloud range is still assigned to the organization’s provider and that the server is the expected source. A logging gap is another possibility: time-zone or exporter changes can make an expected job appear outside its window. Validate exporter timestamps and sampling before changing alert thresholds. If the job owner confirms a documented schedule change and matching records show expected files and volume, update the baseline through change control. If no approved job explains the transfer, preserve flow records and investigate the host. A broad allowlist for the cloud range would hide future misuse and is not a sound resolution. Profiles need enough history to include month-end, weekends, and seasonal work, but expanding the baseline to absorb unexplained activity teaches the system that abnormal behavior is normal. Set thresholds that prompt review, attach the evidence, and revisit them after operational changes. Measure the profile’s usefulness by whether analysts can explain deviations and route them to the right owner.

## Summary

- Forensics follows collection, examination, analysis and reporting.
- Collect the most volatile data first.
- Write blockers and hashes prove integrity; analyze copies, not originals.
- Chain of custody records every hand that touched the evidence.
- Reports state methods, findings and limits in plain language.

:::predict A branch office normally sends 2 to 4 Mbps overnight. On Tuesday, flow records show 18 Mbps from a backup server to an approved cloud range for 40 minutes. There is no new destination, but the transfer is outside the recorded backup window. Is this an incident, a baseline exception, or a monitoring defect? Resolve the alternatives using evidence.
Verify the job ID, owner, change record, process, and exporter time basis. Update the baseline only after an approved schedule change is confirmed. Revisit the evidence before escalating the conclusion.
:::
