---
id: sp8-l-4.5b
exam: secplus-v8
exam_version: "V8, launched 2026-11-17, retirement estimated 3 years after launch"
objective_ids: [sp8-4.5]
lang: en
title: "Access control models, privileged access management and password practice"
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

:::brief EHR pre-audit exposes 140 standing admins and spreadsheet passwords
A regional hospital's pre-audit review of its electronic health record (EHR) platform uncovers severe access governance gaps: 140 staff hold permanent "EHR Admin" privileges left over from old migrations; domain administrator passwords sit inside a shared spreadsheet; password policy still enforces 60-day rotation and rigid symbol rules (causing clinicians to tape sticky notes to monitors); and on-call doctors cannot open emergency-room patient charts overnight without borrowing colleagues' logins. Security must redesign access models, privileged access, and authentication standards before the formal audit.
:::

## Comparing the five core access control models

Every model enforces **least privilege** and **separation of duties** differently:

| Access control model | Decision authority | Operational strength | Typical trade-off |
|---|---|---|---|
| **MAC** (Mandatory) | Operating system via fixed classification labels & clearances | Maximum consistency; users cannot weaken rules | Rigid and expensive to administer |
| **DAC** (Discretionary) | Resource owner setting ACLs/permissions | Flexible collaboration on user files | Prone to permission sprawl |
| **RBAC** (Role-Based) | Administrator assigning job-function roles | Easy onboarding, auditing, and reviews | Role explosion if overly granular |
| **Rule-Based** | Administrator defining global system rules (e.g., firewall, geo) | Fast, uniform enforcement across all users | Too coarse for fine record-level logic |
| **ABAC** (Attribute-Based) | Policy engine evaluating user, resource, action, and environment (**NIST SP 800-162**) | Fine-grained, dynamic, context-aware decisions | Depends on accurate directory attributes |

Combining **time-of-day restrictions** with RBAC or ABAC limits access strictly to scheduled shifts or change windows.

```oca-lab
{
  "id": "sp8-4-5b-iam-least-priv-policy",
  "type": "policy",
  "evaluation": "deny-overrides",
  "title": "IAM least-privilege and explicit-deny lab (deny-overrides)",
  "prompt": "Evaluate EHR IAM policies using DENY-OVERRIDES semantics (an explicit DENY always beats any ALLOW regardless of order). Toggle rules to see how least privilege and break-glass guardrails behave.",
  "trademark": "Simulated IAM policy evaluation aligned with NIST SP 800-162 least-privilege principles. OpenCert Academy is independent and not affiliated with NIST or CompTIA.",
  "rules": [
    { "id": "P1-NURSE-READ", "effect": "ALLOW", "subject": "role:nurse", "action": "ehr:ReadChart", "resource": "ward-a/*", "enabled": true },
    { "id": "P2-ALLOW-BULK", "effect": "ALLOW", "subject": "role:nurse", "action": "ehr:BulkExport", "resource": "ward-a/*", "enabled": true },
    { "id": "P3-DENY-EXPORT-ALL", "effect": "DENY", "subject": "*", "action": "ehr:BulkExport", "resource": "*", "enabled": true },
    { "id": "P4-DOC-ER", "effect": "ALLOW", "subject": "role:oncall-md", "action": "ehr:ReadChart", "resource": "emergency/*", "enabled": true },
    { "id": "P5-ADMIN-JIT", "effect": "ALLOW", "subject": "role:pam-jit-admin", "action": "ehr:ManageConfig", "resource": "system/*", "enabled": false }
  ],
  "requests": [
    { "label": "Ward nurse reading assigned patient chart", "subject": "role:nurse", "action": "ehr:ReadChart", "resource": "ward-a/pt-104", "expect": "ALLOW", "explain": "P1 allows reading charts in ward-a with no explicit deny overriding it." },
    { "label": "Ward nurse attempting bulk export of patient charts", "subject": "role:nurse", "action": "ehr:BulkExport", "resource": "ward-a/*", "expect": "DENY", "explain": "Under deny-overrides, P3 explicit DENY beats P2 ALLOW regardless of rule ordering." },
    { "label": "On-call physician reading emergency department chart", "subject": "role:oncall-md", "action": "ehr:ReadChart", "resource": "emergency/pt-882", "expect": "ALLOW", "explain": "P4 dynamically permits on-call doctors to view ER charts safely." },
    { "label": "Admin changing EHR config without active JIT elevation", "subject": "role:pam-jit-admin", "action": "ehr:ManageConfig", "resource": "system/auth", "expect": "DENY", "explain": "With P5 disabled (no active JIT ticket), implicit deny blocks config modification." }
  ]
}
```

## Privileged access management (PAM) and modern password guidance

Standing administrator privileges turn any single phished laptop into a domain-wide breach. **PAM** platforms enforce four safeguards:

- **Just-in-time (JIT) elevation**: administrators hold zero standing admin rights day to day; they request time-bounded elevation (e.g., 4 hours) tied to a ticket.
- **Password vaulting**: eliminates spreadsheets by storing privileged and break-glass secrets encrypted inside a vault with automatic checkout rotation.
- **Ephemeral credentials**: short-lived session tokens minted for one task and discarded automatically.
- **Session recording and dual approval**: preserves audit video and keystrokes for sensitive production actions.

Modern authentication standards have retired outdated rotation folklore. **NIST SP 800-63-4** and **CISA** recommend:

- **Length over forced complexity**: require at least **15 characters** when passwords serve as the sole factor (drop arbitrary symbol rules that breed predictable strings like `Summer2026`).
- **Compromised-password blocklists**: reject common and publicly breached credentials at creation and reset time.
- **No periodic forced expiration**: rotate passwords immediately on evidence of compromise rather than arbitrary 60-day calendars.
- **Password managers and passwordless sign-in**: deploy vetted managers for unique passwords and transition managed endpoints to **FIDO2 passkeys** (such as Windows Hello) and hardware security keys.

## Applying separation of duties, access reviews, and context

Least privilege operates best alongside **separation of duties (SoD)**: splitting sensitive end-to-end tasks so no single individual can abuse them unilaterally. In finance, one employee creates a vendor record while a second approves wire payouts. In software engineering, one developer writes code while a peer reviews the pull request and a separate pipeline deploys to production. In security, administrators manage servers while auditors independently inspect logs they cannot erase.

Preventing **privilege creep** requires recurring **access reviews (user access recertifications)**. Standard employee roles typically undergo annual or semi-annual manager confirmation, whereas **privileged and break-glass roles** warrant monthly or quarterly reviews. Effective review dashboards present clear, human-readable context: what exact permissions the role confers, when the user last exercised it, who originally approved it, and whether any conflicting SoD duties overlap. Any entitlement left unconfirmed by the deadline should revoke automatically (**default-revoke**), eliminating rubber-stamp approvals.

## Operational nuances of MAC, DAC, RBAC, rule-based, and ABAC

Organizations routinely **blend** models rather than picking just one. A hospital might enforce **RBAC** for broad job titles (`Nurse`, `Pharmacist`, `Physician`), layer **ABAC** attributes (`user.department`, `patient.unit`, `user.on_call`) for dynamic record-level access, enforce **rule-based** firewall policies blocking external non-VPN access across all staff, and apply **DAC** sparingly inside collaborative project folders where team owners share non-regulated drafts. Whenever choosing between models on a design review, verify whether **attribute quality** is reliable: an ABAC engine fed stale HR department data makes bad access decisions instantaneously across thousands of requests.

## Implementing PAM workflows without slowing operations

Engineers resist privileged access controls when emergency fixes require chasing approvals across disconnected email threads. Design **PAM** for speed and auditability simultaneously:

- **Pre-authorized eligible pools**: verify engineers pass MFA and background checks before joining the eligible JIT group; low-risk staging elevations auto-approve instantly with a 2-hour TTL, while Tier-0 production changes require brief peer approval linked directly to a change ticket.
- **Session brokering and recording**: admins connect through a hardened bastion or cloud SSH/RDP proxy that injects vaulted credentials automatically without ever displaying the underlying password in plaintext.
- **Privileged Access Workstations (PAWs)**: dedicate locked-down laptops/VMs with zero general web browsing or email access strictly for high-privilege directory, cloud root, and hypervisor administration, isolating admin tokens from everyday phishing lures.

## Why modern passwordless authentication reduces total cost

Moving away from sticky-note rotation schedules toward **FIDO2 passkeys** and **single-sign-on** simultaneously strengthens security and slashes help desk load. Employees stop inventing predictable variations (`Spring2026`, `Autumn2026`) or reusing breached work passwords on personal forums, while IT spends less time resetting locked accounts and forgotten credentials every Monday morning. Reserve passwords as fallback bootstrap credentials checked continuously against updated compromised-password dictionaries, enforced with length minimums (15+ characters for single-factor logins) and strong rate limiting.

Finally, document **emergency break-glass access** directly inside your hospital or enterprise IAM standard: limit eligibility to two named senior leaders, store split hardware keys inside a locked safe, alert the SOC immediately on any use, and rotate credentials after every drill or real incident. Pair PAM reviews with quarterly service-account audits removing orphaned scripts left behind by retired projects or departed contractors, and verify conditional access policies apply consistently across cloud consoles, VPN gateways, and directory administration tools.

## Rebuilding the hospital's access posture

```text
EHR Access Controls:
  RBAC roles:  Physician, Nurse, Pharmacist, Billing, Support (zero admin)
  ABAC policy: Physician READ chart IF user.dept == patient.ward
               OR (patient.unit == "Emergency" AND user.on_call == true)
  Break-glass: logged emergency override triggers immediate privacy alert

Privileged Access:
  140 standing admins -> 0 standing (6 eligible via PAM JIT, max 4 h window)
  Domain admin credentials vaulted, rotated per checkout; spreadsheet purged
  Daily tasks use standard accounts; admin sessions run from PAWs only

Authentication Standard:
  Min 15 chars (password-only), breached-list check, no scheduled expiry
  Clinical workstations migrated to FIDO2 passkeys where supported
```

Within ninety days, standing EHR admins dropped from 140 to 0 (averaging 9 audited JIT elevations daily) and help desk password reset tickets fell by roughly half.

:::predict Under deny-overrides policy evaluation, an IAM policy has `ALLOW role:nurse -> ehr:BulkExport` on line 1 and `DENY * -> ehr:BulkExport` on line 5. What happens?
The request is **DENIED**. Unlike first-match firewall ACLs, **deny-overrides** evaluates all applicable rules and ensures any explicit `DENY` permanently overrides any matching `ALLOW`.
:::

:::warning Never confuse rule-based with role-based, or keep standing admin
**Role-based** ties rights to job titles (Nurse, Accountant); **rule-based** applies global conditions across everyone (block traffic from specific regions). Eliminate standing admin rights and spreadsheets containing domain credentials.
:::

:::exam-lens What SY0-801 tests on sp8-4.5b
Identify **MAC**, **DAC**, **RBAC**, **rule-based**, and **ABAC** from brief scenarios. Explain **PAM** (**JIT**, **vaulting**, **ephemeral credentials**), **separation of duties**, and modern **NIST SP 800-63-4** password guidance (length, blocklists, no arbitrary expiry, passkeys).
:::
