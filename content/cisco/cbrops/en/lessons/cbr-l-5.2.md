---
id: cbr-l-5.2
exam: cbrops
exam_version: "v1.2 (200-201 CCNACBR)"
objective_ids: [cbr-5.2]
lang: en
title: "Elements of an incident response plan (NIST SP 800-61)"
summary: "What an incident response plan must contain according to NIST guidance (mission, strategies and goals, senior management approval, organizational approach, communication, metrics, roadmap), how it relates to the policy, procedures and playbooks, and how Rev. 3 ties incident response to the Cybersecurity Framework."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/pubs/sp/800/61/r2/final
    title: "SP 800-61 Rev. 2, Computer Security Incident Handling Guide (NIST, withdrawn)"
    checked: 2026-11-25
    expect: ["incident handling"]
  - url: https://csrc.nist.gov/pubs/sp/800/61/r3/final
    title: "SP 800-61 Rev. 3, Incident Response Recommendations and Considerations for Cybersecurity Risk Management (NIST)"
    checked: 2026-11-25
    expect: ["incident response"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A software company with 400 staff had its first serious incident last quarter: an attacker used a stolen developer token to read a private code repository. The response worked, but slowly. Nobody knew who could approve taking the build system offline, the legal team heard about it from a customer, and the engineers kept notes in three different chat channels. The board asks for a proper incident response plan before the next audit. The security manager, who came from the SOC, is asked to write it and to explain to the leadership team what goes in a plan, what does not, and how it differs from the procedures the SOC already uses.
:::

## What you need to know

### Policy, plan, procedures and playbooks

NIST guidance separates several documents, and the exam expects you to know the difference:

- **Incident response policy.** A short, high-level statement approved by senior management. It defines what counts as an incident, who has authority, the structure of the response organization, and severity ratings. It rarely changes.
- **Incident response plan.** The roadmap for implementing the capability. It explains how the policy will be carried out, with resources, roles, communication and metrics.
- **Procedures.** Detailed, step-by-step technical instructions for common tasks, such as collecting a memory image or disabling an account.
- **Playbooks.** Procedures for a specific incident type (phishing, ransomware, lost laptop) that walk the team through each stage.

### Elements of the plan

SP 800-61 Rev. 2, which the CyberOps blueprint still references, lists the elements an incident response plan should include:

1. **Mission.** Why the capability exists and what it protects.
2. **Strategies and goals.** What the team aims to achieve, such as limiting damage, restoring services and preserving evidence.
3. **Senior management approval.** Without it, the team lacks authority to take systems offline or spend money during an incident.
4. **Organizational approach to incident response.** The team model (central, distributed, coordinating), in-house or outsourced, and how it fits the company structure.
5. **How the incident response team will communicate** with the rest of the organization and with outside parties.
6. **Metrics** for measuring the capability and its effectiveness.
7. **Roadmap** for maturing the capability over time.
8. **How the program fits into the overall organization.**

The plan is reviewed at least once a year and after every significant incident, and it should be tested through exercises.

### Communication and roles

A large part of any plan is about people. It names the incident response lead, the technical responders, and the internal contacts in management, legal, human resources, communications, IT operations, physical security and business units. It lists external contacts such as law enforcement, regulators, cyber insurance providers, outside forensic firms and important suppliers. It explains who may speak to the media and who notifies customers. Out-of-band communication (a separate chat or phone bridge) matters, because the normal email system may be compromised.

### Severity and escalation

Plans define severity levels with clear criteria, for example based on functional impact (none, low, medium, high), information impact (none, privacy breach, proprietary breach, integrity loss) and recoverability. Each level states who must be informed and how quickly. A high-severity incident might require the CISO within 30 minutes and the executive team within two hours.

### The Rev. 3 view

SP 800-61 Rev. 3, published in 2025, replaced Rev. 2. It no longer presents a separate incident response life cycle. Instead it maps incident response activities onto the Cybersecurity Framework 2.0 functions: Govern, Identify and Protect as preparation, Detect, Respond and Recover as the response itself, with continuous improvement throughout. The elements of a good plan remain: authority, roles, communication, procedures, metrics and improvement. Rev. 3 stresses that incident response is part of cybersecurity risk management, not a separate activity.

### Plan tests and after-action reviews

A plan becomes reliable through practice. Tabletop exercises walk the team and managers through a scenario such as ransomware on a weekend, checking who is called, who decides and what is communicated. Functional exercises test specific parts, such as restoring a server or rotating secrets. After every exercise and every real incident, an after-action review records what worked, what did not and who will fix each gap by when. Those actions feed the plan's roadmap, so the capability improves with each event instead of repeating the same mistakes.

## How it works in practice

### The software company's plan outline

The security manager drafts a plan with these headings:

```text
1. Mission and scope (production, build systems, code, customer data)
2. Goals: contain within 4 h for high severity; preserve evidence; notify on time
3. Authority: CTO and CISO may isolate any system; approved by CEO on 2026-11-20
4. Team model: central team of 4, on-call rota, retainer with outside DFIR firm
5. Roles and contacts: IR lead, engineering lead, legal, comms, HR, support
6. Communication: incident channel + phone bridge; customer notices via legal
7. Severity matrix and escalation times
8. Metrics: time to detect, time to contain, incidents by type, exercise findings
9. Procedures and playbooks index (token theft, phishing, ransomware, lost device)
10. Review: yearly, after each high-severity incident, after each exercise
```

### Fixing last quarter's problems

Each problem from the token incident now has an answer in the plan. The authority section says the CTO may take the build system offline. The communication section requires legal to be informed within one hour of any confirmed access to customer-related data. A single incident channel is created for each incident, and the IR lead keeps one timeline. A token-theft playbook lists the steps: revoke the token, review audit logs for its use, rotate secrets that the repository contained, and check for new deploy keys. A tabletop exercise is scheduled for next month to test the plan.

:::warning Common pitfalls
- **Writing only technical procedures.** The plan must cover authority, communication and metrics.
- **No senior management approval.** The team then stalls when it needs to act.
- **One channel for everything.** Use out-of-band communication if core systems may be compromised.
- **A plan nobody tests.** Exercises reveal gaps before a real incident does.
- **Never updating it.** Contacts and systems change; review at least yearly.
:::

:::exam-lens Exam focus
- List the elements of an incident response plan from SP 800-61: mission, strategies and goals, management approval, organizational approach, communication, metrics, roadmap, fit in the organization.
- Distinguish policy, plan, procedures and playbooks.
- Know that Rev. 3 aligns incident response with CSF 2.0 functions.
- Recognize why management approval and communication plans matter.
:::

## Case review: evidence, alternatives, and resolution

Preparation determines whether the team has logging, contacts, authority, and tested recovery options before an event. Detection and analysis then validate the signal, identify affected assets, assess impact, and decide whether the event meets incident criteria. Here, the update explanation is plausible, but the temporary-directory process and new destination are conflicting evidence. Check the change record, signer and expected install path, process parent, DNS and proxy history, and whether peers received the same update. Do not treat encryption as proof of benign or malicious content. If policy and the incident lead support containment, isolate the workstation in a way that preserves management access and business evidence. Capture volatile details when appropriate, record time and actions, and preserve relevant logs before removing files. Eradication follows a supported understanding of root cause; recovery verifies that a trusted state is restored and monitors for recurrence. Post-incident work updates detections and procedures. The older five-phase presentation remains useful for organizing work, while current guidance connects incident response to broader risk management. A tempting alternative is to wipe the workstation immediately because the process looks suspicious. That may stop activity, but it can destroy evidence and leave the entry point unresolved. Another is to wait for perfect certainty. That can permit continued harm. Use an explicit confidence and impact threshold, choose proportionate containment, and document who authorized it. Reassess as new facts arrive.

## Summary

- The policy sets authority and definitions; the plan is the roadmap to carry it out.
- Plan elements include mission, goals, approval, approach, communication, metrics and roadmap.
- Procedures and playbooks give the step-by-step detail.
- Communication covers internal teams, external parties and out-of-band channels.
- Review and test the plan regularly; Rev. 3 frames it within CSF 2.0.

:::predict A finance workstation sends an unusual encrypted connection to a new domain. The user reports a software update, but endpoint telemetry shows a newly started process from a temporary directory. What should the incident handler do next under the lifecycle, and what evidence should be preserved before cleanup?
Validate the update explanation while preserving endpoint and centralized evidence. Apply proportionate authorized containment if active risk meets the threshold, then eradicate and recover from a trusted state. Revisit the evidence before escalating the conclusion.
:::
