---
id: sp8-l-3.3
exam: secplus-v8
exam_version: "V8, launched 2026-11-17, retirement estimated 3 years after launch"
objective_ids: [sp8-3.3]
lang: en
title: "\"Protecting data: states, classifications, protection methods, roles, handling and life cycle\""
summary: "How to classify data, which method protects it in each state, who is responsible for it, and how compliance shapes handling and disposal."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/pubs/sp/800/122/final
    title: "SP 800-122, Guide to Protecting the Confidentiality of PII (NIST)"
    checked: 2026-11-24
    expect: ["personally identifiable information"]
  - url: https://csrc.nist.gov/pubs/sp/800/60/v1/r1/final
    title: "SP 800-60 Vol. 1 Rev. 1, Mapping Types of Information and Information Systems to Security Categories (NIST)"
    checked: 2026-11-24
    expect: ["categoriz"]
  - url: https://csrc.nist.gov/pubs/sp/800/88/r2/final
    title: "SP 800-88 Rev. 2, Guidelines for Media Sanitization (NIST)"
    checked: 2026-11-24
    expect: ["sanitization"]
  - url: https://learn.microsoft.com/en-us/purview/dlp-learn-about-dlp
    title: "Learn about data loss prevention (Microsoft Learn)"
    checked: 2026-11-24
    expect: ["data loss prevention"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A European travel agency with an office in Brazil receives a complaint. A customer's passport scan appeared in a support ticket that was visible to a contractor in another country. While investigating, the data protection officer finds passport images in email attachments, a shared drive, the CRM and a spreadsheet on a sales laptop. Nobody can say who owns the data, how long it is kept or how old laptops are wiped. The DPO asks IT security for a data protection plan in six weeks.

## What you need to know

### Data types

- **Regulated data**: covered by law or contract, such as personal data, health records and payment card data.
- **Personally identifiable information (PII)**: data that can identify a person, directly or combined with other data. NIST SP 800-122 explains how to judge the confidentiality impact of PII and protect it.
- **Trade secrets** and **intellectual property**: formulas, designs, source code.
- **Legal and financial information**: contracts, accounts, filings.
- **Human-readable** (documents, images) and **non-human-readable** (binary formats, encoded data). DLP tools must handle both.

### Classification

Classification labels data by how much harm its exposure would cause. Common labels: **public**, **private** or **internal**, **sensitive**, **confidential**, **restricted** and **critical** (needed to keep the business running). NIST SP 800-60 shows how government systems map information types to impact levels for confidentiality, integrity and availability. Companies use simpler schemes, but the idea is the same: the label decides the handling.

### Data states

| State | Where it is | Main protection |
|---|---|---|
| At rest | Disks, databases, backups | Full disk, database or file encryption, access control |
| In transit | Moving across a network | TLS, IPsec, VPN |
| In use | In memory, being processed | Access control, secure enclaves, masking in views |

### Sovereignty and geolocation

**Data sovereignty** means data is subject to the laws of the country where it is stored. **Geolocation** rules may require keeping data in a region or restricting access from certain countries. The contractor seeing passport scans from another country is exactly this problem.

### Methods to protect data

- **Geographic restrictions**: block access or storage outside allowed regions.
- **Encryption**: makes data unreadable without the key.
- **Hashing**: confirms integrity, or stores values that only need comparison.
- **Masking**: hides part of a value in a display, such as `P*****421`.
- **Tokenization**: replaces the value with a token. The real value sits in a protected vault.
- **Obfuscation**: makes data hard to interpret.
- **Segmentation**: keeps sensitive data on separate systems or networks.
- **Permission restrictions**: least privilege on files, databases and apps.

### Data roles

- **Owner**: a business leader accountable for the data and its classification.
- **Controller**: decides why and how personal data is processed (a privacy law term).
- **Processor**: processes personal data on the controller's behalf, such as a cloud CRM provider.
- **Custodian or steward**: handles the data day to day: backups, access requests, quality.

### Data loss prevention

**DLP** tools find sensitive data and enforce rules on it. Microsoft Purview DLP, for example, can detect sensitive information types such as passport numbers in email, files and chats, and warn, block or log the action. DLP runs on endpoints, in email, in cloud apps and on the network.

### Life cycle and disposal

Data has a life cycle: create, store, use, share, archive, destroy. Retention rules say how long each type is kept. At the end, media must be sanitized. NIST SP 800-88 defines three levels: **clear** (logical overwrite, protects against simple recovery), **purge** (protects against lab recovery, such as cryptographic erase or a secure erase command) and **destroy** (shred, disintegrate, incinerate). A **certificate of sanitization** records what was done.

### Data handling rules per label

Each classification label needs short, concrete handling rules that staff can follow without reading a policy manual. A typical table covers storage (where the data may live), sharing (who may receive it and how), transmission (which channels are allowed), printing, retention and disposal. For "Restricted" at the travel agency, that could be: store only in the CRM vault, share only with named roles, never by personal email, no printing, delete 90 days after the trip, purge media at disposal. For "Internal", the rules are looser: company systems only, no public links. Short rules applied by tools such as DLP and sensitivity labels work better than long documents nobody reads.

## How it works in practice

The six-week plan, as the DPO's tracker:

```text
Week 1  Discovery: DLP scan for passport numbers across mail, SharePoint, file share,
        CRM exports, endpoints. Result: 18,400 items in 9 locations.
Week 2  Classification: passports = Restricted. Owner = Head of Customer Ops.
        Custodian = CRM admin team.
Week 3  Consolidate: passports stored only in CRM document vault (EU region).
        Delete copies from mail and shares after owner sign-off.
Week 4  Controls: DLP policy blocks sending Restricted passport data outside
        company, warns on internal share. CRM view masks number for support role.
        Contractor group: no access to Restricted fields; geo-block outside EU/BR.
Week 5  Retention: delete passport images 90 days after trip end (policy POL-DP-7).
Week 6  Disposal: laptop SSDs purged with cryptographic erase; certificates filed.
```

### Choosing the method per state

At rest, the CRM vault is encrypted and access-controlled. In transit, all access uses TLS. In use, support agents see a masked number, because they only need to confirm the last digits.

### Role clarity

The agency is the controller for customer data. The CRM vendor is a processor and signs a data processing agreement. The head of customer operations is the owner and approves retention. The CRM admin team is the custodian.

## Common pitfalls

- **Classifying without handling rules.** A label is only useful if each label has rules for storage, sharing and disposal.
- **Encrypting at rest and forgetting copies.** Exports, attachments and spreadsheets escape the protected system.
- **Confusing owner and custodian.** The owner decides. The custodian carries out.
- **Deleting files and calling it sanitization.** Use clear, purge or destroy per SP 800-88, and record it.
- **Ignoring where data lives.** Sovereignty and geolocation rules apply to storage and to who can access it.

## Exam focus

- Classify data types and pick a label from a description.
- Match protection methods to data states: at rest, in transit, in use.
- Distinguish masking, tokenization, hashing and encryption.
- Identify owner, controller, processor and custodian in a scenario.
- Explain sovereignty and geolocation concerns.
- Choose clear, purge or destroy for disposal.

## Summary

- Data types include regulated data, PII, trade secrets, IP, legal and financial information.
- Classification labels drive handling rules.
- Protect data at rest with encryption, in transit with TLS, in use with access control and masking.
- Owners decide, controllers set purpose, processors act for controllers, custodians operate.
- DLP finds and controls sensitive data across email, files and endpoints.
- Sanitize media with clear, purge or destroy and keep a record.
