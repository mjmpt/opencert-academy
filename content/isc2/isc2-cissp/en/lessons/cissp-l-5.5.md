---
id: cissp-l-5.5
exam: isc2-cissp
exam_version: "Exam outline effective 2024-04-15"
objective_ids: [cissp-5.5]
lang: en
title: "Manage the identity and access provisioning lifecycle"
summary: "Joiners, movers and leavers driven by authoritative sources, account access reviews, privilege creep, privilege escalation control with PAM and JIT, service accounts and role definitions."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/glossary/term/privileged_account
    title: "Privileged account (NIST CSRC glossary)"
    checked: 2026-11-25
    expect: ["privileged"]
  - url: https://csrc.nist.gov/glossary/term/least_privilege
    title: "Least privilege (NIST CSRC glossary)"
    checked: 2026-11-25
    expect: ["least privilege"]
  - url: https://csrc.nist.gov/glossary/term/just_in_time
    title: "Just-in-time (NIST CSRC glossary)"
    checked: 2026-11-25
    expect: ["just"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
An external auditor tests segregation of duties at a distribution company. She finds an employee who moved from accounts payable to treasury two years ago. The employee still holds the payables role, which can create and edit suppliers, and now also has the treasury role, which can release payments. One person can create a fake supplier and pay it. Nobody did anything wrong on purpose: the mover process added the new access and never removed the old. The auditor also finds 40 service accounts with no owner and a domain admin account shared by three people. The CIO asks for a lifecycle redesign that fixes all three findings.
:::

## What you need to know

### The identity lifecycle

Identity and access management follows people and systems through their whole life with the organization. The common short form is **joiner, mover, leaver**.

| Stage | Trigger | Key actions |
|---|---|---|
| Joiner (provisioning) | New hire or contractor record in HR or vendor system | Create identity, assign baseline access by role, approval by manager and data owner for anything more |
| Mover (change) | Job change, team change, promotion | Grant new access and remove old access at the same time; re-check separation of duties |
| Leaver (deprovisioning) | Termination, contract end | Disable accounts, revoke tokens, certificates, keys and badges; transfer data ownership; recover devices |

The lifecycle should be **driven by an authoritative source**, usually the HR system, so changes happen because the record changed, not because someone remembered to file a ticket.

### Leavers in detail

Normal leavers are disabled at the end of their last day. **Hostile** or high-risk terminations are disabled during the termination meeting or just before it. Disable first and delete later, so that audit trails and data ownership can be handled. Revocation must include remote access, cloud and SaaS accounts, API keys created by the person, and shared credentials they knew, which must be rotated.

### Privilege creep

**Privilege creep** (or access accumulation) is the gradual gain of rights beyond current need, usually through moves without removal and through temporary access that never expires. It violates least privilege and creates separation of duties conflicts, as in the scenario.

### Account access reviews

Periodic reviews, also called recertification or attestation, ask owners to confirm that each account and entitlement is still needed.

- User accounts: reviewed by managers or data owners, often quarterly or semi-annually.
- Privileged accounts: reviewed more often and by a second line, such as security.
- Service and system accounts: reviewed by their named owners.

Good reviews show the reviewer what each entitlement means in plain words, highlight changes and conflicts, and remove access automatically when the reviewer says no or does not answer. Rubber-stamping, where reviewers approve everything, is the main failure mode.

### Privileged access management

Privileged accounts can change systems, read all data or disable controls. Controls:

- **Separate admin accounts** from daily user accounts.
- **Privileged access management (PAM)**: credentials stored in a vault, checked out per task, rotated after use, with session recording.
- **Just-in-time (JIT) elevation**: rights granted for a limited time on approval, then removed automatically.
- **Sudo and delegation** on Linux and Unix with per-command rules and logging.
- No shared admin accounts; if a shared account is unavoidable, checkout through PAM gives individual accountability.

### Service accounts

Service accounts run applications and scheduled tasks. They often have high rights and no human watching. Controls: a named owner, no interactive login, least privilege, managed identities or automatically rotated secrets, monitoring for unusual use, and inclusion in reviews.

### Role definitions and separation of duties

Roles must be defined with their permissions, an owner and a list of **toxic combinations**: pairs of rights that should never be held by one person, such as create supplier and release payment. The identity system checks for these combinations at assignment and during reviews.

### Emergency and break-glass accounts

Every organization needs a small number of emergency accounts for the day the identity provider or PAM system fails. These accounts are an exception to normal lifecycle rules, so they need their own controls: very few of them, long random passwords split between custodians or stored in a sealed vault, no daily use, alerts on every sign-in, and a test of the procedure at least once a year. After any use, the password is changed and the event is reviewed.

### Evidence for auditors

Auditors ask for proof, not descriptions. Keep the approval record for each access grant, the review results with reviewer names and dates, the removal records for leavers and movers, and the PAM session logs for privileged work. A lifecycle that works but leaves no evidence still fails the audit.

## How it works in practice

### The redesign

```text
Joiner:  HR record -> identity platform -> baseline role by job code;
         extra access requests need manager + data owner approval
Mover:   job code change -> new role granted, old role scheduled for removal in 14 days
         (handover window), SoD check blocks payables + treasury on one person
Leaver:  HR termination -> accounts disabled same hour; badge, VPN, SaaS via SCIM;
         API keys revoked; shared secrets the person knew are rotated
Reviews: managers quarterly for user access; security monthly for privileged accounts;
         unanswered review items removed automatically after 10 days
Admins:  domain admin shared account removed; three named admin accounts with
         JIT elevation through PAM, sessions recorded
Service: 40 orphaned service accounts assigned owners or disabled; secrets rotated
         and moved to the vault; interactive logon denied
```

### Measuring the result

| Metric | Before | Target |
|---|---|---|
| Leavers disabled within one hour | 60% | 99% |
| Movers with old access removed within 14 days | Unknown | 95% |
| Service accounts with named owner | 0 of 40 | 100% |
| SoD conflicts open | 12 | 0, or documented exception with compensating control |

:::predict An employee changes from accounts payable to treasury, and the new role grants payment release before the old role is removed. What should the access owner require?
Run the separation-of-duties check before the new grant becomes effective, and remove the accounts payable permissions as part of the same controlled move. The employee should not retain both capabilities during a routine handover simply because the systems update at different times. If business operations need a short transition, the manager and control owner should approve a dated exception with a named reviewer and compensating oversight. The identity workflow should track each target system’s completion, not just the central directory change. Keep the request, approvals, conflict check, provisioning results, and removal evidence together. A periodic access review can find stale rights, but it does not replace prompt mover processing. If the new role is delayed because of a conflict, route the case to the owner who can decide whether to redesign the duties or approve a constrained exception. At the end date, automatically remove the exception and verify the old permission is absent. This preserves accountability while preventing privilege accumulation across job changes.
:::

:::warning Common pitfalls
- **Adding access on move without removing old access.** It is the main source of privilege creep.
- **Deleting accounts immediately at leave.** Disable first so audit trails and data transfer are possible.
- **Rubber-stamp reviews.** Make reviews readable, focused and enforced.
- **Shared admin accounts.** They remove accountability; use named accounts and PAM.
- **Orphaned service accounts.** Every service account needs an owner.
- **Ignoring non-HR identities.** Contractors, vendors and bots need lifecycle rules too.
:::

:::exam-lens Exam focus
- Describe joiner, mover and leaver processes and their controls.
- Explain privilege creep and how mover processes and reviews prevent it.
- Design account access reviews for user, privileged and service accounts.
- Apply PAM, JIT elevation and separation of duties to privileged access.
- Manage service accounts securely.
:::

## Summary

- Drive the lifecycle from authoritative sources: HR for staff, vendor systems for contractors.
- Movers must lose old access when they gain new access.
- Leavers are disabled promptly, hostile leavers before or at notification.
- Reviews recertify access; privileged accounts are reviewed more often.
- PAM, separate admin accounts and JIT elevation control privilege.
- Service accounts need owners, least privilege and managed secrets.
