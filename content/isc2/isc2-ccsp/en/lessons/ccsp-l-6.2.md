---
id: ccsp-l-6.2
exam: isc2-ccsp
exam_version: "Exam outline effective 2026-08-01"
objective_ids: [ccsp-6.2]
lang: en
title: "Privacy issues in the cloud"
summary: "How privacy applies to cloud computing: contractual versus regulated private data, country-specific legislation, jurisdictional differences, privacy principles and standards such as ISO/IEC 27018 and the GDPR principles, and privacy impact assessments."
origin: ai-draft
sources:
  - url: https://commission.europa.eu/law/law-topic/data-protection_en
    title: "Data protection (European Commission)"
    checked: 2026-11-24
    expect: ["data protection"]
  - url: https://www.iso.org/standard/27018
    title: "ISO/IEC 27018:2025, Guidelines for protection of PII in public clouds acting as PII processors"
    checked: 2026-11-27
    expect: ["27018"]
  - url: https://www.nist.gov/privacy-framework
    title: "NIST Privacy Framework"
    checked: 2026-11-24
    expect: ["privacy framework"]
  - url: https://csrc.nist.gov/pubs/sp/800/122/final
    title: "NIST SP 800-122"
    checked: 2026-11-24
    expect: ["personally identifiable information"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A health and fitness app company stores users' workouts, heart-rate data and payment details in a public cloud and uses an analytics SaaS. It expands from Europe to Brazil and the United States. The privacy officer must answer: which data is regulated, which is only protected by contract, which laws apply in each market, what the cloud provider must do as a processor, and whether the new heart-rate insights feature needs a privacy impact assessment.
:::

## What you need to know

### Types of private data

- **Regulated private data**: protected by law, such as personal data under the GDPR or LGPD, health information under health privacy laws, financial data under sector rules. Obligations apply regardless of contracts.
- **Contractual private data**: protected because contracts say so, such as client confidential data or card data under PCI DSS (an industry standard enforced by contracts). Obligations depend on agreements.

Many datasets are both.

### Privacy principles

Most privacy laws share principles, reflected in the GDPR: **lawfulness, fairness and transparency**, **purpose limitation**, **data minimization**, **accuracy**, **storage limitation**, **integrity and confidentiality**, and **accountability**. Data subjects have rights such as access, rectification, erasure, restriction, portability and objection. Some data (health, biometrics, children's data) needs extra protection.

### Roles

- **Data controller**: decides why and how personal data is processed (the app company).
- **Data processor**: processes data on the controller's behalf (the cloud provider, the analytics SaaS).
- **Sub-processor**: a processor's provider.
- **Data subject**: the person the data is about.

Controllers must use processors that give sufficient guarantees, with contracts (data processing agreements) covering instructions, confidentiality, security, sub-processors, assistance with rights and breaches, deletion or return of data, and audits.

### Country-specific legislation and jurisdictional differences

- **EU and EEA**: GDPR, with strict transfer rules (adequacy decisions, standard contractual clauses) and 72-hour breach notification to authorities.
- **Brazil**: LGPD, similar principles, a national data protection authority, legal bases including consent and legitimate interest.
- **United States**: no single federal law; sector laws (HIPAA for covered entities and business associates, GLBA for financial institutions, COPPA for children) and state laws such as California's consumer privacy law.
- **Other regions** have their own laws, some with data localization.

Differences include definitions of personal data, legal bases, consent rules, breach timelines and transfer restrictions.

### Standards

- **ISO/IEC 27018**: code of practice for protecting personal data in public clouds acting as processors (consent for use, transparency, no use of data for marketing without consent, return and deletion).
- **ISO/IEC 27701**: privacy information management extension to ISO/IEC 27001.
- **NIST Privacy Framework**: helps organizations manage privacy risk with functions similar to the Cybersecurity Framework.

### Privacy impact assessment

A **privacy impact assessment (PIA)**, called a DPIA under the GDPR when high risk is likely, describes the processing, assesses necessity and proportionality, identifies risks to individuals and plans mitigations. New technologies, large-scale health data and profiling usually require one.

### Cross-border transfers in practice

When personal data leaves the EU or EEA, the GDPR requires a transfer mechanism: an adequacy decision for the destination country, standard contractual clauses with a transfer impact assessment, binding corporate rules, or a narrow derogation. Support access from other countries and sub-processors abroad also count as transfers. Keep a register of transfers per provider, with the mechanism used and supplementary measures such as encryption with keys held in the EU. Similar transfer rules exist in Brazil's LGPD and other laws, with their own mechanisms.

### Privacy and security together

Security protects data from unauthorized access; privacy also limits what authorized parties do with it. A system can be secure and still break privacy rules, for example by using data for a new purpose without a legal basis. Review new uses of data with the privacy team, not only new systems.

### A worked example: tracing one person's data
A useful drill is to pick one real customer record and trace it. It starts in the web sign-up form, lands in the production database, is copied into the CRM, exported nightly to the analytics provider, and appears in support tickets and backups. Each stop needs an answer to the same questions: who is the controller, who is the processor, which country is the data in, how long is it kept and how would an erasure request reach it. Teams that run this drill once a year usually find at least one copy nobody had listed, often an old export in a storage bucket.

## How it works in practice

The privacy officer's plan:

1. **Classification**: heart-rate and workout data as health-related personal data (regulated, special protection in the EU); payment details handled by the payment provider (contractual, PCI DSS), with only tokens stored.
2. **Processors**: data processing agreements with the cloud provider and the analytics SaaS; analytics receives pseudonymized IDs and aggregated metrics only; the provider's ISO/IEC 27018 certificate is reviewed.
3. **Jurisdictions**: EU users' data in EU regions; Brazilian users' data in a Brazilian region where possible with LGPD-compliant notices; US users covered by state law notices and, because the company is not a HIPAA covered entity, by consumer health data rules where applicable (legal confirms).
4. **DPIA** for heart-rate insights: purpose, legal basis (explicit consent for health data), data minimization (no raw data in analytics), retention (raw data 24 months), user controls (turn off, delete), and risk mitigations; approved with conditions.
5. **Rights handling**: self-service export and deletion in the app, propagated to the analytics SaaS through API within 30 days.

DPIA risk entry example:

```
Risk: re-identification of users from heart-rate patterns shared with analytics provider
Likelihood: medium | Impact: high
Mitigation: share only daily aggregates, remove device IDs, contractual ban on re-identification
Residual risk: low (accepted by DPO, 2026-11-20)
```

### Privacy by design

Build privacy into systems from the start: collect less, keep it shorter, pseudonymize early, give users controls, and default to the most privacy-protective settings. These choices are easier than retrofitting after a regulator's inquiry.

:::predict Evidence check: A product team wants to copy customer support records into a new analytics workspace. The records include contact details and free-text notes, and the proposed workspace has a broader user group. What should the privacy reviewer require?

Require the team to state the purpose, data fields, users, retention period, and transfer path before approving the copy. Remove fields that are not needed, restrict access to the approved analytics group, and define deletion and review dates. Assess whether the new use and location fit the original notice and applicable obligations. If the purpose or safeguards are unclear, pause the transfer and complete the privacy impact review. Security controls support privacy, but they do not supply a valid purpose.
:::

```oca-lab
{
  "id": "ccsp-6-2-privacy-review",
  "type": "branch",
  "title": "Review a proposed data use",
  "start": "purpose",
  "nodes": {
    "purpose": {
      "prompt": "A team proposes copying support records to analytics with a larger user group. What should the reviewer establish first?",
      "choices": [
        {
          "label": "Approve because the source system already stores the records.",
          "verdict": "avoid",
          "outcome": "The new use remains unassessed.",
          "explain": "Existing storage does not authorize broader access or purpose."
        },
        {
          "label": "Purpose, needed fields, users, retention, and transfer path.",
          "verdict": "best",
          "outcome": "The proposed processing can be assessed in context.",
          "explain": "These facts define the use and its exposure.",
          "next": "safeguards"
        }
      ]
    },
    "safeguards": {
      "prompt": "The purpose is approved, but free-text notes are not needed for the analysis. What should happen before transfer?",
      "choices": [
        {
          "label": "Exclude unneeded notes and restrict access to the approved group.",
          "verdict": "best",
          "outcome": "The transfer is minimized and access is bounded.",
          "explain": "Data minimization and access control address distinct risks."
        },
        {
          "label": "Copy all fields and rely on the workspace login.",
          "verdict": "avoid",
          "outcome": "Unneeded personal data is exposed.",
          "explain": "Authentication does not reduce unnecessary collection."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Treating all private data the same.** Regulated and contractual data have different obligations.
- **No processing agreements with providers.** Required by law in many places. Sign them.
- **Ignoring jurisdictional differences.** Consent and breach rules vary. Adapt per market.
- **Sending full personal data to analytics.** Minimize and pseudonymize first.
- **Skipping the DPIA for health or profiling features.** Regulators expect it. Assess before launch.
- **Deletion that does not reach processors.** Rights requests stay incomplete. Propagate deletions.
:::

:::exam-lens Exam focus
- Distinguish contractual and regulated private data.
- Apply privacy principles and data subject rights.
- Explain controller, processor and sub-processor duties.
- Compare country-specific privacy laws and transfer rules.
- Use ISO/IEC 27018 and PIAs or DPIAs.
:::

## Summary

- Private data is protected by law, by contract, or both.
- Shared principles: transparency, purpose limitation, minimization, storage limitation, security, accountability.
- Controllers stay accountable; processors act under contracts.
- Laws differ by country; design per jurisdiction.
- PIAs and privacy by design reduce risk before launch.
