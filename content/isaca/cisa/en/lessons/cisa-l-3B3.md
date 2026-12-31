---
id: cisa-l-3B3
exam: cisa
exam_version: "exam content outline effective 2024-08-01"
lang: en
objective_ids: [cisa-3B3]
title: "Control system migration and data conversion"
summary: "A regional insurer is moving policy records to a new platform. The migration includes customer data, document images, access roles, and interfaces to billing and claims."
sources:
  - url: https://www.isaca.org/credentialing/cisa/cisa-exam-content-outline
    title: "CISA Exam Content Outline"
    checked: 2026-12-31
    expect: ["System Migration, Infrastructure Deployment, and Data Conversion", "Evaluate the readiness of information systems for implementation and migration into production"]
  - url: https://csrc.nist.gov/pubs/sp/800/53/a/r5/final
    title: "Assessing Security and Privacy Controls in Information Systems and Organizations"
    checked: 2026-12-31
    expect: ["assessment procedures", "system development life cycle"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
origin: ai-draft
---
:::brief Operating scenario
A regional insurer is moving policy records to a new platform. The migration includes customer data, document images, access roles, and interfaces to billing and claims.
:::


## Migration is a business and control change

Migration moves systems, data, services, or infrastructure from one state to another. It can change data meaning, access, interfaces, performance, and support responsibilities. A migration plan should define what moves, when, how it is validated, and what happens if the target state is incomplete.

The insurer is moving policy records, document images, access roles, and interfaces to billing and claims. A successful file transfer does not prove that records are complete, readable, correctly linked, or protected. The audit should determine whether the organization defined source and target populations, transformation rules, reconciliation, error handling, and business acceptance.

:::brief Counts match, but policy links do not
The migration report shows the same number of records in source and target. A sample reveals that some documents are linked to the wrong policy number. The team should not rely on row counts alone. It should test relationship integrity, key fields, and downstream use, then assess whether the issue affects coverage, claims, or customer service.
:::

## Define migration scope and ownership

Identify systems, data sets, locations, interfaces, users, providers, and business processes affected. Establish who owns the source, transformation, target, acceptance, and rollback decisions. A migration may cross several teams. Clear ownership prevents each group from assuming another will validate the result.

The business owner should define acceptable outcomes. Technology teams can move data and configure infrastructure, but business staff determine whether records support policy and claims operations. Security and privacy owners review access and data handling. Operations owns support and monitoring after cutover. The audit should inspect how these responsibilities are coordinated.

Inventory data types and dependencies. Policy records may reference customers, coverage, documents, payments, and claim history. Interfaces may use codes or identifiers that change in the target system. Map those relationships before conversion and identify data that cannot be moved automatically.

## Validate source quality and conversion rules

Before migration, assess source completeness, accuracy, duplicates, obsolete values, and unresolved errors. Establish whether the source is authoritative for each field. If data quality problems exist, decide whether to correct them before conversion or preserve them with a documented disposition.

Conversion rules should be approved and testable. Document field mappings, code translations, date formats, rounding, null handling, duplicate resolution, and relationship logic. A transformation can preserve the record count and still change meaning. The team should test important fields and relationships, not only file transfer.

Protect data during extraction, transfer, staging, and import. Limit access, use authorized transfer methods, record who handled files, and remove temporary copies when no longer needed. If production data is used in testing, confirm that privacy and security safeguards are suitable.

## Reconcile source and target

Reconciliation compares source and target data to identify missing, altered, duplicated, or mislinked records. Use totals and control counts where appropriate, then test key attributes and relationships. A total can reveal missing rows but not incorrect values. A sample can test attributes but may miss a systematic conversion rule error.

The audit should examine exception queues and correction evidence. Determine who investigates conversion errors, how corrections are approved, and whether the target is re-reconciled. A file marked “loaded” may contain rejected rows or partial failures. Review logs and compare error counts with business records.

| Migration control | What it should establish | Evidence |
| --- | --- | --- |
| Source assessment | The starting data is understood and authorized | Inventory, quality reports, owner approval |
| Mapping | Transformation preserves intended meaning | Field definitions, mapping rules, test cases |
| Transfer | Data remains protected and attributable | Transfer logs, access records, checksums if used |
| Reconciliation | Source and target populations and values are compared | Counts, totals, sampled attributes, exception records |
| Acceptance | Business owners approve usable results | Acceptance criteria, sign-off, unresolved limitations |
| Rollback | The organization can respond to a failed cutover | Backout plan, restoration test, decision record |

## Plan infrastructure deployment

Infrastructure deployment includes compute, storage, network, identity, monitoring, and recovery components needed for the service. Baselines and design approvals should be available before production. Verify that configuration, capacity, and security settings match the approved design.

Check dependencies such as name resolution, certificates, connectivity, time synchronization, backup, monitoring, and access. A system can pass application tests while lacking operational controls. If a cloud or vendor platform is involved, determine how responsibilities are divided and which evidence the organization can obtain.

Deployment sequencing matters. Infrastructure should be ready before data conversion and business cutover. The plan should include prechecks, implementation steps, validation, communications, and rollback triggers. A late infrastructure change may require retesting applications or controls.

## Choose cutover and rollback criteria

Cutover may occur all at once, by business unit, or through a staged approach. Each option has risks. A big-bang migration may reduce parallel operation but creates a larger failure window. A phased migration may allow learning but can leave users and data split across systems. The decision should follow service dependencies and business needs.

Define what constitutes a successful cutover. Criteria can include complete data conversion, reconciled totals, verified relationships, successful interfaces, appropriate access, monitoring, and business acceptance. Set objective thresholds where possible. If a critical criterion fails, identify who can halt or reverse the process.

Rollback should account for new transactions created after cutover. Simply restoring the old server may lose or duplicate data. The plan should identify how to preserve, replay, or reconcile those transactions. Test the rollback method or document why it cannot be fully exercised.

## Work through the insurer migration

The auditor selects policy data and traces it from source extraction through transformation, target loading, and billing use. The team inspects mapping rules, conversion logs, rejected records, reconciliation results, and business acceptance. It separately checks document links and access roles because totals do not prove these details.

The migration team reports 100 percent record loading, but the audit finds unmatched document references. It determines whether the error is limited to one product or affects all policies. It checks whether claims staff can identify the correct documents and whether correction records are approved. The report should state the population, test, effect, and unresolved limit rather than claim the entire migration failed.

## What this objective tests

Look for defined scope, accountable owners, approved transformation rules, complete reconciliation, protected transfer, operational readiness, and realistic rollback. A successful transfer count alone does not establish that the business can rely on migrated information.

:::exam-lens Test meaning, relationships, and recovery
Choose the response that validates converted data against business criteria, checks interfaces and access, and confirms that the organization can respond to a failed cutover. File movement is not the same as a controlled migration.
:::
