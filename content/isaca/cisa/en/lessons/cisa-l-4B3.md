---
id: cisa-l-4B3
exam: cisa
exam_version: "exam content outline effective 2024-08-01"
lang: en
objective_ids: [cisa-4B3]
title: "Audit backup, storage, and restoration"
summary: "A clinic's backup dashboard reports success, but the latest restore test lacked application owners and never verified that patient records could be searched."
sources:
  - url: https://www.isaca.org/credentialing/cisa/cisa-exam-content-outline
    title: "CISA Exam Content Outline"
    checked: 2026-12-31
    expect: ["Data Backup, Storage, and Restoration", "storage, backup, and restoration policies and processes"]
  - url: https://csrc.nist.gov/pubs/sp/800/34/r1/upd1/final
    title: "Contingency Planning Guide for Federal Information Systems"
    checked: 2026-12-31
    expect: ["information system contingency planning", "business impact analysis"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
origin: ai-draft
---

:::brief Operating scenario
A clinic's backup dashboard reports success. The latest restore test lacked application owners and never verified that patient records could be searched. The infrastructure team says the storage system is healthy, but no one can show whether a usable clinical service can be recovered.
:::

## Start from recovery requirements

Backup and restoration controls preserve information and support recovery after loss, corruption, error, or disruption. Audit should begin with the data and services management needs to recover. Identify owners, classification, dependencies, retention needs, recovery priorities, and approved recovery targets. A successful job is meaningful only in relation to this intended outcome.

Map important data across production systems, replicas, backup repositories, archives, endpoints, and third-party services. Confirm which copies are authoritative and how changes flow among them. Include configuration, encryption keys, identity dependencies, application code, and documentation when they are necessary for restoration. An inventory limited to database files may omit the material needed to make the data usable.

The clinic case has a technical success signal but no application validation. Determine which patient records and workflows are essential, what restore point is acceptable, and which systems must return in what sequence. Clinical staff should help define what “usable” means. Searching a record, reviewing its history, and entering a test update may be necessary validation steps, subject to safe test controls.

## Evaluate backup design and protection

Review how backup frequency and coverage align with recovery point requirements and data change. Identify full, incremental, or other methods in use, but focus on the recovery result rather than the label. Examine schedules, scope, exclusions, failed jobs, capacity, and monitoring. Investigate whether owners receive and resolve failures promptly.

Assess protection against accidental deletion, unauthorized change, ransomware, and environmental events. Consider separation of administrative access, credentials, network paths, storage locations, and recovery tooling. A backup under the same compromised identity or readily writable from production may be vulnerable to the same event. Verify the actual access model and how exceptions are monitored.

Encryption may protect confidentiality, but restoration depends on access to valid keys and configurations. Confirm key custodians, recovery procedures, and separation of duties. Do not recommend encryption as a substitute for access governance. Likewise, a geographically separate copy may still share a provider, account, control plane, or administrative credential that creates correlated risk.

Retention and disposal should follow approved needs and obligations. More retention is not automatically safer; it can increase cost and exposure. Determine which copies are retained, why, who can retrieve them, and how expired data is removed. Legal holds and incident preservation should have an owner and documented release process.

## Verify monitoring and exception handling

A backup dashboard is an operational interface, not a complete audit trail. Compare dashboard status with job logs, storage records, alert history, and samples of protected data. Check whether monitoring detects missing files, partial completion, unusually low volume, delayed jobs, and capacity issues. Determine how teams distinguish a valid empty backup from a collection failure.

Review exception handling from detection through resolution. A failed job should have an accountable owner, priority, workaround, and documented closure evidence. Repeated failures may signal a design problem rather than unrelated events. Examine service reports to see whether unresolved gaps are visible to business owners and risk decision makers.

Trace a sample of critical data through the process: source, backup selection, completion record, repository, retention, and recovery. Confirm that the sample is associated with the expected system and time. Where immutability or retention lock is claimed, inspect configuration or independent evidence rather than relying on a product description.

## Test restoration, not just backup creation

A restore test should state its objective, scope, data set, environment, dependencies, expected result, participants, and success criteria. Depending on risk, test a file, database, application, or broader service. A test that reads a backup header proves less than restoration followed by integrity and business validation.

Observe whether restored data is complete, consistent, and within the approved recovery point. Check timestamps, record counts, checksums when appropriate, application behavior, access, and downstream interfaces. Include realistic dependencies while controlling risk to production. Document limitations such as unavailable third-party services or simplified test data.

Recovery procedures should be usable by the people expected to execute them. Review runbooks, contact details, credentials, order of operations, and escalation paths. A technically correct procedure may fail if key staff are unavailable or its access method depends on the system being recovered. Exercises should identify these gaps and lead to tracked improvements.

| Evidence | Indicates | Follow-up test |
| --- | --- | --- |
| Job completion record | A configured task reported completion | Did it cover the intended source and period? |
| Repository inventory | Backup objects appear to exist | Can authorized staff retrieve them independently? |
| Restore log | A restore operation ran | Was data validated by its owner or application? |
| Recovery exercise report | A planned test was conducted | Were limitations and corrective actions tracked? |
| Retention settings | A configured period is present | Are copies protected, expired, and disposed as intended? |

## Assess storage dependencies and lifecycle

Storage management includes capacity, integrity, availability, access, location, lifecycle, and service-provider dependencies. Confirm that growth forecasts account for production data and retained copies. Investigate whether capacity alerts provide enough time to act and whether failure could interrupt collection or recovery.

For cloud or outsourced storage, identify the service boundary, customer responsibilities, export mechanisms, access evidence, and recovery assistance. A contract or provider assurance report can inform the audit but may not establish that the clinic can retrieve its own information in a usable form. Assess portability, credentials, network capacity, and dependence on provider-operated tools.

Review media handling where removable or transported media is used. Determine how it is labeled, tracked, protected, transported, stored, reused, and destroyed. Chain of custody may be essential for sensitive or evidentiary records. Verify that physical and logical safeguards cover the actual workflow.

## Reach a conclusion for the clinic

The auditor should compare approved recovery requirements with coverage, protection, monitoring, restore evidence, and business validation. The clinic's current test is incomplete because no clinical owner confirmed that the recovered records support required work. This does not prove that the backups are unusable, but it does leave a material assurance gap.

Recommend a risk-based restore exercise that includes clinical and application owners, explicit validation criteria, dependencies, and tracked remediation. Sample failures and verify that management sees unresolved coverage gaps. Follow-up should examine a later restore result and confirm that the service can be used, not merely that data was copied.

:::exam-lens Follow a copy through recovery
Evaluate scope, frequency, protection, monitoring, retention, restoration, and business validation. Backup status is only one part of evidence that information can be recovered safely.
:::
