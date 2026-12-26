---
id: cnpa-l-016
exam: cnpa
exam_version: Current CNCF CNPA curriculum, unversioned
objective_ids:
- cnpa-3.3
lang: en
title: How continuous integration connects to continuous delivery
summary: Follow a tested change from source commit through artifact publication and controlled deployment.
origin: ai-draft
sources:
- url: https://docs.gitlab.com/ee/ci/
  title: GitLab CI/CD documentation
  checked: '2026-12-13'
  expect:
  - workflow
  - automatically
- url: https://opengitops.dev/
  title: OpenGitOps Principles
  checked: '2026-12-13'
  expect:
  - declarative
  - continuous delivery
- url: https://kubernetes.io/docs/concepts/overview/working-with-objects/
  title: Kubernetes Objects
  checked: '2026-12-13'
  expect:
  - desired state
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
A software group merges application changes through pull requests, but its production deployment still depends on an operator copying a container tag into a cluster console. A recent release used an image that had passed no tests, and the team cannot tell which source revision produced it. The platform lead wants a delivery path that links verified source to a deployable artifact and gives production an explicit approval and health check.
:::

## What you need to know

### Integration validates changes together

Continuous integration (CI) is the practice of frequently integrating small changes into a shared source branch and automatically checking them. A CI workflow can compile code, run unit and integration tests, check formatting, scan dependencies, build a container image, and publish test results. The exact stages depend on the repository and risk. CI shortens the time between a change and useful feedback, but a passing pipeline only proves that configured checks passed under their tested conditions.

A pipeline is a directed workflow. A job may depend on earlier jobs, run in parallel with independent checks, and produce artifacts for later stages. Keep credentials and permissions scoped to the jobs that need them. A pipeline should fail clearly when a required check fails. Optional checks must be labeled as such so that a green overall result is not mistaken for complete validation. Reproducible inputs and retained logs help identify exactly what was tested.

### Delivery extends the validated result

Continuous delivery (CD) takes the validated output and keeps it ready for release through a repeatable process. A change can be delivered to a test or staging environment automatically while production promotion waits for an approval, a window, or a policy check. Continuous deployment is a stronger practice in which qualifying changes are automatically released to production. These terms describe different release policies, not different ways to compile code.

A sound pipeline promotes the same immutable artifact through environments. If the staging environment tests image digest `sha256:...`, production should deploy that digest, not rebuild the source and assume the result is identical. Record provenance linking the artifact to the source revision, build workflow, and test evidence. Tags such as `latest` are convenient labels but can move; a digest identifies content. Policy can then require signatures, attestations, vulnerability results, or approval before an artifact advances.

### CI and CD form a chain with separate controls

CI answers whether the change and its build meet defined checks. CD answers how the resulting artifact is released and how the target environment reaches the desired version. The boundary is not always a separate product or server. It is a logical handoff: the tested artifact and its evidence become inputs to release controls. A team may run both parts in one pipeline while keeping permissions and approvals distinct.

In Kubernetes environments, a delivery system can update a declarative manifest or chart that specifies an image and configuration. A reconciler observes the desired state and works to make the cluster match it. In a GitOps approach, the repository holds the desired deployment state, and an agent pulls changes and reconciles them. This is different from a CI job directly pushing commands to a cluster. CI can update an environment repository after tests pass, while a CD controller reads that reviewed desired state. The division limits cluster credentials in build jobs and gives operators a versioned change record.

A pipeline can also fail after the artifact is valid. A deployment may be blocked by quota, a bad runtime configuration, a failing readiness probe, or a dependency unavailable in the target environment. Delivery therefore needs rollout health checks and a clear response to failure. Depending on the platform, the release may pause, roll back, or require operator action. Automated rollback also needs care: reverting an application does not undo an incompatible database migration or external side effect.

### Compare release approaches

| Approach | What moves forward | Main control point | Typical concern |
|---|---|---|---|
| CI only | Source change and test results | Merge policy | Passing tests do not install the application |
| Continuous delivery | Verified artifact and release definition | Promotion approval or policy | Human approval can become a slow, unclear queue |
| Continuous deployment | Qualifying artifact reaches production | Automated release policy and health checks | Weak checks can make failures automatic too |
| GitOps delivery | Reviewed desired-state change | Repository review and reconciler policy | Drift or controller permissions need attention |

## How it works in practice

A team packages a service as a container. On a pull request, CI runs unit tests, validates the container build, and creates a candidate artifact. A merge to the protected branch triggers a trusted build that records the source commit and publishes an immutable image. The pipeline stores the digest and test results as release evidence. A deployment job does not accept a developer-provided arbitrary tag; it consumes the digest produced by the trusted build.

For staging, the pipeline changes the staging deployment definition to the candidate digest. A controller applies the desired state and waits for rollout health. A check confirms the expected number of replicas are ready and sends a synthetic request through the service. If the check fails, the release is marked unhealthy and the team investigates. Merely seeing a successful manifest update is not enough because a pod can start while the service endpoint remains unusable.

For production, policy requires an approver from the service's release group. The reviewer sees the source revision, test summary, image digest, staging result, and deployment diff. After approval, the production desired-state repository receives the same image digest. The GitOps controller reconciles the cluster. The production pipeline then observes rollout status and service indicators. This workflow creates distinct gates: source checks, artifact publication, staging verification, production approval, and production health.

A simplified workflow can be represented as:

```text
pull request
    -> test and policy checks
    -> merge to protected branch
    -> build once and publish immutable digest
    -> deploy digest to staging
    -> verify rollout and service behavior
    -> approve production promotion
    -> update production desired state
    -> reconcile and observe health
```

If the team instead has CI push directly to the cluster, the pipeline needs credentials capable of changing production. Limit those credentials to the required namespace and actions, protect their use, and ensure the job cannot run from untrusted pull-request code. A GitOps controller can hold deployment authority inside the cluster while CI updates a repository. This reduces one exposure path, but it does not eliminate the need for repository access controls, controller authorization, or audit logs.

When a release fails in staging, do not rebuild just to retry deployment unless the source or build inputs changed. Reusing the recorded digest preserves the relationship between testing and the candidate. When a release fails in production, stop promotion, compare the actual cluster state with the intended revision, and use the documented rollback or forward-fix path. Keep application and data compatibility in the decision. A pipeline should expose where the failure occurred and who can make the next safe decision.

### Worked case: prove what reached staging

A release ticket says commit `4f82c1` fixed a request validation bug. The pipeline is green, but the staging deployment reports image tag `orders:stable`. The production checklist names `orders:stable` too. A green pipeline is not enough to establish that staging tested the commit in the ticket. The release engineer collects the pipeline job record, artifact digest, staging workload image reference, and source revision before approving promotion.

The build record links commit `4f82c1` to digest `sha256:abc...`. The staging workload, however, resolves `orders:stable` to a different digest, `sha256:def...`. A registry audit entry shows the stable tag was moved after the pipeline completed. One explanation is that the staging controller is still reconciling an older desired state. Another is that the mutable tag now points to a different image. The engineer checks the applied deployment revision and controller status. The revision is current, reconciliation succeeded, and the workload's resolved digest matches the registry's current stable tag. That evidence rejects a stale controller as the leading explanation.

The safe response is to stop production promotion and update the staging desired state to the exact digest produced from `4f82c1`. The change is reviewed, then staging reconciles the pinned artifact. The team reruns the request validation test and a small service-level check. The image reference, source revision, and test result now agree. Production can receive the same digest after its required approval. There is no separate production rebuild, so the tested artifact remains identifiable.

The pipeline owner then fixes the release contract. The build job publishes a candidate artifact and records provenance. The staging update consumes that immutable identifier. Promotion changes the production desired state to the same digest after approval. A tag may remain for human navigation, but the deployment definition no longer relies on it as the content identity. The ticket captures the digest and the test evidence, while pipeline permissions are restricted so untrusted pull request code cannot change production.

This resolution separates four claims: source checks passed, an artifact was built, staging ran that artifact, and production was authorized to use it. Each claim has its own evidence. The failed assumption was that a familiar tag made artifact identity stable. A passing job cannot prove which bytes a later mutable reference selects. The practical release gate is a linked chain from source revision to digest to staging result to approval, followed by production health observation.

:::predict The staging controller reports successful reconciliation, but its running image digest differs from the digest built from the ticket's commit. Should the release proceed, and what evidence resolves the mismatch?
Pause promotion. Compare the desired image reference, resolved running digest, registry record, and build provenance. Pin staging to the build digest, then rerun the relevant test before promoting that same digest. Successful reconciliation proves the controller applied its current desired state, not that the desired state names the reviewed artifact.
:::

:::warning Common pitfalls
- **Calling a green CI run a production release.** CI validates configured checks; CD must still promote and verify the artifact.
- **Rebuilding separately for each environment.** Promote one immutable digest so staging evidence applies to production content.
- **Treating a tag as immutable.** Store and deploy a digest or enforce a repository policy that prevents tag movement.
- **Giving every pipeline job production credentials.** Scope permissions to the specific deployment stage and protect untrusted code paths.
- **Assuming automated rollback undoes every effect.** Check data migrations and external side effects before choosing rollback behavior.
- **Equating reconciliation with health.** A controller can report convergence while the service still fails user-level checks.
:::

:::exam-lens Exam focus
- Explain CI as frequent integration with automated validation.
- Explain CD as controlled promotion and deployment of validated artifacts.
- Distinguish continuous delivery from automatic continuous deployment.
- Trace artifact identity and evidence across test, staging, and production.
- Describe how GitOps can separate build jobs from cluster reconciliation.
:::

## Summary

- CI provides rapid, repeatable feedback on integrated changes and build outputs.
- CD moves validated artifacts through environment-specific release controls.
- Promote the same immutable artifact so prior test evidence remains relevant.
- Production approval, policy, and health checks control risk at release time.
- GitOps keeps desired deployment state reviewable and reconciled by a controller.
