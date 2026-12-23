---
id: cc-l-3.2
exam: isc2-cc
exam_version: "exam outline effective 2026-09-01"
objective_ids: [cc-3.2]
lang: en
title: "Logical access controls: least privilege, separation of duties, DAC, MAC and RBAC"
summary: "The principles that limit what an authenticated user can do (need to know, least privilege, separation of duties) and the main access control models (discretionary, mandatory, role-based and attribute-based), with when each one fits."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/glossary/term/least_privilege
    title: "Least privilege (NIST CSRC glossary)"
    checked: 2026-11-24
    expect: ["least privilege"]
  - url: https://csrc.nist.gov/glossary/term/separation_of_duty
    title: "Separation of duty (NIST CSRC glossary)"
    checked: 2026-11-24
    expect: ["separation of duty"]
  - url: https://csrc.nist.gov/glossary/term/role_based_access_control
    title: "Role-based access control (NIST CSRC glossary)"
    checked: 2026-11-24
    expect: ["role-based access control"]
  - url: https://csrc.nist.gov/glossary/term/mandatory_access_control
    title: "Mandatory access control (NIST CSRC glossary)"
    checked: 2026-11-24
    expect: ["mandatory access control"]
  - url: https://csrc.nist.gov/glossary/term/discretionary_access_control
    title: "Discretionary access control (NIST CSRC glossary)"
    checked: 2026-11-24
    expect: ["discretionary access control"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Help desk analyst requests broad payroll export rights
At a manufacturing company, one accounts payable clerk can create a new supplier, enter invoices and approve payments. Over 18 months the clerk pays 230,000 euros to a fake supplier they set up. At the same time, the engineering file server lets every user share any folder with anyone, and confidential product designs end up in a folder shared with "Everyone". The new security officer is asked to redesign logical access so that no single person can commit fraud alone and sensitive files stay with the people who need them.
:::

## Apply least privilege, separation of duties, DAC, MAC, and RBAC

### Logical versus physical access

**Physical access controls** govern entry to buildings and rooms. **Logical access controls** govern access to systems, applications and data through software: accounts, permissions, access control lists, group memberships and policies. Once a user is authenticated, logical access control decides what they are **authorized** to do.

### Core principles

- **Need to know**: a person gets access to specific information only if their job requires it, even if they have a high clearance or senior position.
- **Least privilege**: users, programs and processes receive only the minimum access rights needed to perform their tasks, for the minimum time. NIST describes it as restricting access privileges to the minimum necessary. A help desk agent can reset passwords but cannot change firewall rules.
- **Separation of duties (SoD)**: a critical task is split so that **no single person** controls it from start to finish. Creating a supplier, approving an invoice and releasing a payment are done by different people. SoD makes fraud require **collusion** between two or more people, which is much less likely.
- **Two-person rule (dual control)**: two authorized people must act together for a sensitive operation, such as opening a vault or approving a key change.
- **Job rotation** and **mandatory vacations**: moving people between duties and requiring time off helps reveal hidden fraud, because someone else does the work for a while.

### Privileged access

Accounts with administrative rights deserve the strongest restrictions: separate admin accounts, MFA, just-in-time elevation of rights, session recording and regular review. Least privilege matters most here, because a compromised admin account can undo every other control.

### Access control models

**Discretionary access control (DAC)**

- The **owner** of a resource decides who can access it.
- Common in file systems: the creator of a folder can share it and set permissions.
- Flexible and easy, but risky for sensitive data: owners can make mistakes, and malware running as the user inherits the user's rights.
- The "Everyone" share on the engineering server is a DAC problem.

**Mandatory access control (MAC)**

- The **system** enforces access based on **labels**: each subject has a **clearance** and each object has a **classification** (for example Confidential, Secret, Top Secret), often with categories or compartments.
- Users cannot change permissions, even on files they create.
- Used in military and government systems and in some hardened operating systems.
- Strong and consistent, but rigid and costly to administer.

**Role-based access control (RBAC)**

- Permissions are assigned to **roles** (such as "Accounts Payable Clerk" or "Payment Approver"), and users are assigned to roles.
- When people change jobs, you change their roles, not dozens of individual permissions.
- Supports least privilege and separation of duties: you can define that one person cannot hold two conflicting roles.
- The most common model in businesses.

**Attribute-based access control (ABAC)**

- Decisions use **attributes** of the user (department, clearance), the resource (classification, owner), the action and the environment (time, location, device health).
- A rule might say: "Engineers in the R&D department can read design files labelled Internal, from a managed device, during working hours."
- Very flexible and suited to cloud and zero trust designs, but needs good attribute data and careful policy design.

**Rule-based access control** applies system-wide rules, such as firewall rules or "no logins between 23:00 and 05:00", regardless of who the user is.

### Access control lists and groups

An **access control list (ACL)** lists which users or groups have which permissions on an object (read, write, execute, delete). Managing permissions through **groups** rather than individual users keeps ACLs short and auditable.

### Default deny

Access control should start from **implicit deny**: if no rule grants access, access is refused. This keeps mistakes on the safe side.

```oca-lab
{
  "id": "cc-l-3-2-rbac-policy",
  "type": "policy",
  "title": "RBAC least-privilege and separation of duties check",
  "prompt": "Configure the minimum rules so payroll_clerk can prepare payroll, finance_approver can approve payment, and neither can hold conflicting duties or export raw SSN data.",
  "trademark": "Browser simulation aligned to the ISC2 Certified in Cybersecurity (CC) exam outline. ISC2 and Certified in Cybersecurity are trademarks of ISC2, Inc. OpenCert Academy is not affiliated with ISC2.",
  "rules": [
    {
      "id": "allow-clerk-prepare",
      "effect": "ALLOW",
      "subject": "payroll_clerk",
      "action": "payroll:PrepareBatch",
      "resource": "corp/payroll/batches",
      "enabled": true
    },
    {
      "id": "allow-clerk-approve-legacy",
      "effect": "ALLOW",
      "subject": "payroll_clerk",
      "action": "payroll:ApprovePayment",
      "resource": "corp/payroll/batches",
      "enabled": true
    },
    {
      "id": "allow-approver-approve",
      "effect": "ALLOW",
      "subject": "finance_approver",
      "action": "payroll:ApprovePayment",
      "resource": "corp/payroll/batches",
      "enabled": false
    },
    {
      "id": "deny-clerk-ssn-export",
      "effect": "DENY",
      "subject": "payroll_clerk",
      "action": "payroll:ExportSSN",
      "resource": "corp/payroll/pii",
      "enabled": false
    }
  ],
  "requests": [
    {
      "label": "payroll_clerk prepares a payroll batch",
      "subject": "payroll_clerk",
      "action": "payroll:PrepareBatch",
      "resource": "corp/payroll/batches",
      "expect": "ALLOW",
      "explain": "Allowing preparation lets the clerk perform the assigned job function."
    },
    {
      "label": "payroll_clerk attempts to approve payment",
      "subject": "payroll_clerk",
      "action": "payroll:ApprovePayment",
      "resource": "corp/payroll/batches",
      "expect": "DENY",
      "explain": "Disable allow-clerk-approve-legacy to enforce separation of duties."
    },
    {
      "label": "finance_approver approves a payroll batch",
      "subject": "finance_approver",
      "action": "payroll:ApprovePayment",
      "resource": "corp/payroll/batches",
      "expect": "ALLOW",
      "explain": "Enable allow-approver-approve so an independent role completes approval."
    },
    {
      "label": "payroll_clerk attempts to export raw SSN data",
      "subject": "payroll_clerk",
      "action": "payroll:ExportSSN",
      "resource": "corp/payroll/pii",
      "expect": "DENY",
      "explain": "Enable deny-clerk-ssn-export (or ensure no Allow exists) to enforce least privilege."
    }
  ]
}
```

## Evaluate role permissions before approving access changes

The security officer's redesign:

```text
Finance (RBAC + SoD):
  Roles: Supplier Maintainer, AP Clerk, Payment Approver, Treasury Releaser
  SoD rule: no user may hold two of these roles
  Payments > 10,000 EUR: dual approval (two Payment Approvers)
  Mandatory 2-week vacation per year for finance staff; duties covered by others
Engineering files (from DAC to RBAC/ABAC):
  Remove "Everyone" permissions; shares only through groups
  Group per project, owner approves membership
  Files labelled Confidential readable only from managed devices (ABAC rule)
Admins: separate admin accounts, just-in-time elevation, MFA, quarterly review
Quarterly access review: managers confirm role membership
```

### How the fraud would be stopped

Under the new design, the clerk can enter invoices but cannot create suppliers or approve payments. To pay a fake supplier, the clerk would need a supplier maintainer and an approver to join in. The mandatory vacation also means another clerk handles the invoices for two weeks and might notice an unknown supplier.

### Finding conflicts

The officer exports role assignments and runs an SoD check. Four people hold conflicting roles from past emergencies. Each conflict is removed or, where staff numbers make it impossible, recorded as a risk exception with a compensating control: a monthly review of all payments by the finance director.

When evaluating access to sensitive datasets or AI training pipelines, check both what a role can read and what actions it can chain together. Combining read access to customer PII with unrestricted external export creates far more risk than either permission alone. Prefer just-in-time elevation for infrequent administrative tasks, require approval logged in a ticket, and automatically expire privileged sessions after the change window closes. Periodic validation of effective permissions against the intended role matrix catches accidental drift before an auditor or attacker discovers it.

:::predict Which principle ensures no single person can both create a vendor record and approve payment to that same vendor?
Separation of duties splits sensitive workflows across multiple roles to reduce fraud and error risk.
:::

:::warning Avoid granting standing admin rights for routine tickets
- **Granting broad access "temporarily"** and never removing it.
- **Confusing least privilege with need to know.** Least privilege limits rights and actions; need to know limits which information.
- **Thinking SoD prevents all fraud.** It requires collusion, which reduces but does not remove risk.
- **Using DAC for highly sensitive data** where owners can share freely.
- **Assigning permissions to individuals** instead of roles or groups.
:::

:::exam-lens Match access control models to real organizational needs
- Apply least privilege, need to know and separation of duties to a scenario.
- Recognize dual control, job rotation and mandatory vacations.
- Distinguish DAC, MAC, RBAC, ABAC and rule-based access control.
- Pick the right model for a scenario, such as MAC for classified data or RBAC for business roles.

Key takeaways:

- Logical access controls decide what authenticated users may do.
- Least privilege and need to know limit rights and information.
- Separation of duties splits critical tasks so fraud needs collusion.
- DAC lets owners decide; MAC uses labels; RBAC uses roles; ABAC uses attributes.
- Manage access through roles and groups, and review it regularly.
:::
