---
id: cnpa-l-004
exam: cnpa
exam_version: Current CNCF CNPA curriculum, unversioned
objective_ids:
- cnpa-1.2
lang: en
title: Sharing delivery and operational responsibility
summary: Connect continuous integration, safe delivery, service ownership, and learning from incidents across platform
  and product teams.
origin: ai-draft
sources:
- url: https://dora.dev/capabilities/continuous-delivery/
  title: DORA Continuous Delivery
  checked: '2026-12-13'
  expect:
  - release changes of all kinds on demand quickly, safely, and sustainably
  - Continuous integration is only one element of implementing continuous delivery
- url: https://dora.dev/capabilities/continuous-integration/
  title: DORA Continuous Integration
  checked: '2026-12-13'
  expect:
  - runs the build and automated tests on every check-in
  - fixing it should take priority over any other work
- url: https://sre.google/sre-book/postmortem-culture/
  title: Google SRE Postmortem Culture
  checked: '2026-12-13'
  expect:
  - Learning from Failure
  - without indicting any individual or team for bad or inappropriate behavior
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief Scenario
A public-sector payments provider has repeated deployment failures after teams copy pipeline files from an old repository. A failed release requires operations staff to run manual recovery commands, while developers wait for a separate weekly release window. The platform and application leads need a delivery model that gives teams fast feedback, keeps production changes reviewable, and turns incidents into improvements rather than blame.
:::

## What you need to know

### Integrate work in small batches

Continuous integration (CI) means developers regularly integrate changes into a shared code line and receive automated feedback. A useful CI system builds and tests each check-in, makes the result visible, and keeps feedback fast enough to help identify the cause of a failure. Small changes reduce the number of possible causes when a test fails. Long-lived branches and infrequent merges make integration conflicts harder to isolate.

CI is a practice and a team agreement, not a product name. Installing a CI server does not establish CI if developers merge only at the end of a long project or routinely ignore a broken build. A working agreement can state that a broken mainline blocks new work until the team restores it. That creates a shared responsibility for the delivery system.

The platform team can provide reusable pipeline components, test execution, artifact storage, and visible status. Product teams still own the tests that express their service behavior and decide whether a change is ready for release. Platform automation should make the reliable workflow easier, while keeping failures understandable and actionable. Hiding test failures behind a manual platform ticket recreates the handoff the platform was meant to remove.

### Connect CI to continuous delivery

Continuous delivery (CD) is the ability to release different kinds of change on demand in a safe and sustainable way. The system should remain in a deployable state throughout its lifecycle. Continuous deployment is a distinct choice to send every qualifying change to production automatically. A team can practice continuous delivery and still require an approval or select a business release time. The key is that deployment does not depend on a rare, fragile ceremony.

A delivery workflow typically checks source changes, builds an artifact, runs automated tests and security checks, and promotes the same artifact through environments. The release controls should be proportionate to risk. A regulated service may require a recorded approval, but it can still use automated evidence and repeatable deployment steps. Repeating an old manual release process more frequently is not the same as improving continuous delivery.

Version control should cover production artifacts and configuration, not just application source. Database changes and infrastructure configuration need review and test paths too. Observability should report system health as experienced by users and let teams investigate emerging issues. If a change fails, operators need a clear way to stop promotion, roll back where appropriate, or mitigate the impact. A pipeline that only measures how quickly code moves can reward unsafe speed.

### Make ownership explicit across team boundaries

Platform teams provide shared capabilities and interfaces. Product teams own their service behavior and should remain involved in build, release, and operation. This does not mean every team must construct its own deployment infrastructure. It means the teams that understand the service participate in its operational decisions, while platform specialists reduce duplicated infrastructure work.

Define a service boundary and a support path. For example, the platform team may own the shared deployment controller and pipeline template, while the product team owns its readiness checks, service-level objectives, and application rollback decision. A platform incident can still affect multiple services, so incident roles should include the teams able to diagnose each layer. Clear ownership prevents the “throw it over the wall” pattern in both directions.

### Respond and learn from incidents

During an incident, stabilize the service, communicate status, preserve a useful timeline, and involve the people who can help. Use observable evidence rather than assuming that a familiar alert has the same cause as last time. For a multi-team incident, assign coordination and technical investigation responsibilities so the responder can focus on restoring service.

After a significant incident, conduct a blameless review focused on conditions and events. Document impact, timeline, contributing factors, detection gaps, and follow-up actions with owners. “The operator made a mistake” is not a sufficient explanation. Ask why the workflow permitted that mistake, why checks did not detect it, and whether the system made the safe action clear. The purpose is to improve the system, not to excuse harmful behavior or avoid accountability.

Follow-up work connects incident learning to DevOps practice. A missing deployment check can become an automated test. A confusing rollback guide can become a tested runbook. A shared controller defect may require a platform release and communication to its users. Track the changes to completion and verify that they address the failure mode. If an action is repeatedly deferred, the team should revisit its priority and risk.

| Practice | Primary purpose | Platform and product contribution |
|---|---|---|
| CI | Detect integration problems early | Platform supplies fast shared checks; product teams maintain service tests |
| Continuous delivery | Keep changes releasable and reduce release risk | Platform automates consistent promotion; product teams own service readiness |
| Incident response | Restore service and coordinate investigation | Platform and product owners diagnose their layers together |
| Post-incident review | Learn and reduce recurrence | Teams improve checks, automation, documentation, and design |

## How it works in practice

The provider maps the existing release from a developer commit to production. The team finds three independent pipeline copies, tests that run only before the weekly release, and a manual script used to restart a worker pool. It chooses one service as a pilot and records current build failure rate, time from commit to test feedback, deployment lead time, and incidents requiring manual recovery.

The platform team publishes one maintained pipeline template. It runs build and unit tests on each check-in, stores a versioned artifact, and exposes the result to the team. The application team contributes integration tests for payment authorization and chooses the health checks needed before promotion. The pipeline deploys the same artifact to a test environment, runs smoke checks, and requires an authorized production approval. The approval is retained as a record, while the actual deployment is automated.

A first change fails because a readiness probe expects a dependency that is unavailable in the test environment. The CI status points to the failing check. The product team fixes its test assumption and the platform team clarifies how test dependencies are configured. They restore the main branch before merging more changes. This makes the failure visible early rather than accumulating uncertainty until release day.

During the next production rollout, a configuration change causes payment workers to restart repeatedly. The on-call responder pauses further promotion, checks service metrics and logs, and brings in the service owner. They identify that a required value was absent from the production secret reference. The team uses its documented recovery procedure to restore service, communicates the effect to stakeholders, and records the incident timeline.

The review finds three contributing conditions: the template did not validate the reference, the service configuration had no deployment test for that environment, and ownership of the secret path was unclear. It does not stop at the person who submitted the change. The platform team adds schema validation to the shared template. The product team adds a configuration test and updates its service ownership page. Both owners set dates and verify the checks on a test deployment before closing the actions.

A simplified delivery sequence may look like this:

```text
change submitted
  -> build and fast tests
  -> security and policy checks
  -> versioned artifact
  -> test deployment and service checks
  -> recorded production approval
  -> automated promotion and health observation
```

This path keeps teams responsible for their work while providing shared automation. The platform team does not approve every application change by hand. Product teams do not need to operate a separate copy of the pipeline machinery. If the deployment controller itself fails, the platform owner coordinates the shared service incident and tells affected teams what actions are safe.

After several releases, the pilot team compares evidence with its baseline. It checks whether test feedback arrived sooner, whether manual recovery decreased, and whether the production service remained within its reliability targets. It also asks whether approvals and pipeline messages are understandable. If deployment time improved but incidents increased, the workflow needs adjustment. The team may add a missing check or improve staged rollout behavior before offering the template to more services.

### Use the incident to test the delivery contract

The payments incident has competing explanations at first. The restart pattern could indicate an application defect, a missing configuration value, an unhealthy dependency, or a pipeline that promoted an artifact different from the one tested. The responder preserves the rollout identifier and compares deployment events, container logs, the secret reference metadata, and the versioned artifact record. The logs show the worker exits while parsing configuration. The deployment record points to the expected image digest, and the secret object exists, but the referenced key is absent. This evidence makes a code regression less likely and identifies the configuration contract as the immediate failure boundary.

Recovery and prevention are separate decisions. The on-call team follows the approved rollback or mitigation procedure to restore payment processing, then checks the service's user-facing health indicators. It avoids printing secret values into the incident channel. After service is stable, the product owner confirms which key the application expects, while the platform owner checks why the shared template accepted a reference that could not be resolved. Each team records evidence from its layer rather than assuming ownership based on where the alert appeared.

The corrective change adds a safe validation that confirms required references exist without exposing their contents. A test deployment exercises the same configuration path used in production. The team then verifies the template change against a controlled missing-key case and a valid reference before closing the follow-up. A successful pipeline run is not enough if the test bypasses the production configuration mechanism.

The before-and-after review uses the baseline measures already collected: feedback time, release lead time, manual recoveries, and service reliability. It also checks whether responders can find the rollback owner and whether teams understand a failed check. If the number of releases rises but the same configuration incident recurs, the delivery contract has not improved. The useful outcome is a reliable, explainable path that catches this class of mismatch earlier and leaves a clear human decision for production approval.
:::predict Payment workers restart after a release. The image digest matches the tested artifact, logs show configuration parsing failure, and the referenced secret object exists. Which boundary should be checked next?
Inspect the required key reference and its metadata without exposing secret contents, then compare it with the application's expected configuration. The evidence lowers the likelihood of an artifact mismatch and points toward the configuration contract. Confirm recovery with service health, not just a successful redeployment.
:::

:::warning Common pitfalls
- **Calling a weekly integration event CI.** Integrate frequently and run automated checks as changes arrive.
- **Treating CI as the whole delivery system.** Add deployable artifacts, promotion, operational checks, and feedback from production.
- **Confusing continuous delivery with automatic production deployment.** Teams may retain deliberate release approval while keeping changes ready to deploy.
- **Measuring only deployment frequency.** Pair speed measures with reliability, failure recovery, and user impact.
- **Assigning every production issue to operations.** Bring the service team into diagnosis and follow-up while platform owners handle shared services.
- **Writing incident reviews that blame an individual.** Examine system conditions and assign concrete, verifiable corrective work.
:::

:::exam-lens Exam focus
- Distinguish CI from continuous delivery and continuous deployment.
- Explain how platform capabilities support, but do not replace, product team ownership.
- Identify small batches, automated checks, visible feedback, and fixing a broken build as collaborative practices.
- Describe an incident response that coordinates platform and product expertise.
- Explain how a blameless review converts operational learning into changes to tests, automation, and documentation.
:::

## Summary

- CI provides frequent integration and useful automated feedback.
- Continuous delivery keeps changes ready for safe release, while continuous deployment is an optional release policy.
- Platform and product teams share a delivery workflow with distinct service ownership.
- Incident response depends on clear coordination, observable evidence, and communication.
- Post-incident actions should improve the system and be verified after implementation.
