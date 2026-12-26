---
id: cbr-l-3.3
exam: cbrops
exam_version: "v1.2 (200-201 CCNACBR)"
objective_ids: [cbr-3.3]
lang: en
title: "Attribution in an investigation: assets, threat actors, IoC, IoA and chain of custody"
summary: "The role of attribution in an investigation: identifying affected assets, linking activity to threat actors, the difference between indicators of compromise and indicators of attack, confidence levels, and why chain of custody matters for evidence."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/glossary/term/indicator_of_compromise
    title: "Indicator of compromise (NIST CSRC glossary)"
    checked: 2026-11-25
    expect: ["indicator"]
  - url: https://csrc.nist.gov/glossary/term/chain_of_custody
    title: "Chain of custody (NIST CSRC glossary)"
    checked: 2026-11-25
    expect: ["chain of custody"]
  - url: https://www.cisa.gov/topics/cyber-threats-and-advisories/advanced-persistent-threats
    title: "Advanced persistent threats (CISA)"
    checked: 2026-11-25
    expect: ["advanced persistent threat"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A defense supplier discovers that design documents for a radar component were copied from its engineering file server. The CEO asks two questions in the first briefing: "Who did this?" and "Can we take them to court or report them to the authorities?" The incident lead explains that attribution is part of the investigation, but that it must be built carefully from evidence: which assets were touched, what indicators were found, which threat actor uses those indicators and behaviors, and whether the evidence was handled in a way that will hold up later.
:::

## What you need to know

### What attribution means

**Attribution** is the process of linking malicious activity to a responsible party: a specific threat actor, group, insider or tool. In a SOC investigation, attribution has practical uses:

- **Scope and response**: knowing the actor suggests which techniques to look for next and how persistent they are likely to be.
- **Threat intelligence**: matching the activity to a known group brings in its known indicators and TTPs.
- **Legal and regulatory**: reporting to law enforcement, regulators or customers, and possible legal action.
- **Strategic decisions**: an opportunistic criminal and a state-sponsored group call for different long-term defenses.

Attribution is often uncertain. Attackers use shared tools, rented infrastructure and false flags. Analysts state conclusions with a **confidence level** (low, moderate, high) and the evidence behind them.

### Assets

The first step is identifying the **assets** involved: which systems, accounts, data and networks were accessed or affected. Asset context (owner, criticality, data classification) shapes the impact assessment and reveals what the attacker was after. Targeting radar designs, rather than payment data, already suggests espionage rather than financial crime.

### Threat actors

A **threat actor** is the person or group behind the activity. Categories include:

- **Nation-state and state-sponsored groups**, often **advanced persistent threats (APTs)**: well-resourced, patient, focused on espionage or disruption. CISA describes APT actors as gaining and maintaining long-term access.
- **Cybercriminals**: financially motivated (ransomware, fraud).
- **Hacktivists**: politically or socially motivated.
- **Insiders**: employees or contractors, malicious or careless.
- **Opportunistic attackers**: using automated tools against any vulnerable target.

### Indicators of compromise (IoC)

An **IoC** is a forensic artifact or observable that suggests a system has been compromised. Examples: malware file hashes, malicious IP addresses and domains, specific registry keys, file names, mutex names, unusual user agents. IoCs are mostly **reactive**: they describe something that already happened, and they are easy for attackers to change (a new hash, a new domain).

### Indicators of attack (IoA)

An **IoA** describes the **behavior and intent** of an attack in progress, regardless of specific tools: for example, a document reader spawning a command shell, credential dumping from LSASS, lateral movement with remote service creation, or mass file encryption. IoAs focus on what the attacker is trying to do, so they still apply when tools and infrastructure change. They support **proactive** detection.

| Aspect | IoC | IoA |
|---|---|---|
| Describes | Artifacts left by an attack | Behavior and intent of an attack |
| Timing | Usually after the fact | During the attack |
| Examples | Hash, IP, domain, file name | Office app spawning PowerShell, LSASS access |
| Durability | Easy for attackers to change | Harder to change; tied to goals |
| Use | Search and block known threats | Detect new and ongoing attacks |

### Chain of custody

**Chain of custody** is the documented, chronological record of who collected, handled, transferred and stored each piece of evidence, when, and how. It shows that evidence was not altered or tampered with. Without it, evidence may be rejected in court or challenged by regulators. Good practice: record collection details, compute and record hashes of images and files at collection, store evidence securely with access logs, and log every transfer with signatures.

### Sharing indicators responsibly

Indicators found during an investigation are valuable to others. Share them through trusted channels such as an industry ISAC or a national CERT, using standard formats like STIX, and mark how widely they may be shared.

## How it works in practice

The incident lead builds the attribution picture.

```text
Attribution worksheet: engineering data theft (IR-2026-031)

Assets
  ENG-FS-01 (file server, radar designs, classification: export controlled)
  Accounts: svc_backup (service account), j.martin (engineer)
  Data: 1,312 design files copied

IoCs found
  SHA-256 of loader: 9c1e...7ab2 (matches public report on group "Group-X")
  C2 domains: update.cloudsvc-check[.]example, cdn.sysmetrics-api[.]example
  Scheduled task name: "MicrosoftEdgeUpdateTaskCore" in wrong path

IoAs observed
  Spearphishing with a fake conference invitation -> macro -> PowerShell
  LSASS memory access from rundll32.exe
  RDP lateral movement with svc_backup outside its normal hosts
  Archive with password (7z) before upload over HTTPS

Comparison with threat intelligence
  Group-X: targets defense supply chain; same loader family; similar domain naming;
           same archive-and-upload pattern
  Confidence: MODERATE (shared loader is sold to other groups; infrastructure overlap is partial)

Chain of custody (extract)
  Item E-04: memory image ENG-FS-01, collected 2026-11-20 14:22 by A. Chen,
             SHA-256 5b0f...e911, sealed bag 0447, evidence locker 2
  Transfer:  2026-11-21 09:05 A. Chen -> forensic lab (R. Ortiz), signatures on form
```

### Why moderate, not high

The loader matches a public report, but such tools are sold or shared. The domain naming style is similar, not identical. The behaviors fit the group's known TTPs, which raises confidence, but none of this is unique. The incident lead tells the CEO: "Moderate confidence that this is Group-X. Strong evidence of what happened and what was taken. The evidence is preserved and documented for law enforcement." That is an honest answer.

### Using attribution for defense

Knowing the likely actor, the team hunts for that group's other known techniques, such as a second persistence method that the report describes, and finds one more compromised host that the first sweep missed.

### Assess the independence of two reports
Two intelligence summaries name the same organization. Before counting them as two independent assessments, follow the references. Both cite a single incident bulletin, and that bulletin gives a moderate confidence rating. A third internal report confirms that the affected workstation contacted a listed address, but the workstation record contains no information about who controlled that address at the time.

Separate the conclusions in the handoff. The workstation owner can act on the confirmed contact and preserve relevant endpoint records. The intelligence team can investigate the proposed attribution without delaying that work. Document the shared source of the two summaries and what a new observation would need to establish. For example, an independently verified record of infrastructure ownership during the incident would be more relevant than another copy of the same bulletin. If a later report changes the attribution, the evidence supporting the original containment decision should still be clear.

:::predict The evidence register has a matching loader, similar domain naming, and familiar archive behavior, but the loader is shared and the infrastructure overlap is partial. What attribution confidence should the incident lead report?
The lead should report moderate confidence in the named group because the indicators and behaviors align, but none is unique.
:::

:::warning Common pitfalls
- **Rushing to name an actor.** Shared tools and false flags mislead; state confidence and evidence.
- **Relying only on IoCs.** Attackers change hashes and domains; IoAs show behavior that persists.
- **Skipping asset context.** What was targeted often reveals motive.
- **Weak chain of custody.** Undocumented handling can make evidence unusable.
- **Treating attribution as the goal.** Containment and recovery come first; attribution supports them.
:::

:::exam-lens Exam focus
- Describe the role of attribution and why it is often uncertain.
- Distinguish indicators of compromise from indicators of attack.
- Explain how assets and threat actors fit into attribution.
- Explain chain of custody and why it matters.
:::

## Summary

- Attribution links activity to an actor and is stated with a confidence level.
- Assets show what was affected and hint at motive.
- IoCs are artifacts of compromise; IoAs describe attack behavior and intent.
- Threat intelligence connects indicators and TTPs to known actors.
- Chain of custody documents evidence handling so it stays credible.
