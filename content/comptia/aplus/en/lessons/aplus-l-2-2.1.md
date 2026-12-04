---
id: aplus-l-2-2.1
exam: aplus
exam_version: "V15 (Core 1: 220-1201, Core 2: 220-1202), launched 2025-03-25"
objective_ids: [aplus-c2-2.1]
lang: en
title: "Security measures: physical controls, identity and access, and logical security"
summary: "Which physical security controls protect buildings and equipment, how identity and access management works (MFA, SSO, least privilege, directory groups), and which logical controls such as ACLs, encryption and DLP a technician supports."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/pubs/sp/800/63/4/final
    title: "NIST SP 800-63-4 Digital Identity Guidelines"
    checked: 2026-11-24
    expect: ["digital identity"]
  - url: https://csrc.nist.gov/glossary/term/least_privilege
    title: "Least privilege (NIST CSRC glossary)"
    checked: 2026-11-24
    expect: ["least privilege"]
  - url: https://www.cisa.gov/secure-our-world/require-multifactor-authentication
    title: "Require multifactor authentication (CISA)"
    checked: 2026-11-24
    expect: ["multifactor"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A regional accounting firm had a near miss: a visitor walked into the server room behind an employee, and a week later a former employee's email account was still active and logged in from abroad. The partners ask the IT team for a short plan that covers the building, the accounts and the data. You need to know the physical controls, identity controls and logical controls a technician helps put in place and support every day.

## What you need to know

### Physical security

Physical controls stop people from reaching equipment and data.

| Control | Purpose |
|---|---|
| Access control vestibule (mantrap) | Lets one person through at a time; stops tailgating |
| Badge readers, key fobs, smart cards | Electronic entry with an audit log |
| Biometric locks | Fingerprint, palm or face for sensitive rooms |
| Door locks, cable locks | Secure rooms and laptops at desks |
| Video surveillance | Deters and records events |
| Security guards, reception, visitor logs | Check identity; escort visitors |
| Alarm systems, motion sensors | Detect intrusion after hours |
| Bollards, fences, lighting | Protect the perimeter |
| Equipment locks and privacy screens | Prevent theft and shoulder surfing |

**Tailgating** (following someone through a door) and **piggybacking** (with permission) are common physical attacks; training and vestibules address them.

### Identity and access management (IAM)

- **Authentication** proves who you are; **authorization** decides what you may do; **accounting** records what you did.
- **Multifactor authentication (MFA)** combines factors: something you know (password, PIN), something you have (authenticator app, hardware key, smart card), something you are (biometrics), sometimes somewhere you are (location). Phishing-resistant methods such as FIDO2 security keys and passkeys are strongest.
- **Single sign-on (SSO)** lets users sign in once to reach many apps, often through SAML or OpenID Connect federation with an identity provider.
- **Least privilege**: users and services get only the access they need.
- **Role-based access**: permissions go to groups that represent roles, and users join groups.
- **Directory services**: Active Directory or cloud directories hold accounts, groups and policies.
- **Just-in-time access** and separate admin accounts reduce the time administrator rights are available.
- **Account life cycle**: create (joiner), change (mover), disable (leaver), with regular reviews.

### Logical security

- **Access control lists (ACLs)** on files, shares and network devices.
- **Encryption** of data at rest (BitLocker, FileVault) and in transit (TLS, VPN).
- **Data loss prevention (DLP)** tools detect and block sensitive data leaving by email, cloud upload or USB.
- **Email security**: filtering, attachment scanning, SPF, DKIM, DMARC.
- **Mobile device management** for phones and laptops.
- **Firewalls** on hosts and networks.
- **Certificates** that identify users, devices and servers.

### Defense in depth

No single control is enough. **Defense in depth** layers physical, technical and administrative controls so that if one fails, another still protects the asset. For a laptop that holds client data, the layers might be: a locked office and cable lock (physical), BitLocker, MFA and endpoint protection (technical), and a policy that laptops are never left in cars, backed by training (administrative). When you review a security incident, ask which layer failed and which layer stopped it from getting worse. That answer shows where to invest next.

### Control types by purpose

Security controls are also grouped by what they do. **Preventive** controls stop an event (locks, MFA, firewalls). **Detective** controls notice it (cameras, alarms, log monitoring). **Corrective** controls fix the damage (backups, reimaging). **Deterrent** controls discourage attempts (warning signs, visible cameras). **Compensating** controls replace a control that cannot be used, such as extra monitoring for a legacy system that cannot run endpoint protection. Most good designs mix all of them.

### Supporting users with security controls

Security controls create tickets: locked-out accounts, lost MFA phones, badge failures, DLP warnings on legitimate emails. Handle them with identity checks that cannot be socially engineered, such as calling back on a number from the directory, and follow the documented procedure, even for senior staff in a hurry. Record each exception so the security team can see where controls cause friction.

## How it works in practice

The firm's plan:

```text
Physical
- Server room: badge reader + PIN, door alarm, camera; visitor escort policy
- Reception: visitor log and badges; staff trained to challenge tailgaters
- Laptops: cable locks at hot desks; privacy screens for partners

Identity
- MFA for all accounts, starting with email and remote access
- Leaver process: HR ticket triggers account disable on the last day, same hour
- Admin accounts separate from daily accounts; no shared admin passwords
- Quarterly access review of finance and payroll groups

Logical
- BitLocker on all laptops; recovery keys escrowed
- DLP rule: warn when client tax IDs are emailed outside the firm
- File share ACLs by group (Audit-Team, Tax-Team), not by individual
```

Checking a user's group memberships on a domain PC:

```text
C:\> whoami /groups
C:\> net user jsmith /domain
   Account active          No
   Last logon              ...
```

### Why leaver processes matter

The former employee's active account shows a common gap: access removal depends on someone remembering. Tie account disabling to the HR record, revoke active sessions and tokens, reset or disable MFA methods, remove licenses, collect devices and badges, and transfer data ownership. Review any shared passwords the person knew and change them. The same day matters: delays leave a window for misuse.

Present the plan to the partners with an owner and a date for each item, and review progress at the next monthly meeting. Security plans that have no owner tend to stall after the first few easy fixes.

## Common pitfalls

- **SMS codes as the only MFA for admins.** Prefer authenticator apps or hardware keys.
- **Adding users directly to file permissions.** Use groups for roles.
- **Shared accounts.** They break accountability.
- **Leaving badges active for leavers.** Disable physical and logical access together.
- **Propping doors open** for convenience, which defeats the access control system.

## Exam focus

- Identify physical controls: vestibules, badges, biometrics, locks, cameras, guards, alarms, lighting, bollards.
- Explain MFA factors, SSO, least privilege, role-based access, directory services and account life cycle.
- Know logical controls: ACLs, encryption, DLP, email security, MDM and certificates.

## Summary

- Physical controls stop people reaching equipment; vestibules stop tailgating.
- MFA combines different factor types; phishing-resistant methods are best.
- Least privilege and role-based groups limit damage.
- Encrypt data at rest and in transit; DLP watches data leaving.
- Disable leavers' physical and logical access the same day.
