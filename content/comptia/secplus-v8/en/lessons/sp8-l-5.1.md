---
id: sp8-l-5.1
exam: secplus-v8
exam_version: "V8, launched 2026-11-17, retirement estimated 3 years after launch"
objective_ids: [sp8-5.1]
lang: en
title: "\"Governance, risk and compliance artifacts: policies, standards, procedures, guidelines and plans\""
summary: "The documents that run a security program, how they differ in authority and detail, and the policies the exam expects you to know."
origin: ai-draft
sources:
  - url: https://www.nist.gov/cyberframework
    title: "Cybersecurity Framework (NIST)"
    checked: 2026-11-24
    expect: ["Cybersecurity Framework"]
  - url: https://csrc.nist.gov/pubs/sp/800/53/r5/upd1/final
    title: "SP 800-53 Rev. 5, Security and Privacy Controls (NIST)"
    checked: 2026-11-24
    expect: ["controls"]
  - url: https://csrc.nist.gov/pubs/sp/800/34/r1/upd1/final
    title: "SP 800-34 Rev. 1, Contingency Planning Guide (NIST)"
    checked: 2026-11-24
    expect: ["contingency"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A fast-growing fintech startup has 400 employees and a single 60-page document called "IT Security Policy", last updated three years ago. It mixes board-level principles, password rules, step-by-step instructions for VPN setup and advice on choosing a laptop bag. Nobody reads it. A bank that wants to partner with the startup sends a due diligence questionnaire asking for its acceptable use policy, incident response plan, change management procedure and encryption standard. The new head of security must turn the single document into a proper set of artifacts in one month.

## What you need to know

### Why separate artifacts

Different documents serve different readers and change at different speeds. A policy approved by the board should be short and stable. A procedure for resetting MFA changes whenever the tool changes. Mixing them means either the board approves every tool update, or nothing is ever approved. Frameworks such as the NIST Cybersecurity Framework 2.0, with its Govern function, and the policy controls in SP 800-53 assume this layered structure.

### The hierarchy

| Artifact | Purpose | Mandatory? | Approved by | Example |
|---|---|---|---|---|
| Policy | States intent and rules at a high level | Yes | Board or executive | "All sensitive data is encrypted in transit and at rest" |
| Standard | Specific, measurable requirements that support a policy | Yes | Security leadership | "TLS 1.2 or higher; AES-256 for data at rest" |
| Procedure | Step-by-step instructions | Yes, for the task | Process owner | "How to enable disk encryption on a new laptop" |
| Guideline | Recommendations and good practice | No | Security team | "Tips for spotting phishing on mobile devices" |

### Policies to know

- **Acceptable use policy (AUP)**: what users may and may not do with company systems, email and internet.
- **Information security policy**: the overall commitment and principles.
- **Business continuity policy**: how the company keeps essential functions running during disruption.
- **Disaster recovery policy**: how IT systems are restored after a disaster. NIST SP 800-34 covers contingency planning that supports both.
- **Incident response policy**: who declares and handles incidents, and the duty to report.
- **Software development life cycle (SDLC) policy**: security requirements in design, coding, testing and release.
- **Change management policy**: how changes are requested, approved and recorded.

### Standards to know

- **Password standard**: length, blocklists, MFA requirements.
- **Access control standard**: least privilege, reviews, account types.
- **Physical security standard**: badges, visitor rules, secure areas.
- **Encryption standard**: approved algorithms, key lengths, key management.

### Procedures to know

- **Change management procedure**: the steps from request to closure.
- **Onboarding and offboarding**: accounts, devices, training, return of equipment.
- **Playbooks**: step-by-step response guides for specific incident types, such as phishing or ransomware.

### External considerations

Artifacts must reflect the outside world: **regulatory** requirements (financial supervisors, data protection authorities), **legal** obligations, **industry** standards (card payment rules), and **local or regional**, **national** and **global** laws that apply where the company operates or where its customers live.

### Monitoring and revision

Every artifact needs an owner, a review date and a version history. Review at least yearly and after major changes: a new law, a merger, a serious incident, or a new technology.

### Governance structures and roles

- **Boards** approve policy and risk appetite. **Committees** (such as a security steering committee) oversee the program. **Government entities** set rules for regulated sectors.
- **Centralized** governance makes decisions in one place, which is consistent but can be slow. **Decentralized** governance lets business units decide, which is faster but uneven.
- **Roles** for data: owners, controllers, processors, custodians and stewards, as covered in the data protection lesson.

### Writing artifacts people follow

A policy that nobody understands does not change behavior. Keep policies short and in plain language, with one idea per statement. Say who the policy applies to, what is required and what happens if it is broken. Link each policy to its standards and procedures, so readers can find the details. Publish the set in one place that staff can search, and record who has read and accepted the acceptable use policy. Track exceptions in a register: who asked, which rule, why, which compensating control, who approved and when it expires. Auditors look for this register, because it shows that rules are applied consciously rather than ignored.

### Mapping artifacts to frameworks

Many organizations map their artifacts to a framework so they can answer questionnaires and audits quickly. A single table lists each framework requirement, such as a CSF 2.0 outcome or an SP 800-53 control, and the policy, standard or procedure that covers it, with the evidence that proves it. Gaps in the table show where a new artifact or control is needed. When the bank's questionnaire arrives, most answers come straight from this mapping.

## How it works in practice

The head of security splits the old document:

```text
New document set (v1.0)
POL-01 Information Security Policy (4 pages, board approval)
POL-02 Acceptable Use Policy (3 pages, signed by all staff at onboarding)
POL-03 Incident Response Policy      POL-04 Change Management Policy
POL-05 Business Continuity & DR Policy  POL-06 Secure SDLC Policy
STD-01 Password & Authentication Standard   STD-02 Encryption Standard
STD-03 Access Control Standard             STD-04 Physical Security Standard
PRC-01 Change Management Procedure  PRC-02 Joiner/Mover/Leaver Procedure
PB-01  Phishing Playbook            PB-02  Ransomware Playbook
GDL-01 Secure Remote Work Guidelines (laptop bags go here)
Each: owner, version, approval date, next review date, mapping to bank questionnaire
```

### Tracing a requirement through the layers

The bank asks how data is protected in transit. The answer shows the chain: POL-01 says sensitive data is encrypted in transit. STD-02 says TLS 1.2 or higher with approved cipher suites. PRC procedures for the load balancer and the API gateway show how it is configured. Evidence from a TLS scan proves it is in place. Each layer supports the one above it.

### Keeping it alive

A compliance calendar lists every artifact's review date. Policy reviews go to the executive committee each spring. Standards are reviewed by the security team every six months, or sooner when a technology changes.

## Common pitfalls

- **Putting technical detail in policies.** Policies state intent. Standards and procedures hold the details.
- **Treating guidelines as mandatory.** Guidelines advise. If something must be done, make it a standard.
- **No owner or review date.** Artifacts go stale and auditors notice.
- **Writing for auditors only.** Staff must be able to understand and follow the rules.
- **Ignoring external requirements.** Map artifacts to laws and contracts that apply.

## Exam focus

- Distinguish policies, standards, procedures and guidelines by purpose and authority.
- Identify common policies (AUP, incident response, BC/DR, SDLC, change management) from a description.
- Recognize external considerations that shape artifacts.
- Compare centralized and decentralized governance, and the roles of boards and committees.

## Summary

- Policies state intent, standards make it measurable, procedures give steps, guidelines advise.
- Common policies cover acceptable use, security, continuity, recovery, incidents, SDLC and change.
- External laws, regulations and industry rules shape every artifact.
- Each artifact needs an owner, a version and a review date.
- Governance can be centralized or decentralized, overseen by boards and committees.
