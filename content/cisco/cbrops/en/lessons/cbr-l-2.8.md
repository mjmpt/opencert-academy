---
id: cbr-l-2.8
exam: cbrops
exam_version: "v1.2 (200-201 CCNACBR)"
objective_ids: [cbr-2.8]
lang: en
title: "Endpoint attacks: buffer overflows, command and control, malware and ransomware"
summary: "How buffer overflows let attackers run code, how command and control (C2) channels work and are detected, the main malware types, and how ransomware attacks unfold, with endpoint and network signs for each."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/glossary/term/buffer_overflow
    title: "Buffer overflow (NIST CSRC glossary)"
    checked: 2026-11-25
    expect: ["buffer overflow"]
  - url: https://attack.mitre.org/tactics/TA0011/
    title: "Command and Control, tactic TA0011 (MITRE ATT&CK)"
    checked: 2026-11-25
    expect: ["command and control"]
  - url: https://www.cisa.gov/stopransomware
    title: "StopRansomware (CISA)"
    checked: 2026-11-25
    expect: ["ransomware"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
At 06:10 on a Monday, staff at a dental clinic group find that patient scheduling software will not open and every shared folder contains files ending in `.lckd` and a text file named `RESTORE_FILES.txt`. The IT provider calls the SOC. Early triage shows that two weeks earlier, a receptionist's PC began contacting an unknown server every few minutes, and that a file server had an unpatched remote service. The SOC lead must explain to the clinic owner how the attack likely unfolded, from the first foothold to the encryption, and what each stage looked like on the endpoints.
:::

## What you need to know

### Buffer overflows

A **buffer overflow** happens when a program writes more data into a memory buffer than it can hold, overwriting adjacent memory. In languages without automatic bounds checking (such as C and C++), this can corrupt data, crash the program, or, if the attacker controls what is written, overwrite a return address or function pointer so the program runs the attacker's code.

- **Stack-based overflow**: overwrites data on the call stack, such as the saved return address.
- **Heap-based overflow**: corrupts dynamically allocated memory structures.

Signs: crashes of a service with access violations, unexpected child processes from a server process, IDS signatures for known exploits. Defenses: patching, safe coding and bounds checking, compiler and OS protections such as data execution prevention (DEP), address space layout randomization (ASLR) and stack canaries, and least privilege for services.

### Command and control (C2)

**Command and control** is how attackers communicate with systems they have compromised, to send commands and receive data. MITRE ATT&CK treats it as a tactic. Common techniques:

- Using normal web protocols (HTTPS) to blend in.
- **Beaconing**: the implant checks in at regular intervals, often with random jitter.
- DNS-based C2, where commands and data hide in DNS queries and answers.
- Using cloud services or legitimate sites as relays.
- Encrypted channels and proxies to hide the real server.

Detection: regular connection intervals to a new or rare destination, newly registered domains, unusual user agents, long-lived connections, DNS query anomalies, and the process making the connection (for example, a document reader connecting to the internet).

### Malware types

| Type | Behavior |
|---|---|
| Virus | Attaches to files and spreads when they run |
| Worm | Spreads by itself across networks, often via exploits |
| Trojan | Looks legitimate but hides malicious functions |
| Remote access trojan (RAT) | Gives the attacker remote control |
| Rootkit | Hides itself and other malware deep in the system |
| Spyware / keylogger | Captures user activity and credentials |
| Botnet agent | Joins a network of infected hosts controlled by C2 |
| Loader / dropper | Downloads or installs further malware |
| Fileless malware | Runs in memory or via built-in tools (PowerShell, WMI) with little on disk |

### Ransomware

**Ransomware** encrypts data and demands payment for the key. Many groups also steal data first and threaten to leak it (**double extortion**). CISA's StopRansomware guidance describes common entry points: phishing, exploitation of internet-facing vulnerabilities, and compromised remote access credentials. A typical attack unfolds over days or weeks:

1. **Initial access**: phishing email, exploited VPN or server, stolen RDP credentials.
2. **C2 and tooling**: a loader installs a remote access tool; beaconing begins.
3. **Discovery and credential theft**: map the network, dump credentials.
4. **Lateral movement**: reach servers and domain controllers.
5. **Exfiltration**: copy sensitive data out.
6. **Impact**: delete backups and shadow copies, then encrypt files across many hosts at once.

Defenses: patching exposed services, MFA on remote access, EDR, offline or immutable backups that are tested, network segmentation, and detection of the early stages before encryption.

### Fileless and living-off-the-land attacks

Modern intrusions often avoid writing malware to disk. They use built-in tools such as PowerShell, WMI and scheduled tasks, and load code directly into memory, so file-based antivirus has nothing to scan. Endpoint telemetry on process trees and command lines is the main way to see them.

## How it works in practice

The SOC reconstructs the clinic's timeline from EDR, firewall and server logs.

```text
Ransomware timeline: clinic group (INC-6011)

Day -14 09:22  Receptionist PC REC-04: email attachment "appointment_change.doc" opened
Day -14 09:23  WINWORD.EXE starts powershell.exe with encoded command (fileless loader)
Day -14 09:24  REC-04 -> 203.0.113.200:443 every 300 s +/- 30 s (C2 beaconing)
Day -10        REC-04 runs network discovery (net view, port scan of 10.1.0.0/16)
Day -9  02:14  REC-04 -> FILESRV01 port 445: exploit traffic; FILESRV01 service crash, then
               new process cmd.exe spawned by the service (buffer overflow in unpatched service)
Day -8         Credential dumping tool on FILESRV01; domain admin hash obtained
Day -3         FILESRV01 -> cloud storage 7.2 GB upload at night (exfiltration)
Day 0  04:30   Scheduled task on 23 hosts: vssadmin delete shadows /all /quiet
Day 0  04:32   Encryption begins; files renamed .lckd; RESTORE_FILES.txt dropped
```

### Reading the stages

The beaconing every five minutes, with small jitter, from a PC to a new external address, was the C2 channel. It ran for two weeks unnoticed. The service crash followed by cmd.exe running under the service account is a classic sign of a successful buffer overflow exploit. The large night-time upload was double extortion. Deleting shadow copies just before encryption is a strong ransomware precursor that EDR rules can alert on.

### What would have stopped it earlier

An alert on Office spawning PowerShell, a C2 beaconing detection, patching the file server service, or blocking the shadow copy deletion would each have broken the chain. The clinic restores from offline backups taken nine days earlier and treats the stolen data as a breach of patient information.

```oca-lab
{
  "id": "cbrops-2-8-proxy-attribution",
  "type": "branch",
  "title": "Resolve the proxy attribution",
  "prompt": "The backend sees only a proxy address. A trusted proxy record maps the request to a workstation, but the client address header is accepted only from known proxy networks.",
  "start": "trust",
  "nodes": {
    "trust": {
      "prompt": "Which evidence should support client attribution?",
      "choices": [
        {
          "label": "Trust any client address header present in the backend request.",
          "verdict": "avoid",
          "outcome": "The report may attribute a request to an unverified header value.",
          "explain": "A client can supply an untrusted header unless the backend restricts accepted values to the authorized proxy path."
        },
        {
          "label": "Use the trusted proxy record and confirm the backend accepted it from the authorized proxy path at the aligned time.",
          "verdict": "best",
          "outcome": "The address is checked against the trusted proxy path.",
          "explain": "The trusted insertion point and matching timestamp support the mapped workstation attribution.",
          "next": "scope"
        }
      ]
    },
    "scope": {
      "prompt": "The request returned success, but the logs contain no export size or audit detail. What is the defensible report?",
      "choices": [
        {
          "label": "Report confirmed data theft because the request used an export path.",
          "verdict": "avoid",
          "outcome": "The report claims a loss without evidence of transferred data.",
          "explain": "A path and success status do not prove which data was returned or whether the requester obtained it."
        },
        {
          "label": "Record the mapped workstation request and successful response, then seek application audit data before claiming records were retrieved.",
          "verdict": "best",
          "outcome": "The incident record distinguishes a successful request from its contents.",
          "explain": "The logs establish a request and response status, not the content or quantity returned."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Treating ransomware as a single event.** Encryption is the last step of a long intrusion.
- **Ignoring regular low-volume connections.** Beaconing is small but persistent.
- **Restoring without removing access.** Attackers with stolen credentials can return; reset accounts and close the entry point.
- **Backups on the same network.** Ransomware deletes or encrypts reachable backups.
- **Forgetting data theft.** Double extortion means a breach even after a clean restore.
:::

:::predict WEB-207 backend logs show only the proxy IP, while the trusted proxy record maps the same request to workstation 10.7.4.18 and the application records a successful export response. What can be attributed, and what still needs confirmation?
Attribute the request to the mapped workstation based on the trusted proxy record and aligned time. A successful response supports that the endpoint returned a response, but does not establish its contents or the human operator. Check application export audit details and identity records before claiming specific data was retrieved.
:::

:::exam-lens Exam focus
- Explain buffer overflows and the protections against them.
- Describe C2 channels, beaconing and how they are detected.
- Identify malware types from their behavior.
- Describe the stages of a ransomware attack and the signs at each stage.
:::

### Evidence review and competing explanations

During review of incident WEB-207, the web team says the application server logged only the reverse proxy address, while the proxy dashboard shows a request from a staff workstation. A load balancer can change what the backend sees, so those addresses are not necessarily contradictory. The analyst verifies that the trusted proxy inserted the client address field and that the backend accepts it only from the proxy network. If arbitrary clients can supply that field, it cannot reliably identify the source. The request time also differs because one system logs UTC and the other local time. After normalizing timestamps, the records align on a request to an administrative export path. A deployment ticket explains that the endpoint was added for a migration, but its access list should have been restricted to the service account. The benign migration explanation accounts for the path and timing, not for the workstation identity or access method. The team checks authentication and authorization records before deciding whether data was returned. If only a status code is available, the record should say the request occurred, not that records were downloaded. Preserve proxy, application, and identity logs together because each answers a different part of the event. Correct the trust configuration and logging policy through change control so future investigations do not depend on an ambiguous client header.

## Summary

- Buffer overflows overwrite memory and can let attackers run code; patch and use memory protections.
- C2 lets attackers control compromised hosts, often via HTTPS or DNS beaconing.
- Malware types range from viruses and worms to RATs, rootkits and fileless malware.
- Ransomware encrypts data, often after data theft; it ends a multi-stage intrusion.
- Detecting early stages and keeping offline backups limit the damage.
