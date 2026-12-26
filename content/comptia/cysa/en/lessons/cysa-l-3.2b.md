---
id: cysa-l-3.2b
exam: cysa
exam_version: "V4 (CS0-004), launched 2026-06-23"
objective_ids: [cysa-3.2]
lang: en
title: "Incident response plans, playbooks, exercises and CSIRT services"
summary: "How to build and maintain an incident response plan and playbooks, run tabletop and functional exercises, define CSIRT services, and connect incident response to business continuity and disaster recovery."
origin: ai-draft
sources:
  - url: https://www.first.org/standards/frameworks/csirts/csirt_services_framework_v2.1
    title: "CSIRT Services Framework version 2.1 (FIRST)"
    checked: 2026-11-24
    expect: ["csirt"]
  - url: https://csrc.nist.gov/pubs/sp/800/61/r3/final
    title: "SP 800-61 Rev. 3, Incident Response Recommendations and Considerations for Cybersecurity Risk Management (NIST)"
    checked: 2026-11-24
    expect: ["incident response"]
  - url: https://www.nist.gov/cyberframework
    title: "Cybersecurity Framework (NIST)"
    checked: 2026-11-24
    expect: ["cybersecurity framework"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
After the checkout incident, the retailer's board approves a project to rebuild incident response readiness. The security manager must deliver a current incident response plan, playbooks for the five most likely incident types, a first tabletop exercise with executives, and a clear description of what the in-house CSIRT does and what is outsourced. Everything must be ready before the holiday trading season.
:::

## What you need to know

### The incident response plan

An **incident response plan (IRP)** is the high-level document approved by leadership. It typically includes:

- Purpose, scope (systems, sites, cloud and SaaS) and definitions.
- **Roles and responsibilities**, including the incident commander and decision rights (who can shut down services).
- **Severity levels** and **escalation** paths with response time targets.
- **Communication** rules: internal updates, executive briefings, legal review, customer and media statements.
- **External contacts**: law enforcement, regulators, cyber insurer, IR retainer, key vendors.
- **Evidence handling** and retention rules.
- Links to **playbooks**, **business continuity (BC)** and **disaster recovery (DR)** plans.
- Review schedule and owner.

### Playbooks and runbooks

**Playbooks** describe the response to a specific incident type, step by step, with decision points. **Runbooks** give detailed technical procedures, often automated in a SOAR platform. Common playbooks:

| Playbook | Key steps |
|---|---|
| Phishing | Analyze message, search and purge from mailboxes, block indicators, reset credentials of clickers |
| Ransomware | Isolate, preserve evidence, identify variant and scope, protect backups, restore, notify |
| Compromised account | Disable or reset, revoke sessions and tokens, review activity and mailbox rules |
| Web application compromise | Remove from service, capture evidence, patch, rebuild, check data exposure |
| Data loss / exfiltration | Scope data, legal assessment of notification duties, block channel |

Good playbooks name **who** does each step, the **tools** used, **approval points** and the **evidence** to collect.

### Exercises

| Type | What happens | Impact on systems |
|---|---|---|
| Tabletop | Walk through a scenario in discussion | None |
| Walkthrough / checklist | Review plan steps with each team | None |
| Functional / simulation | Teams perform specific steps (restore a server, activate call trees) | Limited |
| Full-scale / live | Realistic simulation across teams, sometimes with red team activity | Higher |

Exercises reveal gaps in contact lists, decision authority, tooling and communication. Executive tabletops are especially valuable: they test decisions about paying ransoms, taking services offline and public statements.

### CSIRT services

The FIRST **CSIRT Services Framework** groups services into areas such as **information security event management**, **information security incident management**, **vulnerability management**, **situational awareness** and **knowledge transfer**. Defining which services your team offers, to whom and at what hours sets clear expectations. Many organizations combine an internal team with outsourced services such as a managed detection and response (MDR) provider or an IR retainer.

### Links to BC and DR

Incidents can trigger **business continuity** (keeping critical processes running, perhaps manually) and **disaster recovery** (restoring IT systems). The IRP should state when the incident commander invokes BC/DR, and recovery priorities should match the business impact analysis (BIA) and RTO/RPO targets.

### After-action reports

Every exercise and real incident should end with an after-action report: what happened, what worked, what did not, and a list of improvements with owners and dates. Track those improvements to completion like any other project. Without this step, the same weaknesses appear again in the next exercise, and the program loses credibility with leadership.

### Coordinating with third parties

Modern incidents often involve cloud providers, SaaS vendors, managed service providers and payment processors. The plan should list their incident contacts, contractual notification times and what evidence they can provide, such as audit logs. Test those contacts during exercises: a vendor phone number that goes to a general sales line wastes hours during a real event.

## How it works in practice

The retailer's readiness plan:

```text
Month 1
  - Rewrite IRP: add cloud and SaaS scope, decision rights (CIO can take checkout offline),
    severity matrix, 24/7 on-call rota, external contacts
  - Sign IR retainer; confirm insurer's notification requirements
Month 2
  - Playbooks: phishing, ransomware, compromised account, web compromise, data exfiltration
  - Automate phishing triage in SOAR (header analysis, URL detonation, mailbox purge)
Month 3
  - Tabletop with CEO, CFO, CIO, legal, comms: ransomware on Black Friday morning
    Findings: no pre-approved holding statement; backup restore time unknown; insurer
    hotline not in contact list
  - Functional exercise: restore the order database from backup -> 9 hours (target 4)
Actions
  - Prepare statements; test restores quarterly; update contact list; improve backup design
```

### Keeping plans alive

Plans decay fast. Review the IRP after every significant incident and at least yearly, update contact lists quarterly, and retire playbooks that no longer match the environment. Store the plan where responders can reach it during an outage, including printed or offline copies, since an incident may take down the systems that hold it.

### Measuring readiness

Track simple indicators: date of last exercise per playbook, percentage of on-call staff trained, time to assemble the response team in exercises, and time to restore critical systems in tests. These measures show leadership whether readiness is improving.

### Readiness checklist

Before peak business periods, run a short readiness check: on-call rota confirmed, contact lists tested, retainer and insurer hotlines verified, backups restored recently, playbooks reviewed in the last six months, and offline copies of the plan in place. A ten-item checklist reviewed by the incident commander takes an hour and prevents many surprises during a real event.

Record the result of each readiness check with the date and the name of the person who ran it, fix any failed item before the peak period starts, and keep the checklist with the plan so it is easy to repeat next year.

### Worked example: turning an exercise finding into readiness

In a tabletop, the incident commander requests cloud audit records, but the listed contact routes to a general support queue. The team should not treat the exercise as complete because the plan contains a provider name. The coordinator records the delay, identifies the contract owner, and confirms the provider's documented incident channel and required account details. Legal and procurement review the applicable service terms, while the technical owner confirms which log types the service can supply and how requests are authenticated.

The after-action report assigns the contract owner to update the contact sheet and the CSIRT lead to add a short evidence request checklist to the relevant playbook. The plan owner updates both the online copy and the offline copy. A second exercise inject tests whether the on-call analyst can find the route and whether the provider acknowledges the request through the expected channel. The result is recorded with the date, participants, and remaining limitation.

The same method applies to decision authority. If nobody knows who can take checkout offline, leadership must name an approver and define an escalation backup. The playbook should identify the action owner, approval point, evidence to retain, and communications lead. This gives responders enough structure to act while leaving room for incident-specific judgment.

:::predict The incident plan lists an old insurer hotline, the cloud provider has a separate escalation path, and the holiday exercise starts in three weeks; what should the coordinator prioritize?
Verify the live contacts and contractual notification routes first, then test them in the exercise and record owners for any gap. A plan that names a service but gives responders no working contact cannot support timely coordination. The coordinator should check who may authorize service isolation, where offline plan copies are stored, and which team owns cloud evidence requests. The tabletop can then test a realistic decision and expose whether the internal CSIRT, provider, and retainer understand their boundaries. Assign each finding an owner and date, and retest important fixes before the peak season.
:::

```oca-lab
{
  "id": "cysa-32b-readiness-branch",
  "type": "branch",
  "title": "Resolve an exercise contact gap",
  "start": "contact",
  "nodes": {
    "contact": {
      "prompt": "During a tabletop, the cloud provider contact in the plan routes to general support. What should the coordinator do before the exercise ends?",
      "choices": [
        {"label": "Confirm the contract's incident route with its owner and document the verified path.", "verdict": "best", "outcome": "Responders gain a usable escalation route.", "explain": "The owner can verify the service-specific contact and required request details.", "next": "authority"},
        {"label": "Leave the entry as written because the provider name is present.", "verdict": "avoid", "outcome": "The response may lose time in a general queue.", "explain": "A name without a tested route does not establish incident support."}
      ]
    },
    "authority": {
      "prompt": "The exercise also shows that no one knows who can isolate checkout. What should the plan owner record?",
      "choices": [
        {"label": "Ask responders to decide during a real outage.", "verdict": "avoid", "outcome": "A high impact decision remains unclear.", "explain": "The plan needs an accountable approver and an escalation backup."},
        {"label": "Name the approver, backup, action owner, and review date in the playbook.", "verdict": "best", "outcome": "The next exercise can verify decision authority.", "explain": "Specific roles make the containment decision actionable and reviewable."}
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Plans that sit on a shelf** without testing.
- **Playbooks without owners or decision points.**
- **No executive involvement** until a real incident.
- **Not knowing backup restore times** until they are needed.
- **Assuming the MDR provider handles everything**; responsibilities must be clear.
:::

:::exam-lens Exam focus
- Describe the contents of an incident response plan.
- Explain playbooks and runbooks and give examples.
- Compare tabletop, walkthrough, functional and full-scale exercises.
- Explain CSIRT services and the link to BC/DR plans.
:::

## Summary

- The IRP sets roles, severity, escalation, communication and contacts.
- Playbooks guide specific incident types; runbooks give technical steps.
- Exercises find gaps before real incidents do.
- Define CSIRT services and outsourced responsibilities clearly.
- Connect IR to business continuity and disaster recovery.
