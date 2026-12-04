---
id: cdl-l-5.1b
exam: gcp-cdl
exam_version: "exam guide launched 2026-08-12"
objective_ids: [cdl-5.1]
lang: en
title: "\"Identity and security operations: authentication, authorization, auditing, IAM and SecOps terms\""
summary: "How authentication, authorization and auditing differ, how multi-factor authentication and 2-step verification work, how IAM grants least privilege, and the security operations words posture, threat intelligence and threat response."
origin: ai-draft
sources:
  - url: https://cloud.google.com/iam/docs/overview
    title: "IAM overview (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["IAM", "role", "principal"]
  - url: https://cloud.google.com/iam/docs/using-iam-securely
    title: "Use IAM securely (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["least privilege"]
  - url: https://cloud.google.com/logging/docs/audit
    title: "Cloud Audit Logs overview (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["Cloud Audit Logs", "Admin Activity"]
  - url: https://cloud.google.com/learn/what-is-zero-trust
    title: "What is zero trust security? (Google Cloud)"
    checked: 2026-11-24
    expect: ["zero trust"]
  - url: https://services.google.com/fh/files/misc/cloud_digital_leader_exam_guide_english.pdf
    title: "Cloud Digital Leader certification exam guide (Google Cloud, launched 2026-08-12)"
    checked: 2026-11-24
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

An auditor reviews a software company's Google Cloud setup and writes three findings. First, twelve engineers have the Owner role on the production project "because it was easier". Second, two former contractors still have accounts. Third, when the auditor asked who deleted a database backup last month, nobody could answer quickly. The CISO opens a remediation ticket: "Fix who can sign in, what they can do, and how we prove what happened."

Those three findings map exactly to the three ideas this lesson covers: **authentication**, **authorization** and **auditing**.

## What you need to know

### Authentication: who are you?

**Authentication** verifies the identity of a user or service. Passwords alone are weak, because they can be guessed, reused or stolen through phishing.

- **Multi-factor authentication (MFA)** requires two or more different kinds of evidence: something you know (a password), something you have (a phone or a security key) and something you are (a fingerprint).
- **2-step verification (2SV)** is Google's name for adding a second step after the password, such as a prompt on a phone, a code or a hardware security key. Security keys are the strongest option against phishing.

For the auditor's second finding, the fix starts here: remove the contractors' accounts and require 2SV for everyone else.

### Authorization: what may you do?

**Authorization** decides what an authenticated identity is allowed to do. In Google Cloud this is **Identity and Access Management (IAM)**.

IAM works with three pieces:

- A **principal**: who gets access, such as a user, a group or a service account (an identity used by an application).
- A **role**: a collection of permissions, such as "view Cloud Storage objects" or "administer Cloud SQL".
- A **resource**: what the access applies to, such as a project, a folder, a bucket or a database.

An **allow policy** binds principals to roles on a resource. Policies set on an organization or folder are inherited by the projects and resources below.

Role types:

| Role type | Example | When to use |
|---|---|---|
| Basic roles | Owner, Editor, Viewer | Very broad; avoid in production |
| Predefined roles | Cloud SQL Client, Storage Object Viewer | Most needs; managed by Google |
| Custom roles | A role with exactly the permissions you list | When predefined roles give too much |

**Least privilege** means granting the narrowest role on the smallest resource that lets someone do the job. Twelve Owners on production violates it. A better design gives most engineers Viewer plus specific predefined roles, and gives a small on-call group extra admin roles only when needed.

### Auditing: what happened?

**Auditing** records who did what, where and when, so you can investigate and prove compliance. On Google Cloud, **Cloud Audit Logs** record activity in Cloud Logging. Key types include:

- **Admin Activity** logs: changes to configuration or metadata, such as creating a VM or changing an IAM policy. Always on.
- **Data Access** logs: reads of configuration or data, and user-driven data changes. Often must be enabled, because they can be large.
- **System Event** logs: actions taken by Google systems, such as live migration of a VM.
- **Policy Denied** logs: requests refused because of a security policy.

With these logs, the backup deletion question becomes a two-minute search.

| Concept | Question it answers | Google Cloud example |
|---|---|---|
| Authentication | Who are you? | Google account sign-in with 2SV or a security key |
| Authorization | What can you do? | IAM role binding on a project |
| Auditing | What did you do? | Cloud Audit Logs entry in Cloud Logging |

### Zero trust in practice

In a **zero-trust** model, being on the corporate network does not grant access. Every request is checked using identity, device state and context. Google built this approach for its own staff (known as BeyondCorp). In Google Cloud, Identity-Aware Proxy applies it to applications, so users reach internal apps without a VPN after their identity and context are verified.

### Security operations (SecOps) terms

- **Security posture**: the overall strength of your security at a point in time: configurations, vulnerabilities, controls and risks. Tools such as Security Command Center measure and improve it.
- **Threat intelligence**: information about attackers, their methods and indicators (such as malicious IP addresses or file hashes) that helps you anticipate and detect attacks.
- **Threat response**: the actions taken when a threat is detected: investigate, contain, remove and recover, then learn from it.

## How it works in practice

The cloud team works through the audit findings.

```text
Finding 1: 12 Owners on prod
  remove roles/owner from individuals
  grant group eng-prod-viewers  -> roles/viewer
  grant group eng-oncall        -> specific predefined admin roles
  break-glass account: Owner, security key only, use is alerted
Finding 2: ex-contractors still active
  disable accounts; HR offboarding now triggers removal from all groups
  enforce 2-step verification for every account in the organization
Finding 3: who deleted the backup?
  query Cloud Audit Logs (Admin Activity) for the backup delete method
  result: principal, time, source IP found in under 2 minutes
  enable Data Access logs on production databases
Review: quarterly access review per group owner
```

### Why groups, not people

Granting roles to groups instead of individuals makes reviews simple: a group owner confirms membership each quarter, and leavers drop out of every grant when they leave the group.

### Measuring the result

At the follow-up audit, there is one break-glass Owner account protected with a security key, every human account uses 2SV, and audit evidence is produced in minutes. The security posture improved without slowing engineers down.

## Common pitfalls

- **Confusing authentication with authorization.** Signing in proves identity; it does not grant permissions.
- **Using basic roles in production.** Owner and Editor grant far more than most people need.
- **Granting access to individuals.** Use groups so access follows team membership.
- **Leaving Data Access logs off for sensitive data.** Without them, you cannot show who read the data.
- **Relying on SMS codes for admins.** Prefer security keys for privileged accounts.

## Exam focus

- Differentiate authentication, authorization and auditing, with examples.
- Explain MFA and 2-step verification and why they stop most account takeovers.
- Describe IAM principals, roles and resources, and how least privilege is applied.
- Define security posture, threat intelligence and threat response.

## Summary

- Authentication proves identity; MFA and 2SV make it strong.
- Authorization grants permissions; IAM binds principals to roles on resources.
- Auditing records actions; Cloud Audit Logs answer who did what and when.
- Least privilege: narrowest role, smallest scope, granted to groups.
- Zero trust verifies every request regardless of network location.
- SecOps terms: posture, threat intelligence, threat response.
