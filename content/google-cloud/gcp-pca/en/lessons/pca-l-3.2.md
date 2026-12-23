---
id: pca-l-3.2
exam: gcp-pca
exam_version: "standard exam guide current on 2026-11-24 (case studies: Altostrat Media, Cymbal Retail, EHR Healthcare, KnightMotives Automotive)"
objective_ids: [pca-3.2]
lang: en
title: "Designing for compliance: regulations, sovereignty and sensitive data"
summary: "How to design for legal and commercial compliance on Google Cloud: privacy and health regulations, data residency and sovereignty with Assured Workloads, payment card and personal data handling, and how shared responsibility applies."
origin: ai-draft
sources:
  - url: https://cloud.google.com/security/compliance
    title: "Google Cloud compliance resource center"
    checked: 2026-11-24
    expect: ["compliance"]
  - url: https://cloud.google.com/assured-workloads/docs/overview
    title: "Assured Workloads overview"
    checked: 2026-11-24
    expect: ["assured workloads"]
  - url: https://cloud.google.com/resource-manager/docs/organization-policy/overview
    title: "Organization Policy Service overview"
    checked: 2026-11-24
    expect: ["organization policy"]
  - url: https://cloud.google.com/sensitive-data-protection/docs/sensitive-data-protection-overview
    title: "Sensitive Data Protection overview"
    checked: 2026-11-24
    expect: ["sensitive data protection"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief European expansion enforces strict data residency and compliance
An education technology company sells a learning app to schools in the European Union and the United States. It stores children's progress data, teachers' accounts, and payments from parents for premium features. A school district's procurement questionnaire asks where data is stored, who can access it, whether the provider is certified, how children's data is protected, and how card payments are handled. The CTO asks the architect for a design that answers these questions with evidence rather than promises.
:::

## Map regulatory mandates, data residency, and IAM guardrails

### Regulations and what they ask for

Compliance requirements come from laws, contracts and industry rules. Examples the exam guide mentions by category:

- **Health record privacy** (for example HIPAA in the United States) requires safeguards for protected health information and agreements with service providers.
- **Children's privacy** (for example COPPA in the United States and special protections under the GDPR) restricts collecting and using children's data and requires parental consent in some cases.
- **Data privacy** laws (GDPR, LGPD and others) require lawful basis, data minimization, purpose limitation, rights of access and deletion, breach notification and controls on international transfers.
- **Ownership and sovereignty** requirements decide who controls data and keys, and where data and support personnel may be located.

The architect does not interpret law alone; legal and compliance teams decide what applies. The architect translates their requirements into technical controls and evidence.

### Shared responsibility

Google is responsible for the security of the cloud infrastructure and for compliance certifications of its services. The customer is responsible for how they configure and use services: identities, access, data classification, encryption choices, network exposure, application security and their own processes. Google's compliance resource center lists certifications and reports (for example ISO/IEC 27001, SOC 2 and SOC 3, PCI DSS), which customers use as part of their own audits, but these do not make a customer's application compliant by themselves.

### Data residency and sovereignty

- **Resource location restrictions**: the `gcp.resourceLocations` organization policy limits where resources can be created.
- **Assured Workloads** creates folders with compliance controls for specific regimes (for example EU data boundary, sovereign controls, US regulated workloads): it restricts locations and services, can require CMEK, and limits support access to personnel meeting criteria.
- **Key control**: CMEK and Cloud External Key Manager when customers or regulators require control over keys outside Google.
- **Access transparency and approval**: logs and approval of Google personnel access where available.

### Commercial and sensitive data

- **Payment card data**: minimize scope. Use a payment provider's hosted fields or tokenization so card numbers never touch your systems; if you must process them, isolate the cardholder data environment and follow PCI DSS.
- **Personally identifiable information (PII)**: classify it, restrict access, encrypt, mask or tokenize for analytics with Sensitive Data Protection, set retention, and support deletion requests.

### Evidence

Auditors want evidence: architecture diagrams, policy definitions (organization policies, IAM), configuration exports, audit logs, Security Command Center findings and remediation records, test results, and provider certifications. Infrastructure as code and policy as code make much of this evidence repeatable.

### Classifying data first

Compliance controls are easier to apply when every dataset carries a classification. A simple scheme with four levels (public, internal, confidential, restricted) is enough for most companies. Record the classification as a label or tag on projects, buckets and datasets, let Sensitive Data Protection discovery confirm it, and attach controls to each level: restricted data requires CMEK, a VPC Service Controls perimeter, Data Access logs and a named owner; internal data requires only standard IAM and default encryption. New systems then inherit the right controls from the classification instead of from individual negotiations with the compliance team.

```oca-lab
{
  "id": "pca-l-3-2-compliance-policy",
  "type": "policy",
  "evaluation": "deny-overrides",
  "title": "Compliance least-privilege check (deny-overrides)",
  "prompt": "Permit auditors read-only access to logs while explicitly denying deletion of audit logs and raw PII access.",
  "trademark": "Simulated browser lab aligned to the Google Cloud Professional Cloud Architect exam guide. Google Cloud and gcloud are trademarks of Google LLC. OpenCert Academy is not affiliated with Google LLC.",
  "rules": [
    {
      "id": "allow-audit-read",
      "effect": "ALLOW",
      "subject": "ext_auditor",
      "action": "logging:Read",
      "resource": "org/audit-sink",
      "enabled": true
    },
    {
      "id": "deny-log-delete",
      "effect": "DENY",
      "subject": "*",
      "action": "logging:Delete",
      "resource": "org/audit-sink",
      "enabled": false
    },
    {
      "id": "deny-pii-read",
      "effect": "DENY",
      "subject": "ext_auditor",
      "action": "data:ReadPII",
      "resource": "prod/customers",
      "enabled": false
    }
  ],
  "requests": [
    {
      "label": "ext_auditor reads immutable logs in org/audit-sink",
      "subject": "ext_auditor",
      "action": "logging:Read",
      "resource": "org/audit-sink",
      "expect": "ALLOW",
      "explain": "Read-only evidence access stays allowed."
    },
    {
      "label": "Any principal attempts to delete org/audit-sink logs",
      "subject": "ext_auditor",
      "action": "logging:Delete",
      "resource": "org/audit-sink",
      "expect": "DENY",
      "explain": "Enable deny-log-delete to preserve tamper-evident audit records."
    },
    {
      "label": "ext_auditor attempts raw PII read on prod/customers",
      "subject": "ext_auditor",
      "action": "data:ReadPII",
      "resource": "prod/customers",
      "expect": "DENY",
      "explain": "Enable deny-pii-read to enforce least privilege."
    }
  ]
}
```

## Enforce organizational constraints automatically across all projects

The architect's compliance design:

1. **Separate EU and US environments**: two folders, one using **Assured Workloads** with EU data boundary controls, one for US schools; organization policies restrict locations to `eu` and `us` respectively.
2. **Children's data**: data minimization in the app (no free-text profile fields, no location tracking), parental consent records stored with each child account, retention of progress data until the school ends the contract plus 90 days, then deletion jobs.
3. **Payments**: the app uses the payment provider's hosted payment page; the company stores only a payment token and the last four digits, which keeps its systems out of most PCI DSS scope.
4. **Access**: teachers see only their classes (row-level controls in the app and in BigQuery); support staff access through a ticket-based process with time-limited roles.
5. **Keys**: CMEK for the progress database and analytics datasets in each region.
6. **Evidence pack**: diagram, list of organization policies and Assured Workloads settings, IAM group design, audit log retention settings, Google's ISO 27001 and SOC 2 reports from the compliance resource center, and the deletion job test record.

An organization policy for the EU folder:

```bash
gcloud resource-manager org-policies allow gcp.resourceLocations in:eu-locations \
  --folder=567890123456
```

The procurement questionnaire is answered with references to this evidence pack.

### Data subject requests

Privacy laws give people rights to access, correct and delete their data. Design for them: keep an inventory of where each person's data lives (databases, analytics tables, logs, backups), build a request workflow that finds and exports or deletes it within the legal deadline, and record each request. Backups are usually handled by retention expiry rather than editing, which the privacy notice should explain.

Maintain an up-to-date mapping matrix tying each regulatory article to specific Org Policies, CMEK regions, audit log sinks, and retention locks.

:::predict Which Google Cloud feature restricts resource creation to approved geographic regions automatically?
Organization Policy constraints (`constraints/gcp.resourceLocations`) enforce approved regions across folders and projects regardless of individual IAM edits.
:::

:::warning Avoid relying on manual review alone to enforce residency boundaries
- **Treating Google's certifications as your compliance.** They cover the provider; your configuration and processes need their own controls.
- **Data residency by convention only.** Engineers create resources in the wrong region. Enforce with organization policies or Assured Workloads.
- **Handling card numbers in your own systems.** It expands PCI DSS scope. Use tokenization and hosted payment fields.
- **Collecting more personal data than needed.** It increases risk and obligations. Minimize.
- **No deletion process.** Privacy rights cannot be honored. Build and test deletion.
- **No evidence trail.** Auditors cannot verify controls. Keep policies in code and logs retained.
:::

:::exam-lens Translate legal and compliance rules into preventive cloud controls
- Translate health, children's privacy, data privacy and sovereignty requirements into technical controls.
- Use organization policies, Assured Workloads, CMEK and EKM for residency and sovereignty.
- Minimize scope for payment card data and protect PII with Sensitive Data Protection.
- Explain shared responsibility and the use of provider certifications in audits.

Key takeaways:

- Legal teams decide what applies; architects implement controls and evidence.
- Shared responsibility: Google secures the platform; you secure your use of it.
- Residency and sovereignty are enforced with location policies, Assured Workloads and key control.
- Minimize sensitive data, tokenize payments and protect PII.
- Keep evidence repeatable with policy and infrastructure as code.
:::
