---
id: cissp-l-2.1
exam: isc2-cissp
exam_version: "Exam outline effective 2024-04-15"
objective_ids: [cissp-2.1]
lang: en
title: "Identify and classify information and assets"
summary: "Inventories, data classification schemes, security categorization and who decides the label."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/pubs/fips/199/final
    title: "FIPS 199, Standards for Security Categorization (NIST)"
    checked: 2026-11-23
    expect: ["security categorization"]
  - url: https://csrc.nist.gov/pubs/sp/800/60/v1/r1/final
    title: "SP 800-60 Vol. 1 Rev. 1, Mapping Types of Information to Security Categories (NIST)"
    checked: 2026-11-23
    expect: ["information types"]
  - url: https://www.cisecurity.org/controls
    title: "CIS Critical Security Controls (CIS)"
    checked: 2026-11-23
    expect: ["controls"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A consulting firm merges with a smaller competitor. Within a month, staff on both sides are sharing documents in four different tools. A partner emails a client list to a personal address "because the tool is slow". A junior analyst cannot tell whether a spreadsheet of salary bands is public, internal or restricted, because the two firms used different labels. The new security manager is asked to create one scheme that people can apply in seconds, that covers all information and every asset that holds it, and that tells owners what protection each label demands.
:::

## What you need to know

### Why classify

Classification ranks information and assets by the damage that disclosure, alteration or loss would cause, so protection can be proportionate. Without it, either everything gets maximum protection (expensive and slow) or nothing does (dangerous). Classification also supports legal duties, because rules for personal, financial or health data attach to what the data is.

### Asset identification first

You cannot classify what you have not found. Build an inventory of:

- Information assets: databases, documents, source code, logs, backups, intellectual property.
- Systems and devices that process them: servers, laptops, phones, cloud services, SaaS accounts, IoT.
- People and facilities where relevant.
- Software and licenses.

Each asset needs an **owner** (a business role accountable for it), a location, a custodian who runs it, and a classification. The CIS Controls begin with inventories of enterprise assets and software for this reason.

### Typical classification schemes

| Sector | Example levels (lowest to highest) |
|---|---|
| Commercial | Public, Internal, Confidential, Restricted |
| US government | Unclassified, Confidential, Secret, Top Secret |
| Healthcare or finance | Often add regulated categories such as protected health information or cardholder data |
| Information sharing (Traffic Light Protocol) | White or Clear, Green, Amber, Red |

Keep the number of levels small, usually three to five. More levels mean more mistakes. Define each level with a plain description, examples and handling rules.

### Who decides

The **data owner** decides the classification, because the owner understands the business value and legal duties. The **custodian** applies the controls. Security defines the scheme and checks it works. Users handle information according to the label.

### How to decide the level

Consider:

- Legal and regulatory duties (personal data, health, payment, export control).
- Contractual duties (client confidentiality clauses).
- Business value and competitive sensitivity.
- Impact of loss of confidentiality, integrity or availability.
- Age: value of data can fall over time, and declassification rules should exist.
- Aggregation: a collection can be more sensitive than any single item.

US federal practice uses FIPS 199 to rate potential impact (low, moderate, high) for each of confidentiality, integrity and availability and takes the highest as the overall category. NIST SP 800-60 helps map information types to impact levels. Civilian organizations can adopt the same method without the government labels.

### Classification of assets versus information

Systems inherit the highest classification of information they process. A server that holds both public and restricted data is treated as restricted unless the data is separated. Backups and copies keep the classification of the source.

### Categorization and criticality

Classification looks at sensitivity. Criticality looks at how important an asset is to operations. A public website may have low confidentiality but high criticality for availability. Both feed protection choices and recovery priorities.

### Labeling and marking

Labels should be visible and, where possible, machine-readable: document headers, file metadata, email subject tags, database column tags, cloud resource tags. Automatic discovery and labeling tools can scan repositories for patterns such as card numbers or national IDs and suggest labels. Default rules help: unlabeled information is treated as internal until reviewed.

### Review and reclassification

Review labels when data changes use, when its value changes or on a schedule. Downgrading needs the owner's approval, and declassification is documented. Mistakes in both directions cost money: over-classification slows work, under-classification exposes data.

## How it works in practice

### Building the merged firm's scheme

1. Inventory the information types: client deliverables, client personal data, internal finance, HR records, marketing material, source code for internal tools, pricing models.
2. Define four levels with examples.

| Level | Definition | Examples |
|---|---|---|
| Public | Approved for release | Marketing brochures, published reports |
| Internal | Everyday business use, small harm if leaked | Internal procedures, meeting notes |
| Confidential | Real harm if disclosed, shared only on need | Client deliverables, salary bands, pricing models |
| Restricted | Severe harm or legal duties | Client personal data, merger plans, credentials |

3. Assign owners per information type and let them confirm levels.
4. Record the asset inventory entry.

```
Asset ID:        DOC-2026-0873
Description:     Salary band spreadsheet, all consultants
Owner:           Chief People Officer
Custodian:       HR systems team
Location:        HR cloud drive /compensation
Classification:  Confidential
Impact rating:   C: Moderate  I: Moderate  A: Low  -> overall Moderate
Review date:     2027-06-30
Label applied:   Header + file metadata + folder tag
```

5. Tag cloud resources and drives so that data loss prevention rules and access controls follow the label.

### Handling the analyst's question

With the scheme in place, the analyst opens the spreadsheet, sees the Confidential label and a banner stating that it may be shared only with HR and department heads. The partner's habit of mailing a client list to a personal account is blocked by a data loss prevention rule tied to the Restricted tag, and the event triggers a coaching conversation.

### Measuring adoption

Track the percentage of repositories scanned, of assets with owners, of documents labeled and of incidents caused by mislabeled data. Correct gaps in training or tooling.

### Completing the workbook inventory entry

Once HR accepts ownership, the record identifies the workbook, shared-drive path, business purpose, custodian, systems and copies, and review date. The owner evaluates disclosure, alteration and availability impacts, including whether the named salary data is regulated or contractually restricted. The firm then maps that decision to its own classification scheme and handling rules. If the workbook has been copied into collaboration tools, those locations are added to the inventory and the same classification follows the copies. Periodic reconciliation can then identify stale versions and confirm that access remains appropriate.

:::predict The merged firm finds a salary workbook in a shared drive. It contains named employees and compensation bands, and no business owner is listed. What is the next sound action?
Restrict access while the appropriate HR business owner is identified, then have that owner assess impact and assign the classification. Record the workbook, location, owner and custodian in the inventory. IT can apply the chosen controls, but should not invent the business sensitivity.
:::

:::warning Common pitfalls
- **Too many levels.** People stop applying them.
- **Letting IT decide the classification.** The business owner makes that decision.
- **Classifying once and forgetting.** Data value changes.
- **Ignoring aggregates.** Combining harmless fields can create sensitive profiles.
- **No handling rules per level.** A label without consequences is decoration.
- **Forgetting copies and backups.** They carry the same sensitivity.
:::

:::exam-lens Exam focus
- Identify the data owner as the person who sets classification, and the custodian as the one who applies controls.
- Place assets in a sensible level based on legal duty, value and impact.
- Know that systems take the highest classification of the data they hold.
- Recognize FIPS 199 impact levels and the role of inventory as a first step.
- Choose labeling and review practices that keep classification accurate over time.
:::

## Summary

- Classification matches protection to sensitivity and legal duty.
- Inventory and ownership come before labeling.
- Keep a small, well-defined set of levels with clear handling rules.
- Owners decide, custodians implement, security governs the scheme.
- Systems and backups inherit the highest classification they hold.
- Review and reclassify as value and use change.
