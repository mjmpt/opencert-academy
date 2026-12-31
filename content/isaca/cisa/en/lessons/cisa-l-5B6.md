---
id: cisa-l-5B6
exam: cisa
exam_version: "exam content outline effective 2024-08-01"
lang: en
objective_ids: [cisa-5B6]
title: "Assess evidence collection and digital forensics"
summary: "An investigator copies files from a shared workstation to a personal drive, but records no acquisition method, time, hash, or custody transfer."
sources:
  - url: https://www.isaca.org/credentialing/cisa/cisa-exam-content-outline
    title: "CISA Exam Content Outline"
    checked: 2026-12-31
    expect: ["Evidence Collection and Forensics"]
  - url: https://csrc.nist.gov/pubs/sp/800/86/final
    title: "Guide to Integrating Forensic Techniques into Incident Response"
    checked: 2026-12-31
    expect: ["forensic techniques", "investigating computer security incidents"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
origin: ai-draft
---

:::brief Operating scenario
An investigator copies files from a shared workstation to a personal drive. The notes record no acquisition method, time, integrity check, or custody transfer. A manager asks whether the files can support a disciplinary decision, but the organization cannot establish who handled them or whether they changed.
:::

## Preserve evidence for a defined purpose

Digital forensics applies structured methods to identify, collect, preserve, examine, analyze, and report digital evidence. The organization should define authority, scope, roles, and handling requirements before collection where possible. Incident response may require immediate action, but responders should understand how changes affect evidence and record what they do.

Evidence can include files, system images, logs, network records, cloud activity, mobile devices, messages, configuration, and physical media. Volatile information may be lost when a system is powered down, while live collection can alter state. The appropriate method depends on the question, system, risk, and competence of the investigator.

The shared workstation case begins with uncertainty about authority, scope, and preservation. Determine what information was copied, why, by whom, from which source, and under what approval. Do not assume that a file is reliable simply because it appears relevant.

## Plan collection and protect integrity

Collection procedures should identify the source, method, tools, date and time, operator, scope, and any actions that could change the source. When appropriate, use a forensic image or a controlled export and record integrity checks. Hash values can help detect changes to collected data, but do not by themselves prove that the original source was accurate or that collection was authorized.

Use trusted tools and preserve tool versions and settings where relevant. Investigators should be trained for the technique and system. If a specialist or supplier collects evidence, review instructions, access, transfer, and documentation. Confirm that the organization can obtain the resulting records and explain their provenance.

Avoid modifying original evidence unnecessarily. Secure the source and working copy with access controls. Document exceptions, failed attempts, and limitations. If business operations require changes to a live system, record the reason, actions, timing, and affected data. Evidence handling should support both investigation and safe service operation.

## Maintain custody and access records

Chain of custody records who collected, possessed, transferred, stored, examined, or released evidence, and when. The level of formality should match the evidence purpose and organizational requirements. Review whether evidence is uniquely identified, sealed or otherwise protected, and stored in an approved location.

The personal drive in the scenario creates concerns about access, encryption, malware, loss, and unrecorded copying. Determine whether the device was authorized and secure, whether anyone else accessed it, and whether the copy remains. Preserve available evidence about the handling and report gaps honestly. Do not invent a custody history after the fact.

Access to evidence should be limited to authorized roles and logged. Retention and disposal should follow approved schedules and any preservation hold. Review how evidence is shared with legal, HR, external investigators, regulators, or law enforcement when applicable. Qualified organizational owners should determine legal process and disclosure requirements.

## Examine and analyze with care

Forensic analysis should answer a defined question and use reproducible methods where practical. Maintain a record of steps, tools, filters, time zone assumptions, and findings. Distinguish original evidence from analyst notes and derived artifacts. Where results are uncertain, explain limitations and alternative interpretations.

Time is especially important when correlating events across devices, cloud platforms, and logs. Determine source time zone, clock accuracy, collection time, and transformations. A timestamp mismatch can create an incorrect sequence. Correlate multiple records and avoid treating a single log entry as conclusive proof of human action.

Investigators should consider integrity, completeness, and context. A screenshot may show a displayed value but omit metadata. A log may identify an account but not the person using it. Deleted data recovery can be partial. Explain what the evidence can and cannot establish. Preserve exculpatory or contradictory information as well as facts supporting an initial theory.

| Evidence practice | Inspect | Why it matters |
| --- | --- | --- |
| Authority and scope | Approval and collection plan | Prevents unauthorized or excessive acquisition |
| Acquisition record | Method, tool, operator, time | Supports reproducibility and provenance |
| Integrity control | Hash or validation records | Helps detect changes after collection |
| Custody | Transfer and storage log | Shows handling history and access |
| Analysis notes | Steps, time assumptions, limitations | Allows review of conclusions |

## Evaluate policy, competence, and readiness

Review forensic policies, playbooks, training, tools, evidence storage, and relationships with external specialists. Determine whether teams know when to preserve evidence and when to escalate. Confirm that procedures cover cloud and provider records, mobile devices, endpoints, and systems where the organization has limited control.

Exercises can test collection and custody under realistic conditions. Review objectives, participants, records, findings, and corrective actions. A tabletop may validate decisions but not prove that a team can acquire data correctly. Practical exercises should be authorized and designed to avoid compromising real evidence or business service.

Assess whether incident response and forensic roles coordinate. Responders may contain a threat while forensic specialists preserve evidence. Business owners need service status, while legal or HR teams may need controlled findings. Clear boundaries and communication reduce accidental loss or inappropriate disclosure.

## Reach a defensible conclusion

For the workstation case, identify the available source, the copy, the investigator's notes, access history, and any subsequent analysis. Determine what claims can still be supported. The absence of documented custody does not prove that files were altered, but it weakens assurance about handling and integrity.

Report the precise process gap and its effect on investigative confidence. Recommendations may establish approved evidence storage, acquisition templates, integrity checks, custody records, and role-based training. Follow-up should use a controlled exercise to verify collection, transfer, access, and analysis documentation.

## Preserve context when evidence crosses systems

Cross-system analysis depends on consistent identifiers and time assumptions. Record the source system, account, device, time zone, collection point, and transformation for each artifact. When an export changes format or removes metadata, retain the original where authorized and describe the conversion. This allows later reviewers to distinguish source evidence from analyst-created material.

A reviewer should be able to follow a reported conclusion back to specific evidence and analysis steps. Ask another qualified person to reproduce a key search or verify a sample of findings. Document any inaccessible source, tool limitation, or missing time range. Clear limitations make conclusions more reliable because decision makers can see where confidence is strong and where it is bounded.

:::exam-lens Protect provenance from collection to conclusion
Evaluate authority, collection method, integrity, custody, access, analysis, competence, and limitations. A forensic conclusion is only as reliable as the evidence history and methods that support it.
:::
