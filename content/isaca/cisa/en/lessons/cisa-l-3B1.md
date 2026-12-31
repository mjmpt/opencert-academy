---
id: cisa-l-3B1
exam: cisa
exam_version: "exam content outline effective 2024-08-01"
lang: en
objective_ids: [cisa-3B1]
title: "Determine whether a system is ready for implementation"
summary: "A regional bank plans to launch a replacement loan service. Functional tests pass, but accessibility, security, recovery, and user acceptance results are incomplete. The launch team wants to keep the announced date."
sources:
  - url: https://www.isaca.org/credentialing/cisa/cisa-exam-content-outline
    title: "CISA Exam Content Outline"
    checked: 2026-12-31
    expect: ["System Readiness and Implementation Testing", "Evaluate the readiness of information systems for implementation and migration into production"]
  - url: https://csrc.nist.gov/pubs/sp/800/53/a/r5/final
    title: "Assessing Security and Privacy Controls in Information Systems and Organizations"
    checked: 2026-12-31
    expect: ["assessment plan", "analyzing assessment results"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
origin: ai-draft
---
:::brief Operating scenario
A regional bank plans to launch a replacement loan service. Functional tests pass, but accessibility, security, recovery, and user acceptance results are incomplete. The launch team wants to keep the announced date.
:::


## Readiness is an evidence-based decision

Implementation readiness asks whether a system, its controls, its data, and its support arrangements are prepared for production use. Passing a set of functional tests is only one part of that decision. The organization should define readiness criteria before testing and use evidence to decide whether each criterion is met.

The bank's loan service has incomplete accessibility, security, recovery, and user acceptance results. The launch date does not make the system ready. The audit should determine who owns the go-live decision, what criteria apply, what evidence exists, and how unresolved issues are treated. A release can be delayed, narrowed, or approved with an authorized risk decision, but the decision should be informed.

:::brief The test report says “passed,” but the recovery test never ran
The project dashboard shows a green test status. The recovery test environment was unavailable, so the team marked the test not applicable. The business continuity owner was not consulted. The auditor should verify the criterion, determine whether recovery is in scope, and assess whether an alternate test can provide evidence. A missing test is not a pass.
:::

## Define readiness criteria before results

Criteria should reflect business requirements, control objectives, service needs, and implementation risks. They may include functional acceptance, security testing, performance, data conversion, accessibility, user readiness, support, backup, recovery, monitoring, and rollback. The criteria should identify the owner, evidence, and acceptable condition.

Some criteria are mandatory. Others may permit an exception with approval. The project should distinguish a defect from an accepted limitation. A defect means the system or process fails a requirement. An accepted risk means an authorized decision maker knowingly permits an exposure. A project manager cannot treat every failed test as acceptable to protect schedule.

Set thresholds for blocking issues. A severe unresolved authorization flaw may prevent launch. A minor cosmetic issue may be tracked after deployment if it has no material effect. Classification should follow documented severity and business impact, not stakeholder pressure or vendor preference.

## Test against requirements and risks

Tests should trace to approved requirements and control objectives. Functional testing verifies business behavior. Integration tests check interfaces and data exchange. Security tests evaluate access, configuration, input handling, logging, and vulnerabilities. Performance tests assess behavior under expected and peak load. Recovery tests examine backup restoration and service resumption. User acceptance checks whether the process meets operational needs.

No one test type proves the entire system is ready. A successful demonstration can miss production configuration. A security scan can miss business logic. User acceptance can confirm usability without verifying data integrity. The readiness package should show coverage and limitations across the relevant risk areas.

Test conditions should be repeatable and representative. Use approved test environments and data. Determine whether production data contains personal or sensitive information and whether its use is authorized. Confirm that test environments have the relevant integrations, access roles, and configuration. If an environment differs from production, document the difference and assess its effect on results.

| Readiness area | Evidence to examine | Decision question |
| --- | --- | --- |
| Business function | Requirement trace, test results, user acceptance | Do critical workflows behave as approved? |
| Security and privacy | Assessment results, access tests, defect disposition | Are material exposures resolved or accepted by authority? |
| Data conversion | Reconciliation, sampling, exception records | Is converted data complete and accurate enough for use? |
| Operations | Support procedures, monitoring, training, ownership | Can staff operate and support the service? |
| Resilience | Backup, restoration, failover, recovery evidence | Can the service recover within approved expectations? |
| Release control | Approval, configuration, rollback plan | Is the intended build ready to deploy safely? |

## Evaluate defect handling

Defects should be recorded with severity, affected requirement, owner, status, target date, and retest evidence. The team should verify that fixes resolve the issue without introducing a regression. A defect marked closed in a tracker is not proof of correction. Inspect the retest and the version that will enter production.

Patterns matter. Many low-severity defects in one component may indicate a broader quality issue. Repeated failures in access tests may show that the role model is incomplete. A backlog can be acceptable only if the organization understands risk, prioritizes work, and authorizes any residual exposure.

Unresolved vulnerabilities require context. Determine affected components, exposure, exploitability, compensating safeguards, and response plans. The auditor should not decide risk acceptance, but should verify that the accountable authority received sufficient information and acted within delegated limits.

## Confirm operational readiness

Operations must know how to monitor, support, and recover the new service. Review runbooks, service desk routing, alerts, escalation contacts, capacity thresholds, backup schedules, and maintenance responsibilities. Confirm that the team has appropriate access and training. If support depends on a vendor, check contacts, service levels, and evidence access.

The business process also needs preparation. Users may need training, revised procedures, customer communications, and a process for exceptions. A technically correct system can create errors if staff do not understand new workflows. User readiness should be tested through realistic tasks and observed results.

## Make the go-live decision traceable

The release authority should receive a concise readiness summary with completed criteria, failed or incomplete tests, material defects, dependencies, and proposed mitigations. The decision record should identify approver, date, conditions, and accepted risks. If deployment is phased, define cohort, monitoring, rollback trigger, and authority to pause expansion.

The auditor can compare the approved build with the tested build. If code or configuration changed after testing, determine whether regression tests were run. A test sign-off for an earlier version does not automatically apply to the release candidate.

## Work through the bank's launch

The team traces a high-risk loan approval requirement into test cases and results. It finds that functional tests passed, but a role-based access test failed for a delegated reviewer. The defect is marked fixed, yet the retest record uses a different build. The auditor should verify the production candidate, confirm retest evidence, and assess whether the exception process was tested.

The team also checks recovery and support evidence. If recovery testing is incomplete, leaders should decide whether the service can launch with a limited transaction scope and compensating safeguards, or whether the date should move. The report should state the evidence gap and its business effect. Audit should not make the go-live decision for management.

## What this objective tests

Look for predefined criteria, coverage of business and control risks, reliable test evidence, defect retesting, operational readiness, and an authorized decision. The strongest response distinguishes an incomplete test from a passing result and verifies that the tested build matches the release.

:::exam-lens Readiness follows the release candidate
Choose the action that checks criteria and evidence for the actual build, evaluates open defects and dependencies, and confirms an authorized go-live decision. A schedule or dashboard color does not prove readiness.
:::
