---
id: cissp-l-1.6
exam: isc2-cissp
exam_version: "Exam outline effective 2024-04-15"
objective_ids: [cissp-1.6]
lang: en
title: "Policies, standards, procedures, guidelines and baselines"
summary: "The document hierarchy, who approves each level, how they relate and how to keep them current."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/pubs/sp/800/12/r1/final
    title: "SP 800-12 Rev. 1, An Introduction to Information Security (NIST)"
    checked: 2026-11-23
    expect: ["information security"]
  - url: https://csrc.nist.gov/glossary/term/baseline_configuration
    title: "Baseline configuration, glossary (NIST CSRC)"
    checked: 2026-11-23
    expect: ["baseline configuration"]
  - url: https://csrc.nist.gov/glossary/term/security_policy
    title: "Security policy (NIST CSRC glossary)"
    checked: 2026-11-23
    expect: ["security policy"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A health-technology startup has grown from 20 to 300 staff in two years. During a customer audit, the assessor asks to see the "information security policy", the "password standard" and the "procedure for revoking access". The startup produces a single 40-page document that mixes high-level intent, specific settings, step-by-step screenshots and personal advice. Nobody knows which parts are mandatory, who approved them or when they were last reviewed. The auditor writes a finding. The new security manager is asked to rebuild the documentation set so that executives, administrators and ordinary staff each get what they need.

## What you need to know

### The documentation hierarchy

Security documentation forms layers. Each layer answers a different question for a different reader.

| Layer | Question it answers | Mandatory? | Audience | Stability |
|---|---|---|---|---|
| Policy | What does the organization require, and why? | Yes | Everyone, approved by senior management | Changes rarely |
| Standard | What specific technology, setting or measure must be used? | Yes | IT and security staff | Changes with technology |
| Baseline | What minimum configuration applies to a class of systems? | Yes | Administrators | Updated on version changes |
| Procedure | What are the exact steps to do a task? | Yes, when the task is done | Operators | Changes often |
| Guideline | What advice helps people do it well? | No, recommended | Anyone | Flexible |

Policies are broad and brief. A policy says "access to confidential data must be approved by the data owner and reviewed regularly". A standard says "approvals use the access request form and reviews run every quarter". A procedure walks an administrator through removing an account in the directory.

### Types of policy

- **Organizational (program) policy**: sets the purpose, scope and authority of the security program, signed by top management.
- **Issue-specific policy**: covers one topic such as acceptable use, remote work, mobile devices or encryption.
- **System-specific policy**: applies to one system or class, such as the payroll platform.

Policies should say who is covered, what is required, who enforces, what happens on violation and how exceptions are requested.

### Writing policy that works

- Plain language and short statements of requirement ("must", "must not").
- Clear scope and ownership.
- Linked to business objectives and legal duties.
- Approved by someone with authority, communicated to everyone affected and acknowledged by staff.
- Enforced with consequences, which HR and legal must support.
- Reviewed at least yearly and after major changes or incidents.

### Developing the set step by step

1. Determine need: law, contract, risk, audit finding or incident.
2. Draft with input from legal, HR, IT and business owners.
3. Review and revise.
4. Obtain approval from the authorizing body.
5. Publish and train.
6. Measure compliance and handle exceptions.
7. Review and retire or update.

### Exceptions and waivers

Sometimes a rule cannot be met. A documented exception names the requirement, the reason, the risk accepted, the compensating controls, the owner and an expiry date. Exceptions are tracked and reviewed. An exception with no end date becomes a hidden permanent gap.

### Baselines

A baseline defines the minimum secure configuration for a type of system, for example a server operating system, a database or a network device. Industry benchmarks from CIS or vendor hardening guides are common starting points. Tailoring adapts the baseline to the organization's needs, and deviations are documented. Baselines connect policy to configuration management and make audit evidence easy to produce.

### Law and regulation shape the content

Some policies are required by law or contract, such as breach response or records retention. Cross-reference the source so that when the rule changes the policy owner knows which documents to update.

## How it works in practice

### Restructuring the startup's 40 pages

1. List every statement in the document and tag it as intent, requirement, setting, step or advice.
2. Move intent into an information security policy of two to four pages.
3. Move requirements into topic standards: authentication, encryption, logging, retention, third parties.
4. Move settings into baselines, one per platform.
5. Move steps into procedures owned by the teams who perform them.
6. Put advice into guidelines, such as a password manager tips sheet.

A small traceability table keeps the set coherent.

| Policy statement | Standard | Baseline | Procedure |
|---|---|---|---|
| Access to patient data is limited to need and reviewed | Access control standard v2.1 | Directory group naming and MFA baseline | Quarterly access review runbook |
| Data in transit and at rest is encrypted | Cryptography standard v1.4 | TLS configuration baseline | Certificate renewal procedure |
| Leavers lose access at once | Joiner, mover, leaver standard | Account lifecycle automation baseline | Leaver checklist for managers |

### A sample exception record

```
Exception ID:   EX-0231
Requirement:    MFA on all admin consoles (Access Control Standard 4.2)
System:         Legacy lab controller, no MFA support
Risk accepted:  Medium, reviewed by CISO
Compensating:   Dedicated jump host with MFA, console reachable only from it,
                session recording, quarterly review
Owner:          Lab operations manager
Expires:        2027-03-31 (replace controller, project PRJ-88)
```

### Review cycle

A calendar lists every document, owner, approval date and next review. Triggers outside the calendar include a major incident, a merger, a new regulation or a new technology. Version history records what changed and who approved it. Retired documents are archived for audit.

## Common pitfalls

- **Mixing layers.** A policy full of commands becomes outdated quickly and confuses executives.
- **Policies nobody approved or read.** An unapproved document has no authority, and an unread one will not be followed.
- **No enforcement.** Rules without consequences or monitoring are wishes.
- **Permanent exceptions.** Set an expiry and compensating controls.
- **Treating guidelines as mandatory.** Guidelines are advice, and the exam expects you to know the difference.
- **Copying a template unchanged.** Policy must fit the organization's risk, culture and legal setting.

## Exam focus

- Sort a given statement into policy, standard, baseline, procedure or guideline.
- Know that senior management approves policy and is accountable for it.
- Recognize the value of tailoring a baseline and documenting deviations.
- Understand the policy lifecycle: need, draft, approve, communicate, enforce, review.
- Choose answers that tie documents to business goals and legal duties.

## Summary

- Policy states required intent. Standards, baselines and procedures make it specific. Guidelines advise.
- Management approves and enforces policy, and staff acknowledge it.
- Baselines give a minimum secure configuration that can be audited.
- Exceptions need risk acceptance, compensating controls and an end date.
- Review on a calendar and after triggers such as incidents or law changes.
- Keep the layers separate so each reader finds what they need.
