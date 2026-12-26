---
id: cysa-l-1.2
exam: cysa
exam_version: "V4 (CS0-004), launched 2026-06-23"
objective_ids: [cysa-1.2]
lang: en
title: "Analyzing indicators of potential malicious activity"
summary: "Network, host, application and human indicators, and how to tell a real lead from normal noise."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/glossary/term/indicator_of_compromise
    title: "Indicator of compromise (NIST CSRC glossary)"
    checked: 2026-11-23
    expect: ["indicator"]
  - url: https://attack.mitre.org/tactics/TA0011/
    title: "Command and Control, tactic TA0011 (MITRE ATT&CK)"
    checked: 2026-11-23
    expect: ["command and control"]
  - url: https://attack.mitre.org/techniques/T1071/004/
    title: "Application Layer Protocol: DNS, technique T1071.004 (MITRE ATT&CK)"
    checked: 2026-11-23
    expect: ["dns"]
  - url: https://attack.mitre.org/techniques/T1566/
    title: "Phishing, technique T1566 (MITRE ATT&CK)"
    checked: 2026-11-23
    expect: ["phishing"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
On Monday morning the network team opens a ticket: outbound traffic from one finance laptop is small but steady, a few hundred bytes every 60 seconds to the same IP address, all weekend, while the laptop was supposedly asleep. The help desk sees nothing wrong on the screen. Your job is to decide whether this is malware, what else to look at, and what evidence would let you say so with confidence. An indicator is a clue, not a verdict. This lesson covers the network and host clues, and how to turn them into a finding.
:::

## What you need to know

### What an indicator is

NIST's glossary describes an indicator of compromise as an artifact observed on a network or in an operating system that, with high confidence, indicates a computer intrusion. In practice analysts also use weaker signals, often called indicators of attack or simply anomalies. The difference is confidence. A known-bad file hash is strong. A CPU spike is weak. You build confidence by combining indicators from different sources.

Two habits keep you honest:

- **Baseline first.** What is normal for this host, this user, this hour and this peer group? An accountant uploading 2 GB to cloud storage at 03:00 is odd. A backup server doing the same is not.
- **Correlate across sources.** A beacon in firewall logs, the process that opened the socket on the endpoint and the reputation of the destination together make a case. One of them alone does not.

### Network indicators

- **Beaconing.** Malware contacts its command and control (C2) server on a timer. MITRE ATT&CK describes the Command and Control tactic (TA0011) as the techniques adversaries use to communicate with systems under their control. Real beacons add jitter, so look for near-regular intervals, similar byte counts and a long-lived pattern, not exact clockwork.
- **Bandwidth anomalies.** A sudden outbound spike at night suggests exfiltration. A sudden drop can mean a service died or traffic is being redirected.
- **Unusual peer-to-peer traffic.** Workstations rarely connect directly to each other over SMB (445), RDP (3389) or WinRM (5985, 5986). Lateral movement does.
- **Rogue devices.** An unknown MAC address on a switch port, a new Wi-Fi access point, or a DHCP server that is not yours.
- **Scans and sweeps.** One host touching many ports on one target (port scan) or one port on many targets (host sweep) within a short time.
- **Unexpected ports and protocols.** SSH from a printer, SMB across the internet, TLS to a non-standard port, or DNS that does not go through your resolvers.
- **DNS abuse.** Very long, random-looking subdomains, high volumes of TXT queries and many queries to newly registered domains suggest DNS tunneling or domain generation algorithms. ATT&CK catalogs DNS as a C2 channel (T1071.004).
- **Protocol misuse.** HTTP requests with odd User-Agent strings, POST requests to bare IP addresses, or an ICMP flow carrying payloads far larger than a ping.

### Host indicators

- **Processor and memory spikes** with no business reason, as with cryptominers or ransomware encrypting files.
- **Drive capacity changes.** A disk filling quickly can mean staging before exfiltration or ransomware writing encrypted copies.
- **Unauthorized software, services and scheduled tasks**, especially in user-writable folders such as `%APPDATA%`, `%TEMP%` and `/tmp`.
- **Persistence artifacts.** New run keys, services, cron entries or SSH keys.
- **Privilege changes.** A normal user added to the local Administrators group, or a service account suddenly logging on interactively.
- **Malicious processes.** Odd parent-child chains, unsigned binaries, names that imitate system files with a typo (`scvhost.exe`, `svch0st.exe`).
- **Evidence of exfiltration staging.** Archives (`.7z`, `.rar`, `.zip`) created in temp or public folders, often password protected.
- **Defense evasion.** Security tools stopped, event logs cleared (Windows event 1102), or time stomping of file timestamps.

## How it works in practice

You take the laptop one layer at a time.

**1. Prove the pattern at the network layer.** Pull the firewall or NetFlow records for the laptop's IP, 10.20.14.37, across the weekend and measure the interval between connections.

```text
index=fw src_ip=10.20.14.37 dest_ip=203.0.113.50 earliest=-3d
| sort 0 _time
| streamstats current=f last(_time) as prev
| eval delta=_time-prev
| stats count avg(delta) as avg_s stdev(delta) as sd_s avg(bytes_out) as avg_out by dest_ip, dest_port
```

Output:

```text
dest_ip       dest_port  count  avg_s  sd_s  avg_out
203.0.113.50  443        4312   60.2   3.8   412
```

4,312 connections about 60 seconds apart with a standard deviation of under 4 seconds and nearly identical byte counts is a beacon with a small jitter. The port is 443, which a firewall allows, but the destination is a bare IP with no hostname.

**2. Identify the process.** Ask the EDR which process owns those sockets. Suppose the answer is `OneDriveUpdater.exe` in `C:\Users\Public\`. Real OneDrive lives under `%LOCALAPPDATA%\Microsoft\OneDrive` and is signed by Microsoft. A signature check, hash lookup and path comparison make the case.

**3. Check reputation and age.** Look up 203.0.113.50 and any hostname that resolved to it in your threat intelligence platform. Check when it first appeared in your own logs. A destination seen nowhere else in the company before Friday is a strong clue.

**4. Look for neighbors.** Search all hosts for the same destination, the same process path and the same hash.

```text
index=fw dest_ip=203.0.113.50 earliest=-30d | stats dc(src_ip) as hosts values(src_ip) as sources
```

If three hosts show up, you now have an incident, not an alert.

**5. Decide and document.** Write down the evidence chain: network pattern, process, path, signature, reputation, spread. Record what is still unknown, such as what data left. Escalate under your incident response plan.

### Distinguishing noise from signal

| Observation | Benign explanation | What would make it malicious |
| --- | --- | --- |
| Regular outbound connections | Update checks, monitoring agent | Unknown process, bare IP, odd path |
| High CPU | Antivirus scan, compile job | Unsigned binary, miner pool connection |
| New admin user | Planned onboarding | No change ticket, created at night |
| Large upload | Backup, video export | Unusual destination, archive staged first |
| Many failed logons | User forgot password | Many accounts, one source, then a success |
| DNS to many new domains | CDN, ad tech | High entropy names, TXT answers, one process |

:::predict Evidence: one laptop made 4,312 HTTPS connections to a bare IP at roughly 60-second intervals with similar byte counts, and EDR attributes the sockets to an updater-like name in a public user directory. Which evidence should decide whether this is benign?
Verify the executable's signature, hash, path, owner, and normal deployment, then compare the destination and process across the fleet. Regular timing alone is not a verdict. Preserve the network pattern and record what the host evidence confirms or leaves unknown.
:::
```oca-lab
{
  "id": "cysa-12-indicator-triage",
  "type": "branch",
  "title": "Assess a regular connection pattern",
  "start": "pattern",
  "nodes": {
    "pattern": {
      "prompt": "A laptop connects to one unfamiliar address every minute with similar byte counts. What is the best next step?",
      "choices": [
        {
          "label": "Declare compromise from the timing pattern alone.",
          "verdict": "avoid",
          "outcome": "A benign updater or monitoring service may be misclassified.",
          "explain": "A single network feature does not establish malicious activity."
        },
        {
          "label": "Use EDR to identify the process and preserve its path, signature, and hash.",
          "verdict": "best",
          "outcome": "The analyst can compare the behavior with a known application and continue to fleet scoping.",
          "explain": "Regular timing is an indicator, but process identity and context help determine its meaning.",
          "next": "compare"
        }
      ]
    },
    "compare": {
      "prompt": "The process has an unusual path and an unfamiliar hash. How should the analyst test scope?",
      "choices": [
        {
          "label": "Search only the current laptop and treat no second alert as proof of isolation.",
          "verdict": "avoid",
          "outcome": "Potentially related hosts remain unchecked.",
          "explain": "A local result cannot establish fleet-wide scope."
        },
        {
          "label": "Search fleet telemetry for the hash, path, and destination, noting the time range and sensor coverage.",
          "verdict": "best",
          "outcome": "The team can identify related hosts and state where visibility is incomplete.",
          "explain": "Consistent indicators and an explicit coverage window make the scope result reviewable."
        }
      ]
    }
  }
}
```

### Worked example: separating an indicator from a verdict

Suppose the connection pattern appears on one laptop late on Saturday. Start by confirming that the firewall records use the expected time zone and that the interval calculation uses ordered events from that host. A missing record can make an interval look longer than it was, so note whether collection was continuous. Next, ask EDR for the owning process and compare its full path with the approved software inventory. Check the signature status and hash against the version deployed by IT. A familiar product name in an unfamiliar directory is not enough to clear it. If the file is unsigned or the hash is absent from the approved deployment, keep the indicator open and search other endpoints for the same hash and destination. Record the query window, sources, and result count. If the endpoint sensor was offline, label the scope as unknown instead of reporting that no other hosts were affected. This sequence gives the incident lead evidence for a decision without treating a pattern as proof.

:::warning Common pitfalls
- **Treating regular traffic as automatically malicious.** Software updates and monitoring agents beacon too. Find the process before you decide.
- **Calling high CPU a finding.** It is a lead. Pair it with a process name, a hash and a network connection.
- **Stopping at the first host.** If one laptop beacons, search for the same destination everywhere, including hosts that are off now.
- **Ignoring encrypted traffic.** You cannot read it, but you can still measure timing, volume, destination and certificate details.
- **Relying on a single feed.** An IP that no reputation service flags is not clean. Attackers rent fresh infrastructure for every campaign.
- **Skipping the baseline.** Without knowing normal, every anomaly is a guess.
:::

:::exam-lens Exam focus
- Recognize an indicator from a log, packet or process description and name its category: beaconing, scan, exfiltration, persistence, privilege escalation, evasion.
- Decide which additional data source confirms or refutes an indicator.
- Separate likely benign explanations from likely malicious ones using baselines.
- Know common abused ports and protocols (445, 3389, 5985, 53, 443) and what unusual use looks like.
- Pick the next investigative step rather than jumping to containment on weak evidence.
:::

## Summary

- Indicators differ in confidence. Combine network, host and threat intelligence evidence.
- Beaconing shows as regular intervals, steady sizes and one destination, usually with some jitter.
- Host clues include odd processes and paths, new persistence, new privileges and staging archives.
- Always compare with a baseline and with the same indicator across the fleet.
- Record what is known, what is not, and the next data source to check.
