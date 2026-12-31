---
id: cisa-l-5B2
exam: cisa
exam_version: "exam content outline effective 2024-08-01"
lang: en
objective_ids: [cisa-5B2]
title: "Analyze information system attack methods"
summary: "Several customer accounts show unusual password resets after a supplier mailbox compromise, but the incident team is focused only on malware alerts from employee laptops."
sources:
  - url: https://www.isaca.org/credentialing/cisa/cisa-exam-content-outline
    title: "CISA Exam Content Outline"
    checked: 2026-12-31
    expect: ["Information System Attack Methods and Techniques"]
  - url: https://csrc.nist.gov/pubs/sp/800/30/r1/final
    title: "Guide for Conducting Risk Assessments"
    checked: 2026-12-31
    expect: ["conducting risk assessments", "information systems and organizations"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
origin: ai-draft
---

:::brief Operating scenario
Several customer accounts show unusual password resets after a supplier mailbox compromise. The incident team focuses on malware alerts from employee laptops and has not mapped the supplier's access to customer identity workflows. The organization needs to assess plausible attack paths and determine what evidence to collect.
:::

## Think in attack paths, not isolated labels

Information system attacks use people, processes, technology, and trust relationships to reach an objective. An auditor should understand relevant attack methods at a level that supports risk evaluation and control testing. The goal is not to teach exploitation steps. It is to identify how assets can be exposed, what safeguards should detect or limit the activity, and whether the organization can respond.

Begin with assets, threat sources, vulnerabilities, and potential impact. Attackers may seek financial gain, disruption, espionage, or unauthorized access. The source could be an external actor, insider, criminal group, compromised supplier, or automated activity. A vulnerability can be technical, procedural, or related to human behavior. Risk analysis connects these elements to a plausible path and business consequence.

The supplier mailbox case should expand the incident team's view beyond endpoint malware. A compromised email account might support password reset requests, social engineering, or misuse of a trusted workflow. Map supplier permissions, identity proofing, customer communications, and account recovery. Determine what evidence could show whether the mailbox was involved.

## Recognize common method categories

Credential attacks target authentication through stolen credentials, password reuse, phishing, social engineering, or abuse of recovery processes. Evaluate identity proofing, multifactor controls, rate limits, monitoring, recovery approval, and notification. Strong login controls can be undermined by weak reset procedures or an over-trusted support channel.

Malware and malicious code can arrive through attachments, downloads, compromised software, or removable media. Assess prevention, application controls, patching, endpoint detection, network monitoring, and response. The presence of malware is not required for every intrusion. Cloud and identity attacks may use legitimate interfaces and valid credentials.

Exploitation of vulnerabilities can involve unpatched software, insecure configuration, exposed services, or flaws in a supplier component. Review asset discovery, risk-based remediation, testing, compensating controls, and exceptions. A vulnerability score alone does not determine business priority; exposure, exploitability, data, and service criticality matter.

Social engineering manipulates people into disclosing information, approving actions, or bypassing controls. Evaluate identity verification, payment or reset procedures, awareness, callback practices, and escalation. Insider misuse may involve authorized access used for an unauthorized purpose, so access governance and monitoring remain important.

Denial and disruption methods can target capacity, dependencies, suppliers, or operational processes. Review resilience, rate management, alternate service, incident coordination, and customer communication. Supply chain compromise can affect software, managed services, updates, or trusted business processes. Map dependencies and understand assurance boundaries.

## Connect attack methods to evidence

Build a hypothesis that can be tested. For unusual password resets, identify the accounts, request channels, timestamps, identity signals, approvers, source locations, and subsequent activity. Preserve records according to incident and legal procedures. Compare supplier email logs, help desk tickets, authentication records, customer notices, and access changes.

Separate facts from assumptions. A temporal association between supplier compromise and resets does not prove causation. The auditor should determine whether logs are complete and whether they can attribute actions. If a shared support identity was used, attribution may remain uncertain. Report that limitation clearly and recommend improved traceability if material.

Assess control coverage against the plausible path. Did the organization verify the requester using an independent channel? Were unusual resets flagged? Could the supplier access customer identity data? Were affected accounts protected after the event? Each question should connect to policy, risk, and evidence.

| Attack path element | Audit evidence | Control question |
| --- | --- | --- |
| Entry point | Supplier access, email, endpoint records | Are external identities governed and monitored? |
| Identity change | Reset request and approval history | Is identity verified independently? |
| Privilege or access | Role and account changes | Are high-impact changes reviewed? |
| Detection | Alerts and triage records | Are unusual patterns identified and investigated? |
| Impact and recovery | Customer reports and remediation | Is exposure contained and service restored? |

## Evaluate threat-informed safeguards

Security controls should address plausible scenarios rather than exist as disconnected checklist items. Compare risk assessments, threat intelligence use, architecture, access controls, monitoring, training, supplier oversight, and response plans. Determine how management updates controls when attack methods or business dependencies change.

Threat information can help prioritize but may be incomplete or generic. Examine how the organization decides relevance to its assets and exposure. A feed subscription does not show that analysts use the information. Review examples where a threat signal led to a risk decision, detection update, patch, or user communication.

Assess whether incident responders have playbooks and authority for different attack patterns. A credential compromise may require account containment, session revocation, customer protection, supplier coordination, and evidence preservation. Malware response alone will not cover every identity or supply chain event. Exercises can test cross-functional roles and information flow.

## Form an audit judgment

The auditor does not need to predict every attacker action. The objective is to determine whether the organization identifies plausible attack methods, understands exposure, applies relevant safeguards, detects suspicious activity, and responds effectively. Examine design and operation, and verify claims with records and controlled tests where appropriate.

For the scenario, focus on the supplier relationship and reset workflow, then trace whether the organization can confirm or exclude misuse. If the evidence is insufficient, the conclusion should identify the logging or process gap rather than assert a breach. Recommendations may improve independent verification, supplier account scope, event correlation, and coordinated incident exercises.

## Use scenarios to validate defensive assumptions

A tabletop scenario can test whether teams recognize an attack path that crosses trust boundaries. Present a supplier account compromise, an unexpected reset, and a later customer transaction. Ask participants which evidence they request, who owns each action, and when they escalate. Observe whether teams focus on a single alert type or correlate identity, email, application, and supplier information.

The exercise should not reveal real credentials or use uncontrolled production actions. Define the objective and boundaries, use synthetic accounts where possible, and record decisions and assumptions. Afterward, compare the response with actual playbooks and assign improvements. This can expose a process gap even when no malicious activity is found.

## Distinguish technique evidence from attribution

Similar behavior can be produced by different actors or ordinary processes. An IP address, user agent, or malware family does not alone identify who acted or why. Corroborate technical indicators with account, endpoint, supplier, and business records. Record confidence and alternative explanations. Management decisions about containment should still account for uncertainty and potential harm.

:::exam-lens Follow threat, weakness, and business effect
Assess plausible attack paths, related vulnerabilities, controls, detection, evidence, and response. Link technical or human methods to the assets and business outcomes at risk.
:::
