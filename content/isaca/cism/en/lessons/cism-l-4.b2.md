---
id: cism-l-4.b2
exam: cism
exam_version: "exam content outline effective 2026-11-03"
lang: en
objective_ids: [cism-4b2]
title: Investigate incidents with preserved evidence and bounded claims
summary: "Establish scope and timeline from reliable sources while protecting evidence and recording uncertainty."
scenario: "A compromised support account accessed a records system. The response team disabled the account, but has not determined which records were viewed or when access began."
sources:
  - url: https://www.isaca.org/credentialing/cism/cism-exam-content-outline
    title: "CISM Exam Content Outline"
    checked: 2026-12-31
    expect: ["incident investigation and evaluation"]
  - url: https://csrc.nist.gov/pubs/sp/800/61/r3/final
    title: "Incident Response Recommendations and Considerations for Cybersecurity Risk Management"
    checked: 2026-12-31
    expect: ["Incident Response Recommendations"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
origin: ai-draft
---

## Establish what is known

Incident investigation gathers and evaluates information to understand what happened, its scope, cause, and business effect. The team should distinguish confirmed observations from hypotheses. Disabling an account is a useful containment step, but it does not establish which records were accessed or whether the attacker used another identity.

The support account may have accessed the records system through several applications. Start with the account, its privileges, authentication history, sessions, endpoints, and relevant application records. Identify the service owner and data owner. Legal and privacy advisers may need to evaluate notification duties based on facts and timing.

Define investigation questions. When did unusual activity begin? Which services were reached? What actions occurred? What information could be viewed or changed? Is activity continuing? Which control or process allowed access? Questions help prioritize evidence collection and prevent an unfocused search.

## Preserve relevant evidence

Evidence can include identity logs, application records, endpoint artifacts, network telemetry, user reports, supplier data, and configuration history. Preserve sources that can answer the investigation questions. Record where evidence came from, who collected it, when, how it was protected, and any transformations made.

Avoid modifying a device or record before considering evidence needs. Some response actions can remove volatile information or change timestamps. This does not mean responders should delay urgent containment. The incident lead should coordinate with technical and legal advisers to balance evidence and harm. Preserve what is feasible and record actions taken.

| Evidence source | Question it may answer | Limitation to check |
| --- | --- | --- |
| Identity logs | How did the account authenticate? | Retention and clock accuracy |
| Application audit trail | Which records or actions were accessed? | Coverage and permission changes |
| Endpoint artifacts | Was a device or session compromised? | Collection method and alteration risk |
| Supplier records | Did an external support path participate? | Contract access and time delay |
| User report | What activity was observed? | Recall and exact time uncertainty |

Do not collect more information than needed. Protect personal and sensitive content. Use approved evidence storage and access controls. If a supplier holds relevant records, follow the contract and incident contact path promptly.

## Build a timeline and scope

Normalize times and record their sources. Systems may use different time zones, drift, or delayed ingestion. If exact time is uncertain, show a range and explain why. A reliable timeline can reveal the sequence of account use, privilege changes, and data access.

Determine scope by correlating independent sources. A login record may show a session, while an application audit record shows actions. Compare both. Check whether logs were enabled for the relevant period and whether permissions changed during the event. If data is missing, record the gap rather than assuming no activity occurred.

In the support account case, the response team should search for activity under the account, related sessions, tokens, and privileged actions. It should compare records accessed with the account’s normal duties. Identify similar activity by associated identities. Be cautious about attributing actions to a person solely because an account was used; credentials can be shared or compromised.

## Evaluate cause without jumping to blame

Root cause analysis asks which conditions enabled or prolonged the incident. Causes may include a weak control, configuration error, process gap, supplier issue, or interaction of several factors. Avoid treating the last visible action as the only cause.

The support account may have excessive privileges, weak authentication, poor monitoring, or an account lifecycle gap. Validate each possibility. If the account owner was not responsible for the activity, focus on how the access path was compromised and why controls did not prevent or detect misuse.

Record confidence and alternative explanations. An investigation can conclude that evidence supports a finding without claiming certainty beyond the data. Use qualified specialists for forensic questions and legal matters. Keep investigation scope aligned with authority and obligations.

## Report findings and limits

A useful investigation report states scope, timeline, affected services and information, evidence sources, findings, uncertainty, containment, and open actions. Separate fact from interpretation. Do not call records “exfiltrated” if logs show only that they were viewed, unless other evidence supports transfer.

Share findings with people who need to act. Service owners need remediation. Legal and privacy teams need facts for obligations. Executives need impact and decisions. Protect investigative details and personal information under approved handling rules.

If evidence is incomplete, state the limitation and whether it changes risk or notification decisions. Set actions to obtain missing records or strengthen future collection. Preserve original evidence and analysis so another reviewer can reproduce key conclusions.

## Apply the exam lens

When investigating, preserve relevant evidence, establish scope and timeline, and use multiple sources where possible. Validate assumptions and report uncertainty. Containment can happen quickly, but it does not finish the investigation.

The strongest response protects evidence while reducing harm. It avoids premature conclusions, unsupported attribution, and statements broader than the available records. A clear owner and follow-up plan address evidence gaps.

:::brief Account review
The team correlates identity and application records, confirms a period of unusual access, and identifies the records the account could reach. It reports the evidence gap for an expired log source and assigns the service owner to improve retention and access monitoring.
:::

## Set investigative boundaries and preserve fairness

An investigation needs a defined purpose and authority. Identify which systems, accounts, and periods are in scope, who approved the work, and when expansion requires another decision. If evidence points to another business unit or provider, route the finding through the incident lead rather than conducting an unbounded search.

Protect people as well as systems. Limit access to personal information, avoid unsupported attribution, and preserve records that could explain legitimate activity. Employees and contractors may have used shared devices or service accounts. Confirm identity and context before stating who performed an action. Follow applicable legal and internal procedures for interviews and evidence handling.

Independent review can strengthen sensitive conclusions. A second analyst can validate the timeline or reproduce a key query. Record the method and disagreements. If evidence is insufficient to resolve a question, report the limitation and describe what additional source might help.


## Worked example: a fair access investigation

A payroll analyst reports that a manager viewed a restricted salary export without a business reason. The manager says the file was opened during a routine review. The investigator records the allegation as unconfirmed, preserves the access logs and export history, and limits the case to people who need the facts.

The investigator compares the file access time with the manager’s assigned duties, the request ticket, and the export’s recipient list. A second reviewer checks whether the search scope is proportionate and whether the records include unrelated employees. The manager is interviewed separately from the reporting analyst, and each account is recorded without treating either recollection as proof.

The logs show that the manager opened the export, but the file was generated by a scheduled process and its recipients are not yet clear. The team does not label the event misconduct or close it as harmless. It asks the data owner to confirm the approved purpose and requests the system owner’s evidence about the export path.

The findings distinguish confirmed access from unresolved purpose and distribution. The next step is a scoped review of the recipient list and a documented decision by the data owner. This preserves fairness while protecting the investigation and the affected employees.
