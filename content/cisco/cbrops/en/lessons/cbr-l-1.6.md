---
id: cbr-l-1.6
exam: cbrops
exam_version: "v1.2 (200-201 CCNACBR)"
objective_ids: [cbr-1.6]
lang: en
title: "Access control models: DAC, MAC, RBAC, ABAC and rule-based"
summary: "How discretionary, mandatory, nondiscretionary, role-based, attribute-based, rule-based and time-based access control work, how authentication, authorization and accounting fit together, and how to recognize each model from a scenario."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/glossary/term/discretionary_access_control
    title: "Discretionary access control (NIST CSRC glossary)"
    checked: 2026-11-25
    expect: ["discretionary"]
  - url: https://csrc.nist.gov/glossary/term/mandatory_access_control
    title: "Mandatory access control (NIST CSRC glossary)"
    checked: 2026-11-25
    expect: ["mandatory"]
  - url: https://csrc.nist.gov/glossary/term/role_based_access_control
    title: "Role-based access control (NIST CSRC glossary)"
    checked: 2026-11-25
    expect: ["role"]
  - url: https://csrc.nist.gov/pubs/sp/800/162/upd2/final
    title: "NIST SP 800-162, Guide to Attribute Based Access Control"
    checked: 2026-11-25
    expect: ["attribute based access control"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

An engineering firm that does both commercial and defense work fails an internal audit. The auditor's findings are blunt: project folders are shared by whoever created them, with no review; a former contractor still has access to a defense design folder; and anyone in the building can open the HR share after 22:00 because the night-shift exception was never removed. The CISO asks the security team to propose an access control model for each kind of data, and the SOC wants the change to produce logs it can actually use in an investigation.

## What you need to know

### Authentication, authorization and accounting (AAA)

Access control rests on three steps:

- **Authentication**: proving who you are (password, certificate, MFA).
- **Authorization**: deciding what you are allowed to do once authenticated. The access control model lives here.
- **Accounting**: recording what you did (logons, file access, commands), so actions can be audited and investigated.

A strong model with no accounting leaves the SOC blind; good logs with a weak model show you a breach after the fact.

### Discretionary access control (DAC)

In **DAC**, the owner of a resource decides who may access it. Classic file system permissions work this way: the user who creates a folder can grant read or write to others. DAC is flexible and easy for users, but access spreads without central review, and malware running as the owner can change permissions too. The firm's project folders are DAC.

### Mandatory access control (MAC)

In **MAC**, a central authority sets security labels on subjects (clearances) and objects (classifications), and the system enforces the rules. Users cannot change them, even on their own files. A user with a "Secret" clearance can read "Secret" and lower data but not "Top Secret". MAC is used in military and government environments and in some hardened operating systems. It is strict and hard to change, which is its purpose.

### Nondiscretionary and role-based access control (RBAC)

**Nondiscretionary access control** means a central policy, not the owner, decides access. **RBAC** is the most common form: permissions are assigned to roles (Payroll Clerk, Design Engineer), and users get permissions by being assigned to roles. Joining, moving and leaving become simple: change the role membership. RBAC supports least privilege and separation of duties, but too many narrow roles ("role explosion") become hard to manage.

### Attribute-based access control (ABAC)

**ABAC**, described in NIST SP 800-162, decides access by evaluating attributes against policies at request time:

- **Subject attributes**: department, clearance, citizenship, employment type.
- **Object attributes**: classification, project, owner, data type.
- **Environment attributes**: time, location, device health, network.
- **Action**: read, write, delete, approve.

Example policy: "Allow read on objects with project=Falcon and export_control=yes only if the subject is an employee (not a contractor), citizenship meets the export rule, and the device is managed." ABAC is very fine-grained and suits complex rules, but policies need careful design and testing.

### Rule-based access control

**Rule-based access control** applies fixed rules set by an administrator to all users, regardless of identity, such as firewall rules or router ACLs: "deny all inbound traffic to port 3389 except from the jump host subnet." Do not confuse it with role-based: rule-based looks at rules about the request; role-based looks at the user's job role.

### Time-based access control

**Time-based access control** allows access only during defined time windows, such as office hours for a shift role, or a limited window for an approved change. It is often combined with other models, for example RBAC with time restrictions.

### Comparison

| Model | Who decides | Example | Strength | Weakness |
|---|---|---|---|---|
| DAC | Resource owner | File share permissions set by creator | Flexible | Uncontrolled spread |
| MAC | Central authority via labels | Classified systems | Very strict | Rigid, costly |
| RBAC | Central policy via roles | Payroll role grants payroll app | Easy joiners/leavers | Role explosion |
| ABAC | Policy on attributes | Export-controlled data rules | Fine-grained, contextual | Complex policies |
| Rule-based | Admin-defined rules for all | Firewall ACL | Simple, consistent | Not user-specific |
| Time-based | Policy with time windows | Access only 07:00 to 19:00 | Limits exposure | Needs exception handling |

## How it works in practice

The security team proposes a model per data class.

```text
Access control redesign (AUDIT-2026-07)

Data class                 Model           Rule summary
General project folders    RBAC            Access via project roles; owner cannot add outsiders
Defense design data        ABAC (+ labels) employee AND cleared AND managed device AND project member
HR share                   RBAC + time     HR roles only; no night-shift exception; changes need ticket
Server admin access        RBAC + time     Admin role via just-in-time elevation, 4-hour window
Network segments           Rule-based      ACL: admin ports only from jump host subnet

Joiner/mover/leaver
  HR system event -> identity system updates roles within 1 hour
  Contractor end date attribute -> access removed automatically at end date

Accounting
  File access auditing on defense and HR shares -> SIEM
  Alert: access denied by ABAC policy more than 5 times in 10 minutes
```

### A denied request, logged

```text
2026-11-20T09:14:22Z ABAC decision=DENY
  subject=jlee  employment=contractor  clearance=none  device=unmanaged
  object=/defense/falcon/design_v4.dwg  project=Falcon  export_control=yes
  action=read  reason="subject.employment != employee"
```

This log line is accounting in action. If the former contractor tries again, the SOC sees exactly why access was refused and from which device.

### Why not one model for everything

MAC for the whole firm would block normal commercial work; DAC everywhere is how the audit findings happened. Mixing models by data class gives strict control where the risk is high and simple control where it is not.

## Common pitfalls

- **Confusing rule-based with role-based.** Rule-based applies admin rules to all requests; role-based ties permissions to job roles.
- **Leaving DAC on sensitive data.** Owners grant access without review; use central models for sensitive data.
- **Forgetting leavers.** Without automated deprovisioning, old accounts keep access.
- **Permanent exceptions.** Time-limited needs should get time-limited access.
- **No accounting.** Without access logs, the SOC cannot investigate misuse.

## Exam focus

- Identify DAC, MAC, nondiscretionary, RBAC, ABAC, rule-based and time-based access control from a description.
- Explain who decides access in each model.
- Describe authentication, authorization and accounting and why each matters.
- Choose a model for a given data sensitivity and business need.

## Summary

- DAC lets owners decide; MAC enforces central labels; RBAC grants permissions through roles.
- ABAC evaluates subject, object, environment and action attributes against policy.
- Rule-based applies fixed rules to everyone; time-based limits access to windows.
- AAA: authenticate identity, authorize actions, account for activity.
- Match the model to the data's sensitivity and log the decisions.
