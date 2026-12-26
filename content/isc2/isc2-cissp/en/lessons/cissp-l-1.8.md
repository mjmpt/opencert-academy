---
id: cissp-l-1.8
exam: isc2-cissp
exam_version: "Exam outline effective 2024-04-15"
objective_ids: [cissp-1.8]
lang: en
title: "Personnel security: screening, agreements, onboarding, transfers, termination and third parties"
summary: "Controls across the employee lifecycle, from background checks to exit, plus vendor and contractor agreements."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/glossary/term/separation_of_duty
    title: "Separation of duty, glossary (NIST CSRC)"
    checked: 2026-11-23
    expect: ["separation of duty"]
  - url: https://csrc.nist.gov/glossary/term/insider_threat
    title: "Insider threat, glossary (NIST CSRC)"
    checked: 2026-11-23
    expect: ["insider threat"]
  - url: https://csrc.nist.gov/glossary/term/personnel_security
    title: "Personnel security (NIST CSRC glossary)"
    checked: 2026-11-23
    expect: ["personnel"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A bank hires a database administrator through a staffing agency. In week two he is moved to a project that gives him production access, and nobody checks whether the agency's screening matches the bank's standard. Six months later he is moved to another team but keeps the old project's privileges. A year on, he resigns on bad terms on a Friday afternoon and is allowed to work until the end of the day while still holding admin rights. On Monday morning, a set of customer records is missing. HR, IT and security each thought another team owned the handover. The security manager is asked to build controls that cover the whole life of a person's relationship with the organization.
:::

## What you need to know

### People are part of the control environment

Many serious incidents involve insiders, either through malice, error or compromised accounts. Personnel security manages the risk that comes from hiring, assigning and releasing people. It works in partnership with HR and legal. Security does not run background checks itself but defines the requirements and verifies they are met.

### Candidate screening and hiring

- **Background checks** scaled to the sensitivity of the role: identity, employment history, education, criminal record where law permits, credit checks for financial roles, security clearances for government work.
- Laws limit what you may check and how, so work with HR and legal. Checks should be consistent and documented.
- **Agreements** signed at hire: employment agreement with security duties, acceptable use policy, nondisclosure agreement (NDA), intellectual property assignment, and where appropriate noncompete terms.
- **Job descriptions** that state security responsibilities and the sensitivity of the position.

### Onboarding

New staff receive a defined set of access based on role, a security briefing, policy acknowledgment and training before they touch sensitive systems. Accounts are created through a controlled process that follows the least privilege principle. Probation periods give a chance to review conduct.

### During employment

- **Least privilege and need to know** keep access tied to the job.
- **Separation of duties** ensures that no single person can complete a sensitive process alone, such as creating and approving a payment.
- **Job rotation and mandatory vacation** expose fraud, because someone else sees the work. They also reduce dependence on a single person.
- **Dual control** requires two people to act together, such as two key holders for a vault or a cryptographic key ceremony.
- **Periodic access reviews** check that permissions still match roles.
- **Monitoring** within legal and policy limits, with notices that staff accept.
- **Awareness and accountability** through training and consistent enforcement of consequences.

### Transfers

When people change roles their old privileges should be removed, not accumulated. Privilege creep is the slow growth of access across jobs. A transfer triggers a review. The new access is requested through normal approval for the new role.

### Termination

Termination can be voluntary or involuntary. The goals are to protect assets, preserve evidence and treat people with respect.

- Coordinate HR, IT, security and the manager in advance.
- Disable accounts and revoke tokens, badges and remote access at the time of notice for high-risk departures, or at the end of the last day for normal ones.
- Recover devices, keys and cards, and wipe or reissue them.
- Remind the person of continuing obligations such as the NDA.
- Conduct an exit interview, and review recent activity for risky behavior where policy allows.
- Update ownership of data, shared mailboxes and service accounts the person managed.

### Third parties and contractors

Contractors, consultants, agency staff and vendor personnel need equal care. Contracts should require screening to your standard, security terms, limits on subcontracting, return of assets and an end date. Access for third parties is time-limited, logged and reviewed, and they have a named internal sponsor who is accountable.

### Compliance and consequences

Policy violations lead to a defined process of warnings, suspension or dismissal. Sanctions must be consistent across levels. Whistleblower and anonymous reporting channels give staff a safe way to report concerns.

### Privacy

Personnel data is itself sensitive. Limit who sees background check results, store them securely and keep them only as long as the law and policy allow.

## How it works in practice

### Closing the gaps in the bank's process

Draw the lifecycle and assign an owner to each handoff.

| Stage | Control | Owner | Evidence |
|---|---|---|---|
| Pre-hire | Screening to bank standard, including agency staff | HR, vendor manager | Screening certificate on file |
| Onboarding | Role-based access request, NDA, training | Line manager, IT | Ticket, signed documents |
| Transfer | Privilege review and removal of old access | Line manager, IAM team | Access review record |
| Ongoing | Quarterly access review, mandatory two weeks leave for sensitive roles | Data owners, HR | Review sign-off, leave records |
| Termination | Same-hour revocation for high-risk roles | HR, IAM team | Revocation log timestamp |
| Post-exit | Asset return, mailbox forward, evidence review | IT, security | Asset checklist |

### A termination checklist for a high-risk leaver

```
T-1 day   HR and security agree timing; manager briefed in confidence
T-0 09:00 Meeting held; accounts disabled during the meeting
T-0 09:10 VPN, SSO sessions and API tokens revoked; badge disabled
T-0 09:30 Escort to collect personal items; laptop and phone collected
T-0 10:00 Shared credentials the person knew are rotated
T+1 day   Mailbox delegated to manager; logs for last 30 days reviewed
T+7 days  Confirmation that no residual access remains in any system
```

### Detecting privilege creep

An access review exports each user's permissions, compares them to the role template and flags extras. The DBA in the scenario would show the old project role plus the new team role, and the review would remove the old one.

:::predict A contractor transfers from help desk work to database support, but the old ticketing role remains active. What should the manager do before the new duties begin?
Review the new role with the manager, remove access no longer needed, approve only the database permissions required, and record the change. Verify the contractor's screening and agreement meet the role's requirements. A transfer is an access change that needs review, not just an additional group assignment.
:::
```oca-lab
{
  "id": "cissp-1-8-personnel-transfer",
  "type": "branch",
  "title": "Review access during a role transfer",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "A contractor moves from help desk to database support and still has the old ticketing permissions. What should the manager request?",
      "choices": [
        {
          "label": "Keep the old access and add broad database administration rights.",
          "verdict": "avoid",
          "outcome": "The contractor accumulates privileges unrelated to the new role.",
          "explain": "Adding access without removing obsolete rights violates least privilege."
        },
        {
          "label": "Review the new duties, remove unneeded access and approve the minimum database role.",
          "verdict": "best",
          "outcome": "Permissions match the contractor's current responsibilities.",
          "explain": "A transfer requires access reassessment and a documented role change.",
          "next": "second"
        }
      ]
    },
    "second": {
      "prompt": "The agency confirms identity screening but cannot confirm the contractor signed the current confidentiality terms. What should happen before privileged access?",
      "choices": [
        {
          "label": "Verify required screening and agreements with HR or procurement, then proceed through approval.",
          "verdict": "best",
          "outcome": "Personnel conditions are confirmed before elevated access is granted.",
          "explain": "Third-party personnel must meet the organization's role-based requirements."
        },
        {
          "label": "Grant access because the agency supplied the worker.",
          "verdict": "avoid",
          "outcome": "A required personnel control remains unverified.",
          "explain": "Supplier involvement does not transfer the organization's accountability."
        }
      ]
    }
  }
}
```
### Transfer control record

The manager opens a role-change request that names the contractor, former role, new role, sponsor and effective date. The help-desk group is removed, database duties are mapped to a limited access profile, and the database owner approves the request. HR or procurement confirms that the screening and signed terms cover the new sensitivity. IT applies the change and records completion; the manager verifies that old access is gone. This creates a clear handoff between business authorization, personnel checks and technical execution.

:::warning Common pitfalls
- **Treating contractors differently.** They often hold privileged access with weaker screening.
- **Delaying account removal for departures.** Hours of delay can matter for a hostile exit.
- **Accumulated privileges.** Transfers without cleanup create powerful accounts nobody noticed.
- **Screening once and never again.** Sensitive roles may need periodic re-checks within legal limits.
- **Ignoring shared and service accounts a leaver knew.** Rotate them.
- **Security acting alone.** HR and legal must be involved in screening, sanctions and monitoring.
:::

:::exam-lens Exam focus
- Match controls to lifecycle stages: screening, onboarding, transfer, termination.
- Explain separation of duties, dual control, job rotation and mandatory vacation and what each prevents.
- Pick the answer that removes access promptly and coordinates with HR for terminations.
- Apply third-party personnel rules with sponsors, screening and time limits.
- Recognize NDAs, acceptable use agreements and sanctions as part of the control set.
:::

## Summary

- Personnel security covers the whole relationship: hire, join, move, leave and third parties.
- Screening and agreements are scaled to the role and constrained by law.
- Separation of duties, rotation and dual control reduce fraud and error.
- Transfers need privilege cleanup to avoid creep.
- Terminations need coordinated, timely access removal and asset recovery.
- Contractors and vendor staff are in scope and need an accountable sponsor.
