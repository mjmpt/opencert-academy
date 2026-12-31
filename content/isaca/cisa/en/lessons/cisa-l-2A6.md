---
id: cisa-l-2A6
exam: cisa
exam_version: "exam content outline effective 2024-08-01"
lang: en
objective_ids: [cisa-2A6]
title: "Audit privacy across the information lifecycle"
summary: "A healthcare network adds an online appointment service that collects patient contact details, health preferences, and location data. The audit must understand purpose, access, retention, vendor use, and how the organization handles privacy requests."
sources:
  - url: https://www.isaca.org/credentialing/cisa/cisa-exam-content-outline
    title: "CISA Exam Content Outline"
    checked: 2026-12-31
    expect: ["Privacy Program and Principles", "Evaluate the organization's privacy program"]
  - url: https://csrc.nist.gov/pubs/sp/800/53/r5/upd1/final
    title: "Security and Privacy Controls for Information Systems and Organizations"
    checked: 2026-12-31
    expect: ["security and privacy controls", "protect organizational operations and assets, individuals"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
origin: ai-draft
---
:::brief Operating scenario
A healthcare network adds an online appointment service that collects patient contact details, health preferences, and location data. The audit must understand purpose, access, retention, vendor use, and how the organization handles privacy requests.
:::


## Privacy applies to the whole data lifecycle

A privacy program governs how an organization collects, uses, shares, retains, and disposes of information about people. It should connect business purpose, legal and contractual obligations, risk, systems, vendors, and individual expectations. Privacy is not only a notice on a website or a security control around stored records.

The appointment service collects contact details, health preferences, and location data. The audit should determine why each data element is needed, how it is used, who can access it, where it travels, and when it is deleted or de-identified. The team should verify what the service actually collects, not rely only on a product description.

:::brief A field added for convenience
The service team adds a precise location field to help users find a nearby clinic. The field is also sent to an analytics vendor, though the business owner cannot explain whether exact location is necessary. The auditor should trace collection and disclosure, identify the purpose and approved basis, and test the controls that limit access and retention. A feature's convenience does not by itself establish that its data use is appropriate.
:::

## Establish purpose and authority

The organization should define the business purpose for collecting information and determine which obligations govern that activity. Requirements depend on the person, jurisdiction, service, entity, and context. The auditor should not make a legal determination from general memory. Qualified privacy and legal specialists interpret applicable requirements; audit evaluates whether governance, controls, and evidence support the organization's decisions.

Purpose should be specific enough to guide collection and use. “Improve service” may be too broad to explain why an application needs health preferences or location history. The data owner should describe how each element supports the service, whether use is optional, and what happens if the person declines. Later reuse should receive review rather than silently expanding beyond the stated purpose.

Trace purposes into system behavior. Compare the privacy assessment, product requirements, notices, collection forms, database schema, API payloads, and vendor configuration. If the documentation says location is collected only for clinic search but the analytics feed retains precise coordinates, the mismatch needs analysis. A statement of intent does not prove that the system follows it.

## Minimize data and limit access

Data minimization means collecting and retaining information that is appropriate for the defined purpose. It does not mean deleting useful records without considering the service or applicable retention requirements. The organization should justify sensitive or detailed data elements and define a retention period or decision rule.

Review access by role and purpose. A scheduling employee may need appointment details but not analytics exports. A vendor may need a limited field set to provide a service. Privileged users should have approved access and monitoring. Test access against actual job responsibilities and examine how changes, transfers, and departures are handled.

Protection should follow data across copies and environments. A production database may be controlled while test environments contain exported patient data. Analysts may download files to local devices. Vendors may retain logs after the core record is deleted. Map important data flows and check where safeguards, access controls, retention, and deletion apply.

| Lifecycle step | Privacy question | Evidence to examine |
| --- | --- | --- |
| Collection | Is each field tied to a defined purpose? | Requirements, forms, data schema, notices |
| Use | Is the information used within the approved purpose? | Application logic, analytics jobs, access records |
| Sharing | Are recipients and fields appropriate and governed? | Contracts, API payloads, provider configurations |
| Retention | Is there a defined period or review rule? | Retention schedule, deletion job, exception records |
| Disposal | Can the organization verify deletion or de-identification? | System logs, vendor attestations, sample verification |
| Requests | Are individual requests routed and completed? | Case records, identity verification, response evidence |

## Evaluate privacy risk before change

A new service, data element, vendor, or secondary use can create privacy risk. The organization should assess the people affected, information sensitivity, possible harm, data flows, access, retention, and safeguards. The form of assessment varies, but it should inform design and approval rather than be completed after launch.

The auditor can select a recent feature and trace it through change governance. Review the privacy analysis, approval, data-flow diagram, test evidence, and launch decision. Determine whether unresolved risk was accepted by an authorized person and whether assumptions were revisited after implementation. If exact location was unnecessary, a less precise option may meet the purpose with less exposure.

Privacy risk is not limited to confidentiality breaches. Incorrect data can affect a person's service or decision. Excessive retention can increase exposure. An opaque use can undermine trust even when access is restricted. Assess the type of harm that could occur, not only the likelihood of an external attack.

## Review transparency and individual requests

People need understandable information about relevant data practices. The organization should explain material collection and use through appropriate channels and avoid claims that conflict with actual system behavior. The auditor can compare the notice with observed data flows and vendor practices. A notice can be accurate when issued but become stale after a feature change.

Organizations may receive requests to access, correct, delete, or otherwise act on personal information, depending on applicable requirements. The program should route requests, verify identity, find relevant records, apply the right process, and record completion or a justified exception. Avoid assuming that a single database contains every copy. Data may also exist in logs, backups, vendor systems, and downstream exports.

Test a sample of completed requests. Trace intake, identity verification, scope determination, system searches, vendor coordination, response, and closure. Check whether the time period and recipient were appropriate. A closed ticket does not prove the request was fulfilled. If the organization denied a request, inspect the basis and approval.

## Govern service providers

When a provider processes information for the organization, define permitted use, access, protection, retention, incident notification, and deletion expectations in appropriate agreements. Confirm that contract terms match the actual service and data flows. A vendor's general assurance report may not cover a particular feature or customer configuration.

The organization should know which providers receive information and whether subcontractors are involved. Provider oversight can include due diligence, contract review, assurance reports, incident coordination, and exit planning. Audit should determine whether the oversight is risk-based and whether the organization can obtain evidence when needed.

For the analytics vendor, inspect the fields sent, purpose, access paths, retention settings, and contract terms. Determine whether precise location is necessary and whether the service can operate with less detail. If the vendor cannot confirm deletion, record the control limitation and its effect on the organization's privacy risk.

## Handle incidents and exceptions

Privacy incidents may include unauthorized access, misdirected information, excessive collection, loss, incorrect disclosure, or failure to meet an individual's request. The response process should identify, assess, contain, investigate, and communicate incidents through assigned roles. Notification obligations and timelines depend on applicable requirements, so the auditor should verify those with qualified specialists.

Exceptions should be documented with purpose, scope, owner, safeguards, approval, review date, and expiration. A temporary data export for a migration should not become an unmanaged permanent copy. If the business purpose changes, reassess whether collection, access, or retention remains appropriate.

## Check whether the program learns from operational results

Privacy oversight should use incident trends, request delays, access exceptions, retention failures, and vendor changes to update controls. The audit can compare reported incidents with service desk records and security events to identify gaps in escalation. It can also check whether lessons from a complaint or incident changed design or training. A closed incident ticket is not evidence that the underlying weakness was corrected. Verify the action and test a later instance when the risk warrants it.

## Report what the evidence establishes

Connect the finding to a specific data flow, purpose, obligation, and control. State whether the issue concerns collection, use, access, sharing, retention, requests, or deletion. Avoid claiming a legal violation unless the qualified requirement analysis supports that conclusion. Explain actual and potential effects with care and protect sensitive details in the report.

Recommendations can clarify data ownership, require privacy review for new features, reduce unnecessary fields, improve vendor oversight, or verify deletion. Management chooses the design and accepts residual risk within its authority. Follow-up should test real system behavior and records, not only a revised policy.

## Verify deletion and de-identification

Deletion can be more complex than removing a row from the primary database. The organization may retain backup copies, search indexes, exported reports, and provider-held records. Confirm which systems are in scope for the retention rule and what evidence demonstrates completion. A deletion job should record failures and route them to an owner. For de-identification, determine whether the resulting data can still be linked to individuals through other retained information. The audit should not treat a label such as “anonymous” as proof that re-identification is impossible.

## What this objective tests

Look for privacy governance across the information lifecycle. The strongest response identifies purpose, scope, data flow, responsible owner, safeguards, and evidence. A privacy notice, access control, or vendor contract alone does not demonstrate that the entire program is effective.

:::exam-lens Follow the information from collection to disposal
Choose the action that checks why information is collected, how it moves and is used, who can access it, and how requests and retention are handled. Limit the conclusion to the systems and periods actually examined.
:::
