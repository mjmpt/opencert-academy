---
id: cisa-l-4A8
exam: cisa
exam_version: "exam content outline effective 2024-08-01"
lang: en
objective_ids: [cisa-4A8]
title: "Control change, configuration, and patching in operations"
summary: "A bank reports a critical patch as complete, but has an incomplete asset inventory and a service owner reports a configuration change."
sources:
  - url: https://www.isaca.org/credentialing/cisa/cisa-exam-content-outline
    title: "CISA Exam Content Outline"
    checked: 2026-12-31
    expect: ["IT Change, Configuration, and Patch Management", "Evaluate the organization's change, configuration, release, and patch management programs"]
  - url: https://csrc.nist.gov/pubs/sp/800/53/r5/upd1/final
    title: "Security and Privacy Controls for Information Systems and Organizations"
    checked: 2026-12-31
    expect: ["Configuration Management", "System and Information Integrity"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
origin: ai-draft
---

:::brief Operating scenario
A bank reports a critical patch as complete, but its asset inventory is incomplete and a service owner reports a changed configuration.
:::

## Control the state of production systems

Change management governs modifications to systems, configurations, services, and operating processes. Configuration management records approved states and tracks differences. Patch management evaluates and applies updates that correct defects or vulnerabilities. The processes are related but answer different questions: what changed, what state is approved, and which update should be applied.

The bank reports a critical patch as complete, but the asset inventory is incomplete and a service owner reports a configuration change. The auditor should determine which assets were in scope, what versions were applied, whether changes were authorized, and whether the production state matches the approved baseline.

:::brief Patch status is green, one server is missing
The patch dashboard shows 98 percent completion. The remaining two percent includes one internet-facing server that is absent from the asset inventory. The patch team cannot tell whether the device was retired or overlooked. The organization needs asset reconciliation and an exception owner before it can conclude that patching is complete.
:::

## Maintain configuration baselines

A baseline records the approved configuration of a system or component. It should include relevant versions, settings, access roles, services, and dependencies. Baselines need owners and review when systems change. Compare them with actual production state using reliable technical records or configuration monitoring.

Investigate deviations. Some may be approved exceptions, emergency changes, or drift. A difference is not automatically a failure, but it should have a reason, owner, approval, and risk assessment. Unexplained deviations can weaken security and make recovery difficult.

Configuration records support incident response and patching. If the organization does not know which operating system or application version runs on a device, it cannot reliably assess update exposure. Reconcile inventory with endpoint tools, network records, cloud accounts, and procurement.

## Evaluate and approve changes

A change request should explain purpose, affected assets, risk, implementation steps, testing, approval, and rollback. Review should occur before implementation except through a controlled emergency process. The approver needs enough information to understand business impact and dependencies.

The bank's configuration change may affect a service even if it is not part of the patch. Trace it to a request and determine whether the change was tested and approved. Check who can modify production, whether logs identify the actor, and whether independent review is appropriate.

Emergency changes should be limited to what is needed and documented. Retrospective review should check the actual change, test evidence, impact, and ongoing need. A temporary emergency setting should not become permanent without evaluation.

| Process | Key control question | Evidence |
| --- | --- | --- |
| Inventory | Are all relevant assets known? | Reconciled inventories, discovery records |
| Baseline | Is the intended state approved? | Configuration record, owner and version |
| Change | Was the modification assessed and authorized? | Request, risk review, approval, test |
| Patch | Was the correct update applied to the correct asset? | Applicability result, deployment log, version evidence |
| Exception | Is delayed or failed work visible and owned? | Rationale, compensating measure, review date |
| Verification | Does production match the expected state? | Scan, configuration comparison, service test |

## Prioritize patches based on risk

Patch programs should identify applicable updates, assess risk, prioritize, test, deploy, and verify. Priority can depend on severity, exposure, exploit information, system criticality, compensating controls, and operational constraints. A uniform schedule may be easier to manage but can leave a high-risk exposed system untreated.

The auditor should inspect how the organization determines applicability and deadlines. A vendor bulletin may affect some versions and not others. A scanner result should be validated against asset configuration. If an update cannot be applied, record why, who accepted the risk, what safeguards exist, and when the exception will be reviewed.

Testing should be proportionate. Critical services may need validation in a representative environment. Test results should identify build, configuration, dependencies, and defects. A successful test on a different version may not support production deployment.

## Verify deployment and monitor exceptions

Deployment evidence should identify the target asset, package or version, date, operator or automation, and outcome. Verify a sample independently. A central dashboard can report success when a device did not check in or when the scanner cannot see a component. Reconcile results with actual versions and service health.

Failed, deferred, and excluded assets need attention. Assign owners and dates. Determine whether the device is still active, whether it can be isolated, and whether compensating monitoring is operating. Expired exceptions should be escalated rather than silently renewed.

Monitor for configuration drift and unauthorized changes after deployment. A patch can alter settings or break a service. Confirm that the system remains within baseline and that service owners review important changes. Repeat testing when a significant configuration changes.

## Work through the bank's patch report

The auditor reconciles the patch list to asset inventory and endpoint discovery. It selects a critical server and compares the reported package with its actual version. The team examines the change ticket, test results, deployment log, and service owner's configuration notice.

The missing server is active and internet-facing. The report should state that the population is incomplete and that one asset remains unverified. It should not claim all other patches failed. The response should establish ownership, assess exposure, apply an update or approved compensating control, and reconcile the inventory.

## Review program measures with their denominator

Patch reporting should show the applicable population, completion status, age, severity, and exception state. A high completion percentage can conceal a small number of important exposed systems. Confirm how the denominator is built, whether devices that failed to report are included, and whether assets with no scan result are treated as unknown rather than compliant. Trend exceptions by owner and age. Leadership should receive enough information to prioritize risk and verify that overdue items are resolved.

## Confirm exceptions remain temporary

A deferred update needs a documented reason, compensating measure, accountable owner, and review date. Reassess the decision when exposure, exploit information, system use, or business conditions change. If a device is isolated as a temporary safeguard, confirm that isolation is monitored and cannot be bypassed through another interface. Exceptions should close when the update is applied, the asset is retired, or an authorized decision replaces the planned treatment.

## What this objective tests

Look for accurate asset scope, approved baselines, controlled changes, risk-based patch priority, verified deployment, and managed exceptions. A percentage complete is not reliable when the population is incomplete.

:::exam-lens Verify the asset and its actual state
Choose the action that reconciles the population, checks the approved change and deployed version, and follows up on exceptions. A green report is only useful when its scope and data are reliable.
:::
