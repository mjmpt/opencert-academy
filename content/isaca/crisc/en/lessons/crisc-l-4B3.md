---
id: crisc-l-4B3
exam: crisc
exam_version: "exam content outline effective 2025-11-03"
lang: en
objective_ids: [crisc-4B3]
title: "Separating privacy risk from data protection controls"
summary: "Explains how privacy risk, personally identifiable information, data minimization, retention, and cryptographic key management fit together in a data protection review."
sources:
  - url: https://www.isaca.org/credentialing/crisc/crisc-exam-content-outline
    title: "CRISC Exam Content Outline"
    checked: 2027-01-01
    expect: ["data privacy and data protection principles"]
  - url: https://www.nist.gov/privacy-framework
    title: "NIST Privacy Framework"
    checked: 2027-01-01
    expect:
      - "about the nist privacy framework (pf) is a voluntary tool developed in collaboration with stakeholders intended to help organizations identify and manage privacy risk"
  - url: https://nvlpubs.nist.gov/nistpubs/CSWP/NIST.CSWP.40.pdf
    title: "NIST Privacy Framework 1.1"
    checked: 2027-01-01
    expect:
      - "nist privacy framework 1.1"
  - url: https://csrc.nist.gov/pubs/sp/800/122/final
    title: "NIST SP 800-122, Guide to Protecting the Confidentiality of PII"
    checked: 2027-01-01
    expect:
      - "protecting the confidentiality of personally identifiable information (pii) in information systems"
      - "pii should be protected from inappropriate access, use, and disclosure"
  - url: https://csrc.nist.gov/pubs/sp/800/57/pt1/r5/final
    title: "NIST SP 800-57 Part 1 Rev. 5, Recommendation for Key Management"
    checked: 2027-01-01
    expect:
      - "cryptographic key-management guidance"
      - "management of cryptographic keying material"
review:
  expert: { by: "GPT-6 Luna AI (lessons)", date: "2027-01-01" }
  second: { by: "OpenAI Codex AI", date: "2027-01-01" }
status: published
origin: ai-draft
---

:::brief Alder Retail's loyalty data request

Alder Retail's marketing team wants to append third-party lifestyle data to customer loyalty profiles and send the combined dataset to a new analytics vendor. The dataset includes names, email addresses, purchase history, and partial payment data. The data is encrypted at rest, and one administrator holds the keys for the customer platform. The privacy team receives the request on a Monday and is asked for an answer by Friday. A regulator has also asked how long loyalty records are kept. The risk practitioner is asked to review the request and to separate the privacy questions from the protection controls.

:::

## Privacy risk and data protection are related, not identical

Privacy risk concerns what happens to individuals when their information is collected, used, shared, or lost. It includes unwanted exposure, use for a purpose the person did not expect, inaccurate profiles, and loss of trust. Data protection is the set of controls that reduce those outcomes: access rules, encryption, retention, logging, and deletion.

The NIST Privacy Framework is a voluntary tool developed with stakeholders to help organizations understand and manage privacy risk while protecting individuals' privacy. It treats privacy risk as a consequence of how an organization processes data, not only as a gap in security controls. NIST Privacy Framework 1.1 sets out three parts in its section 1. The Core comprises Functions, Categories, and Subcategories: five Functions, Identify-P, Govern-P, Control-P, Communicate-P, and Protect-P, describe outcomes for managing privacy risk from data processing. Organizational Profiles describe the privacy activities an organization currently runs and the target state it wants. Implementation Tiers reflect a progression from informal, reactive responses to approaches that are agile and risk informed. Use the framework as a set of analysis prompts: what data is processed, in what context, and what problems could individuals experience. It is not a checklist of encryption settings.

NIST SP 800-122 addresses how to keep personally identifiable information (PII) confidential inside information systems and says that PII needs protection from access, use, or disclosure that is inappropriate. That wording is broader than a breach. A marketing use that exceeds what the customer agreed to is a privacy problem even if no attacker is involved.

A practical review therefore starts with three prompts from the framework: what data the organization processes, what context surrounds that processing, and what problems individuals could experience. It then asks two sets of questions. The privacy questions are about purpose, consent, fairness, and individual expectations. The protection questions are about access, storage, transmission, retention, and deletion. Alder's request fails if either set is unanswered.

## Know what counts as PII and how much protection it needs

PII is information that can identify a person, directly or in combination with other data. A name and email address are obvious. A loyalty number, a device identifier, a purchase history, or a location trail can become identifying when joined to other records.

NIST SP 800-122 provides context-based guidance for identifying PII and for deciding how much protection a given instance warrants. That is an important nuance. Not every PII element needs the same control. A public mailing list needs less protection than a file that combines a name, a payment token, and a health-related purchase.

Build an inventory before deciding. For each dataset, record what is collected, why, who can access it, where it is stored, how long it is kept, and who it is shared with. The inventory turns a vague privacy review into a set of specific decisions.

Alder's team finds that the loyalty platform holds three categories: contact details, transaction history, and a payment token. The marketing request would add a fourth category from an outside source. The inventory shows that the retention rule covers contact details but not the inferred lifestyle data, which is the gap the regulator's question exposes.

## Privacy principles drive data protection choices

Privacy principles give the review its direction. Collect only what the purpose needs. Use data only for the purpose it was collected for unless a new basis is established. Keep it accurate. Retain it only as long as needed. Give people a way to ask what is held and to correct it. Limit who can see it.

Each principle becomes a control. Data minimization becomes a field review and a default that rejects unnecessary attributes. Purpose limitation becomes a rule in the analytics contract and a check on the new use. Retention becomes a schedule with a deletion job and an exception process. Accuracy becomes a correction workflow. Access becomes role-based permission and periodic review.

Alder's marketing request involves a new purpose. Even if the vendor is careful, combining loyalty data with outside lifestyle data may go beyond what customers expected when they joined. The review should ask whether the new purpose is compatible with the original one, whether notice or consent needs to be refreshed, and whether the data can be limited to a smaller set.

## Key management and encryption are operational controls

Encryption protects data only while the keys are protected. NIST Special Publication 800-57 Part 1, Revision 5 provides cryptographic key-management guidance and covers how cryptographic keying material is managed, including the protection each key type needs and the functions involved in key management.

Alder's single administrator model is a weak point. One person can read the keys, restore the data, and change the access rules without a second check. If that account is compromised, encryption at rest does not help. If the administrator leaves, the organization may not be able to recover the data.

A workable key process covers the full life of the key: generate it in an approved system, inventory it, restrict who can use it, separate duties between key custodians and data administrators, rotate it on a schedule, recover it through a controlled process, and destroy it when the data is retired. The process should also cover keys held by vendors and keys used in backups.

Encryption is one control among several. It reduces the effect of a lost disk or a copied database. It does not stop an authorized user from exporting data to a personal account, and it does not answer whether the data should have been collected at all.

## Worked example: reviewing the enrichment request

Alder's risk team builds a decision table for the request. Each row is a data element or a control question, with a decision attached.

| Item | Purpose in the request | Privacy question | Protection decision |
|---|---|---|---|
| Name and email | Identify the customer for outreach | Was this purpose disclosed at signup? | Keep, limit to opted-in customers |
| Purchase history | Build segments | Is the new use compatible with the original? | Allow in aggregate, not at customer level |
| Inferred lifestyle data | Enrich profiles | Is the source lawful and accurate? | Defer until source and notice are confirmed |
| Partial payment data | Match transactions | Is it needed for the purpose? | Remove, it is not necessary |
| Analytics vendor access | Host the combined dataset | Who can see it and where? | Contract, access review, and deletion clause |

The table changes the answer. The request is not approved as submitted. The team approves a narrower version: opted-in customers only, aggregated purchase segments, no payment data, and a vendor contract that limits use, requires deletion at the end, and allows an audit. The inferred lifestyle data waits until the source and the customer notice are confirmed.

The sequence for the review is short enough to repeat:

1. Define the purpose and the business need.
2. Check the notice and the basis for the new use.
3. Minimize the data elements to what the purpose requires.
4. Assess the vendor and the data flow.
5. Set retention and deletion terms.
6. Approve with conditions and record the review date.

## Third parties and the data lifecycle

A vendor extends the organization's data lifecycle. The data is still Alder's responsibility after it leaves the building. The contract should say what the vendor may do with the data, who may access it, where it is processed, how long it is kept, how it is returned or deleted, how a breach is reported, and what audit rights the organization keeps.

The lifecycle view helps catch gaps. Collection happens at signup. Use happens in marketing and analytics. Sharing happens with the vendor. Storage happens in the cloud. Retention and disposal happen at the end. Each stage needs an owner and a control. A program that only controls collection and storage will miss the sharing and disposal risks.

Retention deserves a specific date and a specific action. "Kept as long as needed" is not a schedule. A record type should have a retention period, a trigger for the period to start, and a disposal method. The same schedule should cover backups, archives, and vendor copies.

:::warning Encryption does not answer a privacy question

A team that says "the data is encrypted" has answered one protection question. It has not answered whether the data should be collected, whether the new use matches the customer's expectation, how long the record is kept, or who inside the vendor can see it. Treat encryption as a control that reduces one kind of harm. Keep the purpose, minimization, retention, and access questions separate, and make each one produce a decision with an owner.

:::

:::exam-lens Distinguishing privacy risk from data protection controls

Privacy risk is not the same as a data protection control, PII differs from other data, and a policy is not evidence that a control operates. A scenario may describe a new use of customer data, a vendor request, a retention question, or a key management weakness. The decisions to separate are the purpose and notice question, the minimization and retention decision, the access and encryption control, and the key management process. Common confusions include treating encryption as a complete privacy answer, treating privacy as only confidentiality, assuming that aggregated or inferred data is always harmless, treating consent as the only possible basis for processing, and treating key management as a technical detail rather than a control with owners and evidence.

:::

## Back to Alder Retail's decision

By Friday the risk team returns a conditional approval and a list of open questions. Marketing may proceed with opted-in customers, aggregated purchase segments, no payment data, and a vendor contract with deletion and audit terms. The inferred lifestyle data is deferred until the source is documented and the customer notice is updated.

The regulator receives a retention schedule with a start trigger, a disposal method, and an owner for the loyalty records. The key management finding goes to the platform owner with a plan to separate key custody from data administration and to add rotation and recovery. The request is smaller than marketing proposed, and the organization can explain why each element is collected.
