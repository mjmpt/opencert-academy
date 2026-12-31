---
id: cisa-l-3A3
exam: cisa
exam_version: "exam content outline effective 2024-08-01"
lang: en
objective_ids: [cisa-3A3]
title: "Evaluate whether the development method fits the system"
summary: "A public service agency is building a case-management system. The delivery team releases small changes every two weeks, while legal and operations teams expect formal approval before requirements and records change."
sources:
  - url: https://www.isaca.org/credentialing/cisa/cisa-exam-content-outline
    title: "CISA Exam Content Outline"
    checked: 2026-12-31
    expect: ["System Development Methodologies", "Evaluate controls at all stages of the information systems development life cycle"]
  - url: https://csrc.nist.gov/pubs/sp/800/218/final
    title: "Secure Software Development Framework Version 1.1"
    checked: 2026-12-31
    expect: ["integrated into each SDLC implementation", "Few software development life cycle (SDLC) models explicitly address software security in detail"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
origin: ai-draft
---
:::brief Operating scenario
A public service agency is building a case-management system. The delivery team releases small changes every two weeks, while legal and operations teams expect formal approval before requirements and records change.
:::


## A development method shapes where controls belong

System development methodology organizes work from need through design, build, test, implementation, and operation. It affects when requirements are approved, how change is controlled, when stakeholders review work, and what evidence exists. The auditor should understand the method actually used, not assume a team follows a named framework because a project plan says so.

The agency uses frequent releases, while legal and operations expect formal approval. These needs can coexist if the method defines which decisions are fixed, which can evolve, and how each change is tested and approved. The audit question is whether the process controls risk and produces a system that meets requirements, not whether the project uses an iterative or sequential label.

:::brief Fast delivery with unclear sign-off
The team deploys updates every two weeks. User stories are accepted in a development tracker, but legal requirements are held in a separate spreadsheet and operations does not review changes until production. The auditor should trace a legal requirement through design, implementation, testing, release approval, and operating evidence. The delivery cadence does not remove the need for traceability.
:::

## Compare lifecycle approaches by their control needs

A sequential approach defines major phases and reviews before moving forward. It can provide clear documentation and stage decisions when requirements are stable. It can also discover usability or integration problems late if users see the system only after much design and build work.

An iterative approach develops and reviews smaller increments. It can expose feedback earlier and adapt to changing needs. It requires disciplined backlog management, version control, test automation, and release governance. “Agile” does not mean that documentation, approvals, or security review are unnecessary. It means the team organizes work differently and must place controls within that flow.

Prototyping can help clarify requirements before the final system is built. A prototype may not have production security, performance, or data handling. Users and decision makers should understand what it demonstrates and what remains untested. A prototype should not quietly become a live service without appropriate review.

The auditor should examine method fit. Consider requirement stability, safety or regulatory obligations, integration complexity, user feedback needs, delivery risk, and support capability. A method can be suitable if its control points address these conditions. A method chosen for speed alone may create hidden risk.

## Follow requirements through the life cycle

Requirements should be specific enough to design and test. They include business functions, data, access, availability, privacy, audit records, performance, and support. Assign owners and resolve conflicts. If the requirement says that a case must be retained for a defined period, identify which system, record type, and event start that period.

Trace representative requirements to design decisions, code or configuration, test cases, defects, and acceptance. This reveals whether a requirement was implemented and whether the test evaluates it. If requirements change, preserve prior versions and show who approved the change and how affected tests were updated.

Traceability also helps analyze impact. A change to a case status may affect reports, retention, access, and downstream integrations. The project should identify affected requirements and controls before release. If a change is urgent, use an approved emergency path and complete required follow-up review.

## Integrate security and privacy practices

Security and privacy should be considered throughout development. NIST's Secure Software Development Framework can be integrated into different lifecycle implementations. This is important because a methodology may not explicitly cover every security practice. The organization should define how secure requirements, code review, dependency management, testing, release protection, vulnerability handling, and learning from defects fit its process.

The audit should determine whether teams know the required practices and whether the project evidence demonstrates them. Inspect access to source code, approval of changes, security test results, dependency records, and defect disposition. A scan result does not prove that the system is secure. It shows what a particular tool detected under its configuration at a point in time.

Review how the team handles failed tests and unresolved vulnerabilities. The release authority should know the severity, affected components, compensating safeguards, and risk owner. An exception should be approved by a person with suitable authority and have a review condition. Developers should not silently waive a failed control check to keep the release date.

| Lifecycle activity | Control question | Evidence |
| --- | --- | --- |
| Requirements | Are business and control needs approved and traceable? | Requirement versions, owners, acceptance criteria |
| Design | Are architecture, data, and trust boundaries reviewed? | Design decisions, threat analysis, approvals |
| Build | Are changes controlled and attributable? | Repository access, reviews, dependency records |
| Test | Do cases cover requirements and risk? | Test results, defects, retests, coverage rationale |
| Release | Is readiness approved using defined criteria? | Release record, risk exceptions, rollback plan |
| Operation | Are incidents and defects used to improve development? | Monitoring, vulnerability response, lessons learned |

## Evaluate source control and build integrity

The development environment needs accountable access, separation of duties where appropriate, and reliable records. Check who can change code, approve merges, modify build settings, and deploy. Shared accounts weaken attribution. A developer who can change the code, bypass review, and deploy directly may undermine independent checks.

Build and deployment processes should preserve the relationship between approved source, tested artifact, and production release. The auditor can select a release and trace its source version, approvals, test results, package, and deployment. If the build is created manually on an engineer's workstation, investigate whether the artifact can be reproduced and whether unauthorized changes could be introduced.

## Assess the test approach

Test planning should connect to requirements and risk. Functional tests show whether features behave as specified. Security testing examines risks such as unauthorized access and unsafe input handling. Integration tests check interfaces and data exchange. Performance and recovery tests address service requirements. User acceptance confirms business suitability, but does not replace technical control testing.

Look at how the team selects test data. Production data may contain personal or confidential information. Determine whether use is approved and protected, or whether representative synthetic data can meet the purpose. Inspect defect severity, retest evidence, and release decisions. A defect marked “closed” should have proof that the fix was tested.

## Work through the agency release

The auditor selects a recent change that affects case retention. The team traces the story to a legal requirement and owner approval. It examines the design, code review, test case, failed result, correction, and release approval. The tracker shows acceptance by a product owner, but not legal review or operations readiness. The auditor then checks whether the organization assigned these approvals elsewhere in the method.

If the requirement was never traced, determine whether the system still meets it through other evidence. If not, report the gap and its effect. Do not conclude that the entire iterative method is deficient based on one missed step. The recommendation should address requirement ownership and release evidence while respecting the agency's delivery approach.

## What this objective tests

Look for whether the chosen methodology integrates requirements, security, testing, approval, and feedback through the full life cycle. The strongest response evaluates evidence from actual work and avoids assuming that a method name guarantees control.

:::exam-lens Test the method as practiced
Choose the response that traces a requirement or risk through design, build, test, release, and operation. The method is effective when its controls produce evidence and informed decisions at the right points.
:::
