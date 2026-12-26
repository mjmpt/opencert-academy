---
id: gcd-l-015
exam: google-cloud-devops-pro
exam_version: Exam guide live November 23, 2026
objective_ids:
- gcd-2.1
lang: en
title: Build event-driven Cloud Build delivery pipelines
summary: Connect repository events to Cloud Build triggers and structure pipeline stages for repeatable application
  delivery.
origin: ai-draft
sources:
- url: https://docs.cloud.google.com/build/docs/triggers
  title: Cloud Build triggers
  checked: '2026-12-13'
  expect:
  - build triggers to enable CI/CD automation
  - repository events
- url: https://docs.cloud.google.com/build/docs/building/build-containers
  title: Build container images
  checked: '2026-12-13'
  expect:
  - build config file
  - steps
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
A media company deploys a container service from a developer’s workstation after each release. The process depends on undocumented commands and sometimes uses a different source revision than the one reviewed. The platform team wants repository events to start consistent builds, run checks before packaging, and clearly separate validation from production deployment.
:::

## What you need to know

### Triggers turn events into builds

Cloud Build triggers start builds in response to configured events. Repository triggers can react to pushes or pull requests and can select branches, tags, or changed-file patterns. A trigger connects an event source to a build configuration and a service account. These elements answer different questions: the event says when to run, the build configuration says what steps to execute, and the identity says which Google Cloud resources the build can access.

A broad push trigger may run for every change. That is useful for fast validation but can waste capacity when unrelated documentation changes occur. Included and ignored file patterns can narrow repository triggers. Be careful when they overlap: ignored files can prevent a build even when another pattern includes the same path. Test trigger behavior with representative changes before relying on it as a release control.

Cloud Build also supports Pub/Sub and webhook triggers for other event sources. A Pub/Sub event can respond to a message such as an image push. A webhook can connect a compatible external system. Choose a trigger based on the event that represents the intended transition. Do not use a schedule when a source event is the reliable signal, and do not assume every trigger type supports identical controls.

### Build configuration and repeatability

A build configuration describes the sequence of steps and relevant inputs. Keep it with application source where code review can see changes to the build process. Pin tool and base-image versions where the team requires reproducibility. Use substitutions for values that legitimately vary by trigger, such as a deployment environment or repository context. Treat substitutions as inputs to validate, not as permission to accept arbitrary values.

A pipeline should make its order visible. Typical stages include source validation, tests, image build, vulnerability or policy checks, artifact publication, and a later deployment stage. A failure in a required validation step should stop downstream publication. The build configuration should not embed long-lived credentials. The build service account should have only the permissions required for the selected stages.

### Artifacts and identity

Store built images in Artifact Registry. A repository should exist before the build attempts to publish. The build identity needs Artifact Registry Writer permissions on the target repository. When the repository is in another project or a user-specified service account is used, grant access in the repository’s project. This cross-project boundary is a common source of permission errors.

Use a unique artifact reference tied to the source revision, and record the produced digest or build metadata in the delivery process. A mutable tag such as `latest` is convenient for development but weak evidence of exactly what was tested. Promote the same built artifact between environments when possible, rather than rebuilding from a branch after approval. That keeps the production candidate tied to the validated source and build.

### Review and approval boundaries

A trigger can require approval before its build executes. This is useful when the event is eligible to create a production deployment but a person must authorize it. Approval is not a substitute for tests or least-privilege IAM. The approval reviewer should have enough context to identify the source revision, target environment, and change record.

Separate continuous validation from release authorization. Pull request builds can test changes without gaining production write permissions. A protected release trigger can publish or deploy after merge or tag creation. If approval is required, the build remains pending until an authorized user approves it; denial prevents the build from starting. Design service account roles so an unapproved validation build cannot deploy simply because it shares a configuration file.

| Pipeline element | Responsibility | Review question |
|---|---|---|
| Trigger | Selects event and source conditions | Which change should invoke this build? |
| Build configuration | Defines steps and inputs | Are checks and artifact creation ordered correctly? |
| Service account | Grants build permissions | Can this trigger alter only its intended resources? |
| Artifact Registry | Stores package or image | Is the tested artifact identifiable and promotable? |
| Approval gate | Holds a build for human decision | Can the reviewer see revision and target context? |

## How it works in practice

A team connects its Git repository to Cloud Build and creates a pull request trigger for the application branch. The build configuration runs unit tests and static checks. It does not publish to the production repository and uses an identity limited to reading source and writing test logs. A separate trigger responds to a protected release tag and builds the release candidate with the same checks.

The release build produces a container image and writes it to a designated Artifact Registry repository. The administrator grants the build’s service account Artifact Registry Writer on that repository. If the repository belongs to a separate project, the grant is made in that project. The team records the immutable image digest with the release metadata and uses that digest for later deployment.

For production, the release trigger requires approval. Before approving, the release manager checks the source tag, build result, artifact digest, and change ticket. When approved, the build proceeds to the deployment stage. A denied approval leaves the production stage unexecuted. If a docs-only change should not invoke the application pipeline, the team configures ignored paths and tests the pattern against sample commits.

The operations team then monitors trigger history and build results. If a trigger does not fire, they inspect the repository connection, branch or tag conditions, path filters, and region settings. If image upload fails, they check repository existence and the service account’s permissions. Diagnosis follows the boundary that failed rather than granting broader project access as a first response.

:::warning Common pitfalls
- **Using one trigger for both validation and production deployment.** Separate event conditions and permissions by risk.
- **Assuming the build configuration chooses when it runs.** Trigger rules select the event; configuration defines build steps.
- **Publishing to a cross-project repository without granting Writer.** Grant the build identity access in the repository project.
- **Promoting a mutable tag without recording the tested artifact.** Track a digest or other immutable reference.
- **Treating approval as a test result.** Require checks before the human authorization step.
- **Filtering paths without testing overlaps.** Verify that included and ignored patterns produce the intended events.
:::

:::exam-lens Exam focus
- Match repository, Pub/Sub, or webhook events to the delivery requirement.
- Distinguish trigger conditions from build steps and build identity.
- Configure a pipeline that validates source before publishing artifacts.
- Diagnose Artifact Registry permission failures using the build service account boundary.
- Apply approval gates to release execution while keeping validation automated.
:::

### Trigger investigation

A team expects a build after merging a change but sees no Cloud Build record. The build file is suspected, yet a build configuration cannot explain an event that never started a build. Trigger history shows a successful event from the configured release branch; the missing merge updated the default branch. A broken repository connection is another possible cause, but successful delivery history makes a general outage unlikely. The team confirms the intended branch policy with the repository owner, reviews the trigger filter, and tests a low-risk commit. The resulting build identifies the expected source revision. If an event appears and a step fails, then inspect build steps, substitutions, permissions, and logs. Triggers express explicit event and branch selection; they do not infer what “release branch” means. Narrow filters can omit intended changes, while broad filters may run delivery work on unreviewed changes. Test an event that should match and one that should not. Once a build starts, keep steps understandable and record commit, trigger, configuration file, and artifact reference. A successful trigger that produces an untraceable output still leaves a delivery gap. Distinguish no build, failed step, and failed publication in incident notes.

:::predict Trigger history shows that a release-branch test starts a build, but a merge to the default branch creates no build. What should be corrected first?
Review and correct the trigger event or branch filter to match the approved repository workflow. The build configuration is not the first suspect because no build started.
:::

## Summary

- Cloud Build triggers connect source or service events to build execution.
- Build configurations define ordered steps and should be reviewable with source.
- Artifact Registry access depends on the identity used by the build.
- Immutable artifact references help deploy the version that passed validation.
- Approval gates control eligible builds and complement automated checks.
