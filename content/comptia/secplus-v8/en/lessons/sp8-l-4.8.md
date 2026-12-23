---
id: sp8-l-4.8
exam: secplus-v8
exam_version: "V8, launched 2026-11-17, retirement estimated 3 years after launch"
objective_ids: [sp8-4.8]
lang: en
title: "Supporting an investigation: log types, data sources, integrity, system images and stakeholders"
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
  - url: https://man7.org/linux/man-pages/man1/sha256sum.1.html
    title: "GNU Coreutils SHA-2 checksums"
    checked: 2026-12-23
    expect: ["sha256sum"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Confidential salary spreadsheet leaked online
An HR director at a manufacturing firm discovers an internal salary spreadsheet posted on a public forum. Only six employees held read permissions on that network share. The security analyst must establish which account accessed the file, how it exited the corporate network, and whether additional records left with it. Legal insists every artifact remain court-admissible, HR expects objective facts, and local works-council rules require advance notice before inspecting any employee mailbox.
:::

## Matching investigative questions to the right data source

Strong investigations never rely on one log stream alone; corroborating multiple independent records builds defensible timelines aligned with **NIST SP 800-92**:

| Investigative question | Best primary data source | What it proves |
|---|---|---|
| Who opened the file? | File server object access / application logs | Account ID, host, timestamp |
| Did it copy to USB media? | EDR / endpoint device control logs | Removable device serial and write event |
| Where was it uploaded? | Proxy, DLP, and firewall logs | Destination URL/domain, HTTP method, bytes |
| Which host held IP `10.4.2.17` at 19:47? | DHCP lease logs | MAC address, hostname, lease window |
| How much total traffic left that host? | **NetFlow / IPFIX (RFC 7011)** | Volume, endpoints, timing (no payload) |
| Who created or edited the file? | File metadata & email headers | Author tags, created/modified timestamps |
| Exact unencrypted packet bytes? | Full packet captures (PCAP) | Payload content (if captured in real time) |

Supporting sources round out the view: **IDS/IPS alerts**, **OS security event logs** (Windows Event IDs / Linux auth logs), **vulnerability scan archives** (showing whether an old flaw existed), and **automated summary dashboards**.

## Evidence integrity, forensic imaging, and stakeholders

**NIST SP 800-86** emphasizes repeatable handling so findings withstand scrutiny:

- **Cryptographic hashing**: record a **SHA-256** digest of every exported log file or image at collection and verify it matches before analysis.
- **Write blockers**: hardware or software blockers prevent accidental metadata writes to original storage media during acquisition.
- **Forensic system images**: bit-for-bit copies of **RAM** (live processes, sockets) or **disk** (deleted files, slack space) analyzed strictly as duplicates.
- **Chain of custody & UTC time sync**: track every handoff in writing and normalize timestamps to **UTC**, documenting any source clock offset explicitly.

Investigations extend well beyond IT: **Legal** (privilege, admissibility, legal holds, notification law), **HR** (employee policy and labor process), **Privacy / DPO** (data minimization and mailbox search limits), **employee representatives / works council** (where mandated), **executive leadership / communications**, and external **insurers or law enforcement**.

## Building a defensible UTC timeline and preserving metadata

Raw logs rarely tell a coherent story until stitched into a unified chronological table normalized to **UTC**. Every row captures five columns: normalized UTC timestamp (plus documented clock offset if a host drifted), source system (`FileServer`, `EDR`, `Proxy`, `DHCP`, `NetFlow`), host/IP, account ID, and concise factual observation. Highlight unexplained **time gaps** directly so Legal and management immediately notice missing data or potential anti-forensic tampering.

**Metadata** often yields decisive context that file contents omit: Office document author tags and revision histories, email `Received:` headers tracing the true originating SMTP relay, PDF creation software identifiers, and EXIF geolocation tags inside photographs. Because viewing or editing a file on a live operating system can alter access (`atime`) or modification timestamps immediately, **always preserve originals untouched** and inspect forensic copies created behind verified **write blockers**.

## Knowing what packet captures and flows can and cannot answer

Defenders frequently expect full packet captures (`PCAP`) after every breach, yet storing raw payloads across gigabit links fills terabytes daily and typically rolls over within hours. **NetFlow / IPFIX (RFC 7011)** retains lightweight conversation metadata for months, revealing **who talked to whom, on which port, when, and how many bytes moved** without exposing sensitive payloads. Pair NetFlow with proxy/DNS logs and EDR process records to reconstruct exfiltration paths accurately long after short-term PCAP buffers have expired.

## Avoiding common evidence-handling failures during investigations

Even skilled analysts accidentally weaken otherwise airtight investigations through avoidable shortcuts:

- **Relying on volatile live commands without preservation**: running ad-hoc scripts directly on a compromised disk alters access times, overwrites unallocated clusters, and risks triggering anti-forensic traps. Capture memory images first, then mount disk images read-only behind verified write blockers.
- **Forgetting ephemeral IP leases (DHCP and NAT)**: an internal firewall log showing `10.4.2.17` means nothing two days later once DHCP reassigns that address to another employee's laptop. Export matching DHCP lease tables and NAT translation logs spanning the exact incident window immediately.
- **Over-collecting unrelated personal data**: pulling an entire employee's private messages or unrelated medical files violates privacy minimization principles. Work strictly within Legal/DPO-approved scope criteria (specific user accounts, date ranges, and keywords).
- **Skipping clear chain-of-custody seals**: store physical evidence drives inside tamper-evident bags logged in a locked safe, and record digital exports with SHA-256 digests, collector names, UTC timestamps, and storage access logs at every transfer.

## Reporting facts objectively to diverse stakeholders

Tailor final deliverables to each audience without distorting underlying facts. **Legal** requires exact artifact hashes, custody chains, and neutral factual phrasing separating confirmed logs from hypotheses. **Executive leadership** needs business scope, data sensitivity impact, containment status, and remediation priorities. **IT operations** receives concrete IOCs, patch tickets, and detection tuning recommendations closing the root cause permanently. Recording exact collection commands, tool versions, and verification hashes inside an appendix lets outside counsel or independent investigators reproduce every analytical step months later without re-touching live corporate infrastructure.

When cases involve **cloud environments**, also preserve ephemeral IAM role policies, API Gateway access logs, and storage bucket snapshot metadata immediately before automated lifecycle rules rotate them away. Cloud control-plane logs often capture the decisive privilege change or bulk object read long after short-lived containers or serverless runtimes terminate automatically.

```oca-lab
{
  "id": "sp8-4-8-forensics-term",
  "type": "terminal",
  "title": "Read-only evidence hashing and log correlation drill",
  "prompt": "Record the SHA-256 digest of the simulated proxy export and correlate its upload event with a DHCP lease.",
  "trademark": "Simulated forensic evidence correlation output for OpenCert Academy Security+ (SY0-801) practice. CompTIA Security+ is a trademark of CompTIA, Inc. OpenCert Academy is not affiliated with CompTIA.",
  "cwd": "/cases/inc-512",
  "files": {
    "/cases/inc-512/proxy.log": "2026-11-18T19:47:02Z POST https://filedrop.example/upload src=10.4.2.17 bytes=2148320\n2026-11-18T19:48:15Z GET https://intranet.example/home src=10.4.2.19 bytes=41200\n",
    "/cases/inc-512/dhcp.log": "2026-11-18T18:00:00Z LEASE 10.4.2.17 -> PC-ENG-114 (user=jdoe)\n2026-11-18T18:05:00Z LEASE 10.4.2.19 -> PC-FIN-022 (user=msmith)\n"
  },
  "tasks": [
    {
      "id": "t1",
      "prompt": "Compute the SHA-256 hash of proxy.log to record in the chain-of-custody log.",
      "hint": "Run sha256sum proxy.log or sha256sum /cases/inc-512/proxy.log",
      "accept": [
        "^sha256sum\\s+(/cases/inc-512/)?proxy\\.log$"
      ],
      "output": "a27b7b1fd44cf43d1be7fa5ceaa9ece420faed247d75d646722e1dd0d4020818  proxy.log"
    },
    {
      "id": "t2",
      "prompt": "Search proxy.log for the upload to filedrop.example.",
      "hint": "Run grep filedrop proxy.log",
      "accept": [
        "^grep\\s+['\"]?filedrop(\\.example)?['\"]?\\s+(/cases/inc-512/)?proxy\\.log$"
      ],
      "output": "2026-11-18T19:47:02Z POST https://filedrop.example/upload src=10.4.2.17 bytes=2148320"
    },
    {
      "id": "t3",
      "prompt": "Check dhcp.log to resolve which workstation held 10.4.2.17.",
      "hint": "Run grep 10.4.2.17 dhcp.log",
      "accept": [
        "^grep\\s+['\"]?10\\.4\\.2\\.17['\"]?\\s+(/cases/inc-512/)?dhcp\\.log$"
      ],
      "output": "2026-11-18T18:00:00Z LEASE 10.4.2.17 -> PC-ENG-114 (user=jdoe)"
    }
  ],
  "commands": {
    "sha256sum proxy.log": "a27b7b1fd44cf43d1be7fa5ceaa9ece420faed247d75d646722e1dd0d4020818  proxy.log",
    "sha256sum /cases/inc-512/proxy.log": "a27b7b1fd44cf43d1be7fa5ceaa9ece420faed247d75d646722e1dd0d4020818  /cases/inc-512/proxy.log"
  },
  "welcome": "Case INC-512 evidence replay. Examine the synthetic working copies in /cases/inc-512.",
  "hostTitle": "soc@evidence-workstation:~",
  "promptText": "[soc@evidence-workstation ~]$"
}
```

## Corroborating the timeline without jumping to conclusions

```text
19:30 UTC  Badge system  : jdoe entered main office lobby.
19:42 UTC  File server   : salaries_2026.xlsx read by jdoe on PC-ENG-114 (Event 4663).
19:47 UTC  EDR           : browser process on PC-ENG-114 uploaded 2.1 MB.
19:47 UTC  Proxy & DHCP  : 10.4.2.17 (PC-ENG-114) POST -> filedrop.example/upload.
19:47 UTC  NetFlow       : 2.2 MB outbound TLS session to 198.51.100.23:443.
```

Six independent records align cleanly on account `jdoe` and workstation `PC-ENG-114`. Even then, the analyst reports **facts about an account and device**, never stating conclusively that the named human acted personally until Legal and HR complete their review (an account could have been left unattended or compromised).

:::predict You hash a forensic disk image after copying it through a write blocker, then copy that image to an analyst workstation. Why hash it a second time?
Compare the working copy with the recorded acquisition digest. A match supports byte integrity during transfer. The chain-of-custody record separately documents who handled the evidence, when they handled it, and why.
:::

:::warning Never search employee data without proper authorization
Always obtain written approval from **Legal, HR, and Privacy/DPO** (and notify employee representatives where required) before inspecting personal mailboxes or private folders. Improper collection can render valid evidence legally unusable.
:::

:::exam-lens What SY0-801 tests on sp8-4.8
Map forensic questions to **firewall, application, endpoint, OS, IDS/IPS, proxy, DNS, DHCP, NetFlow/IPFIX, PCAP, and metadata** sources. Recall **SHA-256 hashing**, **write blockers**, **bit-for-bit images**, **UTC normalization**, and **stakeholder roles** (Legal, HR, DPO, management).
:::
