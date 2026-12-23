---
id: sp8-l-5.1
exam: secplus-v8
exam_version: "V8, launched 2026-11-17, retirement estimated 3 years after launch"
objective_ids: [sp8-5.1]
lang: en
title: "Governance, risk and compliance artifacts: policies, standards, procedures, guidelines and plans"
summary: "The documents that run a security program, how they differ in authority and detail, and the policies the exam expects you to know."
origin: ai-draft
sources:
  - url: https://www.nist.gov/cyberframework
    title: "Cybersecurity Framework (NIST)"
    checked: 2026-11-24
    expect: ["Cybersecurity Framework"]
  - url: https://csrc.nist.gov/pubs/sp/800/53/r5/upd1/final
    title: "SP 800-53 Rev. 5, Security and Privacy Controls (NIST)"
    checked: 2026-11-24
    expect: ["controls"]
  - url: https://csrc.nist.gov/pubs/sp/800/34/r1/upd1/final
    title: "SP 800-34 Rev. 1, Contingency Planning Guide (NIST)"
    checked: 2026-11-24
    expect: ["contingency"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Splitting a 60-page catch-all security document
A 400-employee fintech startup maintains a single 60-page file titled "IT Security Policy" last edited three years ago. It blends board-level mandates, TLS cipher requirements, step-by-step VPN client screenshots, and tips for selecting laptop bags. Nobody reads it. When a partner bank sends a due-diligence questionnaire requesting the firm's Acceptable Use Policy, Incident Response Plan, Change Management Procedure, and Encryption Standard, the new Head of Security has one month to build a clean, auditable document hierarchy.
:::

## The GRC artifact hierarchy

Separating governance documents lets each layer evolve at its own cadence without forcing the board to re-approve minor tool updates, matching the **Govern** function of **NIST Cybersecurity Framework (CSF) 2.0** and **NIST SP 800-53**:

| Artifact | Purpose | Mandatory? | Approval authority | Concrete example |
|---|---|---|---|---|
| **Policy** | High-level strategic intent and binding principles | Yes | Board / executive leadership | "All sensitive data must be encrypted at rest and in transit" |
| **Standard** | Specific, measurable technical or process rules | Yes | Security / IT leadership | "TLS 1.2+ with modern ciphers; AES-256 for storage" |
| **Procedure** | Exact step-by-step task execution instructions | Yes (for task) | Process / team owner | "Steps to enable BitLocker recovery escrow on new laptops" |
| **Guideline** | Flexible recommendations and best practices | No (advisory) | Security team | "Practical tips for recognizing phishing on mobile phones" |

### Core policies, standards, and operational procedures

- **Essential policies**: **Acceptable Use Policy (AUP)** (permitted use of corporate systems and email), **Information Security Policy**, **Business Continuity (BC) Policy**, **Disaster Recovery (DR) Policy** (supported by **NIST SP 800-34**), **Incident Response Policy**, **Secure SDLC Policy**, and **Change Management Policy**.
- **Core standards**: Password & Authentication, Access Control, Physical Security, and Encryption standards.
- **Repeatable procedures and playbooks**: Change Management workflow, Joiner/Mover/Leaver onboarding and offboarding, and targeted incident **playbooks** (phishing, ransomware).

External drivers shape every artifact: **regulatory mandates** (financial supervisors, privacy agencies), **legal obligations**, **industry frameworks** (such as payment card rules), and **local, national, and global laws** wherever customers reside.

## Governance structures, ownership, and framework mapping

Security oversight scales through clear roles: **boards** approve risk appetite and top-level policies; **steering committees** coordinate cross-departmental execution; and **government regulators** enforce statutory baselines. **Centralized** governance yields uniform decisions (sometimes slower), whereas **decentralized** governance grants autonomy to business units (faster, yet uneven).

Every artifact requires a **named owner**, **version history**, **approval date**, and **scheduled review cycle** (at least annually, and after major mergers, incidents, or legal shifts). Track approved deviations in a formal **exception register** listing compensating controls and expiry dates. Mapping artifacts directly to CSF 2.0 or SP 800-53 controls turns customer security questionnaires from multi-week fire drills into quick table lookups.

## Writing practical governance documents staff actually follow

Governance fails quietly when policies read like dense legal contracts buried inside forgotten intranet folders. Apply four plain-language rules across every artifact:

1. **One requirement per sentence**: replace ambiguous phrasing ("systems should generally be protected adequately") with testable obligations ("All corporate laptops must run full-disk encryption escrowed to MDM").
2. **Clear scope and consequences**: state explicitly which employees, contractors, cloud accounts, and devices fall under the rule, alongside proportionate enforcement paths for intentional violations.
3. **Cross-reference instead of duplicating**: link `POL-01` directly to `STD-02` and `PRC-01` so updating a cipher list requires editing one standard rather than twelve separate policies.
4. **Central searchable hub and attestation logs**: host current approved versions in a single read-only repository, archiving superseded PDFs clearly, and collect dated annual **AUP acknowledgements** inside the HR/LMS system.

## Aligning governance with frameworks and audits

Organizations rarely invent control catalogs from scratch. Mapping every internal policy, standard, and procedure to **NIST CSF 2.0** outcomes (`Govern`, `Identify`, `Protect`, `Detect`, `Respond`, `Recover`) or **NIST SP 800-53 Rev. 5** control families instantly highlights coverage gaps before regulators or enterprise customers ask. Maintain a living **evidence column** beside each mapped requirement noting exactly which system report proves compliance (for instance, MDM encryption dashboard export, GitHub branch-protection screenshot, or quarterly access-review sign-off).

Additionally, match **centralized** versus **decentralized** governance to business reality. Highly regulated banks typically favor **centralized** committees enforcing strict uniform standards worldwide, while global multi-brand conglomerates often use a **hybrid model**: one mandatory corporate baseline paired with local business-unit standards reflecting regional statutes.

## Lifecycle maintenance, exception registers, and stakeholder roles

Static governance documents decay rapidly as cloud platforms, AI tooling, and statutory rules shift. Run a disciplined **annual review calendar** (and trigger out-of-cycle updates immediately after mergers, major breaches, new regulations, or platform migrations). Track every artifact's metadata in a master register recording ID, owner, approver, version, effective date, next review date, and mapped regulatory controls.

Whenever a business unit cannot satisfy a mandatory standard immediately (for instance, a legacy factory controller incapable of TLS 1.3), avoid informal side agreements. Record the gap inside the **exception register** with five mandatory fields: rule bypassed, business justification, compensating control implemented (such as isolated VLAN plus jump host), approving authority (risk owner plus CISO), and hard expiration date (commonly 90 to 180 days). Auditors treat a well-maintained exception register as proof of mature governance rather than weakness.

Finally, clarify distinct oversight duties across the enterprise: the **board of directors** defines risk appetite and endorses top-level policies; the **security steering committee** resolves cross-departmental resource trade-offs; **process owners** keep procedures and playbooks accurate; and **all employees and contractors** uphold the Acceptable Use Policy daily.

Integrating governance directly into onboarding, procurement, and **change advisory board (CAB)** checklists turns written artifacts into lived operational habits. Rather than dusting off static PDFs once a year for auditors, teams reference standards naturally when deploying new cloud platforms, selecting software vendors, granting privileged access, or responding to high-severity incidents across global business units. Clear version numbers and executive sponsorship keep governance documentation credible during customer reviews and regulatory inspections alike.

## Reorganizing the fintech's document set (v1.0)

```text
POL-01  Information Security Policy (4 pp., board approved)
POL-02  Acceptable Use Policy (3 pp., signed at onboarding)
POL-03  Incident Response Policy        POL-04  Change Management Policy
POL-05  BC / DR Policy                  POL-06  Secure SDLC Policy

STD-01  Password & Auth Standard        STD-02  Encryption Standard
STD-03  Access Control Standard         STD-04  Physical Security Standard

PRC-01  Change Management Procedure     PRC-02  Joiner/Mover/Leaver Procedure
PB-01   Phishing Playbook               PB-02   Ransomware Playbook

GDL-01  Secure Remote Work Guidelines   (laptop-bag advice moves here!)
```

When the partner bank asks how customer data is encrypted in transit, security answers with one unbroken chain: `POL-01` (mandate) -> `STD-02` (TLS 1.2+ requirement) -> load balancer configuration procedure -> recent external TLS scan report.

:::predict An engineer argues that "Use a password manager for personal work sites" should go into a Guideline rather than a Standard. What is the practical difference?
A **Standard is mandatory** and auditable (non-compliance requires a formal exception). A **Guideline is advisory** and describes recommended best practice without creating an audit violation if skipped.
:::

:::warning Keep tool steps out of board-level policies
Putting exact firewall menu clicks or cipher versions inside a board-approved policy makes the document obsolete the moment a vendor ships an update. Keep policies stable and high-level; place measurable rules in standards and exact clicks in procedures.
:::

:::exam-lens What SY0-801 tests on sp8-5.1
Distinguish **policies**, **standards**, **procedures**, and **guidelines** by mandatory status, detail level, and approval authority. Recognize **AUP**, **BC/DR**, **IR**, **SDLC**, and **change management** policies, and compare **centralized** vs. **decentralized** governance.
:::
