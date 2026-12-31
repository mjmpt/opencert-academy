---
id: cisa-l-3B2
exam: cisa
exam_version: "exam content outline effective 2024-08-01"
lang: en
objective_ids: [cisa-3B2]
title: "Control configuration and release into production"
summary: "A bank plans to deploy a loan-service update. The tested build passed, but the release package was rebuilt after a dependency change and the configuration record has not been updated."
sources:
  - url: https://www.isaca.org/credentialing/cisa/cisa-exam-content-outline
    title: "CISA Exam Content Outline"
    checked: 2026-12-31
    expect: ["Implementation Configuration and Release Management", "Evaluate the organization's change, configuration, release, and patch management programs"]
  - url: https://csrc.nist.gov/pubs/sp/800/53/r5/upd1/final
    title: "Security and Privacy Controls for Information Systems and Organizations"
    checked: 2026-12-31
    expect: ["Configuration Management", "Configuration Management"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
origin: ai-draft
---
:::brief Operating scenario
A bank plans to deploy a loan-service update. The tested build passed, but the release package was rebuilt after a dependency change and the configuration record has not been updated.
:::


## A release is a controlled change to a known configuration

Configuration and release management preserve a reliable relationship between approved requirements, system components, tested changes, and production state. A configuration baseline records the approved starting point. Change control evaluates proposed changes and authorizes them. Release management coordinates packaging, testing, deployment, communication, and rollback.

The bank's release package was rebuilt after a dependency change. The earlier test result may not apply to the new artifact. The auditor should determine what changed, who approved it, whether the affected tests were repeated, and whether the production configuration will match the approved package.

:::brief A release hash does not match the test record
The test environment used one package, while production is scheduled to receive a package with a different build identifier. The developer says the change only updated a library. The release manager should verify the dependency change, assess its impact, and require appropriate retesting before deployment. An explanation is not a substitute for version evidence.
:::

## Maintain a known baseline

A baseline identifies the approved configuration of a system or component at a point in time. It can cover software versions, settings, dependencies, interfaces, access roles, and infrastructure. The organization should identify who owns the baseline, how it is approved, and how deviations are detected.

Baselines must reflect production. A standard configuration document may not show what is actually deployed. Compare approved settings with system records, configuration repositories, deployment artifacts, and monitoring. Investigate differences. Some may be approved exceptions; others may be drift or undocumented changes.

Configuration items should have identifiers and relationships. An application release may depend on a database schema, operating system image, third-party library, and feature settings. If the team cannot identify the components in a release, it cannot reliably determine the effect of a change or reproduce the build.

## Assess and authorize proposed changes

Change requests should describe reason, scope, affected components, risk, test plan, implementation steps, rollback, and approvals. The reviewer should assess business impact, security, privacy, capacity, compatibility, and dependencies. Approval should occur before implementation except for a defined emergency process.

The bank's library update can affect vulnerabilities, compatibility, and runtime behavior. The change record should identify the dependency version, source, impact analysis, test results, and approval. A minor version label does not prove that the change is low risk. Determine what component changed and which controls depend on it.

Separate duties where practical. The requester, developer, approver, tester, and deployer should not all be the same person for a high-risk change. Small teams may need compensating review, such as independent approval and post-deployment inspection. Emergency changes should receive retrospective review promptly and be compared with the authorized criteria.

| Release control | Audit question | Evidence |
| --- | --- | --- |
| Baseline | Is the approved state known and current? | Configuration record, repository, production comparison |
| Change request | Is scope, risk, and impact documented? | Request, affected components, assessment |
| Approval | Did the right authority approve before deployment? | Approval record, role assignments, exception history |
| Testing | Does testing cover the actual changed artifact? | Build identifier, test results, defects, retest |
| Deployment | Did production receive the approved package? | Release manifest, deployment logs, configuration check |
| Rollback | Can the service recover from a failed release? | Backout procedure, restoration evidence, decision owner |

## Protect build and package integrity

The release process should preserve the connection between source, dependencies, build, tests, and deployed artifact. Record versions and approvals. Restrict changes to build pipelines and release repositories. Protect credentials used for deployment. If a package is rebuilt after testing, identify the difference and determine whether testing remains valid.

An automated pipeline can make builds more repeatable, but it still needs controlled configuration and review. A pipeline administrator may be able to alter steps or bypass checks. Audit who can change the pipeline, whether changes are reviewed, and whether logs identify the actor and artifact.

Third-party components require oversight. Maintain an inventory of important dependencies and monitor relevant updates. Determine whether the team obtains components from trusted sources, verifies integrity, and evaluates vulnerabilities. A vendor patch can fix a defect but may also change behavior or require compatibility testing.

## Plan deployment and rollback

Deployment procedures should specify sequence, responsibilities, timing, verification, communication, and success criteria. The team should know what conditions trigger a pause or rollback and who makes that decision. Rollback may not be simple when data schemas or customer records change. The plan should explain how the organization will restore service and preserve data integrity.

Consider staged or limited deployment where it reduces risk. A pilot can expose defects before broad rollout, but the pilot population must be chosen and monitored. Define how results will determine whether to continue. A phased rollout that automatically proceeds despite serious errors is not a meaningful safeguard.

After deployment, verify the production state and monitor for unexpected effects. Compare version identifiers and key settings with the release record. Review incidents, errors, transaction outcomes, and access changes. Confirm that documentation and support materials reflect the new state.

## Handle emergency and unauthorized changes

Urgent fixes may be needed during an outage or active security event. The emergency process should still identify an authorized requester, assess immediate risk, preserve evidence, and limit scope. Retrospective review should check what was changed, whether testing was performed, and whether the change should remain.

An unauthorized change may be detected by configuration monitoring or a mismatch between baseline and system state. Determine when it occurred, who performed it, what systems were affected, and whether it altered security or business behavior. Do not assume that a difference is malicious; establish whether an approved record exists and evaluate its impact.

Repeated emergency changes can indicate weak planning, poor capacity, or an ineffective normal process. Review trend information and cause. The organization may need to improve testing environments, release schedules, vendor coordination, or technical debt management.

## Work through the bank release

The auditor compares the tested package identifier with the release manifest. The dependency update created a new artifact. The team inspects the change request, dependency information, test impact analysis, approval, and retest evidence. It confirms whether the deployment pipeline can alter the artifact after approval and whether the production deployment log records the exact package.

If the changed dependency affects the service but no relevant regression test ran, the release readiness decision lacks evidence. The auditor should report the gap and its risk, not assume the update caused a failure. Management can require testing, delay the release, or accept a documented risk through the appropriate authority.

## Verify release completion

Closure includes confirming the deployed state, updating configuration records, closing or assigning defects, and recording lessons. A release ticket marked complete does not prove that the system matches the baseline. Select components and compare actual settings with the approved release.

Follow-up should check that failed deployments and rollbacks are recorded and investigated. If a release was reversed, determine whether data or configuration changes were also reversed. If the organization accepted a temporary exception, check its expiration and review condition.

## What this objective tests

Look for controlled baselines, impact analysis, prior approval, testing of the actual artifact, secure deployment, rollback, and post-release verification. A successful test of an earlier build does not automatically support a changed production release.

:::exam-lens Trace the approved artifact into production
Choose the response that confirms component versions, approvals, test results, deployment evidence, and rollback readiness. A release label or developer assurance alone does not establish configuration integrity.
:::
