---
id: cplus-l-4.2
exam: cloudplus
exam_version: "V4 (CV0-004), launched 2024-09-24"
objective_ids: [cplus-4.2]
lang: en
title: "Data sovereignty, classification and the standards auditors ask about"
summary: "Separates ownership, sovereignty and locality, connects a classification level to handling and retention rules, and explains what a PCI DSS assessment, a SOC 2 report, an ISO 27001 certificate and a CSA listing each prove."
origin: ai-draft
sources:
  - url: https://www.pcisecuritystandards.org/standards/pci-dss/
    title: "PCI DSS (PCI Security Standards Council)"
    checked: 2027-01-02
    expect:
      - "a baseline of technical and operational requirements"
      - "designed to protect payment account data"
      - "merchants, processors, acquirers, issuers"
  - url: https://cloudsecurityalliance.org/
    title: "Cloud Security Alliance (CSA)"
    checked: 2027-01-02
    expect:
      - "building customer trust with star"
      - "publishing to csa's star registry"
  - url: https://csrc.nist.gov/pubs/sp/800/53/r5/upd1/final
    title: "Security and Privacy Controls for Information Systems (NIST SP 800-53 Rev. 5)"
    checked: 2027-01-02
    expect:
      - "a catalog of security and privacy controls"
      - "supports organizations using the privacy controls"
  - url: https://learn.microsoft.com/en-us/azure/compliance/offerings/offering-soc-2
    title: "SOC 2 Type 2 (Microsoft Learn)"
    checked: 2027-01-02
    expect: ["operating effectively over a specified time period"]
  - url: https://learn.microsoft.com/en-us/azure/compliance/offerings/offering-iso-27001
    title: "ISO/IEC 27001 (Microsoft Learn)"
    checked: 2027-01-02
    expect: ["formally specifies an information security management system"]
  - url: https://learn.microsoft.com/en-us/azure/compliance/offerings/offering-csa-star-attestation
    title: "CSA STAR Attestation (Microsoft Learn)"
    checked: 2027-01-02
    expect: ["independent third-party assessments such as csa star attestation"]
review:
  expert: { by: "Hermes technical review AI", date: "2027-01-02" }
  second: { by: "Hermes editorial review AI", date: "2027-01-02" }
status: published
---

:::brief Sable Creek Water Authority billing archive

Sable Creek Water Authority moved its customer billing system to a cloud provider in March. A rate dispute with a large commercial customer went to litigation in June, and counsel placed a hold on every record for that account. In July the billing team found that the nightly backup job had been copying the whole database to a region in another country since the migration, because the storage replication default pointed at the provider's paired region. The regulator requires billing records to stay in the country. Three questions arrive at once: who owns the data, where it may sit, and which standard the auditor will cite.

:::

## Ownership, sovereignty and locality are three questions

Ownership answers who controls the data. Sable Creek owns the billing records and the provider processes them on its behalf under contract. Ownership settles who may export a copy, who may instruct deletion, and who answers a customer's subject access request. It does not settle which law applies to the copy.

Sovereignty answers that legal question. It depends on the obligations the organization carries, the provider's corporate structure, and the legal process the provider can be compelled to follow. A provider headquartered elsewhere may face orders that reach data held in your country, and a local provider may still use staff abroad. Sovereignty is a question for counsel and procurement, answered in the contract, not a checkbox in a console.

Locality is the technical question and the one an engineer can change: where the bytes are stored, including the primary region, replicas, backups, snapshots, logs, metadata and the paths used for support access. Sable Creek's regulator imposed a locality rule. The breach was a replication default, not a legal theory.

| Question | What it decides | Where the answer lives | Who can change it |
|---|---|---|---|
| Ownership | Who may export, delete or disclose the record | Contract and data processing terms | Procurement and counsel |
| Sovereignty | Which legal system reaches the data | Provider structure, subprocessors, contract terms | Counsel and provider negotiations |
| Locality | Where every copy is stored | Region and replication settings, backup jobs, log exports | Platform and storage engineering |
| Classification | Who may read it and how it must be handled | Data inventory and tagging policy | Data owner with security |
| Retention | How long a copy exists and what ends it | Retention policy, hold register, lifecycle rules | Records manager with counsel |

The practical habit is to treat locality as a property of every copy, not of the database. A bucket that replicates to a paired region by default will do so the first night after migration, before anyone reads a policy. Pin replication to an approved region before the first backup runs, then test with one object to confirm where the replica landed.

:::warning The backup that stayed behind

Deleting a record in the primary database does not delete the snapshots taken before the delete. Sable Creek's erasure request would have left 280 snapshot copies in two countries. A deletion job must enumerate the database, its snapshots, the backup vault, the log archive and any export a team made for analysis, and record the date each copy was removed. If the erasure ticket closes on the primary only, the data outlives the ticket by the length of the retention period.

:::

## Classification decides who may touch a record

Classification is the step that turns a vague instruction like "protect customer data" into rules a system can enforce. Each level names the handling: which identities may read it, whether it may leave the country, whether it may enter a test environment, whether it may be pasted into a support ticket or a third party's assistant. NIST SP 800-53 revision 5 groups its controls into families that include media protection, audit and accountability, and personally identifiable information processing and transparency, and it treats privacy as a set of controls alongside security rather than an afterthought. A classification scheme is where those controls attach to real records.

| Level | Example from the billing system | Storage and access rule | Sharing rule |
|---|---|---|---|
| Public | Published water quality reports | Open read, no restriction on copies | May be published |
| Internal | Route schedules, meter reading routes | Staff group read, no external sharing | Named partner only, under contract |
| Confidential | Billing records, contract terms | Encrypted, least privilege group, access logged | Approved parties, tracked per request |
| Restricted | Card details, identity documents, health exemptions | Encrypted with customer managed keys, small group, access reviewed | Prohibited outside the payment flow |

Three properties make a scheme usable. Every record has one owner who can approve access, every level has a rule a system can enforce, and labels are applied when a record is created so a new export inherits its level. A classification kept only in a spreadsheet goes stale the first time a team creates a bucket.

## Retention has a driver and a release date

A retention period is a decision about why a copy exists. Four drivers produce most periods, and they can conflict.

- Regulatory: a law or regulator requires records to be kept for a period, and the authority must be able to show it.
- Contractual: a customer or supplier agreement sets a period, often longer than the law requires.
- Litigation hold: counsel directs that records relevant to a dispute must not be destroyed, which suspends the ordinary disposal schedule.
- Operational: a backup or log exists for restore or troubleshooting, with a period set by recovery needs rather than law.

When a hold lands, the disposal job is the danger. It runs on a schedule, knows nothing about the dispute, and will delete the records the hold protects. The response is procedural: suspend the lifecycle rule for the affected data, preserve every version and backup, notify the custodians, and release the hold only on written instruction. Then count the copies the hold covers, because the arithmetic is larger than teams expect.

```text
snapshots per day = 4
snapshot retention = 35 days
regions holding replicas = 2
copies under hold = 4 x 35 x 2 = 280
copies after the primary database is deleted = 280
```

That is the number that belongs in the erasure ticket. A lifecycle rule that expires objects after 35 days removes them from the active bucket, and it does not shorten the period a hold requires, because a hold suspends disposal rather than extending it. Sable Creek's hold register now lists the account, the date, the records in scope, the systems that hold copies, and the person who may release it.

## What each standard actually gives an auditor

Standards differ in who produces the evidence and what it covers. PCI DSS, published by the PCI Security Standards Council, is a baseline of technical and operational requirements written to protect payment account data. Its audience is any entity that stores, processes or transmits cardholder data, or that could affect the security of the environment holding it, which includes merchants, processors, acquirers, issuers and service providers.

SOC 2 Type 2 is a report from an independent CPA on a provider's controls against trust services criteria, for a stated period and a stated system. ISO/IEC 27001 is a management system standard, and a certificate from a certification body says the provider's management system conforms. The Cloud Security Alliance is a not-for-profit that publishes the Cloud Controls Matrix and the Consensus Assessments Initiative Questionnaire. Its STAR program has a Level 1 self-assessment and Level 2 third-party assessment paths, including certification or attestation. The public registry lists assessments, so check the specific entry and level. NIST SP 800-53 is a catalog of controls that organizations select and tailor.

| Standard | What it is | Evidence produced | What it does not prove |
|---|---|---|---|
| PCI DSS | Requirements baseline for payment account data | Assessment evidence, with external scans where required by the validation path | That unrelated systems, or your own application code, are secure |
| SOC 2 Type 2 | Independent CPA report on service-organization controls for a stated period | Report from a CPA, with scope and period stated | That the provider's other services, or your configuration, are covered |
| ISO/IEC 27001 | Management system standard | Certificate from a certification body | That a specific control works as you need it to |
| CSA STAR | Cloud security assurance program with assessment levels | Level 1 self-assessment or Level 2 third-party assessment entry | That every listed service has the same assessment scope or level |
| NIST SP 800-53 | Catalog of selectable controls | A tailored control baseline you can be assessed against | Certification by itself |

NIST publishes crosswalks between SP 800-53 and ISO/IEC 27001:2022 and the NIST Cybersecurity Framework, and it cautions that such mappings are not always one to one and that equivalency should not be assumed. That caution is the right instinct for every row of the table. A mapping document is a starting point for a conversation with an auditor, never a substitute for the assessment the auditor asked for.

:::exam-lens Separating three ideas and four kinds of evidence

Objective 4.2 tests whether you can keep ownership, sovereignty and locality apart, and whether you know what each standard produces. Ownership is contractual control. Sovereignty is which law applies. Locality is where the copies sit, and it is the only one a region setting changes. For standards, ask who produced the evidence: a certified body issues a certificate, an independent accountant issues a report, a provider publishes a registry listing, and a framework offers controls you tailor. The common wrong turn is answering that the provider owns customer data, or that an ISO 27001 certificate proves PCI DSS compliance.

:::

## Scoping cardholder data that arrives by accident

Most scope problems start with data nobody meant to collect: a card number emailed to a shared mailbox, pasted into a ticket, or written to a bucket by a nightly export. Under PCI DSS the question is whether a system stores, processes or transmits cardholder data, or could affect the security of the environment that does. If it does, the requirements attach to that system and to anything connected to it. Classify at ingestion, route payments through a provider's hosted page or a token so the number never reaches the authority's systems, and segment what remains onto its own network.

## Answering with evidence instead of adjectives

An auditor asks for artefacts, and each question maps to one. Where is the data: region and replication configuration exports, a backup inventory, a data flow diagram. Who may read it: group membership, role assignments, access review records. How long: retention policy with the driver named, lifecycle rules, deletion logs. Which standard: the report or certificate with its scope and period, plus a mapping only where the auditor accepts one. Sable Creek's answer became a one page table per system, listing level, region, retention driver and evidence owner.

What changed at the authority was not the standard it claimed. The billing system still has one regulator, one contract and one provider. What changed is that every copy now has a named region, a retention driver and an owner, and the hold register can be read aloud in a meeting.
