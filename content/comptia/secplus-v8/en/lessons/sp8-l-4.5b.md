---
id: sp8-l-4.5b
exam: secplus-v8
exam_version: "V8, launched 2026-11-17, retirement estimated 3 years after launch"
objective_ids: [sp8-4.5]
lang: en
title: "\"Access control models, privileged access management and password practice\""
summary: "How mandatory, discretionary, role-based, rule-based and attribute-based access control differ, how PAM tools limit admin rights, and what current guidance says about passwords and passwordless sign-in."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/pubs/sp/800/162/upd2/final
    title: "SP 800-162, Guide to Attribute Based Access Control (NIST)"
    checked: 2026-11-24
    expect: ["attribute based access control"]
  - url: https://csrc.nist.gov/pubs/sp/800/63/4/final
    title: "SP 800-63-4, Digital Identity Guidelines (NIST)"
    checked: 2026-11-24
    expect: ["identity"]
  - url: https://www.cisa.gov/secure-our-world/use-strong-passwords
    title: "Use Strong Passwords (CISA)"
    checked: 2026-11-24
    expect: ["password"]
  - url: https://learn.microsoft.com/en-us/windows/security/identity-protection/passkeys/
    title: "Support for passkeys in Windows (Microsoft Learn)"
    checked: 2026-11-24
    expect: ["passkey"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A hospital's IT security team is preparing for an audit of its electronic health record system. Findings from the pre-audit: 140 users hold the "EHR Admin" role, many from old projects; domain admin passwords are stored in a spreadsheet; the password policy still forces a change every 60 days with complex character rules, and help desk tickets show staff write the passwords on notes. Doctors also complain they cannot see records of patients in the emergency department at night. The security manager must redesign access control, admin access and the password policy.

## What you need to know

### Access control models

- **Mandatory access control (MAC)**: the system enforces access based on labels. Data has a classification, users have a clearance, and users cannot change the rules. Used in military and high-security systems.
- **Discretionary access control (DAC)**: the owner of a resource decides who gets access, such as file owners setting permissions. Flexible but hard to control at scale.
- **Role-based access control (RBAC)**: rights belong to roles such as "Nurse" or "Billing clerk". Users get roles. Changes of job mean changes of role.
- **Rule-based access control**: rules apply to everyone, such as firewall rules or "no access from outside the country".
- **Attribute-based access control (ABAC)**: decisions use attributes of the user, the resource, the action and the environment. NIST SP 800-162 describes ABAC and its policy decision and enforcement points. Example: allow a doctor to read a record if the doctor's department matches the patient's current ward.
- **Time-of-day restrictions**: access only during certain hours, often combined with other models.
- **Least privilege**: in every model, give only the access needed for the job.

| Model | Who decides | Strength | Weakness |
|---|---|---|---|
| MAC | System, by labels | Strong, consistent | Rigid, costly to run |
| DAC | Resource owner | Flexible | Inconsistent, permissions sprawl |
| RBAC | Admin, by role | Easy to manage, auditable | Role explosion if roles are too fine |
| Rule-based | Admin, global rules | Simple to apply to all | Coarse |
| ABAC | Policy over attributes | Fine-grained, context-aware | Needs good attribute data |

### Privileged access management

Admin accounts are the most valuable targets. **Privileged access management (PAM)** tools reduce that risk:

- **Just-in-time (JIT) permissions**: admins request elevation for a task and a time window. Rights expire automatically.
- **Password vaulting**: admin and service passwords live in a vault, are checked out per session and rotated after use. Nobody keeps them in a spreadsheet.
- **Ephemeral credentials**: short-lived credentials created for one session or task, then destroyed.
- **Session recording** and approval workflows add accountability.

### Password practice

Current guidance has moved away from old rules. NIST SP 800-63-4, in its authentication volume, asks verifiers to allow long passwords, to check new passwords against lists of known compromised or common values, and not to force periodic changes or composition rules such as "one symbol and one number". A change is required when there is evidence of compromise. For a password used as the only factor, the guidance sets a minimum length of 15 characters. CISA's public advice is similar: long, random, unique passwords for each account, and a password manager to store them.

Concepts to know:

- **Length** matters more than complexity.
- **Complexity** rules often lead to predictable patterns such as `Summer2026!`.
- **Reuse** lets a breach on one site open another. Check against breached-password lists.
- **Expiration** and **age**: forced regular changes lead to small, predictable edits. Change on compromise instead.
- **Password managers** generate and store unique passwords.
- **Passwordless**: sign-in with passkeys, security keys or device-bound credentials with biometrics or a PIN. Windows supports passkeys, protected by Windows Hello.

### Separation of duties and access reviews

Least privilege works together with separation of duties. No single person should be able to complete a sensitive process alone, such as creating a vendor and approving its payment, or writing code and deploying it to production without review. Access control models enforce this when roles are designed with conflicts in mind. Regular access reviews then catch drift. Managers or data owners confirm each user's roles, and anything not confirmed is removed. Privileged roles deserve shorter review cycles, often monthly or quarterly, because their misuse causes the most harm. Reviews work best when the tool shows clear, plain information: what the role allows, when it was last used, and who granted it.

## How it works in practice

The security manager's redesign:

```text
EHR access
  RBAC roles: Physician, Nurse, Pharmacist, Billing, EHR-Support (no admin)
  ABAC rule:  Physician may read record IF user.department == patient.ward
              OR patient.location == "Emergency" AND user.on_call == true
  Break-glass: emergency access with reason field, alert to privacy office
EHR Admin
  140 standing admins -> 6 eligible admins via PAM, JIT for max 4 h,
  approval by second admin, session recorded
Domain admin
  Passwords moved to vault; rotated after each checkout; spreadsheet deleted
  Daily tasks done with normal accounts; admin accounts only from PAWs
Passwords (staff)
  Minimum 15 characters for password-only systems; no composition rules;
  block known breached and common passwords; no scheduled expiry;
  forced reset on evidence of compromise
  Passkeys with Windows Hello on clinical workstations where supported
```

### Solving the night shift problem

RBAC alone gave physicians access only to their own department's patients. The ABAC rule adds context: an on-call physician can read records of emergency department patients. A break-glass option covers true emergencies, with logging and review afterwards.

### Measuring the change

After three months, standing admin rights fell from 140 to 0, with an average of 9 JIT elevations a day. Password reset tickets dropped by about half once scheduled expiry ended and passkeys rolled out.

## Common pitfalls

- **Keeping standing admin rights.** Use JIT so privilege exists only when needed.
- **Storing admin passwords in files or spreadsheets.** Vault and rotate them.
- **Forcing regular password changes without cause.** It weakens passwords. Change on compromise.
- **Confusing rule-based and role-based.** Rules apply to everyone. Roles depend on the job.
- **Designing ABAC without reliable attributes.** Wrong department data means wrong decisions.

## Exam focus

- Identify MAC, DAC, RBAC, rule-based and ABAC from a scenario.
- Apply least privilege and time-of-day restrictions.
- Explain JIT permissions, password vaulting and ephemeral credentials.
- Apply current password guidance: length, blocklists, no forced expiry, password managers, passwordless.

## Summary

- MAC uses labels, DAC lets owners decide, RBAC uses roles, rule-based applies global rules, ABAC uses attributes.
- Least privilege applies to every model.
- PAM tools give JIT admin rights, vault passwords and use short-lived credentials.
- Long, unique passwords checked against breach lists beat complexity and forced expiry.
- Passkeys and other passwordless methods remove the password from sign-in.
