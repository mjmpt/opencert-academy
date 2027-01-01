---
id: crisc-l-4A5
exam: crisc
exam_version: "exam content outline effective 2025-11-03"
lang: en
objective_ids: [crisc-4A5]
title: "Data lifecycle management: from collection to sanitized disposal"
summary: "Shows how to manage risk across the life of data, including classification, copies, personal information, retention and deletion, and sanitization evidence at disposal."
sources:
  - url: https://www.isaca.org/credentialing/crisc/crisc-exam-content-outline
    title: "CRISC Exam Content Outline"
    checked: 2027-01-01
    expect: ["data lifecycle management"]
  - url: https://csrc.nist.gov/pubs/sp/800/88/r2/final
    title: "NIST SP 800-88 Rev. 2, Guidelines for Media Sanitization"
    checked: 2027-01-01
    expect:
      - "media sanitization refers to a process that renders access to target data on the media infeasible for a given level of effort"
  - url: https://csrc.nist.gov/pubs/sp/800/122/final
    title: "NIST SP 800-122, Guide to Protecting the Confidentiality of PII"
    checked: 2027-01-01
    expect:
      - "protecting the confidentiality of personally identifiable information (pii) in information systems"
      - "pii should be protected from inappropriate access, use, and disclosure"
  - url: https://www.nist.gov/privacy-framework
    title: "NIST Privacy Framework"
    checked: 2027-01-01
    expect:
      - "about the nist privacy framework (pf) is a voluntary tool developed in collaboration with stakeholders intended to help organizations identify and manage privacy risk"
review:
  expert: { by: "GPT-6 Luna AI (lessons)", date: "2027-01-01" }
  second: { by: "OpenAI Codex AI", date: "2027-01-01" }
status: published
origin: ai-draft
---

:::brief A retailer's archive holds more than it can explain

A retail chain is preparing to move its order management system to a new platform. The migration team discovers that the current database holds twelve years of customer order records, including payment details that were supposed to be deleted after 90 days. Three backup sets from decommissioned servers are still in a storage room. A marketing analytics team has a copy of the customer table with names, email addresses, and loyalty numbers on a shared drive. No one can say which copy is covered by the retention schedule or which one the privacy notice describes. The data protection officer asks the risk practitioner to map the data before the migration copies all of it into the new environment.

:::

## The life cycle is wider than storage

Data has a life from the moment it is collected or generated to the moment it is archived or deleted. The ISACA glossary describes the data life cycle as the order of stages that data passes through. A practical model uses stages: collect, create or derive, use, share, store, archive, and dispose. Each stage has a risk question and a control.

Most data risk programs focus on storage because that is where the database and the backup live. The retailer's problem shows why that is too narrow. The same customer record exists in the production database, a backup, a marketing extract, and possibly a vendor system. Each copy has its own access path, retention period, and owner. If the inventory lists only the database, the organization cannot answer a breach notification question, a subject access request, or a deletion request with confidence.

## Classification decides what protection follows

Data classification assigns a sensitivity level and connects that level to controls. The point is not the label. The point is that a label tells a system owner which handling rules apply: encryption, access approval, retention, logging, sharing restrictions, and disposal method.

Public, internal, confidential, and restricted is enough for many organizations. The important design choice is that the definition names examples and the required controls for each level. A scheme with five levels and no rules for any of them is a taxonomy, not a control.

Classification also has to survive copying. A confidential extract placed on a shared drive does not become internal because the folder is open. The control that matters is how data is tagged, discovered, and tracked when it moves. Data loss prevention tools, cataloging, and access reviews can help, but the underlying requirement is that the owner of the data knows where the copies are.

## Personal information raises the stakes

NIST SP 800-122 addresses how to keep personally identifiable information (PII) confidential inside information systems. It says organizations must guard PII against access, use, or disclosure that is not appropriate, and it explains the relationship between confidentiality and privacy through fair information practices. It also recommends context-based protection and response plans for incidents involving PII.

Two lessons from that guidance matter for the lifecycle. First, protection is context-based. A name and address in a public directory and the same fields in a payroll system need different handling. Second, an incident response plan that does not address PII will struggle when the affected data is identified late. The retailer cannot say which customers were in the backup set, so it cannot answer the notification question without a broad and expensive search.

Privacy risk is not identical to security risk. The NIST Privacy Framework is a voluntary tool built with stakeholders so that organizations can find and handle privacy risk while protecting individuals' privacy. A system can protect data from attackers and still create a privacy problem by collecting more than it needs, keeping it too long, or using it for a purpose the notice never described. The risk practitioner should include both questions: can someone access this who should not, and should the organization hold this at all.

## Retention and deletion are risk decisions

A retention schedule states how long each record type is kept and what triggers disposal. It is usually built from legal, regulatory, contractual, and business requirements. The schedule is not a suggestion. Holding data beyond its retention period increases the exposure without adding value. Deleting data too early destroys evidence and may breach an obligation.

The common failure is a schedule with no execution. The policy says 90 days for payment details, and the database has twelve years. Nobody built the job, or the job failed quietly, or an exception was granted years ago and never reviewed. The risk question is not whether a policy exists. It is whether the production data matches the schedule, who checks, and what happens when it does not.

Deletion has to cover every copy: production, backups, archives, analytics extracts, test data, and vendor systems. A backup that is kept for seven years for disaster recovery is still a copy of the data. Legal hold can suspend deletion for specific records, and the hold should be documented with a scope and an end date. An undefined "keep everything in case legal asks" position is a risk acceptance that no one signed.

## Disposal needs evidence, not a wipe command

Under NIST SP 800-88 Revision 2, sanitizing media means making the selected data impractical to recover within a specified level of effort. The standard helps organizations make sanitization decisions based on the confidentiality of the information.

Overwriting a disk may be enough for internal reuse. Physical destruction may be required for media that held restricted data and is leaving the organization. Cryptographic erase can be appropriate for encrypted media when the key is destroyed. The choice depends on the media type, the data classification, and where the asset is going.

Evidence matters as much as method. Keep the asset identifier, the sanitization method, the date, the operator, and the verification result. A vendor that destroys media should provide a certificate and be subject to audit. A decommissioned laptop that disappears from the inventory without a sanitization record is an open risk, even if someone remembers wiping it.

## Worked example: mapping the retailer's copies

The practitioner builds a simple inventory of the customer data, so each copy becomes visible with an owner.

| Copy | Data | Retention rule | Owner | Action |
|---|---|---|---|---|
| Order database | Orders, names, addresses, masked card data | 7 years for orders, 90 days for card data | Order systems manager | Purge card data, confirm scope |
| Backup sets | Backup images of the order database, including three sets from decommissioned servers | 90 days | Infrastructure manager | Verify expiry, restore test, sanitize the three orphaned sets |
| Marketing extract | Names, email, loyalty numbers | Consent-based, 24 months | Marketing operations | Review consent, delete expired rows |
| Decommissioned servers | Unknown, possibly full disk | Dispose on retirement | Asset manager | Locate, sanitize, record evidence |

The table exposes four different problems. The order database has data that should already be gone. The backups are a legitimate recovery control but need an expiry that matches policy. The marketing extract may have a lawful basis, but the consent records need to support it. The servers are an asset management gap that could become a breach if the disks leave the building.

:::warning "Keep it just in case" is not a retention policy

Keeping old data is cheap until it is not. A breach, a legal request, or a migration turns every forgotten copy into cost and disclosure. A retention rule with no deletion job, an exception with no expiry, and a backup with no end date all produce the same result: data the organization cannot justify holding. Review exceptions on a schedule, test that deletion jobs run, and include archives and backups in the scope.

:::

:::exam-lens Managing risk across the full life of data

Managing risk across the whole life of data means accounting for every copy, from the first record to final disposal. Check that you can separate a data classification from a retention schedule, privacy risk from security risk, deletion from sanitization, and a backup copy from an archive. The decision is to locate every copy, assign an owner, apply the retention rule, and keep evidence of disposal. Common confusions include treating the production database as the only copy, treating a policy document as proof of deletion, and treating privacy as a synonym for confidentiality.

:::

## Back to the retailer's migration

The migration starts with the inventory rather than the copy job. Card data is purged from the order database, and the backup expiry is confirmed with a test restore. The marketing team deletes expired rows and documents the consent basis for the rest. The three orphaned backup sets are located, sanitized, and recorded in the asset register.

The new platform receives only the data the retention schedule allows. The data protection officer has a map of where the remaining data lives and who owns it. The migration is slower by two weeks and narrower by five years of order history and the expired card data. That trade is the point of lifecycle management.
