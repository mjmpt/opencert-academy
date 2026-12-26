---
id: cissp-l-2.6
exam: isc2-cissp
exam_version: "Exam outline effective 2024-04-15"
objective_ids: [cissp-2.6]
lang: en
title: "Determine data security controls and compliance requirements"
summary: "Data states, scoping and tailoring, standards selection and protection methods such as DRM, DLP and CASB."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/glossary/term/tailoring
    title: "Tailoring (NIST CSRC glossary)"
    checked: 2026-11-23
    expect: ["tailoring"]
  - url: https://csrc.nist.gov/glossary/term/data_loss_prevention
    title: "Data loss prevention (NIST CSRC glossary)"
    checked: 2026-11-23
    expect: ["data loss"]
  - url: https://csrc.nist.gov/glossary/term/digital_rights_management
    title: "Digital rights management (NIST CSRC glossary)"
    checked: 2026-11-23
    expect: ["rights"]
  - url: https://www.pcisecuritystandards.org/
    title: "PCI Security Standards Council"
    checked: 2026-11-23
    expect: ["pci"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A telehealth company handles patient video visits, prescriptions, billing and analytics. It operates in three countries, accepts card payments, uses a cloud analytics platform and shares anonymized data with a research partner. Auditors are coming, and the product team wants to launch a new feature that stores consultation notes in a free-text field. The security manager must decide which controls apply to which data, check that the choices meet compliance needs, and explain to engineers why some data gets stronger protection than other data.
:::

## What you need to know

### Controls follow data and obligations

Data security controls are chosen based on three inputs.

1. **Classification and value** of the data (from the earlier lessons).
2. **Legal, regulatory and contractual obligations** attached to that data type.
3. **Risk assessment** of threats and the state of the data (at rest, in transit, in use).

The aim is to apply the right controls in the right place at a sensible cost, and be able to show evidence to auditors.

### Scoping and tailoring

Frameworks ship with a large catalogue of controls. Organizations do not apply them blindly.

- **Scoping**: decide which systems and data are in scope for a given standard. PCI DSS applies to the cardholder data environment, so segmentation reduces scope and effort.
- **Tailoring**: adjust the baseline of controls to the organization's context by removing, adding or modifying controls, with documented rationale.
- **Compensating controls**: alternatives that meet the intent of a requirement when the stated control cannot be applied.
- **Control inheritance**: a system relies on controls provided by a platform or provider, such as physical security in a cloud data center. Document who provides what, using a shared responsibility model.

### Standards and baselines

| Source | Typical use |
|---|---|
| PCI DSS | Payment card data security, applied through card brand contracts |
| HIPAA Security Rule | Protection of electronic protected health information in the US |
| GDPR and other privacy laws | Personal data security and accountability |
| ISO/IEC 27001 and 27002 | Management system and control catalogue |
| NIST SP 800-53 and SP 800-171 | Controls for federal systems and for protecting controlled unclassified information in contractor systems |
| Sector rules | Financial, energy, telecommunications and others |

### Technical controls by data state

| State | Controls |
|---|---|
| At rest | Full disk or database encryption, file-level encryption for sensitive fields, key management with separation from data, access control, backup protection |
| In transit | TLS for web and APIs, VPN, secure file transfer, mutual authentication, email encryption where needed |
| In use | Strong authentication, role-based access, masking of fields in user interfaces, application controls, secure enclaves for highly sensitive processing |

Key management is part of data security. Encryption is only as strong as the protection of the keys, their rotation, backup and destruction.

### Data loss prevention and rights management

- **Data loss prevention (DLP)** inspects data in motion, at rest and at endpoints, and blocks or warns on policy violations, such as card numbers in email.
- **Digital rights management (DRM) or information rights management** attaches usage rights to a file so that protection travels with it: no print, no forward, expiry date.
- **Cloud access security brokers (CASB)** and cloud security posture tools monitor SaaS and cloud data.
- **Database activity monitoring** watches queries on sensitive stores.

### Privacy engineering

Design systems so that privacy is built in: collect less, separate identifiers from content, set purposes, give people access and deletion paths, and keep records of processing. Privacy impact assessments (data protection impact assessments) are performed for new high-risk processing.

### Evidence and compliance

Controls matter only if you can prove them. Collect evidence continuously: configuration exports, access review records, scan results, training logs and policy approvals. Map each control to the requirement it satisfies, so that one control can serve multiple standards. Internal audits and readiness reviews find gaps before external auditors do.

### Third parties and sharing

Data shared with partners needs a contract that sets purpose, security requirements, return or deletion and audit rights. For analytics and research, apply de-identification and test for re-identification risk.

## How it works in practice

### Building a control map for the telehealth company

| Data type | Obligations | Key controls | Evidence |
|---|---|---|---|
| Patient health records | Health privacy law, GDPR special category data | Field encryption, role-based access with break-glass logging, audit trails, retention limits | Access review, log samples, DPIA |
| Payment card data | PCI DSS | Tokenization via payment provider, network segmentation, no card data stored | Scope diagram, provider attestation |
| Video session streams | Privacy law, contract | TLS with strong ciphers, no recording by default, consent screen | Configuration export, consent logs |
| Analytics extracts | Privacy law, research agreement | De-identification, small-cell suppression, restricted workspace | Re-identification test report |
| Consultation notes (new free text) | Health privacy law | Classify as sensitive health data, encrypt field, DLP scanning for identifiers, access only by treating clinician | Design review record |

### Reducing PCI scope

Instead of handling card numbers, the company redirects payment to the provider's hosted page and receives a token. The cardholder data environment shrinks to the provider. The company still has duties: manage the redirect integrity, keep the provider's attestation of compliance on file and review it yearly.

### A tailoring record

```
Baseline:      NIST SP 800-53 moderate-type set, adapted to company risk
Control:       Session lock after 15 min inactivity
Tailoring:     Clinical workstations: 30 min with proximity badge logoff
Rationale:     Patient safety, shared stations in treatment rooms
Compensating:  Badge-based auto-logoff when clinician leaves,
               screen privacy filters, monitoring of idle sessions
Approved by:   CISO and clinical lead; review 2027-06
```

### Collecting evidence

Create a calendar of recurring evidence: quarterly access reviews, monthly vulnerability scans, yearly penetration test, and training attestations. Store records in a controlled repository labeled by control ID.

:::predict Evidence: A finance team wants to send payroll files to a new hosted service, but the vendor review is incomplete and the destination is not on the approved list. What control decision is appropriate?
Block the payroll transfer until the destination passes vendor review and the data owner approves its purpose and handling. Check access, retention, deletion, encryption responsibilities, and incident terms. If finance must proceed meanwhile, use an already approved service and record that temporary choice; an unlisted destination is not authorized by urgency.
:::

### Worked example: Applying the decision

Pause the transfer and identify the data owner, classification, destination, and business purpose. The security team should assess the service against the organization’s requirements before approving data movement. A policy statement alone is insufficient: the workflow needs an enforceable destination rule, an owner, and a review path for legitimate exceptions. A data loss prevention control can alert or block a transfer, but the alert must route to staff who can make a timely decision. The team should verify what the service stores, who can access it, how the provider handles deletion, and what evidence supports its commitments. If the service is approved, document permitted fields, access roles, retention, encryption responsibilities, and incident contacts. Test the rule with a harmless sample that contains no payroll information. Confirm that an approved destination succeeds and an unapproved destination is stopped or escalated as designed. Keep the test result with the control record. If the business need is urgent, use an already approved channel and record the temporary operational choice. Do not treat urgency as approval to bypass the data owner.



:::warning Common pitfalls
- **Applying all controls everywhere.** Scoping and tailoring save money and focus attention.
- **Treating compliance as security.** Meeting a standard sets a floor, not full protection.
- **Weak key management.** Encrypted data with exposed keys is not protected.
- **Forgetting shared responsibility.** Cloud providers secure their part, the customer secures configuration and data.
- **No evidence.** An unproven control counts as missing in an audit.
- **Sharing data without contract terms.** Liability and legal duties stay with you.
:::

:::exam-lens Exam focus
- Choose controls based on data type, state and obligation, not on a preferred product.
- Understand scoping, tailoring, compensating controls and inheritance.
- Match DLP, DRM, tokenization and encryption to scenarios.
- Recognize which standards attach to which data types.
- Select answers that provide evidence and use key management properly.
:::

## Summary

- Controls are chosen from classification, legal obligations and risk.
- Scope narrowly, tailor with documented reasons and use compensating controls when needed.
- Protect data at rest, in transit and in use, with disciplined key management.
- DLP, rights management and monitoring address leakage and misuse.
- One control can serve several standards if mapped and evidenced.
- Contracts and de-identification govern what leaves the organization.
