---
id: cisa-l-3A4
exam: cisa
exam_version: "exam content outline effective 2024-08-01"
lang: en
objective_ids: [cisa-3A4]
title: "Design controls into the system before release"
summary: "A university is building a scholarship application portal. Requirements mention fair review and secure records, but the design has no defined approval evidence, access roles, or exception handling."
sources:
  - url: https://www.isaca.org/credentialing/cisa/cisa-exam-content-outline
    title: "CISA Exam Content Outline"
    checked: 2026-12-31
    expect: ["Control Identification and Design", "Evaluate controls at all stages of the information systems development life cycle"]
  - url: https://csrc.nist.gov/pubs/sp/800/53/r5/upd1/final
    title: "Security and Privacy Controls for Information Systems and Organizations"
    checked: 2026-12-31
    expect: ["catalog of security and privacy controls", "controls are flexible and customizable"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
origin: ai-draft
---
:::brief Operating scenario
A university is building a scholarship application portal. Requirements mention fair review and secure records, but the design has no defined approval evidence, access roles, or exception handling.
:::


## Identify controls from the risk, not the feature list

Control identification starts with business objectives, risks, obligations, and system boundaries. A feature list says what the portal should do. Control design explains how the system and people will prevent, detect, and correct errors or misuse while delivering those functions.

The scholarship portal must support fair review and protect student records. The project should identify risks such as unauthorized viewing, reviewer conflicts, lost applications, altered scores, and incomplete decisions. For each risk, define the control objective and choose controls that can address it. “Add role-based access” is a design choice. “Only assigned reviewers can view an application, and changes to a score are attributable and reviewable” is closer to an objective that can be tested.

:::brief The portal has roles, but no assignment rule
The design defines “reviewer” and “administrator” roles. It does not specify who assigns reviewers, how conflicts are checked, or when access ends. The role list alone does not ensure fair or limited access. The project needs an assignment process, conflict review, approval evidence, and revocation when a review cycle closes.
:::

## Convert risks into testable control objectives

Describe what must be true. An objective can require that applications are complete before review, reviewer access is limited to assigned cases, score changes are attributable, and final decisions are retained with supporting evidence. Objectives should map to risks and requirements so the project can assess whether controls are sufficient.

Consider preventive, detective, and corrective actions. Input validation may prevent incomplete submissions. A conflict check may prevent an ineligible reviewer from scoring a case. An audit log may detect later changes. A documented correction process may address an error. The control design should explain how these activities work together and who owns them.

Control objectives should account for manual steps. A system can enforce that a reviewer is assigned to a case, but a person may approve the assignment. The design must define who performs the manual approval, what evidence is retained, and what happens when the approval is unavailable. A screen with an “approved” status does not show whether the approval was authorized.

## Design for the system boundary and data flow

Controls should cover the full process, including external services, interfaces, storage, administrators, and downstream reporting. Identify where information enters, changes, and leaves. Determine which components enforce access, which record events, and which teams investigate exceptions.

For application scoring, the design should protect score input, preserve a history of changes, and restrict finalization. If an external identity provider authenticates users, the portal still needs correct role assignment and session handling. If a vendor hosts the database, contract terms and provider evidence become part of the design assurance.

Interface controls are important. A message may fail, be duplicated, or arrive out of order. Define validation, error queues, reconciliation, and ownership. If application status synchronizes to a reporting platform, test that the status and decision data preserve meaning across the transfer.

## Balance control strength and usability

Controls that are too weak leave risk untreated. Controls that are excessive can block legitimate work and encourage users to create workarounds. The design team should consider risk, volume, impact, user roles, support capacity, and operational constraints. A manual dual review may be appropriate for a high-impact decision but burdensome for every minor update.

Assess segregation of duties. The person who enters a score may not be the only person who can approve a final award. In a small department, full separation may not be practical. A compensating review can provide independent challenge if it is timely, has the relevant evidence, and produces a record. The control should define how conflicts are handled.

Design for failure. If the identity provider is unavailable, the system should not silently grant broad access. If the audit log is full, the system should alert an owner or block sensitive actions according to the risk. If an application is submitted twice, the system should preserve a clear record. Exception paths should be designed and tested, not improvised at launch.

| Risk | Control objective | Design evidence |
| --- | --- | --- |
| Unauthorized viewing | Limit records to assigned, approved reviewers | Role model, assignment rules, access tests |
| Conflict of interest | Prevent or identify conflicted assignments | Conflict criteria, declaration workflow, review record |
| Score alteration | Attribute changes and require authorized review | Audit log, change approval, integrity test |
| Lost application | Confirm receipt and reconcile processing | Receipt identifier, queue monitoring, reconciliation |
| Improper finalization | Require defined approvals before decision | Workflow criteria, role separation, test cases |

## Trace controls into requirements and tests

Control design should be visible in requirements, architecture, development tasks, and test plans. Each important control objective needs a test or review procedure. A requirement without a test can be forgotten. A test without a requirement may verify a feature that does not reduce a material risk.

For reviewer assignment, test normal cases, conflict cases, expired access, and emergency exceptions. Confirm that the system blocks disallowed assignments and records who approved an exception. For score changes, test whether prior values and reasons are retained and whether users can alter logs. Test what happens when components fail or data is incomplete.

Keep the link from risk to control and test. When a requirement changes, review affected controls. When a test fails, resolve the defect or obtain an authorized risk decision before release. Project status should not turn a failed control into a green item without evidence.

## Evaluate control ownership and operation

Every control needs an owner responsible for operation, monitoring, exception handling, and periodic review. The development team may implement an automated rule, but the business owner defines the decision criteria and exception authority. Security and privacy roles advise on safeguards. Operations maintains the service. Document the handoff so controls continue after the project team disbands.

Control design should include measures and evidence. A reviewer assignment control needs a record that can be examined. An alert needs a response owner and closure process. A role must be reviewed when responsibilities change. If a control depends on a vendor, define how the organization obtains evidence and responds to a gap.

Consider maintainability. Configuration values, role mappings, rules, and interfaces change. The design should identify how changes are authorized, tested, and documented. A control that cannot be maintained may degrade after release. Include training and support needs in the plan.

## Work through a scholarship score change

The auditor selects a requirement that protects score integrity. The design says that reviewers may change scores before submission, but the project has not defined whether prior values are retained. The team inspects the data model, change history, role permissions, and planned tests. It asks whether an administrator can edit a score after finalization and whether the edit produces an alert.

If the design cannot identify who changed the score, the team should raise the gap before release. A compensating control such as a periodic report could help only if it is complete, independently reviewed, and timely enough to detect and correct the change. The project should decide whether to redesign the control or accept a documented risk through the proper authority.

## Report design gaps precisely

Describe which risk lacks a control objective or which design does not meet it. Distinguish missing design from an implementation defect. A proposed control that is not yet built may be a project risk; an implemented control that fails test is a different condition. Explain the affected process and evidence.

Recommendations can clarify ownership, add exception handling, strengthen auditability, or include missing tests. Avoid prescribing a specific product when the need is a control outcome. Follow-up should verify that the design was implemented and that the control behaves as intended.

## What this objective tests

Look for risk-based control objectives, coverage of interfaces and exceptions, clear owners, and traceability from design to testing. The strongest answer evaluates whether controls are suitable and testable before release rather than relying on a feature list.

:::exam-lens Follow the control from risk to test
Choose the response that names the risk, states the required control outcome, checks ownership and exception paths, and verifies that tests cover the design. A role or configuration alone does not show that the control objective is met.
:::
