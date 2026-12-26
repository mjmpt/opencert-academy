---
id: sscp-l-7.1
exam: isc2-sscp
exam_version: "exam outline effective October 1, 2025 (English PDF labeled MAR-EXAMS-SSCP-Exam_Outline-English---10012025---FINAL)"
objective_ids: [sscp-7.1]
lang: en
title: "Malicious code and malicious activity analysis"
summary: "Malware families differ by propagation and payload, from viruses and worms to ransomware and rootkits. Identification combines signatures, behaviour, reputation and context from endpoint telemetry. Analysis in isolation reveals capabilities without risking production systems. Indicators must be handled carefully because they age, collide and need corroboration. Response removes persistence and entry paths, then hunts for related activity estate wide."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/pubs/sp/800/83/r1/final
    title: "NIST SP 800-83 Rev. 1, Guide to Malware Incident Prevention and Handling (NIST)"
    checked: 2026-12-10
    expect: ["Guide to Malware Incident Prevention and Handling for Desktops and Laptops"]
  - url: https://csrc.nist.gov/pubs/sp/800/61/r2/final
    title: "NIST SP 800-61 Rev. 2, Computer Security Incident Handling Guide (NIST)"
    checked: 2026-12-10
    expect: ["Computer Security Incident Handling Guide"]
  - url: https://owasp.org/www-project-top-ten/
    title: "OWASP Top 10 (OWASP)"
    checked: 2026-12-10
    expect: ["OWASP Top 10"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
A workstation starts encrypting documents while a second office reports the same popup after opening invoice attachments. Antivirus flags one machine, misses another, and the help desk wants to delete files and move on. The incident lead instead isolates both hosts, preserves samples through approved channels, and asks what each program does, how it arrived, and where else its footprint appears. This lesson covers malware identification and analysis discipline that turns cleanup into eradication.
:::

## What you need to know

### Malware families by behaviour

Classification by behaviour guides response better than filename folklore. Viruses attach to host files and spread when those files run. Worms self propagate across networks without user action, exploiting services or weak credentials. Trojans disguise themselves as useful software while carrying payloads. Ransomware encrypts or threatens data for payment, often with theft pressure added. Rootkits hide presence and subvert operating system views. Spyware and stealers harvest credentials and documents. Remote access tools grant attacker control channels. Modern campaigns blend families: a phishing attachment installs a loader, which downloads a stealer, which opens remote access. Exam stems signal families with propagation and payload clues. Self spreading network traffic points to worms, hidden processes point to rootkits, and encryption for payment points to ransomware. Name behaviour before naming vendor detections, because eradication follows how the code persists and spreads.

### Identification from telemetry and samples

Identification starts with endpoint telemetry: process trees, file creation, registry or autostart changes, network connections and detection verdicts from anti malware tools. Hashes fingerprint samples for comparison, signatures match known patterns, and reputation services add context, while behaviour analysis watches what heuristics and sandbox runs reveal. No single signal settles identity. A signed legitimate updater and a trojanised copy can share names, and a clean verdict on an old signature proves little against new code. Analysts preserve samples in isolated evidence storage when policy and law allow, record hashes without executing on production hosts, and correlate indicators across the estate to find further hosts. User reports of popups or renamed files are evidence too, captured before cleanup wipes the story. Exam answers should corroborate across endpoint, network and email sources. Deleting the visible file while missing persistence is cosmetic.

### Safe analysis methods

Analysis determines capabilities in controlled environments. Static analysis inspects code structure, strings and imports without running the sample. Dynamic analysis executes the sample in an isolated sandbox with monitored file, registry and network simulation. Behaviour reports answer practical questions: persistence mechanisms, credential access, lateral movement attempts, data theft paths and command channels. Reverse engineering depth is chosen by need. Incident teams usually need entry point, persistence and indicators quickly, while legal cases may need deeper provenance. Safety rules are absolute: isolated networks, snapshots that can be reverted, no production credentials, and sample handling through approved malware procedures. Analysts must resist curiosity execution on office machines. Exam stems test environment discipline with requests to open suspicious attachments on analyst workstations. Refuse. Analyse in isolation, document methods, and let findings drive eradication and hunts.

### Indicators, hunting and eradication

Indicators such as file hashes, domains, addresses and mutex names support hunts for related hosts. Indicators decay as attackers rotate infrastructure, collide innocently when shared services are involved, and need confidence labels. A hunt queries endpoint and network telemetry for the footprint, including weaker behaviour matches beyond exact hashes, such as the same persistence method or command pattern. Eradication then removes samples, persistence entries, attacker accounts, scheduled tasks and browser or email remnants, patches the entry vulnerability, and rotates exposed credentials. Recovery validation watches for reinfection signals and confirms business data integrity. Lessons feed email filtering, application control and user coaching where attachments were the entry. Exam answers should hunt beyond patient zero, eradicate persistence rather than visible files, and close the entry path. Malware response ends when the ecosystem that admitted the code has changed, not when one host looks quiet.

## How it works in practice

The response follows isolation, analysis and estate wide hunting. The extract below shows the sanitised findings log used by responders.

```text
Malware findings extract, invoice attachment campaign
Patient hosts: WS-118 and WS-204, both isolated before cleanup began
Telemetry observed in sandbox analysis:
  Attachment macro dropped loader executable to user profile path
  Loader created persistence through a scheduled task, contacted rare external domain
  Credential access behaviour against browser stores observed in sandbox
Estate hunt:
  Hash hunt found no further hosts, behaviour hunt found one host with same task name
  Email gateway search found 14 recipients, 3 opened attachments, users contacted
Eradication recorded:
  Hosts rebuilt from clean image, task and loader removed by rebuild
  Exposed credentials rotated, mail filtering rule added for attachment pattern
  Entry path review: macros blocked by policy for external documents, update ticket raised
```

Analysis changed the scope. Hash matching alone would have missed the second host with a different loader copy, while behaviour hunting found it through the persistence pattern. Email search widened coaching to recipients who had not yet reported anything. Rebuilding removed persistence more reliably than file deletion, and the macro policy ticket closed the entry path for the next campaign. For the exam, classify by behaviour, identify through corroborated telemetry, analyse only in isolation, hunt by indicators and behaviour, and eradicate persistence plus entry. Clean up without that sequence invites reinfection.

### Comparison

| Family clue | Behaviour | Response emphasis |
| --- | --- | --- |
| Worm | Self propagates across network services | Segment, patch services, hunt spread paths |
| Ransomware | Encrypts and threatens data for payment | Isolate, preserve backups, hunt entry and theft |
| Trojan loader | Useful disguise drops further payloads | Remove loader and delivered tools, check persistence |
| Rootkit | Hides processes and subverts system views | Offline analysis and rebuild from trusted media |
| Stealer | Harvests credentials and documents | Rotate exposed secrets and hunt access use |

Propagation and payload clues name the family. Eradication must remove persistence and entry paths and hunt beyond the first infected host.

:::predict A workstation has been isolated after an endpoint warning. The help desk wants to reimage immediately, while the response lead has requested evidence preservation. What should the technician do?
Maintain the approved containment state and coordinate preservation with the response lead before rebuilding. Record the device identity, timestamps and actions already taken. A rebuild can remove information needed to establish scope and decide whether other endpoints need attention. Follow the authorized recovery plan once the evidence owner confirms the required material is secured. Before returning the workstation, verify that monitoring is active and the expected configuration has been restored.
:::

:::warning Common pitfalls
- Deleting visible files while scheduled tasks and persistence entries survive.
- Opening suspicious samples on production analyst machines to see what happens.
- Trusting one clean signature verdict against new or mutated code.
- Treating initial hosts as total scope without email and behaviour hunts.
- Rebuilding hosts while leaving the macro, patch or credential entry path open.
:::

:::exam-lens Exam focus
- Classify malware by propagation, persistence and payload behaviour.
- Identify samples through hashes, telemetry, reputation and corroboration.
- Analyse statically and dynamically only inside isolated environments.
- Hunt estate wide by indicators and behaviour patterns, with confidence labels.
- Eradicate persistence and entry paths, rotate exposed secrets, then validate recovery.
:::

## Summary

- Malware families differ by propagation and payload, from viruses and worms to ransomware and rootkits.
- Identification combines signatures, behaviour, reputation and context from endpoint telemetry.
- Analysis in isolation reveals capabilities without risking production systems.
- Indicators must be handled carefully because they age, collide and need corroboration.
- Response removes persistence and entry paths, then hunts for related activity estate wide.
