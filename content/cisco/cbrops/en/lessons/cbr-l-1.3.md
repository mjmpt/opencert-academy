---
id: cbr-l-1.3
exam: cbrops
exam_version: "v1.2 (200-201 CCNACBR)"
objective_ids: [cbr-1.3]
lang: en
title: "Security terms: threat intelligence, threat hunting, malware analysis and more"
summary: "The security terms the exam lists (threat intelligence and TIPs, threat hunting, malware analysis, threat actor, run book automation, reverse engineering, sliding window anomaly detection, least privilege, zero trust) and how they appear in daily SOC work."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/glossary/term/threat_intelligence
    title: "Threat intelligence (NIST CSRC glossary)"
    checked: 2026-11-25
    expect: ["threat intelligence"]
  - url: https://csrc.nist.gov/glossary/term/threat_actor
    title: "Threat actor (NIST CSRC glossary)"
    checked: 2026-11-25
    expect: ["threat actor"]
  - url: https://csrc.nist.gov/glossary/term/tactics_techniques_and_procedures
    title: "Tactics, techniques and procedures (NIST CSRC glossary)"
    checked: 2026-11-25
    expect: ["tactics"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A logistics company has just hired three new SOC analysts. On their first day, the SOC manager hands them the weekly report. It says: "The TIP ingested a new feed on a ransomware threat actor; the hunt team ran a hypothesis-driven hunt for its TTPs; malware analysis of a sample from the mailroom found a packed loader that needed reverse engineering; the RBA playbook for phishing closed 140 tickets; the sliding window detector flagged a spike in VPN logons; and the zero trust project removed standing admin rights in line with least privilege." Half the words are new to them. This lesson explains each term and where it shows up in real work.
:::

## What you need to know

### Threat intelligence and threat intelligence platforms

**Threat intelligence (TI)** is information about threats that has been collected, analyzed and put in context so that it can support decisions. Raw data, such as a list of IP addresses, becomes intelligence when someone adds context: who uses these addresses, against which sectors, how confident we are, and what to do about it. TI comes in levels:

- **Strategic**: trends and risks for leadership (which groups target logistics, why).
- **Operational**: details of specific campaigns and how they run.
- **Tactical**: tactics, techniques and procedures (TTPs) used by adversaries.
- **Technical**: indicators such as hashes, IP addresses, domains and URLs.

A **threat intelligence platform (TIP)** collects intelligence from many feeds and reports, removes duplicates, scores and enriches indicators, and shares them with tools such as the SIEM, firewall and EDR.

### Threat actor and TTPs

A **threat actor** is a person or group that carries out or intends harmful activity: cybercriminal gangs, nation-state groups, hacktivists, insiders, or opportunistic attackers. **Tactics, techniques and procedures (TTPs)** describe how an actor behaves: the tactic is the goal (for example, persistence), the technique is how it is achieved (a scheduled task), and the procedure is the specific way that actor does it.

### Threat hunting

**Threat hunting** is the proactive search for threats that have evaded existing detections. Hunters start from a hypothesis, often based on TI ("this actor uses scheduled tasks named like updaters for persistence; are there any in our fleet?"), search the data, and either find an intrusion or confirm absence and turn the search into a new detection. Hunting differs from alert triage: triage reacts to alerts, hunting looks where no alert fired.

### Malware analysis and reverse engineering

**Malware analysis** studies a suspicious file to learn what it does, how it persists, how it communicates and how to detect it.

- **Static analysis** examines the file without running it: hashes, strings, file headers, imported functions.
- **Dynamic analysis** runs the file in a controlled sandbox and watches its behavior: processes, files, registry and network activity.

**Reverse engineering** goes deeper: analysts disassemble or decompile the code to understand its logic, often needed for packed or obfuscated samples, or to extract configuration such as C2 addresses.

### Run book automation (RBA)

A **run book** is a documented, step-by-step procedure for a recurring task, such as triaging a phishing report. **Run book automation** executes those steps automatically, usually in a SOAR platform: extract URLs from the email, check them against TI, search for other recipients, delete the message from mailboxes, close the ticket if benign. It gives speed and consistency on high-volume work.

### Sliding window anomaly detection

**Sliding window anomaly detection** compares current activity with a baseline calculated over a moving time window, for example the last 30 days or the same hour over the last four weeks. As time moves, the window slides, so the baseline adapts to normal change. An alert fires when activity departs from the baseline by more than a threshold.

### Principle of least privilege

The **principle of least privilege** gives each user, process or system only the access it needs to do its job, and no more, for only as long as needed. It limits the damage a compromised account or program can do.

### Zero trust

**Zero trust** is a security model that removes implicit trust based on network location. Every access request is authenticated, authorized and continuously evaluated using identity, device health and context, whether it comes from inside or outside the network. Least privilege and micro-segmentation are core parts of zero trust.

## How it works in practice

The SOC manager walks the new analysts through one week of activity, term by term.

```text
Week 47 activity log (logistics SOC)

TIP        New feed: ransomware actor "GRAVEL" targets freight firms
           Indicators: 14 domains, 22 IPs, 6 file hashes -> pushed to firewall and EDR block lists
           TTPs: scheduled task "UpdaterSvc", RDP from VPN, data staged in C:\PerfLogs
Hunt H-31  Hypothesis: GRAVEL persistence via scheduled tasks named like updaters
           Query: all scheduled tasks created in 30 days with names containing "update"
           Result: 2 hits, both legitimate vendor tasks -> new SIEM rule created
Malware    Sample from mailroom phishing: invoice.js
           Static: obfuscated JavaScript, SHA-256 recorded
           Dynamic (sandbox): drops packed DLL, contacts 2 domains
           Reverse engineering of DLL: config extracted, C2 list -> added to TIP
RBA        Phishing playbook: 140 reports processed, 131 closed benign, 9 escalated
Anomaly    Sliding window (same hour, last 4 weeks): VPN logons at 02:00 = 4.3x baseline
           Triage: payroll contractor batch logons, confirmed with HR -> benign
Zero trust Removed standing domain admin rights from 11 accounts; just-in-time elevation
```

### How the terms connect

Intelligence about an actor's TTPs gave the hunters a hypothesis. Malware analysis of a local sample produced new indicators that went back into the TIP. Run book automation freed analyst time to do the hunt. The anomaly detector caught something no fixed rule covered. And least privilege, applied through the zero trust project, means that if an attacker steals one of those 11 accounts, it no longer has domain admin rights all day.

### Worked review: distinguish a feed hit from corroborated intelligence

A 90-day-old feed entry is a lead, not a current verdict. Record the feed publisher, publication and last-updated times, confidence, and the exact indicator type. Then compare the workstation's single contact with DNS resolution, proxy history, endpoint process events, and the organization's own baseline. Shared hosting means the same IP can serve unrelated customers; a match at that address alone does not identify malicious content or establish that the workstation was compromised. The analyst should not block an entire shared service solely because an old list contains its address.

A block becomes more supportable when several independent observations align: the destination resolves to a domain named in a current report, the endpoint process is unexpected, the contact follows a suspicious execution event, or the same indicator is present in related host evidence. Record which observations are direct and which are enrichment. If the workstation made only one contact and the process is a known updater, ask the application owner to confirm the expected destination and update schedule before deciding. If evidence remains uncertain, monitor or use a narrow control with an owner and review date instead of describing the host as compromised.

Threat hunting begins with a testable hypothesis and a defined search window. If the feed describes scheduled tasks, query task creation records for the stated period and compare names and owners with approved software. A legitimate task hit should be documented so it does not become an unexplained alert later. If a repeatable pattern is confirmed, the detection team can assess a SIEM rule; a single inconclusive search should not automatically become a broad block.

:::warning Common pitfalls
- **Calling a raw indicator list "intelligence".** Without context and analysis, it is data.
- **Confusing threat hunting with alert triage.** Hunting is proactive and starts from a hypothesis.
- **Treating reverse engineering as the same as sandboxing.** Sandboxing observes behavior; reverse engineering studies the code itself.
- **Using a fixed baseline forever.** A sliding window adapts as normal activity changes.
- **Thinking zero trust is a product.** It is a model applied through identity, device checks, segmentation and least privilege.
:::

:::exam-lens Exam focus
- Define threat intelligence, TIP, threat hunting, malware analysis, threat actor, run book automation and reverse engineering.
- Describe sliding window anomaly detection.
- Explain the principle of least privilege and the zero trust model.
- Recognize how these terms appear together in SOC workflows.
:::

:::predict A 90-day-old feed flags an IP contacted once by a workstation; DNS identifies shared hosting. What supports a block or compromise conclusion?
Validate indicator age, confidence, current ownership, and corroborating endpoint or flow evidence first. One contact to shared hosting is a lead, not proof; a broad block could affect unrelated tenants.
:::

## Summary

- Threat intelligence is analyzed, contextual information about threats; a TIP collects and distributes it.
- Threat hunting proactively searches for threats that evaded detection, starting from a hypothesis.
- Malware analysis is static or dynamic; reverse engineering studies the code in depth.
- Run book automation executes documented procedures automatically.
- Least privilege limits access to what is needed; zero trust removes implicit trust based on location.
