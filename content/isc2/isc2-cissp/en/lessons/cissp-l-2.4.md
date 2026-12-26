---
id: cissp-l-2.4
exam: isc2-cissp
exam_version: "Exam outline effective 2024-04-15"
objective_ids: [cissp-2.4]
lang: en
title: "Manage the data lifecycle and data roles"
summary: "Data roles (owner, controller, custodian, processor, user, subject), collection, location, maintenance, retention, remanence and destruction."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/glossary/term/data_steward
    title: "Data steward (NIST CSRC glossary)"
    checked: 2026-11-23
    expect: ["steward"]
  - url: https://csrc.nist.gov/pubs/sp/800/88/r1/final
    title: "SP 800-88 Rev. 1, Guidelines for Media Sanitization (NIST)"
    checked: 2026-11-23
    expect: ["media sanitization"]
  - url: https://csrc.nist.gov/glossary/term/object_reuse
    title: "Object reuse (NIST CSRC glossary)"
    checked: 2026-11-23
    expect: ["object reuse"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
An insurance company keeps customer claim files in a core system, copies of them in a data warehouse, extracts on analysts' laptops and attachments in email. A customer asks under privacy law to have their data deleted. Nobody can say where all the copies are, who owns each one or how long each should be kept. Meanwhile a machine learning team wants to train a model on historical claims. The security manager is asked to map the data lifecycle, name the roles that make decisions at each stage and set controls so that data is protected from creation until it is destroyed.
:::

## What you need to know

### The data lifecycle

Data passes through stages. Different authors name them slightly differently, but the sequence is stable.

| Stage | What happens | Typical controls |
|---|---|---|
| Create or collect | Data is created, captured or received | Collect only what is needed, classify, label, record purpose and lawful basis |
| Store | Data is saved in a system | Encryption, access control, backup, location rules |
| Use | Data is read, processed or changed | Least privilege, monitoring, masking, integrity checks |
| Share | Data goes to others, internally or externally | Contracts, secure channels, DLP, rights management |
| Archive | Data is kept for later reference | Cheaper storage with protection, retention clock, access limits |
| Destroy | Data is deleted and media sanitized | Approved sanitization, verification, records |

Security requirements apply at every stage, and they change as the data moves. Data that is archived still has confidentiality needs. Data that is shared leaves your direct control, so contracts and technical measures matter more.

### Data roles

| Role | Duty |
|---|---|
| Data owner (controller in privacy terms, with nuance) | Senior business person who decides classification, who may access, how long to keep |
| Data steward | Handles day-to-day quality, definitions and policy application on behalf of the owner |
| Data custodian | Runs the systems and applies technical controls such as backups and access settings |
| Data controller | Under privacy law, decides the purposes and means of processing personal data |
| Data processor | Processes personal data on behalf of the controller under contract |
| Data subject | The person the personal data is about |
| Data user | Person or system that works with the data within granted access |

In privacy law the controller carries the main legal duties and must have a contract with each processor. A cloud provider that stores your customers' data is typically a processor. The accountable party stays the controller.

### Data states

Protection differs by state.

| State | Meaning | Controls |
|---|---|---|
| At rest | Stored on disk, tape or in a database | Encryption, access control, secure storage |
| In transit | Moving across a network | TLS, VPN, secure file transfer |
| In use | Loaded in memory and processed | Memory protection, secure enclaves, masking, application-level controls |

### Data minimization and quality

Collect and keep only what is needed. Less data means less to protect, less to produce in a legal request and less to lose in a breach. Data quality (accuracy, completeness, consistency) is an integrity matter. Bad data leads to bad decisions, including in automated systems.

### De-identification techniques

| Technique | Idea | Notes |
|---|---|---|
| Masking | Hide parts of a value (show last four digits) | Useful for display and test data |
| Tokenization | Replace a value with a random token, with the mapping held in a secure vault | Common for card numbers, reversible only through the vault |
| Pseudonymization | Replace identifiers with pseudonyms, keep separate key | Still personal data under many laws |
| Anonymization | Remove identifiability so that re-identification is not reasonably possible | Hard to achieve, check for linkage risk |
| Aggregation | Report groups, not individuals | Small groups can still reveal individuals |
| Encryption | Make data unreadable without a key | Protects confidentiality but data remains personal data |

### Data mapping and discovery

You cannot manage the lifecycle of data you cannot find. A data map records where each data type lives, who owns it, what flows exist and which systems and vendors touch it. Discovery tools scan repositories for patterns, and flow diagrams show transfers. Maps support privacy requests, breach response and retention.

### Object reuse and residual data

When storage or memory is reused, earlier contents must not leak to the next user. Controls include clearing memory and storage before reuse and encrypting volumes so that old content cannot be read.

### Lifecycle governance

Policies define retention by data type, who approves exceptions and how destruction is proven. Legal holds suspend destruction when litigation or investigation is likely. Records management and security work together so that both retention and deletion duties are met.

## How it works in practice

### Mapping a customer's claim data

1. Identify the data: claimant name, address, injury details, bank details, photos.
2. Trace the flow: web form to core system, nightly extract to the warehouse, ad hoc exports to analysts, emailed attachments to adjusters and repair shops.
3. Assign owners and roles.

| Item | Owner | Steward | Custodian |
|---|---|---|---|
| Claims master data | Chief claims officer | Claims data lead | Platform team |
| Warehouse copy | Chief claims officer | Analytics data lead | Data engineering |
| Email attachments | Individual handlers | Claims data lead | Messaging team |

4. Apply lifecycle controls at each point: encryption at rest in the core and warehouse, DLP on mail, no extracts to laptops except to a managed secure workspace, retention periods of seven years after claim closure unless law says otherwise, and deletion jobs that cover copies.

### Answering the deletion request

The privacy team checks whether any legal duty requires keeping the data. Where deletion is allowed, the data map guides removal from the core system, the warehouse and the analyst workspace. Backups age out on their schedule, and a note records that the data will not be restored for use. The team replies within the legal deadline with a record of actions.

### Enabling machine learning safely

Instead of copying raw claims, create a de-identified training set.

```
Source:        Claims warehouse, closed claims 2015-2024
Transform:     Remove names, addresses, bank data
               Replace claim ID with random token
               Generalize age to 10-year bands; truncate postal code
Check:         Re-identification risk test; minimum group size 10
Environment:   Isolated analytics workspace, no internet, logged access
Retention:     Training set deleted 12 months after model approval
Approval:      Data owner and privacy officer
```

Documenting the decision shows due care and gives a basis for later audit.

### Lifecycle checkpoints

| Checkpoint | Question |
|---|---|
| Collection | Do we need this field, and do we have a lawful basis? |
| Storage | Is the data classified, encrypted and backed up? |
| Sharing | Is there a contract and a secure path? |
| Retention | Is the clock set and monitored? |
| Destruction | Is the method approved and the result recorded? |

:::predict Evidence: An employee asks to copy a customer export to a personal device before leaving. The record contains regulated data, has an approved retention date, and the device is not managed. What should the data owner decide first?
Deny the personal-device copy first. The record is regulated, and the device is unmanaged, so the owner should confirm the lawful purpose and recipient before approving any movement. If there is a valid need, route the minimum necessary fields through an approved managed workspace with named access and logging. Record the decision and retention handling in the ticket.
:::

### Worked example: Applying the decision

The data owner should deny the unmanaged copy, confirm the business purpose and authorized recipient, then direct an approved transfer path. Classification, lawful use, retention, access, and disposal decisions follow the data owner’s accountability. The system owner operates the platform and can implement controls, but cannot independently authorize a new purpose for the data. A ticket should identify the data set, requester, purpose, recipient, and required date. The owner checks whether the request fits the recorded classification and retention rule. If the purpose is valid, the team can use a managed workspace with access limited to named staff and audit logging enabled. If the request has no valid purpose, deny it and record the reason. When the retention date arrives, the custodian applies the approved disposition method and keeps evidence of completion. This small decision trail lets an auditor connect business authority to technical handling. It also avoids treating a successful file transfer as proof that the transfer was appropriate.



:::warning Common pitfalls
- **Treating the system owner as the data owner.** The business decides about the data, IT runs the system.
- **Forgetting copies.** Extracts, backups and email attachments live outside the main system.
- **Believing pseudonymized data is anonymous.** If a key exists, it is still personal data in most laws.
- **Over-retention.** Keeping data forever increases breach impact and legal exposure.
- **Skipping the in-use state.** Data in memory and in analytics tools is exposed in different ways.
- **No evidence of destruction.** Auditors will ask for proof.
:::

:::exam-lens Exam focus
- Name the lifecycle stages and map controls to each.
- Distinguish owner, steward, custodian, controller, processor and data subject.
- Recognize protection methods for data at rest, in transit and in use.
- Select masking, tokenization, pseudonymization or anonymization for a given need.
- Apply minimization, mapping and retention rules to a scenario.
:::

## Summary

- Data moves from creation through storage, use, sharing, archive and destruction.
- Roles define decision rights: owner and controller decide, steward guides, custodian operates, processor acts under contract.
- Protect data at rest, in transit and in use with fitting controls.
- Minimization, mapping and retention reduce risk and cost.
- De-identification choices have different strength and legal effect.
- Prove destruction and honor legal holds.
