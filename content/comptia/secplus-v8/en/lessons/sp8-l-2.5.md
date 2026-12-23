---
id: sp8-l-2.5
exam: secplus-v8
exam_version: "V8, launched 2026-11-17, retirement estimated 3 years after launch"
objective_ids: [sp8-2.5]
lang: en
title: "Indicators of malicious activity: malware, physical attacks and indicators of compromise"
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
  - url: https://man7.org/linux/man-pages/man1/sha256sum.1.html
    title: "GNU Coreutils SHA-2 checksums"
    checked: 2026-12-23
    expect: ["sha256sum"]
  - url: https://man7.org/linux/man-pages/man8/ss.8.html
    title: "iproute2 ss command reference"
    checked: 2026-12-23
    expect: ["Show process"]
  - url: https://www.freedesktop.org/software/systemd/man/latest/journalctl.html
    title: "systemd journalctl command reference"
    checked: 2026-12-23
    expect: ["--unit"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Four help desk alerts at 07:40 on Monday morning
Within ten minutes of opening on Monday, a law firm's service desk logs four unusual tickets. A managing partner reports that files on the shared drive now carry a `.lkd` extension and cannot be opened. A paralegal's account is locked out even though she has not touched a keyboard since Friday afternoon. The finance manager's laptop fan has run loudly all weekend. Finally, the SIEM flags a six-hour gap in the file server's security event log overnight Sunday. The SOC analyst must determine whether these are unrelated glitches or connected indicators of one active compromise.
:::

## Recognizing malware families from observable behavior

Attackers rarely leave neat labels behind; defenders infer what happened from system artifacts, process behavior, and **indicators of compromise (IOCs)** such as suspicious hashes, unauthorized services, and unexpected outbound connections.

| Malware family | How it spreads | Signature behavior or indicator | Immediate priority |
|---|---|---|---|
| Ransomware | Initial access + lateral movement | Mass file renames, new extension, ransom notes, deleted backups | Isolate hosts; verify offline backups |
| Worm | Self-propagates across network | Sudden traffic spike between internal hosts on one port | Segment network, block port, patch |
| Trojan | Disguised as legitimate installer | Unexpected child process or outbound beacon after download | Isolate, remove, hunt persistence |
| Virus | Attaches to host files/executables | Infected binaries modified when executed by users | Quarantine, clean or reimage |
| Spyware / keylogger | Bundled dropper or physical tap | Captured keystrokes, screenshots, credential exfiltration | Remove, rotate all typed credentials |
| Logic bomb | Planted inside code or task scheduler | Destructive trigger on specific date or HR termination event | Audit scripts, cron/scheduled tasks |
| Rootkit | Kernel-level or privileged foothold | OS tools disagree on running processes, ports, or files | Rebuild from known-good media |
| Bloatware | Preinstalled software bundles | Unwanted background services expanding attack surface | Uninstall per hardened baseline |

**CISA's StopRansomware** guidance emphasizes that modern ransomware operators pair encryption with data theft (**double extortion**) and routinely delete shadow copies or online backup catalogs before launching encryption.

## Physical attacks and behavioral IOCs

Not every indicator originates in malicious software. Physical threats include **brute force** attacks against locks and doors, **RFID cloning** (duplicating an employee's proximity badge with a concealed reader), and **environmental attacks** targeting HVAC cooling, UPS power, or fire suppression systems to force downtime.

Across identity, endpoint, and SIEM telemetry, analysts watch for nine high-value indicators:

- **Account lockout**: repeated failed authentication attempts locking a user out, especially outside working hours.
- **Concurrent session usage**: the same credential actively authenticated from two unrelated endpoints simultaneously.
- **Blocked content**: bursts of proxy, DNS, or EDR blocks from one host attempting to contact malware staging sites.
- **Impossible travel**: successful sign-ins from geographically distant cities within a timeframe physically impossible to travel.
- **Resource consumption**: sustained unexplained CPU, GPU, memory, or disk I/O spikes caused by cryptomining or mass encryption.
- **Resource inaccessibility**: files, shares, or management consoles suddenly refusing connections.
- **Out-of-cycle logging**: administrative commands, exports, or account creations occurring during quiet weekend or overnight hours.
- **Published or documented exposure**: stolen records spotted on extortion leak sites or reported by external researchers.
- **Missing logs**: abrupt gaps in security or audit event streams indicating deliberate log clearing to conceal activity.

**Privilege escalation** (MITRE ATT&CK tactic **TA0004**) frequently appears alongside these signs: newly created local administrator accounts, unexpected group memberships, or suspicious background services installed with privileged rights.

## Distinguishing false alarms from active compromise

SOC analysts avoid panic by checking context around every isolated symptom before declaring a full incident:

- **High CPU or memory**: could indicate a runaway backup compression job, a pending OS update, or browser tab exhaustion rather than cryptomining. Check the owning binary path, digital signature, parent process, and active outbound network connections.
- **Account lockouts**: frequently stem from an employee changing their password on a laptop while their phone mail client keeps retrying the old password in the background. Verify source IP and device identity; lockouts originating from an unrelated workstation or external IP warrant immediate triage.
- **Impossible travel**: corporate VPN gateways, cloud proxy egress nodes, or mobile carrier IP pools can bounce a user's apparent geolocation across regions within minutes. Inspect user-agent strings, device compliance IDs, and MFA challenge status to tell legitimate VPN hops apart from stolen session cookies.
- **Missing log gaps**: maintenance reboots or agent upgrades leave predictable, ticketed pauses lasting seconds or minutes. An unexplained six-hour blackout on a critical file server overnight, especially paired with explicit log-clear events (such as Windows Event ID 1102 or truncated Linux audit files), represents a high-confidence indicator of deliberate tampering.

When multiple weaker indicators converge on the **same host, account, and time window**, confidence jumps sharply. A single help desk ticket about slow files is routine; slow files combined with a locked account, a brand-new `uid=0` systemd service, an outbound port 443 socket to an unknown external IP, and a cleared audit log confirms active malicious intrusion requiring immediate containment.

## Operational guidance for physical attack indicators

Physical tampering leaves subtle clues alongside digital IOCs. Door-forced-open alarms, propped fire exits, missing asset tags, or unexpected inline USB hardware adapters plugged between a keyboard and workstation desktop warrant prompt inspection. **RFID cloning** often appears in physical access logs as a badge swiping successfully at two buildings minutes apart, mirroring the digital impossible-travel indicator. Environmental attacks targeting CRAC cooling units, power distribution panels, or fire suppression loops show up first in BMS/facility telemetry spikes before servers overheat and shut down automatically.

```oca-lab
{
  "id": "sp8-2-5-ioc-triage-term",
  "type": "terminal",
  "title": "Read-only Linux IOC triage on a suspected host",
  "prompt": "Use read-only commands (ss, journalctl, sha256sum, cat) on simulated host fileserv-02 to spot persistence, outbound C2 connections, and suspicious log gaps before isolating the host.",
  "trademark": "Simulated read-only Linux triage output for OpenCert Academy Security+ (SY0-801) practice. CompTIA Security+ is a trademark of CompTIA, Inc. OpenCert Academy is not affiliated with CompTIA.",
  "cwd": "/var/log",
  "files": {
    "/var/log/auth-summary.log": "2026-11-22T21:10:02Z sshd: Failed password for paralegal from 10.20.4.17\n2026-11-22T21:42:18Z pam_faillock: Account paralegal locked\n2026-11-22T22:05:11Z systemd: Started winupd-helper.service (uid=0)\n2026-11-22T22:30:00Z rsyslogd: [LOG GAP 22:30Z - 04:30Z]\n2026-11-23T01:02:14Z crypt-worker: bulk write /srv/shares/*.lkd\n",
    "/tmp/dropper.bin": "OpenCert Academy training file. This fixture contains text only.\n"
  },
  "tasks": [
    {
      "id": "t1",
      "prompt": "Inspect active TCP listening sockets and established connections with numeric addresses.",
      "hint": "Run ss -tanp",
      "accept": [
        "^ss\\s+-tanp$"
      ],
      "output": "State  Recv-Q Send-Q Local Address:Port   Peer Address:Port Process\nLISTEN 0      128    0.0.0.0:22           0.0.0.0:*         users:((\"sshd\",pid=1842,fd=3))\nESTAB  0      0      10.20.4.25:49122     198.51.100.88:443  users:((\"winupd-helper\",pid=4812,fd=7))",
      "diagnostics": [
        {
          "match": "^netstat",
          "why": "Use the modern ss utility in this lab (for example: ss -tuna)."
        }
      ]
    },
    {
      "id": "t2",
      "prompt": "Read the condensed authentication summary log to identify the source IP and log gap.",
      "hint": "Run cat /var/log/auth-summary.log",
      "accept": [
        "^cat\\s+/var/log/auth-summary\\.log$",
        "^cat\\s+auth-summary\\.log$"
      ],
      "output": "2026-11-22T21:10:02Z sshd: Failed password for paralegal from 10.20.4.17\n2026-11-22T21:42:18Z pam_faillock: Account paralegal locked\n2026-11-22T22:05:11Z systemd: Started winupd-helper.service (uid=0)\n2026-11-22T22:30:00Z rsyslogd: [LOG GAP 22:30Z - 04:30Z]\n2026-11-23T01:02:14Z crypt-worker: bulk write /srv/shares/*.lkd"
    },
    {
      "id": "t3",
      "prompt": "Inspect recent systemd journal entries for the suspicious service.",
      "hint": "Run journalctl -u winupd-helper.service",
      "accept": [
        "^journalctl\\s+-u\\s+winupd-helper(\\.service)?"
      ],
      "output": "Nov 22 22:05:11 fileserv-02 systemd[1]: Started winupd-helper.service.\nNov 22 22:05:12 fileserv-02 winupd-helper[4812]: beacon established -> 198.51.100.88:443\nNov 22 22:29:58 fileserv-02 winupd-helper[4812]: audit log truncated",
      "diagnostics": [
        {
          "match": "^journalctl$",
          "why": "Filter to the suspicious unit using journalctl -u winupd-helper.service."
        }
      ]
    },
    {
      "id": "t4",
      "prompt": "Record the digest of the inert sample file so another analyst can compare the same artifact.",
      "hint": "Run sha256sum /tmp/dropper.bin",
      "accept": [
        "^sha256sum\\s+/tmp/dropper\\.bin$"
      ],
      "output": "dd4f45a3e40fe791867825012411919d4a438e369ab80f950b8d7455c269211b  /tmp/dropper.bin",
      "diagnostics": [
        {
          "match": "^md5sum",
          "why": "MD5 is vulnerable to collisions. Use sha256sum for reliable IOC hashing."
        }
      ]
    }
  ],
  "welcome": "SOC incident replay on fileserv-02. Inspect sockets and the recorded systemd journal before containment.",
  "hostTitle": "soc@fileserv-02:~",
  "promptText": "[soc@fileserv-02 ~]$"
}
```

## Correlating the law firm's timeline

Putting all four help desk tickets onto one clock proves they belong to a single ransomware intrusion:

```text
Sun 21:10  Paralegal account: 312 failed logons from 10.20.4.17 (finance laptop)
Sun 21:42  Paralegal account locks out automatically
Sun 22:05  Finance laptop: new privileged service WinUpdSvc created
Sun 22:30  File server: Security event log cleared (gap until 04:30)
Mon 01:00  File server: 41,000 documents encrypted to *.lkd
Mon 07:40  Partner calls service desk reporting inaccessible files
```

The responder executes containment in strict sequence: isolate both the finance laptop and file server via EDR, disable compromised credentials and reset local admin passwords, preserve volatile memory and log exports, confirm offline backups remain untouched, and escalate to incident management and legal counsel.

:::predict A user's account locks out repeatedly on Sunday evening, and the help desk simply clears the lockout and closes the ticket. What critical clue did they miss?
They missed the **source host** driving the failed logons (`10.20.4.17`, the finance laptop). Clearing the lockout without checking source IPs and correlating surrounding SIEM events allows an attacker's password guessing or lateral movement script to continue unchecked.
:::

:::warning Contain before you clean up
Do not delete suspicious binaries or reboot compromised machines while they remain connected to the production network. Isolation stops ongoing encryption and lateral movement while preserving volatile memory and disk evidence needed to determine scope and data theft.
:::

:::exam-lens What SY0-801 tests on sp8-2.5
Differentiate **ransomware**, **worm** (self-propagating), **virus** (needs host file), **trojan** (disguised installer), **rootkit** (kernel stealth), **keylogger**, and **logic bomb**. Treat **missing log gaps**, **impossible travel**, **concurrent sessions**, and **out-of-cycle activity** as high-priority IOCs requiring correlation and immediate containment.
:::
