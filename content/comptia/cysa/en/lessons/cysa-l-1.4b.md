---
id: cysa-l-1.4b
exam: cysa
exam_version: "V4 (CS0-004), launched 2026-06-23"
objective_ids: [cysa-1.4]
lang: en
title: "Threat hunting: hypotheses, data and techniques"
summary: "How to run a hunt from a hypothesis, which data and methods to use, and how to turn findings into permanent detections."
origin: ai-draft
sources:
  - url: https://attack.mitre.org/
    title: "MITRE ATT&CK"
    checked: 2026-11-23
    expect: ["tactics"]
  - url: https://csrc.nist.gov/pubs/sp/800/150/final
    title: "SP 800-150, Guide to Cyber Threat Information Sharing (NIST)"
    checked: 2026-11-23
    expect: ["cyber threat information sharing"]
  - url: https://csrc.nist.gov/glossary/term/indicator_of_compromise
    title: "Indicator of compromise (NIST CSRC glossary)"
    checked: 2026-11-23
    expect: ["indicator"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
Your SOC has had no confirmed incident for three months, and the dashboard is green. The CISO asks whether that means you are safe or blind. Alerts only fire for what rules know about. Threat hunting is the practice of looking for adversary activity that the existing detections missed. This week's hunt starts from a report that attackers abuse scheduled tasks for persistence on servers. You will test whether any of your servers show that behavior.
:::

## What you need to know

### What hunting is, and is not

Threat hunting is a proactive, analyst-driven search through data for signs of compromise that automated tools did not flag. It assumes a breach may already exist (assume breach) and asks where it would hide. It is not the same as triage, which reacts to an alert, nor as a vulnerability scan, which looks for weaknesses.

A hunt has a start (a question) and an end (an answer, a new detection, a gap noted, or an incident). A hunt that finds nothing is still useful if it records which data was checked and which gaps exist.

### Hunt triggers

- **Intelligence-driven.** A new campaign or technique in a report. Start from indicators or TTPs.
- **Hypothesis-driven.** "If an attacker has stolen a domain admin credential, we would see logons for that account outside business hours from unusual hosts."
- **Anomaly-driven.** Baselines and statistics point to outliers, such as a server with an unusually rare process.
- **Crown-jewel-driven.** Start from what matters most (payment systems, source code) and ask who could reach it and how.
- **Post-incident.** After an incident, hunt for the same technique elsewhere.

### The hunt loop

1. **Hypothesis.** One testable sentence tied to a technique and to data you have.
2. **Data.** Identify the logs required. If they do not exist, that is a finding.
3. **Investigate.** Query, filter, pivot. Use baselines to remove normal activity.
4. **Resolve.** Benign, suspicious (escalate), or malicious (incident).
5. **Operationalize.** Convert useful queries into scheduled detections, close visibility gaps and document the hunt.

### Techniques

- **Stacking (frequency analysis).** Count something across the fleet and look at the rare tail. A process name seen on 1 of 900 servers is more interesting than one seen on 899.
- **Grouping and clustering.** Bucket by user, host, parent process or destination.
- **Timeline and sequence analysis.** What happened before and after a suspicious event?
- **Baselining and deviation.** Compare against historical behavior for the same entity.
- **Indicator sweeps.** Search retrospectively for hashes, domains and IPs.
- **Long-tail and string analysis.** Look at the least common user agents, command lines and scheduled task names.

### Common hunt targets

- Living off the land: legitimate tools (PowerShell, WMI, `certutil`, `bitsadmin`, `mshta`) used for malicious aims.
- Persistence: scheduled tasks, services, run keys, new SSH keys.
- Credential access: access to LSASS memory, Kerberoasting (many service ticket requests), DCSync.
- Lateral movement: remote service creation, SMB admin shares, RDP between workstations.
- Command and control: beaconing, rare TLS certificates, DNS anomalies.
- Data staging and exfiltration: archives followed by large uploads.

### Hunt data and tooling

SIEM, EDR query consoles, Zeek logs, DNS logs, authentication logs and cloud audit trails are the main stores. Notebooks (Jupyter) help with statistics and visualization. Document every hunt in a case file or a hunt library with hypothesis, ATT&CK technique, data sources, queries, result, and follow-up.

## How it works in practice

Hypothesis: "An attacker with administrative access to a server created a scheduled task that runs a script from a user-writable folder." ATT&CK technique: Scheduled Task/Job (T1053). Data: Windows Security events 4698 (task created) and Sysmon process creation.

**1. Query for task creation.**

```text
index=wineventlog EventCode=4698 earliest=-30d
| rex field=TaskContent "<Command>(?<cmd>[^<]+)</Command>"
| rex field=TaskContent "<Arguments>(?<args>[^<]*)</Arguments>"
| stats count dc(host) as hosts values(user) as creators by cmd
| sort count
```

**2. Stack and read the tail.** The common tasks, such as the backup agent, appear on hundreds of servers. The tail shows:

```text
cmd                                   count hosts creators
C:\Windows\System32\cleanmgr.exe        312   312  SYSTEM
C:\Program Files\Veeam\...\agent.exe    241   241  SYSTEM
C:\ProgramData\upd\svcupd.bat             1     1  svc-deploy
C:\Windows\System32\cmd.exe               2     2  jlima
```

`svcupd.bat` in `ProgramData` was created on one server by `svc-deploy`, a service account that should never create tasks. Two `cmd.exe` tasks created by a named user are also odd.

**3. Pivot.** For the batch file host, find what the task runs, who logged on as `svc-deploy` before it, and where that logon came from.

```text
index=wineventlog host=SRV-FIN-07 EventCode=4624 user=svc-deploy earliest=-30d
| table _time LogonType IpAddress WorkstationName
```

The logon came via RDP (type 10) from a workstation, WS-0231, at 02:11. A service account should not log on interactively. The file content (read from disk) downloads a script from an external IP.

**4. Resolve.** This is a true positive. Open an incident, contain SRV-FIN-07 and WS-0231, reset the service account, search other servers for the file hash and for `svc-deploy` logons from workstations.

**5. Operationalize.** Create two detections: task creation by an account that is not on an allow list, and any service account logon type 10. Add Sysmon coverage to the servers that lacked it. Record the hunt: date, hypothesis, data, outcome, new rules.

### Hunting versus related activities

| Activity | Trigger | Output |
| --- | --- | --- |
| Alert triage | Detection fires | Close or escalate alert |
| Threat hunting | Hypothesis | Finding, new detection or gap |
| Vulnerability scanning | Schedule | List of weaknesses |
| Penetration test | Engagement | Proof of exploitable paths |
| Incident response | Confirmed incident | Containment and recovery |

:::predict A scheduled task event names a service account, but the server has no process creation records for that hour. Is the task benign, and what is the next useful step?
The missing process record does not make the task benign. It limits what the hunt can establish. Preserve the task creation event and inspect its creator, task definition, host role, and approved change records. Check whether process logging was enabled and healthy on that server at the time. Then compare the task name and configuration with the organization's known baseline and query other sources, such as endpoint inventory or centralized task configuration records. Escalate if the creator or action is unauthorized, while stating which execution details remain unknown. Record the telemetry gap as a hunt result and restore the missing coverage before claiming the search was complete.
:::

```oca-lab
{
  "id": "cysa-hunt-branch-01",
  "type": "branch",
  "title": "Triage an unusual scheduled task",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "A task was created by a service account outside its normal deployment window. Process logs are incomplete. What is the safest next action?",
      "choices": [
        {
          "label": "Preserve the task event, review its definition and change record, and document the logging gap.",
          "verdict": "best",
          "outcome": "The hunt gathers context without overstating what the logs prove.",
          "explain": "The task event is a lead. Missing process telemetry needs to be recorded and checked.",
          "next": "second"
        },
        {
          "label": "Close the case because there is no process event.",
          "verdict": "avoid",
          "outcome": "Potentially relevant evidence is dismissed despite incomplete visibility.",
          "explain": "Absence of a record is not proof of benign activity when collection is incomplete."
        }
      ]
    },
    "second": {
      "prompt": "The task action is not in the approved baseline and no change ticket exists. What should the analyst do?",
      "choices": [
        {
          "label": "Delete the task immediately and report the host as clean.",
          "verdict": "avoid",
          "outcome": "Evidence may be lost and the cause remains unexamined.",
          "explain": "Removal without an approved response step can erase useful context and does not establish scope."
        },
        {
          "label": "Escalate through incident handling, preserve evidence, and search for related activity using available sources.",
          "verdict": "best",
          "outcome": "The finding receives investigation while evidence and uncertainty stay clear.",
          "explain": "An unapproved task warrants escalation, and the missing process data remains a limitation."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Hunting without a hypothesis.** "Look around for bad stuff" has no stopping rule. Write the question first.
- **Hunting with missing data.** If the logs do not exist, say so, and add the source rather than hunt blind.
- **Not keeping the queries.** A hunt that cannot be repeated is a lost asset. Save, tag and review it.
- **Treating rare as malicious.** Rare means worth a look. Confirm with context before declaring an incident.
- **Skipping the feedback.** Every successful hunt should become a detection, and every failed one should record its gaps.
- **Hunting only with indicators.** Behavior and technique hunts find new variants where indicator sweeps cannot.
:::

:::exam-lens Exam focus
- Explain the purpose of hunting and the assume-breach mindset.
- Build a hypothesis from a threat report or an ATT&CK technique and identify the data needed.
- Recognize hunting techniques such as stacking, baselining and pivoting.
- Describe how findings turn into detections, tickets or incidents.
- Compare hunting with triage, scanning and testing.
:::

## Summary

- Hunting searches for what detections missed, starting from a hypothesis and available data.
- Stacking and baselining expose rare behavior in large datasets.
- Each hunt ends in an incident, a new detection, a visibility fix or a recorded negative result.
- ATT&CK technique IDs make hunts comparable and traceable to coverage.
- Document the hypothesis, queries and outcome so the work compounds.
