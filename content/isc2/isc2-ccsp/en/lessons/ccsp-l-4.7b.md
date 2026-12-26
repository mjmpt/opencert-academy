---
id: ccsp-l-4.7b
exam: isc2-ccsp
exam_version: "Exam outline effective 2026-08-01"
objective_ids: [ccsp-4.7]
lang: en
title: "Authorization models, secrets and privileged access in cloud applications"
summary: "How to authorize users and services in cloud applications: role-based and attribute-based access control, least privilege, service identities and secrets management, privileged access management and just-in-time access."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/pubs/sp/800/210/final
    title: "NIST SP 800-210, General Access Control Guidance for Cloud Systems"
    checked: 2026-11-24
    expect: ["access control"]
  - url: https://csrc.nist.gov/glossary/term/least_privilege
    title: "Least privilege (NIST CSRC glossary)"
    checked: 2026-11-24
    expect: ["least privilege"]
  - url: https://csrc.nist.gov/pubs/sp/800/207/final
    title: "NIST SP 800-207, Zero Trust Architecture"
    checked: 2026-11-24
    expect: ["zero trust"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
An insurance company's claims application has grown over ten years. It has 140 roles, many with overlapping permissions, support staff can see every customer's claims, batch jobs run with a database account that has full rights, and cloud administrators keep standing owner access "in case of emergencies". An audit flags excessive access as a high risk. The identity architect must redesign authorization for users, services and administrators.
:::

## What you need to know

### Authorization models

- **Role-based access control (RBAC)**: permissions grouped into roles assigned to users. Simple to understand; can explode into many roles when every exception becomes a new role.
- **Attribute-based access control (ABAC)**: decisions based on attributes of the user (department, region, clearance), the resource (classification, owner), the action and the context (time, device, location). Flexible and expresses rules like "adjusters may view claims in their region with classification up to Confidential".
- **Relationship-based access control** (ReBAC): decisions based on relationships (the user is the case owner), common in collaboration apps.
- **Policy-based** engines evaluate central policies at run time, separating authorization logic from application code.

NIST SP 800-210 discusses access control considerations for IaaS, PaaS and SaaS, including how the cloud model affects who enforces which policies.

### Least privilege and separation of duties

- Grant the minimum access needed for the task, for the minimum time.
- **Separation of duties**: split sensitive tasks (creating a payee and approving a payment) between people.
- **Need to know**: access to data only when the task requires it.
- Review access periodically and remove unused permissions (cloud providers offer recommendations based on actual use).

### Service identities and secrets

Services and jobs need identities too:

- Use **workload identities** (managed identities, service accounts with federation) instead of passwords or long-lived keys.
- Scope each service's permissions to its own resources.
- When secrets are unavoidable (third-party API keys, database passwords for legacy systems), store them in a **secrets manager**, inject at run time, rotate automatically and audit access.

### Privileged access management

Privileged accounts (cloud administrators, database admins, break-glass accounts) carry the highest risk. **Privileged access management (PAM)** practices:

- **Just-in-time (JIT)** elevation: no standing privilege; users request time-limited roles with approval and justification.
- **Separate admin accounts** from daily accounts, with phishing-resistant MFA.
- **Session recording and monitoring** for sensitive access.
- **Break-glass accounts**: emergency access with strong credentials stored securely, alerting on every use and review afterward.
- **Privileged access workstations** or managed devices for admin tasks.

### Zero trust alignment

Zero trust (NIST SP 800-207) evaluates every access request based on identity, device and context, with policies enforced close to the resource. Fine-grained authorization, continuous verification and least privilege are its core.

### Choosing between RBAC and ABAC

RBAC suits organizations with stable job functions and simple rules; it is easy to audit ("who has the adjuster role?"). ABAC suits rules that depend on data and context, such as regions, classifications, case assignment or time of day; it reduces the number of roles but makes "who can access this record?" harder to answer without tooling. Many systems combine them: roles for coarse permissions, attributes for fine-grained conditions. Whichever model you choose, keep policies in one place, version them, test them with realistic cases, and make sure auditors can get reports of effective access.

### Access in the cloud management plane

The same principles apply to cloud consoles and APIs: predefined roles scoped to projects, conditions (only from managed devices, only during working hours for some roles), JIT elevation for administrative roles, and regular reviews using the provider's access analysis tools to remove unused permissions.

## How it works in practice

The architect's redesign:

1. **Role cleanup**: analysis of actual use reduces 140 roles to 22 job roles; ABAC rules add region and classification conditions:

```
Permit view claim if
  user.role in {adjuster, senior_adjuster}
  and user.region == claim.region
  and claim.classification in {internal, confidential}
Permit view claim if user.role == fraud_investigator and case.assigned_to == user.id
Deny export of claims > 100 records unless user.role == data_steward
```

2. **Support staff**: can view a claim only when a customer contact ticket is open for that customer (relationship and context), with a banner and audit log.
3. **Batch jobs**: each job runs with its own workload identity and database role limited to the tables it needs; the full-rights database account is retired; remaining legacy passwords move to the secrets manager with 30-day rotation.
4. **Cloud administrators**: standing owner roles removed; JIT elevation for up to 4 hours with approval from another administrator; break-glass accounts with hardware keys in a safe, alerts on use.
5. **Reviews**: quarterly access reviews by managers, monthly reports of unused permissions.

Audit follow-up shows 85 percent fewer users with access to all claims and zero standing cloud owner assignments.

### Authorization in APIs and microservices

Enforce authorization in every service, not only at the front end. Pass the user's identity and relevant attributes in signed tokens, check them in each service, and log decisions. Central policy engines help keep rules consistent across services while each service enforces them locally.

### Measuring access risk

Track the number of privileged identities, standing versus JIT privilege, accounts with permissions unused for 90 days, secrets older than their rotation period, and time to remove access for leavers. Report trends to the risk committee.

:::predict Support staff currently see every claim, and batch jobs use a full-rights database identity. Which redesign gives the strongest immediate reduction in routine exposure?
Replace broad support access with a case-bound rule that permits viewing only when a relevant customer contact ticket is open, and give each batch job its own workload identity with permissions limited to required tables. These changes address two different paths and should be tracked separately. The case condition needs a clear owner, audit record and expiry when the ticket closes. The job identities need an inventory, a tested mapping from job to data needs, and review of effective permissions after deployment. Remove the standing full-rights account only after confirming every job succeeds with its scoped role. Preserve a monitored emergency process for exceptional maintenance. Measure how many people retain broad claim access and whether denied requests match expected boundaries.
:::

```oca-lab
{
  "id": "ccsp-access-decision-v1",
  "type": "branch",
  "title": "Review an access decision",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "An adjuster can view claims across regions. What change should the architect validate first?",
      "choices": [
        {
          "label": "Create another broad role for every adjuster.",
          "verdict": "avoid",
          "outcome": "Broad access and role sprawl remain.",
          "explain": "A new role alone does not express the resource boundary."
        },
        {
          "label": "Add a region condition and test allowed and denied cases.",
          "verdict": "best",
          "outcome": "Routine access is limited by the claim's region.",
          "explain": "Check effective authorization against realistic assignments.",
          "next": "second"
        }
      ]
    },
    "second": {
      "prompt": "The batch job still works only with its full-rights database account. What should happen next?",
      "choices": [
        {
          "label": "Retire the account immediately without checking dependencies.",
          "verdict": "avoid",
          "outcome": "The change may interrupt an untested job.",
          "explain": "Validate the required tables before removing the old identity."
        },
        {
          "label": "Test a per-job workload identity with only required table rights.",
          "verdict": "best",
          "outcome": "The job gains a scoped, attributable identity.",
          "explain": "Confirm the workload succeeds before retiring broad access."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Role explosion.** Hundreds of roles become unmanageable. Use fewer roles with attributes.
- **Authorization only in the user interface.** APIs remain open. Enforce in every service.
- **Shared service accounts with broad rights.** One compromise exposes everything. One identity per workload.
- **Standing administrator privilege.** Stolen admin credentials are immediately powerful. Use JIT.
- **Break-glass accounts without monitoring.** Misuse goes unnoticed. Alert on every use.
- **No access reviews.** Permissions accumulate. Review regularly.

- **Policies scattered in code.** Rules differ between services and cannot be audited. Centralize policy definitions and test them.
- **No report of effective access.** Auditors cannot see who can read what. Provide access reports from the policy engine or tooling.
:::

:::exam-lens Exam focus
- Compare RBAC, ABAC and relationship-based models.
- Apply least privilege, separation of duties and need to know.
- Use workload identities and secrets management for services.
- Implement privileged access management with JIT, separate accounts and break-glass procedures.
:::

## Summary

- RBAC is simple; ABAC adds context and reduces role explosion.
- Least privilege and separation of duties limit damage from mistakes and attacks.
- Services need their own identities; secrets belong in a manager with rotation.
- PAM removes standing privilege and monitors privileged sessions.
- Measure and review access continuously.
- Combine roles for coarse access with attributes for fine-grained conditions, and centralize and test policies.
