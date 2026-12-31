---
id: cisa-l-2A7
exam: cisa
exam_version: "exam content outline effective 2024-08-01"
lang: en
objective_ids: [cisa-2A7]
title: "Audit data ownership and classification in practice"
summary: "A university merges student records from three campuses. Staff use different labels for the same information, and a research group keeps local exports with no documented owner."
sources:
  - url: https://www.isaca.org/credentialing/cisa/cisa-exam-content-outline
    title: "CISA Exam Content Outline"
    checked: 2026-12-31
    expect: ["Data Governance and Classification", "Evaluate data classification practices for alignment with the organization's data governance program"]
  - url: https://csrc.nist.gov/pubs/sp/800/53/r5/upd1/final
    title: "Security and Privacy Controls for Information Systems and Organizations"
    checked: 2026-12-31
    expect: ["information systems and organizations", "protect organizational operations and assets, individuals"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
origin: ai-draft
---
:::brief Operating scenario
A university merges student records from three campuses. Staff use different labels for the same information, and a research group keeps local exports with no documented owner.
:::


## Data needs ownership throughout its life

Data governance defines who is accountable for data and how the organization manages quality, access, use, protection, retention, and change. Classification gives staff a way to distinguish data by sensitivity or business importance. A label helps only when responsibilities and handling rules are clear.

The university has three campus systems and research exports. The audit should determine who owns student records, who stewards definitions, which system is authoritative, and how local copies are controlled. If two departments use different meanings for “active student,” a report may misstate enrollment even when each system operates as configured.

:::brief A local copy becomes a new source
The research group exports student records to study enrollment trends. The file is refreshed monthly and gains manually corrected values. Staff now use it for advising decisions. The auditor should determine whether the export is authorized, who owns its accuracy, what classification applies, how access is restricted, and whether corrections reconcile back to the official record.
:::

## Separate ownership, stewardship, and custody

The data owner is accountable for business use and decisions about access or quality. A steward may maintain definitions and coordinate quality rules. IT staff operate systems and implement safeguards. Custodians may host or store data. These roles can be combined in a small organization, but accountability should remain clear.

Map important data sets to owners and systems. Check whether a person can approve access, define quality thresholds, resolve conflicting records, and authorize retention. An owner who cannot see where data is copied cannot govern it effectively. A vendor that stores the data may be a custodian, but business accountability usually remains with the organization.

Inspect how ownership changes when staff move or leave. A departing data owner should not leave a critical dataset without an accountable successor. Governance records should identify the current owner and a review process for changes in business responsibility.

## Apply classification consistently

Classification categories should express the handling needs of information. An organization may distinguish public, internal, confidential, or restricted data, but its definitions must be usable. Staff need to know how classification affects access, encryption, sharing, storage, and disposal. A label with no handling rule is only a word.

Review a sample of data sets and compare their labels with content and use. A student record may include public course information and protected personal details. A combined file should receive a classification that reflects the most sensitive relevant content or be split into appropriately protected parts. Classification should also account for context and aggregation, since several low-sensitivity fields together can identify a person.

New data products need classification before broad use. Data copied into a test environment, analytics platform, or vendor service should keep appropriate handling requirements. The process should prevent labels from disappearing during export or transformation.

## Govern quality and meaning

Data quality includes accuracy, completeness, consistency, timeliness, and validity for a defined use. Different data sets need different quality rules. An enrollment report may require accurate status and term. A research analysis may allow missing values if the limitation is understood. Governance should define expectations and resolve material defects.

Trace an important data element from source through interface and report. Determine whether transformations are documented, whether totals reconcile, and who resolves errors. If campus systems use different codes, inspect the mapping table and change process. A mapping change can affect reports without changing the source record.

Quality dashboards need ownership and thresholds. A chart that shows error counts is not enough if no one investigates them. Check that the people responsible receive exceptions, correct them at the right source, and evaluate whether downstream systems need repair.

| Governance activity | Audit question | Evidence |
| --- | --- | --- |
| Ownership | Who may approve use and access? | Role assignments and approval records |
| Classification | Do labels drive suitable handling? | Definitions, data samples, access rules |
| Quality | Are accuracy and completeness measured for a use? | Reconciliations, exception queues, correction records |
| Lineage | Can important values be traced through systems? | Interface maps, transformation logic, report definitions |
| Retention | Are copies kept only as permitted and needed? | Schedule, deletion evidence, exception approvals |

## Track lineage and copies

Data lineage records where information originates, how it changes, and where it is used. It helps teams assess impact when a source changes, correct errors, and locate copies. Lineage can be maintained through diagrams, metadata catalogs, interface documentation, and system records. The format is less important than whether it is accurate and used.

The auditor should choose a data element used in a significant decision and trace it. Compare the source record, transformation, destination, and final report. Check whether ownership and classification travel with the data. If a spreadsheet is manually adjusted, determine who made the change and how it was approved.

Unmanaged copies increase exposure and make correction difficult. Search for exports, shared drives, local databases, and vendor-held copies. The audit should use authorized discovery methods and avoid unnecessary collection of personal data. When a copy is legitimate, determine its owner, purpose, access, update process, and retention.

## Handle access and lifecycle decisions

Access should reflect job duties and data sensitivity. Review role definitions and privileged access. A broad research role may need a limited extract rather than full student records. Check whether access changes are approved and periodically reviewed. Classification should inform these decisions, but access also depends on purpose and authorization.

Retention should reflect business need and applicable requirements. Keeping records indefinitely can increase privacy and security exposure. Deleting too early can impair obligations and operations. The owner should understand retention rules, system capabilities, backups, archives, and vendor deletion. Exceptions should be documented and reviewed.

At disposal, verify that active copies and relevant vendor records are handled appropriately. A deletion job should record failures. A data set in a backup may have a different lifecycle from a live application. The audit should distinguish normal backup retention from unmanaged duplicate storage and state which systems were examined.

## Worked review of the merged student record

The team selects a student status field used in financial aid reporting. It identifies the source system at each campus, the business owner, and the mapping into the consolidated platform. It compares definitions, checks a sample of records against source evidence, and examines exceptions where values conflict. It inspects who can alter mappings and whether changes are tested.

The team then traces a research export containing the field. It checks approval, purpose, owner, classification, access list, update method, and retention. If manually corrected values are used for advising, the organization should decide whether those corrections belong in the authoritative system. The auditor reports the control and governance gap supported by evidence, not a blanket claim that all research is inappropriate.

## Report governance gaps with context

Describe the affected data, systems, owner, classification, and use. Explain how unclear accountability or inaccurate lineage affects decisions, privacy, security, or retention. Avoid saying “data is ungoverned” when the evidence concerns one data set. Recommend ownership, handling rules, quality thresholds, or lifecycle controls that address the cause.

## What this objective tests

Look for accountable owners, usable classifications, quality rules, traceable lineage, and controlled lifecycle decisions. Strong audit work follows a meaningful data element through its uses and copies, then tests whether people can make and verify the right decisions.

:::exam-lens Follow data through its uses
Choose the response that identifies owner and purpose, checks classification against actual content, and traces quality, access, copies, and retention. A metadata label alone does not demonstrate effective data governance.
:::
