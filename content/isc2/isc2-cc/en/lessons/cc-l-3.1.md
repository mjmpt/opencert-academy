---
id: cc-l-3.1
exam: isc2-cc
exam_version: "exam outline effective 2026-09-01"
objective_ids: [cc-3.1]
lang: en
title: "Identity life cycle: joiners, movers, leavers and access reviews"
summary: "How an identity is created, proofed, provisioned, changed and removed across its life (joiner, mover, leaver), how privileged and service accounts are handled, and why periodic access reviews catch the access that processes miss."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/glossary/term/identity_proofing
    title: "Identity proofing (NIST CSRC glossary)"
    checked: 2026-11-24
    expect: ["identity proofing"]
  - url: https://csrc.nist.gov/glossary/term/provisioning
    title: "Provisioning (NIST CSRC glossary)"
    checked: 2026-11-24
    expect: ["provisioning"]
  - url: https://csrc.nist.gov/pubs/sp/800/63/4/final
    title: "SP 800-63-4, Digital Identity Guidelines (NIST)"
    checked: 2026-11-24
    expect: ["digital identity"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Department transfer leaves contractor with stale admin rights
A hospital's internal audit samples 50 user accounts. Seven belong to people who left months ago, including a contractor whose VPN account was used last week. A nurse who moved from the emergency department to radiology still has full access to emergency patient records. And nobody can say who owns an account called "svc_lab_export" with domain admin rights. The CIO asks the identity team to fix the identity life cycle end to end before the external audit in three months.
:::

## Manage joiner, mover, leaver, and access review stages

### What an identity life cycle is

An **identity** represents a person, device or service in an organization's systems. It has a life cycle: it is created, used, changed and eventually removed. **Identity and access management (IAM)** governs this life cycle so that each identity has the right access at the right time, and no more.

The life cycle is often summarized as **joiner, mover, leaver (JML)**.

### Joiner: creating an identity

1. **Request and approval**: HR or a manager raises a request based on a real hiring or contract event.
2. **Identity proofing**: confirming that the person is who they claim to be, for example by checking a government ID document during onboarding. NIST's digital identity guidelines describe levels of assurance for proofing.
3. **Registration and credential issue**: create the account with a unique identifier, issue credentials (password, MFA enrollment, badge, smart card).
4. **Provisioning**: grant access to the systems and data needed for the role. NIST describes provisioning as creating and assigning access rights. Good practice is to provision through **roles** (for example "Radiology nurse") rather than copying another person's access.

The principle of **least privilege** applies from day one: give only what the role needs.

### Mover: changing roles

When someone changes job, team or location:

- Grant the access the new role needs.
- **Remove access the new role does not need.** This step is often forgotten, so long-serving staff collect access over years, a problem called **privilege creep** or access accumulation.
- Changes should be triggered by HR events, not by the employee remembering to ask.

### Leaver: removing access

When someone leaves:

- **Disable accounts promptly**, ideally at the exact time of departure, and immediately for involuntary terminations.
- Revoke remote access, VPN certificates, tokens and badges.
- Transfer ownership of files and mailboxes as policy requires.
- **Delete** accounts later according to retention rules, after any data needed for records or legal reasons is preserved.

Contractors, temporary staff and interns need **end dates** set at creation so their accounts expire automatically.

### Privileged accounts

**Privileged accounts**, such as domain administrators, database administrators and root accounts, can change systems and security settings. They need extra care:

- Separate admin accounts from everyday accounts (the admin does email with a normal account).
- Strong MFA on every privileged sign-in.
- **Just-in-time** access: rights granted only for the time needed, then removed.
- Logging and review of privileged activity.
- **Privileged access management (PAM)** tools to vault passwords and record sessions.

### Service and non-human accounts

Applications, scripts and devices also have identities: service accounts, API keys, certificates, bots and AI agents. They often have broad access and no human owner, so they must have:

- A **named owner** responsible for them.
- Only the permissions the service needs.
- Credentials stored securely and rotated.
- Regular review, and removal when the service is retired.

### Access reviews (recertification)

Even with good processes, access drifts. **Periodic access reviews** ask managers or data owners to confirm, for each person, that their access is still needed. Typical cycles are quarterly for privileged and sensitive access and yearly for the rest. Anything not confirmed is removed. Reviews produce **evidence** for auditors.

### Automation

An **identity governance** tool can connect HR systems to directories and applications so that hires, moves and departures trigger account changes automatically. Automation reduces delays and forgotten steps, which are the main causes of orphaned accounts.

### Account types to track

The inventory of identities should include every type, because each one has its own life cycle:

- **Standard user accounts** for employees.
- **Privileged accounts** for administrators.
- **Guest and external accounts** for partners and contractors, with end dates.
- **Shared accounts**, which should be avoided because they break accountability; where they are unavoidable (such as an emergency break-glass account), they are vaulted and every use is logged.
- **Service accounts, API keys and certificates** used by applications.
- **AI agents and bots** that act on behalf of users or systems.

A quarterly report of each type, with counts and owners, quickly shows growth that nobody planned.

## Prevent privilege creep across human and non-human identities

The identity team's plan:

```text
Joiner
  - HR system is the source of truth; new hire event creates account
  - Identity proofing at onboarding desk (photo ID checked, recorded)
  - Role-based access packages: "ED nurse", "Radiology nurse", "Lab tech"
Mover
  - HR job change event: add new role package, remove old one after 14 days
Leaver
  - HR termination event: disable account, VPN and badge within 1 hour
  - Contractors: end date mandatory; accounts expire automatically
Privileged
  - Separate admin accounts, MFA, PAM vault, quarterly review
Service accounts
  - Inventory; owner assigned; svc_lab_export reduced from domain admin
    to read access on the lab export share
Access reviews
  - Quarterly for clinical systems and admins; yearly for others
```

### Cleaning up the past

Before automation goes live, the team runs a one-time cleanup. They compare every active account with the HR list. 312 accounts have no matching current employee. After checks with managers, 280 are disabled, and 32 are found to be service accounts that get owners. The former contractor's VPN login is reported to the incident team.

### What the auditors see

At the external audit, the team shows the HR-driven workflow, the cleanup report and the first quarterly access review with manager sign-offs. A sample of ten leavers shows all accounts disabled within an hour of departure.

Extend identity life cycle reviews to non-human accounts, including service principals, API tokens, and automation bots that connect to AI models or data warehouses. Each non-human identity needs a named human owner, a documented business purpose, and a scheduled credential rotation date. During periodic access reviews, require managers to confirm whether permissions are still actively used rather than approving legacy entitlements by default. Promptly disabling dormant accounts and revoking expired tokens closes a common entry path while keeping audit evidence clean for compliance reviews.

:::predict An employee moves from Finance to Marketing. What should happen to their Finance privileges during the transition?
Finance privileges that are no longer needed for the new role should be promptly revoked when Marketing access is provisioned, preventing privilege creep.
:::

:::warning Avoid adding new role permissions without removing old ones
- **Copying a colleague's access** for a new joiner, which spreads excess rights.
- **Forgetting to remove old access** when people move.
- **Slow leaver processing**, especially for contractors.
- **Service accounts with no owner** and admin rights.
- **Treating access reviews as a rubber stamp.**
:::

:::exam-lens Spot lifecycle gaps during role changes and offboarding
- Describe the identity life cycle: proofing, provisioning, changes, deprovisioning.
- Explain joiner, mover, leaver and privilege creep.
- Describe controls for privileged and service accounts.
- Explain the purpose of periodic access reviews.

Key takeaways:

- Identities are created, proofed, provisioned, changed and removed.
- Least privilege applies from the first day.
- Movers must lose old access; leavers must be disabled promptly.
- Privileged and service accounts need owners, MFA, limits and review.
- Access reviews and HR-driven automation keep access accurate.
:::
