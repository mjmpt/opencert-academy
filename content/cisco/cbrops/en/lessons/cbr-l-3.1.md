---
id: cbr-l-3.1
exam: cbrops
exam_version: "v1.2 (200-201 CCNACBR)"
objective_ids: [cbr-3.1]
lang: en
title: "Endpoint technologies: HIDS, antimalware, host firewall, allow lists and sandboxing"
summary: "How host-based intrusion detection, antimalware and antivirus, host-based firewalls, application allow and block listing, and system-based sandboxing work on the endpoint, how they use rules, signatures and predictive AI, and what each contributes to security monitoring."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/pubs/sp/800/83/r1/final
    title: "NIST SP 800-83 Rev. 1, Guide to Malware Incident Prevention and Handling for Desktops and Laptops"
    checked: 2026-11-25
    expect: ["malware"]
  - url: https://csrc.nist.gov/pubs/sp/800/167/final
    title: "NIST SP 800-167, Guide to Application Whitelisting"
    checked: 2026-11-25
    expect: ["application whitelisting"]
  - url: https://csrc.nist.gov/glossary/term/sandbox
    title: "Sandbox (NIST CSRC glossary)"
    checked: 2026-11-25
    expect: ["sandbox"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A law firm's endpoint team is replacing an old antivirus product. The vendor pitch for the new suite lists "HIDS, next-gen antimalware with predictive AI, host firewall, application control and sandboxing". The CIO asks the SOC lead, who will consume the alerts, to explain in plain words what each piece does, what it would add to monitoring, and where it might cause problems for the lawyers' daily work. Last month, a paralegal ran a macro-enabled document that the old antivirus did not detect, so the question is urgent.
:::

## What you need to know

### Host-based intrusion detection (HIDS)

A **HIDS** monitors activity on a single host: system and application logs, file integrity, registry changes, process activity and local network connections. It compares activity against rules and, in some products, against a baseline of normal behavior. Examples of alerts: a system binary was modified, a new service was installed, many failed logons occurred, a user was added to the administrators group. A **host-based IPS** can also block the activity. HIDS sees inside the host, including activity hidden by encryption on the network.

### Antimalware and antivirus

**Antivirus** traditionally scans files against **signatures** of known malware. **Antimalware** extends this:

- **Signatures** for known samples and families.
- **Heuristics** that look for suspicious structure or code patterns.
- **Behavior monitoring** that watches what a program does (encrypting many files, injecting into other processes).
- **Predictive AI / machine learning models** that score a file or behavior as likely malicious based on features learned from millions of samples, so new, never-seen variants can be blocked before execution.
- **Cloud lookups** for file reputation.

NIST SP 800-83 describes antimalware as a core control, along with other layers, because no single detection method catches everything.

### Host-based firewall

A **host-based firewall** filters traffic to and from one endpoint by application, port, address and network profile. It limits lateral movement (for example, blocking inbound SMB and RDP between workstations) and its logs show blocked connections, which can reveal scanning from a compromised neighbor.

### Application allow listing and block listing

- **Allow listing** (whitelisting, NIST SP 800-167) permits only approved applications to run, identified by publisher signature, file hash or path. Everything else is blocked by default. It is very effective against unknown malware but needs careful management of approved software and updates.
- **Block listing** (blacklisting) prevents specific known-bad applications from running and allows everything else. It is easier to run but misses anything not on the list.

### System-based sandboxing

**Sandboxing** runs code in an isolated environment with restricted access to the rest of the system, so that a compromise of the sandboxed process cannot easily reach the operating system or other data. Examples the exam names: browsers such as Chrome run web content in sandboxed processes; PDF readers such as Adobe Reader use a protected mode sandbox; Java has historically used a sandbox for untrusted code. Separately, **detonation sandboxes** run suspicious files in a virtual machine to observe behavior (covered in the malware analysis lesson).

### Rules, signatures and predictive AI

| Method | How it decides | Strength | Weakness |
|---|---|---|---|
| Signatures | Match known patterns or hashes | Precise, few false positives | Misses new variants |
| Rules | Admin-defined conditions (block macros from internet files) | Predictable, enforce policy | Must be maintained |
| Predictive AI / ML | Model scores features learned from large data sets | Catches new variants | Some false positives, less explainable |
| Behavior | Watches actions at runtime | Catches fileless and new attacks | Acts after code starts |

### What each adds to monitoring

| Technology | Typical events sent to the SIEM |
|---|---|
| HIDS | File integrity changes, new services, privilege changes, log-based alerts |
| Antimalware | Detections with file hash, path, verdict, action taken |
| Host firewall | Blocked and allowed connections per application |
| Allow listing | Blocked execution attempts with file hash and publisher |
| Sandboxing | Sandbox escape attempts, blocked actions by sandboxed apps |

### Endpoint telemetry and EDR

Many of these functions now ship in one **endpoint detection and response (EDR)** agent. Beyond blocking, EDR records process starts, command lines, network connections, file and registry changes, and keeps this telemetry centrally for weeks. That record lets an analyst answer questions after the fact, such as "which other hosts ran this file?" or "what did this process do in the ten minutes before the alert?". When you evaluate an endpoint product, ask how long telemetry is kept, which events are recorded, and whether response actions such as host isolation can be triggered from the SOC.

### Tuning to avoid alert fatigue

Endpoint tools generate many events. Send detections and high-value events (new services, allow list blocks, HIDS integrity alerts) to the SIEM, and keep the full telemetry in the EDR console for investigation.

## How it works in practice

The SOC lead replays last month's macro incident against the new suite in a test lab.

```text
Lab replay: macro-enabled document (INC-7023 rerun)

Step                                   Old AV        New suite component        Result
Open contract_review.docm (internet)   No detection  Rule: block macros from     BLOCKED (if policy on)
                                                     internet-origin files
Macro allowed (policy off for test)
WINWORD.EXE -> powershell.exe -enc     No detection  Behavior + predictive AI    BLOCKED, score 0.97 malicious
Dropped file C:\Users\pl\AppData\     No detection  Predictive AI file model    QUARANTINED (unknown hash)
  Local\Temp\upd.exe
upd.exe execution (if allowed)         n/a           Allow listing (unsigned,    BLOCKED
                                                     not approved)
Outbound to 203.0.113.50:443           n/a           Host firewall: allowed      Logged (web allowed)
Registry Run key added                 n/a           HIDS                        ALERT

SIEM receives: macro block event, behavior detection, quarantine, allow list block, HIDS alert
```

### Rolling it out without stopping the lawyers

The SOC lead proposes allow listing first in audit mode for a month, to collect the list of legitimate applications (document management, dictation software, court e-filing tools), then enforce it. Macro blocking applies only to files from the internet, so internal templates still work. Predictive AI detections go to a quarantine that the SOC reviews, with a fast release process for false positives.

```oca-lab
{
  "id": "cbrops-3-1-endpoint-controls",
  "type": "branch",
  "title": "Choose endpoint evidence and response",
  "prompt": "A workstation viewer is signed but differs from the approved publisher record. It spawned a helper process, created a startup entry, and its outbound attempt was blocked.",
  "start": "correlate",
  "nodes": {
    "correlate": {
      "prompt": "What is the best next evidence check?",
      "choices": [
        {
          "label": "Allow the viewer because any signed installer is trusted.",
          "verdict": "avoid",
          "outcome": "An unrelated signed binary could receive approval.",
          "explain": "A valid signature does not establish organizational approval or explain the observed behavior."
        },
        {
          "label": "Compare the package hash and signer with the managed repository, then inspect the helper process and startup entry timeline.",
          "verdict": "best",
          "outcome": "The package is compared with the organization’s approved release.",
          "explain": "Repository comparison validates approval while process and persistence telemetry clarify behavior.",
          "next": "contain"
        }
      ]
    },
    "contain": {
      "prompt": "The hash is absent from the repository and the application owner cannot confirm the source. What action fits?",
      "choices": [
        {
          "label": "Delete all endpoint records and permanently allow the publisher to avoid disrupting users.",
          "verdict": "avoid",
          "outcome": "The response destroys the records needed to assess the installer.",
          "explain": "Deleting evidence obstructs review, and a publisher-wide exception is broader than the unverified package."
        },
        {
          "label": "Keep execution contained under the response procedure, preserve relevant metadata, and escalate the unapproved package for review.",
          "verdict": "best",
          "outcome": "The team retains the installer evidence while containing execution.",
          "explain": "This limits further activity while retaining evidence and uses the established owner and incident workflow."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Assuming antivirus equals antimalware.** Signatures alone missed the macro attack.
- **Enforcing allow listing without an audit phase.** It will block legitimate tools and frustrate users.
- **Ignoring host firewall logs.** Blocked inbound connections can reveal a compromised neighbor scanning.
- **Treating predictive AI verdicts as infallible.** Review false positives and keep explainable evidence.
- **Confusing application sandboxing with detonation sandboxes.** One contains running apps; the other analyzes suspicious files.
:::

:::predict LAW-22 ran a newly received viewer, spawned a helper process, attempted a denied connection, and created a startup entry. The package signature differs from the approved publisher record. Is the signed installer sufficient reason to allow it?
No. A signature identifies a signer but does not establish that the package is approved or that its behavior is expected. Keep execution controlled, compare the hash and publisher with the managed repository, verify the business ticket, and investigate the child process and startup entry before disposition.
:::

:::exam-lens Exam focus
- Describe HIDS, antimalware and antivirus, host firewalls, allow and block listing, and system-based sandboxing.
- Compare signature, rule, behavior and predictive AI detection on the endpoint.
- Identify what each technology contributes to security monitoring.
:::

### Evidence review and competing explanations

On workstation LAW-22, a new document viewer triggers an endpoint alert after creating a child process and attempting an outbound connection. The help desk says the viewer was installed for a court filing deadline, which is a plausible business explanation. The software inventory confirms a signed package, but its publisher differs from the approved vendor record. The process tree shows that the child process appeared only after opening a document received by email. Host firewall records show the connection was denied, and HIDS reports a new startup entry. Those independent controls provide stronger evidence than the installer name alone. They still do not prove that the document was malicious: a legitimate viewer may use a helper process or update component. The SOC compares the file hash and signer with the managed software repository, checks the change ticket, and asks the application owner to confirm the package source. Until resolved, the response can block execution through policy and preserve the file metadata without deleting the only evidence. Allow listing should be piloted in audit mode because a broad immediate policy may disrupt court workflows. A block list has lower operational friction but would not stop a previously unseen program. Endpoint controls are complementary: firewall records describe network decisions, HIDS describes host changes, and antimalware describes file or behavior verdicts. The analyst must retain each control's evidence and uncertainty.

## Summary

- HIDS watches host logs, files and settings for suspicious changes.
- Antimalware combines signatures, heuristics, behavior and predictive AI.
- Host firewalls limit and log connections per endpoint.
- Allow listing permits only approved software; block listing stops known-bad software.
- Sandboxing contains applications such as browsers and PDF readers so a compromise stays isolated.
