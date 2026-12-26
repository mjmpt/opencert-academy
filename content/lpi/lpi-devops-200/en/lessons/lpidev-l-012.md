---
id: lpidev-l-012
exam: lpi-devops-200
exam_version: 2.0 (objectives 2.0.0)
objective_ids:
- lpi-devops-200-701.4
lang: en
title: Control the path from delivery to production
summary: Design release gates, environment promotion, and deployment controls for a production change.
origin: ai-draft
sources:
- url: https://docs.github.com/en/actions/get-started/continuous-deployment
  title: Continuous deployment (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - You can configure your CD workflow to run when an event occurs
  - environments to require approval for a job to proceed
- url: https://www.jenkins.io/doc/book/pipeline/
  title: Pipeline (Jenkins)
  checked: '2026-12-13'
  expect:
  - suite of plugins which supports implementing and integrating continuous delivery pipelines into Jenkins
  - Pipeline provides an extensible set of tools for modeling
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
A public transport operator releases a passenger information service every two weeks. A recent change passed automated tests but caused incorrect arrival estimates after reaching all users at once. The incident review found no controlled production approval, no gradual exposure, and no quick way to identify the release that introduced the issue. The team must preserve a fast delivery path while reducing the impact of a bad deployment.
:::

## What you need to know

### Delivery and deployment boundaries

Continuous delivery keeps software in a releasable state through automated build and test stages. A release to production can require an explicit human decision. Continuous deployment automatically publishes every change that passes the configured controls. Both approaches depend on reliable tests and a clear definition of success. Neither term implies a particular hosting provider, programming language, or deployment style.

A pipeline should separate build validation from production authorization. Pull request checks can run on proposed changes. A protected release job can run only for the default branch or an approved version tag. An environment can represent staging or production and can enforce who may deploy, what branches are permitted, or whether approval is required. Protect the credentials used for deployment and grant only the actions needed by that job. A successful build job should not automatically receive production authority merely because it shares a workflow.

### Promotion and deployment strategies

Promotion moves an already built and tested version between environments. Staging and production should receive the same immutable package when the goal is to validate the release candidate. Configuration can differ by environment, but the code artifact should remain identifiable. A deployment record should show the version, source revision, target, time, and result.

A rolling deployment replaces instances in groups while keeping service capacity available. It can reduce interruption, but mixed versions may operate concurrently during the rollout. A canary deployment first sends a limited portion of traffic to the new version and expands exposure if health signals remain acceptable. A blue-green deployment maintains two environments, directs traffic to the active one, and can switch traffic to the other after validation. These are patterns, not guarantees: database schema changes, shared state, and incompatible client behavior can limit rollback.

Feature flags can separate code deployment from user-facing activation. The software may be present while a feature remains disabled for most users. Flags add operational state and must have owners, safe defaults, and a removal plan. They do not substitute for securing an endpoint or protecting data. A hidden feature can still have exposed code paths that require authorization tests.

### Observability, rollback, and change control

Define health signals before deployment. Examples include error rates, latency, saturation, business transaction success, and logs for a specific release identifier. Compare the candidate with a baseline over an appropriate observation period. An alert that is too broad can cause noisy rollbacks; an absent alert can leave a bad change live. The responsible operator should know which signal pauses or reverses the rollout.

Rollback restores an earlier known-good version or shifts traffic away from the candidate. It is not always safe to reverse data changes. A migration that deletes or irreversibly transforms data may require a forward fix or a coordinated recovery plan. Design schema changes to tolerate a transition period when old and new application versions coexist. Practice the recovery path in a representative environment and record the time and authority required.

An approval is useful when it verifies a concrete risk decision, such as a change window, customer impact, or regulated release. It is not useful when approvers merely click through an opaque status. Give reviewers the change summary, test results, artifact identity, rollout plan, monitoring links, and rollback procedure. Automated checks and human review address different failure modes.

## How it works in practice

The transit team deploys a versioned service package to staging, runs smoke tests, then requests approval for production. A canary receives limited traffic. The operator watches service health and a domain-specific estimate accuracy metric before increasing traffic. The release system records a commit and package digest so an incident responder can identify exactly what is running.

A generic Jenkins pipeline can express sequential stages. The actual production gate may use an environment integration or a separate protected deployment job; stage names alone do not provide authorization.

```groovy
pipeline {
  agent any
  stages {
    stage('Build and test') {
      steps { sh 'make test package' }
    }
    stage('Staging') {
      steps { sh './deploy.sh staging' }
    }
    stage('Smoke test') {
      steps { sh './smoke-test.sh staging' }
    }
    stage('Production canary') {
      steps { sh './deploy-canary.sh --version "$RELEASE_VERSION"' }
    }
  }
}
```

This example illustrates sequence, not a complete approval design. A production system must source `RELEASE_VERSION` from a trusted, immutable build record, safely handle shell arguments, and restrict who can start or modify the production job. It should pause for the organization’s approval mechanism before the canary, then measure defined signals and either continue or restore the previous route. Secrets should not be printed into logs.

For a release with a database change, the change owner asks whether the new schema remains compatible with the currently running version. If not, a direct traffic switch can leave old instances failing. One safer pattern is to add a nullable field, deploy code that can read both states, migrate data, and remove old support only in a later release. The exact sequence depends on the database and application; the pipeline should encode validated migration steps rather than assume that application rollback undoes data changes.

During an incident, pause further promotion first. Identify the running artifact and compare its health against baseline. If the deployment is the likely cause and the previous version is compatible with current data, restore traffic to that version. Preserve logs, metrics, and the deployment record for diagnosis. Avoid rerunning the whole release pipeline blindly, because that may repeat a migration or deploy a different artifact.

### Selecting a rollout pattern

| Pattern | Traffic change | Useful control | Main concern |
|---|---|---|---|
| Rolling | Instances change in groups | Capacity and mixed-version checks | Versions may coexist |
| Canary | Small share first, then expands | Health-based pause or rollback | Signals must represent user impact |
| Blue-green | Traffic switches between environments | Validate inactive environment before switch | Duplicate capacity and shared data |
| Feature flag | Behavior toggled separately from deployment | Flag permissions and expiry | Stale flags and hidden code paths |


### Worked diagnostic: a canary is healthy but the release identity is unclear

A canary dashboard shows normal latency and error rate, but the production deployment record lists release `2.7.4` while the staging record lists `2.7.4-rc2`. The team expected promotion of the same tested package. The canary's health measures answer how the running service behaved; they do not prove which source and artifact reached it. Before increasing traffic, compare the deployed package digest, source commit, and environment configuration reference.

Preserve the staging and production records, canary start time, route percentage, health windows, and observed release identifiers. Inspect whether the production job rebuilt the package or resolved a moving version label after approval. Verify the deployment system's record against the actual running workload using its supported inspection method. If identities differ, pause promotion and identify whether the difference is an intentional release candidate transition or an unintended rebuild. Do not treat matching human-readable version strings as proof that package bytes match.

Once identity is established, evaluate the health gate over the agreed observation period and confirm the business signal, such as arrival estimate accuracy, remains within the team's release threshold. If it does not, hold or reverse exposure according to the preapproved recovery path, checking data compatibility first. The incident record should connect the artifact, source revision, target, time, measurements, and decision owner.
:::predict Evidence: canary health is normal, but staging and production records name different release versions despite an expectation of same-artifact promotion. What must be verified before traffic increases?
Compare the running package digest and source commit with both deployment records, and inspect whether production rebuilt or resolved a moving label. Pause expansion until the identity difference is understood.
:::

:::warning Common pitfalls
- **Confusing delivery with automatic production deployment.** State whether an authorized release decision remains.
- **Treating a stage name as a security control.** Enforce permissions and environment protection in the platform.
- **Rebuilding after approval.** Deploy the same identified artifact that passed validation.
- **Assuming rollback reverses data.** Check schema and data compatibility before defining recovery.
- **Canary without useful metrics.** Select signals tied to customer and system behavior before rollout.
- **Leaving flags forever.** Track ownership, default behavior, and cleanup in follow-up work.
:::

:::exam-lens Exam focus
- Compare continuous delivery with continuous deployment.
- Select a rollout approach based on traffic, compatibility, and recovery needs.
- Explain why approvals, branch restrictions, and scoped secrets belong at the deployment boundary.
- Identify the artifact and monitoring evidence needed to investigate a release.
:::

## Summary

- A release gate separates successful validation from production authority.
- Promotion should preserve the identity of the artifact that passed checks.
- Rolling, canary, blue-green, and feature flags manage different aspects of exposure.
- Monitoring and rollback plans must account for data compatibility.
- Human approval is meaningful when reviewers have actionable release evidence.
