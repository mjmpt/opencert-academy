---
id: cbr-l-5.9
exam: cbrops
exam_version: "v1.2 (200-201 CCNACBR)"
objective_ids: [cbr-5.9]
lang: en
title: "Protected data: PII, PSI, PHI and intellectual property"
summary: "Recognizing the kinds of sensitive data that drive security and reporting duties (personally identifiable information, personal security information, protected health information and intellectual property), examples of each, how the SOC uses data classification during an incident, and why the data type changes notification and priority."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/pubs/sp/800/122/final
    title: "SP 800-122, Guide to Protecting the Confidentiality of Personally Identifiable Information (NIST)"
    checked: 2026-11-25
    expect: ["personally identifiable information"]
  - url: https://csrc.nist.gov/glossary/term/protected_health_information
    title: "Protected health information (NIST CSRC glossary)"
    checked: 2026-11-25
    expect: ["health"]
  - url: https://csrc.nist.gov/glossary/term/intellectual_property
    title: "Intellectual property (NIST CSRC glossary)"
    checked: 2026-11-25
    expect: ["intellectual property"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A SOC analyst at a company that runs employee benefits for other businesses investigates an alert: a cloud storage bucket was made public for six hours over the weekend. The bucket contains thousands of files. Before anyone can decide whether this is a minor mistake or a reportable breach, the team needs to know what kind of data was in it. A list of file names suggests a mix: spreadsheets with names and salaries, PDFs of medical claim forms, a folder of password reset answers, and the source code for the company's benefits calculator. Each type brings different duties and a different priority.
:::

## What you need to know

### Why the data type matters

Laws, contracts and industry rules attach duties to certain data types: how it must be protected, who may see it, and who must be told if it is exposed. In an incident, the type of data involved often decides the severity, the stakeholders, and the deadlines. The SOC does not decide legal questions, but it must recognize sensitive data quickly and tell the people who do.

### Personally identifiable information (PII)

NIST SP 800-122 defines PII as any information about an individual that can be used to distinguish or trace their identity, such as name, social security number, date and place of birth, mother's maiden name or biometric records, and any other information that is linked or linkable to an individual, such as medical, educational, financial and employment information. Examples: full name with home address, passport number, driver's licence number, email address, phone number, salary records.

SP 800-122 recommends assessing the confidentiality impact level of PII (low, moderate or high) using factors such as how identifiable the data is, how many people are affected, how sensitive each field is, and the context of use. A list of names alone is lower impact than names with social security numbers.

### Personal security information (PSI)

PSI is data used to secure a person's accounts and identity: passwords, PINs, answers to security questions, private keys, and authentication tokens. Exposure lets an attacker take over accounts directly, often across many services if people reuse secrets. PSI should never be stored in plain text, and its exposure demands immediate resets.

### Protected health information (PHI)

PHI is individually identifiable health information held or sent by a covered entity or its business associate under the US HIPAA rules. It covers past, present or future physical or mental health, the provision of health care, and payment for health care, when it identifies or could identify the person. Examples: medical claim forms with patient names, lab results with patient numbers, appointment records, insurance member IDs linked to diagnoses. HIPAA's Breach Notification Rule sets duties to notify individuals, the regulator and in some cases the media.

### Intellectual property (IP)

Intellectual property is the organization's valuable creations: source code, designs, formulas, research data, product plans, trade secrets, and copyrighted content. IP is not personal data, so privacy laws may not apply, but its loss can harm competitiveness and may break contracts with partners. Trade secret protection may depend on showing that reasonable measures were taken to keep the data secret.

### Other regulated data

Payment card data is governed by PCI DSS, which sets strict rules for storing and handling card numbers. Many countries have their own privacy laws, such as the GDPR in Europe and LGPD in Brazil, with their own definitions of personal data and breach deadlines. The SOC should know which ones apply to the organization.

### Using classification in the SOC

Data classification labels (for example public, internal, confidential, restricted) and data loss prevention (DLP) tools help the SOC know what is at risk. A DLP alert can show which pattern matched, such as a card number or a social security number. Asset inventories should record which systems hold which data types, so an alert on a host can be enriched with "this server stores PHI".

### Minimizing what you hold

The safest sensitive data is data the organization does not keep. SP 800-122 recommends minimizing the collection and retention of PII to what is strictly needed for the business purpose. Practical steps include deleting old records on a schedule, masking or truncating identifiers that staff do not need to see in full, and using tokenization so that applications store a token instead of the real card or account number. For the SOC, minimization shrinks the impact of every incident, because there is simply less to expose.

### Logs can hold protected data too

Security logs themselves may contain PII, PSI or PHI: user names, IP addresses, email subjects, URLs with patient numbers, or, through careless logging, passwords and tokens. Access to the SIEM should be restricted and audited, retention should follow policy, and developers should avoid logging secrets.

## How it works in practice

### Sorting the bucket contents

The analyst samples the files with the privacy officer and records the types:

```text
Folder              Example content                         Data type   Impact note
payroll/            name, employee ID, salary, bank details  PII         moderate to high
claims/             patient name, diagnosis, claim amount    PHI         high; HIPAA BA duties
security/           user ID + security question answers      PSI         high; force resets
src/calculator/     source code and pricing formulas         IP          high to business
```

The access logs show 14 unknown IP addresses downloaded files during the six hours, including files from `claims/` and `security/`. That moves the incident to high severity.

### What the data types trigger

PHI exposure triggers the business associate agreement with the client health plans and HIPAA breach analysis, led by legal and the privacy officer. PSI exposure triggers forced reset of security questions and passwords for the affected users and a move to stronger authentication. PII exposure brings in data protection laws in the states and countries of the employees. IP exposure is reported to the CTO and the product owner, and the code is checked for embedded secrets, which are rotated. The SOC's part is fast recognition, preserved access logs and an accurate list of which files were downloaded.

:::warning Common pitfalls
- **Treating all data the same.** Type decides duties and deadlines.
- **Ignoring PSI.** Exposed passwords and answers allow immediate takeover.
- **Forgetting linkable data.** Fields that seem harmless can identify people when combined.
- **Assuming IP is unregulated.** Contracts and trade secret law still apply.
- **No data map.** Without knowing where sensitive data lives, scoping is slow.
:::

:::exam-lens Exam focus
- Define and recognize PII, PSI, PHI and intellectual property.
- Give examples of each data type.
- Explain why the data type affects incident severity and notification.
- Know that SP 800-122 covers PII and that HIPAA governs PHI in the US.
:::

## Case review: evidence, alternatives, and resolution

Filenames are clues, not a reliable data inventory. Sample records with authorized privacy or data owners, inspect metadata and access logs, and establish which objects were reachable or downloaded during the exposure. PII can be identifying alone or linkable when combined with other fields. PHI depends on individually identifiable health information and the applicable context, including the covered entity or business associate relationship. Passwords, recovery answers, tokens, and private keys are authentication secrets even when they do not fit a familiar regulatory label. Source code and pricing logic may be intellectual property with contractual or trade-secret implications. Synthetic data lowers privacy impact only if it is genuinely non-identifying; copied production records with masked names can remain linkable. Provide decision makers with confirmed categories, uncertain categories, object counts, time window, access evidence, and the method used to sample. Clearly label what is not yet known. The SOC should not make a legal notification determination alone, but it must route facts quickly enough for legal and privacy teams to assess obligations. A common error is to call the event harmless because most files were synthetic. Another is to label every object regulated based on a folder name. Both conclusions skip evidence. Preserve access logs, restrict further exposure, and avoid copying sensitive samples into ordinary tickets. Record the data owner and retention location. After the incident, improve classification tags and retention so future scoping can rely on trustworthy metadata. The response priority should reflect sensitivity, affected population, access evidence, and business impact, not just the largest file count.

## Summary

- PII identifies or can be linked to a person.
- PSI secures a person's accounts and must be reset if exposed.
- PHI is identifiable health information under HIPAA.
- Intellectual property is valuable business information such as code and designs.
- The data type shapes priority, stakeholders and reporting duties.

:::predict A shared bucket was exposed for two hours. Its filenames mention payroll and claims, but a sample shows some records are synthetic training data, while another folder contains named employees and account recovery answers. What should the SOC report to privacy and business owners while classification is still being confirmed?
Report confirmed and uncertain data categories, exposed object scope, access evidence, and the sampling method. Route legal notification decisions to authorized privacy and legal owners. Revisit the evidence before escalating the conclusion.
:::
