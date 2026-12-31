---
id: cisa-l-4A11
exam: cisa
exam_version: "exam content outline effective 2024-08-01"
lang: en
objective_ids: [cisa-4A11]
title: "Audit database administration and controls"
summary: "A billing platform's database has broad administrator access and inconsistent change records, while month-end reports sometimes disagree with application totals."
sources:
  - url: https://www.isaca.org/credentialing/cisa/cisa-exam-content-outline
    title: "CISA Exam Content Outline"
    checked: 2026-12-31
    expect: ["Database Management", "Evaluate the organization's database management practices"]
  - url: https://csrc.nist.gov/pubs/sp/800/53/r5/upd1/final
    title: "Security and Privacy Controls for Information Systems and Organizations"
    checked: 2026-12-31
    expect: ["Access Control", "Configuration Management"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
origin: ai-draft
---

:::brief Operating scenario
A billing platform's database has broad administrator access and inconsistent change records. Month-end reports sometimes disagree with application totals. The database team says the discrepancies are corrected manually, but cannot show a consistent reconciliation trail.
:::

## Start with the data service and its owners

Database management covers the platform, data structures, operational practices, and people responsible for preserving reliable and protected information. An audit starts by understanding the business service that depends on the database. A database server can appear healthy while its application returns incomplete results, a batch job misses records, or a privileged operator changes data without an accountable record.

Map the service from user transaction to stored data and back. Identify the application, database engine, hosting layer, interfaces, batch jobs, reporting extracts, and recovery dependencies. Confirm who owns the data, who approves business rules, who administers the database, and who can deploy application changes. Roles may be split across internal teams and vendors. Record where duties overlap or where one person can request, approve, execute, and verify a sensitive change.

The billing platform's month-end totals disagree. The auditor should not assume the database is the sole cause. Trace a sample transaction through application validation, database commit, downstream interface, and report generation. Establish the system of record for each field and the expected reconciliation between components. This gives the audit a control objective that can be tested rather than a vague concern about database security.

## Examine architecture and configuration governance

Review whether database instances and schemas are inventoried, classified, and assigned owners. An unknown development copy can contain production data or an unsupported configuration. Compare the inventory with cloud or infrastructure records, application architecture, and observed connections. Ask how new databases are approved and how obsolete instances are retired, including destruction or retention of stored information.

Configuration governance should define approved versions, settings, extensions, network exposure, authentication, backup integration, and monitoring. The exact secure setting depends on the engine, business needs, and vendor guidance. Avoid treating a generic baseline as proof that a system is appropriate. Inspect a sample of production configuration, compare it with the approved baseline, and trace exceptions to documented risk decisions and compensating controls.

Changes to schemas, stored procedures, indexes, database options, or access paths can affect confidentiality, integrity, availability, and application behavior. Determine whether changes are requested, tested, approved, separated from production execution, and reviewed after implementation. Emergency changes need a defined retrospective review. Compare a sample of approved tickets with deployed change records and version history. A ticket marked complete does not prove that the correct artifact reached the intended instance.

## Test privileged and application access

Build an access picture from database-native accounts, directory groups, service identities, application roles, and administrative tooling. Compare current access with job responsibilities and owner approvals. Broad administrator membership can hide unnecessary privileges, but a role name alone does not establish what a user can do. Inspect effective permissions and representative activity for high-risk accounts.

Separate routine application access from database administration. The application identity may need to read and update defined records, but should not automatically hold schema administration rights. Administrators may need additional privileges for maintenance, but the access should be individually attributable and governed. Review shared accounts, dormant identities, vendor access, service credentials, emergency accounts, and mechanisms that record privileged sessions or actions.

Consider the full lifecycle: request, approval, provisioning, periodic review, role change, termination, and emergency access. Compare identity source records with database accounts and group membership. Verify that owners review exceptions and that access removal propagates to all relevant systems. Where a system cannot support individual identity for a specific technical task, look for compensating attribution and monitoring controls rather than accepting an untraceable account without analysis.

## Assess integrity, transactions, and reconciliation

Database integrity depends on application validation, constraints, transaction handling, authorized changes, and checks between related records. Choose samples that cover ordinary and high-impact processing. Trace source documents to application records and database state. Inspect how failed, duplicate, reversed, and partially completed transactions are handled. Confirm that reconciliation exceptions have owners, deadlines, and evidence of resolution.

For the billing discrepancy, compare transaction counts and totals at defined processing points. Determine whether the report uses a snapshot, replica, or extract that can lag behind the source. Review how late-arriving records, corrections, rounding, and time boundaries are treated. Sample differences to identify whether they stem from a known rule, interface failure, manual adjustment, or unexplained data loss. Record the populations, criteria, and evidence so another auditor can reproduce the test.

Logs and audit trails should support the business question. A database log may show a statement or account, but the organization may need to connect it to an application request, approved change, or business transaction. Check time consistency, identity mapping, event completeness, access to records, and retention. Avoid claiming individual responsibility when records only identify a shared technical identity.

## Evaluate resilience and operational care

Review backup and recovery responsibilities with the service owner. Determine what data and configuration must be recovered, which dependencies matter, and how the organization validates a restored service. Backup job success alone does not prove the database can be restored to a usable and consistent state. Inspect evidence from restore exercises, including access, integrity checks, application validation, and follow-up on failures.

Database availability also depends on capacity, replication, maintenance, patching, monitoring, and incident response. Review operational thresholds and how teams investigate degraded performance. A replica can improve service continuity but may reproduce corruption or unauthorized changes. Understand what each resilience mechanism is meant to address and how the organization knows it is operating as designed.

Assess whether production support procedures control direct data correction. Manual changes may sometimes be justified, but should have an approved reason, bounded scope, independent review, before-and-after evidence, and a way to confirm downstream consistency. Repeated manual corrections can indicate a process or application defect that needs root-cause analysis.

## Reach a defensible conclusion

The auditor combines design and operating evidence. Interviews explain responsibilities; configuration and access exports show current state; change records show governance; transaction samples test integrity; and restore results show recovery capability. Corroborate important claims across sources. If management says administrator access is reviewed monthly, inspect the review, population, exceptions, and evidence of action.

A useful finding states the condition, criteria, cause when supported, and business effect. For this case, the condition may be broad database access and weakly linked change evidence. The effect could be unauthorized or unexplained billing changes that are difficult to investigate. The recommendation should address role design, independent review, and traceability. The auditor should distinguish confirmed errors from a control weakness that creates exposure.

:::exam-lens Follow the data lifecycle
Evaluate ownership, configuration, access, change control, transaction integrity, operations, and recovery. Strong evidence links a business event to authorized activity and verifies that the resulting data remains complete and usable.
:::
