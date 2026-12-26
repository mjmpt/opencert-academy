---
id: cgrc-l-1.1c
exam: isc2-cgrc
exam_version: "exam outline effective June 15, 2024"
objective_ids: [cgrc-1.1]
lang: en
title: "Security and privacy concepts: CIA, privacy principles and data protection duties"
summary: "Security properties can trade off against each other and must be balanced explicitly. Privacy governs purpose, minimization, transparency and retention. Classification determines handling rules across the data lifecycle. Copies inherit sensitivity unless properly transformed. Security and privacy owners must jointly approve conflicting requirements."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/pubs/sp/800/12/r1/final
    title: "SP 800-12 Rev. 1, An Introduction to Information Security (NIST)"
    checked: 2026-12-10
    expect: ["introduction to information security"]
  - url: https://www.nist.gov/privacy-framework
    title: "Privacy Framework (NIST)"
    checked: 2026-12-10
    expect: ["privacy framework"]
  - url: https://www.isc2.org/certifications/cgrc/cgrc-certification-exam-outline
    title: "CGRC certification exam outline (ISC2)"
    checked: 2026-12-10
    expect: ["governance, risk and compliance"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
A city agency holds benefits case files, two vendor databases and a public web portal in one authorization boundary. A manager proposes copying case files to a training environment so developers can test faster. Records contain names, household income and health related notes. The privacy officer objects. The developers say the data is already inside the network. The security architect says the copies would sit outside the assessed boundary. The case needs a clear statement of which security and privacy concepts are at stake and which duties follow each data type.
:::

## What you need to know

### Confidentiality, integrity, availability and related properties

Confidentiality limits disclosure to authorized parties. Integrity protects accuracy and completeness and resists unauthorized modification. Availability keeps systems and data accessible for authorized use when needed. Non repudiation, authenticity and accountability support those goals by proving who acted and what happened. Exam scenarios test these properties through trade offs. Strong encryption supports confidentiality while poor key management threatens availability. A control that helps one property can weaken another, so state the trade off explicitly.

Privacy adds duties that security alone does not cover. Privacy concerns collection, use, sharing, retention and disposal of personal information, plus the effect of decisions on individuals. A system can be secure against outsiders and still violate privacy through excessive collection or secret secondary use. CGRC work therefore joins security controls with privacy requirements, notices, consent or lawful basis where applicable and rights handling processes. Treat privacy as a design constraint, not a legal review at the end.

### Data classification drives protection choices

Classification shows how sensitive information is and what handling rules follow. Labels support encryption, access limits, retention periods, sharing rules and disposal methods. Without classification, teams protect everything equally or protect nothing consistently. Both outcomes waste resources and still leave sensitive records exposed. The CGRC task is to connect classification to control selection: higher impact information needs stronger controls, clearer owners and more frequent assessment.

Classification must follow the data through its lifecycle. A copy in a test environment inherits the sensitivity of the source unless it is transformed through approved de identification or synthetic generation. Marking, access control and retention rules should travel with the data, including backups and exports. Many audit findings trace to unlabeled extracts, forgotten reports and retired media. When a scenario describes a copy, ask where it lives, who can reach it and when it is destroyed.

### Privacy governance and individual rights

Privacy programs define lawful purposes, minimization, transparency and accountability. Minimization means collecting and keeping only what the purpose requires. Transparency means people receive clear notice of uses and sharing. Accountability means a named owner can show how choices were made. Where laws grant rights such as access, correction or deletion, processes and timelines must exist before incidents force improvisation. The NIST Privacy Framework organizes this work around identifying, governing, controlling, communicating and protecting data actions.

Security and privacy teams sometimes pull in different directions. Security monitoring may collect detailed logs while privacy requires minimization and retention limits. The resolution is documented, proportionate monitoring with purpose, access limits and review. CGRC professionals do not win that argument by rank. They win it by showing the requirement, the risk of each option and the approved balance recorded by the accountable owners.

### When security duties travel with the data

The training copy request fails a simple test: sensitivity travels with the data, not with the network segment. Case files containing income and health related notes remain regulated personal data in a development environment, even when that environment sits behind the same firewall. Every copy multiplies the places where access control, logging, retention and disposal must operate. CGRC answers remove the copy or shrink it, rather than promising to guard a copy that should not exist.

Classification is the step that makes the later steps mechanical. Once fields are classified, handling rules for copies, backups, exports and test extracts follow from the labels. The highest sensitivity element governs the copy, because a file is only as safe as its most revealing field. Teams that classify by folder or by system age miss this point and protect the average field instead of the dangerous one. Assessors sample the dangerous field first.

Privacy adds a question security alone does not ask: should this data exist here at all? Purpose limitation, minimization and retention limits can forbid a copy that encryption would protect perfectly. That is why the privacy officer and the security architect can both be right in this scenario. Security asks how to protect the extract, privacy asks whether testing convenience justifies production data. A complete answer addresses both, usually with synthetic or masked data and a short lived, inventoried approval for any exception.

Objective 1.1 decision pattern: name the accountable role first, then the risk appetite or tolerance in measurable terms. Exam options that route other outcomes upward but never name an owner, or that let a delivery team approve the harm it creates, fail at the first sorting step. In scenario answers, state who recommends, who decides and who implements as separate lines, with conditions and a review trigger on every acceptance. That one habit answers a large share of governance stems.

## How it works in practice

Decide the training copy request using classification and privacy duties.

1. Classify the case file fields and confirm the highest sensitivity element sets the copy handling rules.
2. Check purpose limitation: testing convenience does not justify production personal data.
3. Approve synthetic data or masked extracts with re identification risk assessed.
4. Place any approved extract inside the boundary with expiry, access list and destruction proof.
5. Record the privacy review outcome beside the security assessment evidence.

```text
DATA HANDLING DECISION: training extracts
Source data: Benefits case files (names, income, health notes)
Classification: High sensitivity personal information
Request: Full production copy for developer testing
Decision: Denied for full copy
Approved alternative: Synthetic datasets plus masked sample set
Controls: Boundary inclusion, named access list, 14 day expiry
Disposal: Verified deletion with log retained per schedule
Owners: Data owner and privacy officer concur
```

Decide the request field by field. List the case file elements, mark the income and health related fields, and let those marks set the handling rule for any extract. Then apply the purpose test: developers need realistic shapes and edge cases, which synthetic data supplies without exposing residents. If a masked extract is approved for a narrow test window, place it inside the boundary with an access list, an expiry date and disposal proof, and record the privacy review beside the security evidence.

### Comparison

| Concept | Protects against | Example control |
| --- | --- | --- |
| Confidentiality | Unauthorized disclosure | Encryption, need to know access |
| Integrity | Unauthorized or accidental change | Checksums, change control, approvals |
| Availability | Loss of authorized access | Backups, redundancy, capacity planning |
| Privacy | Excessive or unlawful use of personal data | Minimization, notice, retention limits |

In exam stems, watch for the phrase already inside the network. It signals the distractor that location replaces classification and purpose. The strong answer keeps sensitivity attached to the data, chooses synthetic or minimized substitutes, and names owners for both the security and the privacy decision. A copy guarded well is still worse than a copy never made, and the lesson table row for privacy exists to remind you of that ordering.

:::warning Common pitfalls
- Copying production data into test environments because the network feels safe. Sensitivity travels with the data.
- Treating de identified data as risk free without checking re identification risk.
- Protecting only confidentiality and forgetting integrity or availability consequences.
- Collecting more personal data than the purpose needs and keeping it indefinitely.
- Letting security monitoring expand without privacy review of purpose and retention.
:::

:::exam-lens Exam focus
- Match CIA and privacy concepts to the harm in each scenario.
- Apply classification to copies, backups, exports and disposal.
- Choose minimization and purpose limits over convenience copies of production data.
- Name accountable owners for both security and privacy decisions.
:::

## Summary

- Security properties can trade off against each other and must be balanced explicitly.
- Privacy governs purpose, minimization, transparency and retention.
- Classification determines handling rules across the data lifecycle.
- Copies inherit sensitivity unless properly transformed.
- Security and privacy owners must jointly approve conflicting requirements.

:::predict The agency needs realistic training data, while the proposed copy contains identifiable benefits and health details and would sit outside the assessed boundary. Which action best resolves the security and privacy conflict?
Pause the copy, establish purpose and minimum data needs, then use an approved de-identified or synthetic dataset and verify that residual identification risk and handling obligations are addressed.
:::
