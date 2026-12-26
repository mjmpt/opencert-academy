---
id: cissp-l-7.4
exam: isc2-cissp
exam_version: "Exam outline effective 2024-04-15"
objective_ids: [cissp-7.4]
lang: en
title: "Apply foundational security operations concepts"
summary: "Need to know, least privilege, separation of duties and responsibilities, privileged account management, job rotation, mandatory vacations, and service level agreements, applied to daily operations."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/glossary/term/need_to_know
    title: "Need-to-know (NIST CSRC glossary)"
    checked: 2026-11-25
    expect: ["need-to-know"]
  - url: https://csrc.nist.gov/glossary/term/separation_of_duty
    title: "Separation of duty (NIST CSRC glossary)"
    checked: 2026-11-25
    expect: ["separation"]
  - url: https://csrc.nist.gov/glossary/term/service_level_agreement
    title: "Service level agreement (NIST CSRC glossary)"
    checked: 2026-11-25
    expect: ["service level agreement"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A regional bank discovers that a long-serving IT administrator has been quietly reading executives' email for years. He was the only person who administered the mail system, never took more than two days of leave, approved his own changes and held domain admin rights "because it was easier". When he finally took a two-week holiday for a family wedding, his replacement noticed a forwarding rule that copied the CEO's inbox to a hidden mailbox. The board asks what basic operational controls were missing. The answer lists most of the foundational concepts of security operations.
:::

## What you need to know

### Need to know

**Need to know** limits access to information to what a person requires for their current duties, even if their clearance or role would allow more. A mail administrator needs to run the mail system, not read the CEO's messages. Need to know is enforced through access design, monitoring and, for sensitive content, technical controls such as encryption that administrators cannot bypass.

### Least privilege

**Least privilege** gives users, processes and systems only the permissions they need to perform their tasks, and only for as long as needed. In operations this means separate admin accounts, scoped admin roles (mail admin is not domain admin), just-in-time elevation and regular removal of unused rights.

### Separation of duties and responsibilities

**Separation of duties (SoD)** divides a sensitive task so that no single person can complete it alone, reducing the chance of fraud and error. Examples: one person requests a change, another approves it; one creates a supplier, another approves payments; one writes code, another deploys it. A related idea, **two-person control** (dual control), requires two people to act together, such as two keys for a vault or two approvals for a large transfer. SoD only works if **collusion** is harder than acting alone, so monitoring and rotation support it.

### Privileged account management

Privileged accounts can change systems and read data. Controls include an inventory of privileged accounts, separate admin identities, vaulting and rotation of credentials, session recording, just-in-time elevation and frequent review. Privileged activity is logged to a system the privileged users cannot alter.

### Job rotation and mandatory vacations

**Job rotation** moves people between roles periodically. It reduces dependence on one person, spreads knowledge and makes long-running fraud harder, because a successor may notice irregularities. **Mandatory vacations** require people in sensitive roles to take consecutive time off, often one or two weeks, during which someone else does their job. Fraud schemes that need daily attention are often discovered during these absences, exactly as in the scenario.

### Service level agreements

A **service level agreement (SLA)** is a contract or agreement that defines the expected level of service between a provider and a customer, with measurable targets such as availability, response times and incident resolution times, and consequences when targets are missed. Related terms: an **operational level agreement (OLA)** between internal teams, and **underpinning contracts** with suppliers. For security operations, SLAs cover items such as time to respond to security incidents, patch deadlines, log retention and breach notification by suppliers.

### How the concepts fit together

| Concept | Risk it reduces | Example control |
|---|---|---|
| Need to know | Unnecessary data exposure | Mailbox access only through approved, logged process |
| Least privilege | Misuse and attack impact | Scoped admin roles, JIT elevation |
| Separation of duties | Fraud and undetected error | Change requester and approver are different people |
| Privileged account management | Abuse of powerful accounts | Vault, session recording, review |
| Job rotation | Single points of knowledge and hidden fraud | Planned rotation every 12 to 24 months |
| Mandatory vacations | Ongoing concealed fraud | Two consecutive weeks of leave per year |
| SLAs | Unclear expectations with providers | Incident response and notification targets |

### Operating these concepts in a small team

Small organizations often say separation of duties is impossible with three IT staff. It is harder, but not impossible. Use compensating controls: a manager or an outside provider reviews logs of privileged activity, changes need a second person's approval even if that person is not technical, and critical actions such as payment changes need two people from the business. Automation also helps, because a deployment pipeline can enforce that nobody pushes code without a peer review.

## How it works in practice

### The bank's corrective plan

```text
1. Remove standing domain admin from the mail administrator; create a scoped
   mail admin role; domain admin only via JIT with approval.
2. Mailbox access to other users' mail only through a logged request approved
   by legal or HR; alerts on new forwarding rules to hidden or external mailboxes.
3. Changes to mail system: requester and approver must be different people
   (enforced in the ticketing tool).
4. Second trained mail administrator; job rotation plan for infrastructure roles.
5. Mandatory two consecutive weeks of leave for privileged IT staff and finance
   staff with payment authority; access suspended during leave.
6. PAM vault and session recording for all admin sessions; monthly review by
   security, not by the admins themselves.
7. SLA with the managed mail provider updated: breach notification within 24 h,
   admin activity logs delivered to the bank's SIEM.
```

### Checking the controls work

Internal audit samples changes to confirm different requester and approver, reviews leave records for mandatory vacation compliance, and checks that forwarding rule alerts reach the SOC.

:::predict A small IT team has one mail administrator with broad standing rights, and the same administrator can request and approve changes. Which control should management implement first to reduce immediate exposure?
Management should remove unnecessary standing privileges and require a separate approver for sensitive changes. The mail administrator can use a scoped role for routine work and request time-limited elevation for a task that needs more authority. A manager can approve the change even without deep technical expertise by checking its purpose, scope, timing, and rollback plan. Privileged actions should be logged where the administrator cannot alter the record, then reviewed by an independent person. Job rotation and mandatory leave help expose hidden dependencies over time, but they do not replace least privilege or independent approval today. The team should document an emergency path with a second reviewer after the event, so urgency does not become a routine bypass. For a weekend maintenance request, name a second manager who can approve the change and a reviewer who can compare the activity record with the ticket. Document the expiry of temporary access and confirm it after the window closes.
:::

:::warning Common pitfalls
- **Granting broad admin rights for convenience.** Scope roles and raise rights only when needed.
- **One person who knows and controls everything.** Creates both a fraud risk and an availability risk.
- **Mandatory vacations without suspending access.** If the person still logs in daily, concealment continues.
- **Separation of duties that the tools do not enforce.** Policy alone is easy to bypass.
- **Admins reviewing their own activity.** Review must be independent.
- **SLAs without security terms.** Include notification, response and evidence obligations.
:::

:::exam-lens Exam focus
- Distinguish need to know from least privilege.
- Apply separation of duties and two-person control to a process.
- Explain how job rotation and mandatory vacations detect fraud.
- Describe privileged account management controls.
- Explain SLAs, OLAs and the security terms they should include.
:::

## Summary

- Need to know limits information; least privilege limits permissions and time.
- Separation of duties stops one person completing a sensitive task alone.
- Privileged accounts need inventory, vaulting, JIT, recording and independent review.
- Job rotation and mandatory vacations expose hidden fraud and reduce key person risk.
- SLAs set measurable service and security expectations with providers.
- Enforce these concepts in tools and verify them through audit.
