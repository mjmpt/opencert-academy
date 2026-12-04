---
id: sp8-l-2.5
exam: secplus-v8
exam_version: "V8, launched 2026-11-17, retirement estimated 3 years after launch"
objective_ids: [sp8-2.5]
lang: en
title: "\"Indicators of malicious activity: malware, physical attacks and indicators of compromise\""
summary: "How malware families and physical attacks show up on systems, and the account, resource and logging indicators that point to compromise."
origin: ai-draft
sources:
  - url: https://attack.mitre.org/tactics/TA0004/
    title: "Privilege Escalation, Tactic TA0004 (MITRE ATT&CK)"
    checked: 2026-11-24
    expect: ["Privilege Escalation"]
  - url: https://www.cisa.gov/stopransomware
    title: "StopRansomware (CISA)"
    checked: 2026-11-24
    expect: ["ransomware"]
  - url: https://cheatsheetseries.owasp.org/cheatsheets/Input_Validation_Cheat_Sheet.html
    title: "Input Validation Cheat Sheet (OWASP)"
    checked: 2026-11-24
    expect: ["input validation"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

At 07:40 on a Monday, the service desk of a law firm gets four calls in ten minutes. One partner cannot open any file on the shared drive; every file now ends in `.lkd`. A paralegal's account is locked out, although she has not tried to log in since Friday. The finance manager's laptop fan has run at full speed all weekend. And the SIEM shows that the file server's security log has a six-hour gap on Sunday night. The SOC analyst on shift must decide which of these are signs of one attack, what kind of malware is involved, and what to look at first.

## What you need to know

### Why indicators matter

Attackers rarely announce themselves. You see effects: odd files, failed logins, slow machines, missing logs. An **indicator of compromise (IOC)** is evidence that a system may have been breached, such as a known malicious file hash, an unusual login or a connection to a known bad domain. Learning which symptom points to which attack lets you respond to the right problem quickly.

### Malware families

- **Ransomware** encrypts files or systems and demands payment. Modern groups also steal data first and threaten to publish it. Signs: mass file renames, new extensions, ransom notes, deleted shadow copies. CISA's StopRansomware guidance stresses offline backups and fast isolation.
- **Trojan**: malware disguised as legitimate software. The user installs it willingly.
- **Worm**: spreads by itself across the network, exploiting a flaw, without user action. Signs: sudden traffic between many hosts on one port.
- **Virus**: attaches to files or programs and spreads when they run. Needs a host and usually a user action.
- **Spyware**: watches the user and sends data out: browsing, screenshots, credentials.
- **Keylogger**: records keystrokes to capture passwords and messages. A type of spyware.
- **Bloatware**: unwanted software preinstalled on a device. Not always malicious, but it adds attack surface and slows systems.
- **Logic bomb**: code that waits for a condition, such as a date or an account being deleted, then runs a harmful action. Often planted by insiders.
- **Rootkit**: hides itself and other malware deep in the operating system, often with kernel-level access, so normal tools cannot see it.

| Malware | Spreads by | Key sign | First response |
|---|---|---|---|
| Ransomware | Attacker action after access | Mass renames, ransom note | Isolate hosts, protect backups |
| Worm | Itself, over the network | Traffic spike between hosts | Segment, block the port, patch |
| Trojan | User installs it | Unknown process after a download | Remove, check persistence |
| Rootkit | Attacker with high privilege | Tools disagree on what runs | Reimage from known good media |
| Keylogger | Trojan or physical device | Unknown driver, USB device | Remove, reset all typed credentials |
| Logic bomb | Insider placement | Action on a date or event | Review code and scheduled tasks |

### Physical attacks

- **Brute force** on physical security: forcing doors, locks or cabinets.
- **RFID cloning**: copying an access badge with a reader, then using the copy.
- **Environmental attacks**: targeting power, cooling or fire systems to cause outages.

### Indicators to know

- **Account lockout**: many failed logins locked the account. If the user did not try, someone else did.
- **Concurrent session usage**: the same account active in two places at once.
- **Blocked content**: security tools report many blocked downloads or sites from one host.
- **Impossible travel**: logins from two places too far apart for the time between them.
- **Resource consumption**: unexplained high CPU, memory, disk or network use. Crypto mining or encryption in progress can cause it.
- **Resource inaccessibility**: files or services suddenly unavailable.
- **Out-of-cycle logging**: log entries at times when nothing should happen, such as admin activity at 03:00.
- **Published or documented**: the attack is already reported, for example your data appears on a leak site or a researcher contacts you.
- **Missing logs**: gaps in logs often mean an attacker cleared them to hide activity.

### Privilege escalation

Most serious malware needs high privileges. MITRE ATT&CK lists privilege escalation (TA0004) as the tactic of gaining higher permissions, for example by abusing a vulnerable service or stolen admin credentials. Signs include new admin accounts, users added to privileged groups and services installed by unexpected accounts.

## How it works in practice

The analyst lines up the four calls against a timeline.

```text
Sun 21:10  paralegal account: 312 failed logons from 10.20.4.17 (finance laptop)
Sun 21:42  paralegal account locked out
Sun 22:05  finance laptop: new service "WinUpdSvc" created by local admin
Sun 22:30  file server: Security log cleared (event 1102), gap until 04:30
Mon 01:00  file server: 41,000 files renamed to *.lkd
Mon 07:40  partner reports files cannot be opened
```

### Reading the evidence

The failed logons came from the finance laptop, not from the paralegal. The laptop's high CPU over the weekend fits password guessing and later encryption. A new service created by a local admin is a persistence and privilege escalation sign. The cleared security log matches the six-hour gap. The renamed files and ransom note confirm ransomware. These are four symptoms of one attack.

### First actions

```text
1. Isolate finance laptop and file server from the network (EDR isolation).
2. Disable accounts used in the attack; reset local admin passwords.
3. Confirm backups are offline and untouched before any restore.
4. Preserve evidence: memory image of the laptop, copies of logs.
5. Open an incident; notify management and legal per the IR plan.
```

### Why order matters

Isolation comes before cleanup. If the team starts deleting files on a live network, the malware may keep spreading and evidence is lost.

## Common pitfalls

- **Treating each call as a separate ticket.** Correlate symptoms by time and host. One attack often produces many signs.
- **Resetting the locked account and moving on.** Ask where the failed logins came from.
- **Ignoring missing logs.** A gap is often the strongest sign of tampering.
- **Restoring before checking backups.** Ransomware groups target backups first.
- **Confusing a worm with a virus.** A worm spreads by itself. A virus needs a host file and usually a user action.

## Exam focus

- Identify a malware type from its behavior: ransomware, worm, trojan, rootkit, keylogger, logic bomb, spyware.
- Recognize physical attacks such as RFID cloning and environmental attacks.
- Interpret indicators: lockouts, impossible travel, concurrent sessions, resource use, missing or out-of-cycle logs.
- Decide the first response to a malware indicator, starting with containment.

## Summary

- IOCs are evidence of compromise, from file hashes to unusual logins.
- Each malware family has typical signs and a typical first response.
- Physical attacks include forcing entry, cloning badges and attacking the environment.
- Lockouts, impossible travel and missing logs are strong indicators.
- Correlate symptoms on a timeline, then contain before you clean up.
