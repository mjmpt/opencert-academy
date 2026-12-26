---
id: cgoa-l-024
exam: gitops-cgoa
exam_version: Current public CGOA outline checked 2026-12-13
objective_ids:
- gitops-cgoa-patterns-5
lang: en
title: Choose and manage a GitOps state store
summary: Select a desired-state source and revision policy that support review, promotion, access boundaries, and
  recovery.
origin: ai-draft
sources:
- url: https://fluxcd.io/flux/guides/repository-structure/
  title: Ways of Structuring Your Repositories
  checked: '2026-12-13'
  expect:
  - Repo per environment
  - Repo per app
- url: https://fluxcd.io/flux/components/source/gitrepositories/
  title: Flux Git Repositories
  checked: '2026-12-13'
  expect:
  - specify the Git reference to resolve and watch for changes
  - To Git checkout a specified commit
- url: https://fluxcd.io/flux/components/source/ocirepositories/
  title: Flux OCI Repositories
  checked: '2026-12-13'
  expect:
  - latest synchronized state from the OCI repository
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
A software company has three Kubernetes environments and several product teams. An audit finds that production manifests are edited in a shared repository without a clear review trail, while developers cannot tell which configuration revision is running in each cluster. The platform team needs a state-store design that supports review, controlled promotion, and a reliable answer to “what should this cluster run?”
:::

## What you need to know

### Desired state and live state

In GitOps, a state store is the source from which a reconciler obtains the declared configuration for a managed system. Git is common because it records commits, supports review workflows, and lets teams identify a revision. The running cluster is not the state store. It contains observed live resources, which the reconciler compares with desired state. That difference matters during an incident: a healthy Git source can coexist with a cluster that has drifted or has not yet reconciled.

A state-store decision covers more than a Git hosting product. It includes repository boundaries, directory layout, revision selection, permissions, promotion, artifact retention, and recovery. The design should make it possible to connect a deployed state to a reviewed source revision. It should also let the right operators make changes without giving every contributor access to every environment.

### Repository boundary choices

A monorepo can keep cluster configuration, shared platform settings, and application deployment definitions together. This can make cross-cutting changes and review context easier to find. It can also make access separation harder when teams must not read or modify all environment configuration. Git hosting permissions often apply at repository level or through additional policy, so a directory boundary by itself should not be treated as a security boundary.

Separate repositories by environment can provide distinct access and promotion gates. A team may test a change in staging and then promote the approved change to production. This improves separation but introduces coordination work. The team must ensure that promoted configuration is traceable to the tested revision and that shared files do not diverge accidentally.

A repository per team or application can align ownership with existing development teams. Platform configuration can then reference or include application deployment content. This can reduce duplicated manifests, but operators need clear ownership of shared defaults and compatibility expectations. Repository design should follow the actual review, access, and promotion workflow rather than a universal rule that every organization needs one layout.

### Revision and artifact choices

A reconciler can follow a branch, tag, semantic version range, or fixed commit, depending on the supported source and desired update behavior. A branch is convenient when teams want changes to flow after merge, but its head moves. A tag or commit can make a deployment reference more explicit and repeatable. A range can allow controlled updates within a version policy. The team must understand the precedence and semantics of its reconciler's source configuration.

Repositories may also distribute configuration as OCI artifacts. An OCI source can provide a packaged artifact and digest that downstream controllers consume. This is useful when a build pipeline publishes a versioned configuration bundle or when teams want to separate source authoring from artifact distribution. It does not remove the need for provenance, access control, and a clear revision policy. A tag can move in some registries or workflows, while a digest identifies artifact content. Record the source commit in build metadata when traceability is required.

### Secrets and availability

A state store should not become an unreviewed secret vault. Keep credentials out of plaintext manifests and commit history. Use an approved secret-management method, and define how the reconciler obtains decryption or retrieval authority. Protect signing or verification keys separately from the configuration they validate. Grant write permissions only to the identities and review paths that need them.

Availability matters because a reconciler cannot fetch a new desired revision when its source is unavailable. Existing workloads may continue running, but drift correction and updates may pause. Plan source backups or replicated hosting, retention, recovery access, and a documented last-known-good revision. Test restoration rather than assuming a mirror or backup is usable. For OCI artifacts, preserve required artifacts and metadata for the retention period needed to recover prior deployments.

## How it works in practice

The company chooses a repository per environment for the highest-risk production settings, with a shared application repository for source and base manifests. A reviewed promotion request updates the staging environment first. After health checks and operator approval, a separate production change points to the tested commit. A Flux source can pin the environment configuration to a commit while preserving a branch constraint.

```yaml
apiVersion: source.toolkit.fluxcd.io/v1
kind: GitRepository
metadata:
  name: production-config
  namespace: flux-system
spec:
  interval: 5m
  url: ssh://git@git.example.net/platform/prod-config
  ref:
    branch: main
    commit: 0123456789abcdef0123456789abcdef01234567
  secretRef:
    name: prod-config-read-key
```

The commit identifier in this example is illustrative. The source controller can report which revision it fetched. The deployment team records that revision with the change request and checks that the expected artifact is ready before investigating downstream reconciliation. If a team instead consumes a release artifact from an OCI registry, its source object should select the intended artifact and expose the observed revision or digest for the deployment record.

Promotion should move an approved revision, not rebuild configuration differently for each environment without a reason. If environment-specific values are required, keep the differences explicit and reviewed. Avoid editing live objects as a hidden promotion mechanism. A reconciler may restore the declared value, leaving no durable history of the manual change.

The runbook names the repository owner, the reviewers who can approve production changes, the controller identity that reads the source, and the recovery contact for source outage. It states how to locate the deployed commit or artifact digest from controller status. It also documents how to revert a bad change through a reviewed source update. Operators rehearse a source outage and restoration in a test environment to confirm credentials, retention, and restore instructions work together.

## Comparison

| Store or boundary | Useful when | Main review concern |
| --- | --- | --- |
| Monorepo | Teams need shared context and coordinated changes | Repository-level access may expose production configuration broadly |
| Repository per environment | Environments need distinct approval and access paths | Promotion must preserve tested revision traceability |
| Repository per team or app | Ownership follows product teams | Shared defaults and cross-team dependencies need clear ownership |
| Git branch reference | Merged changes should be followed continuously | The branch head moves, so deployed revision must be recorded |
| Git tag or commit reference | A deployment should identify a specific revision | Promotion and rollback require deliberate reference updates |
| OCI artifact source | Configuration is packaged and distributed as an artifact | Preserve digest, provenance, access, and retention information |

These options can be combined. For example, each environment repository can point to an application repository, and a release pipeline can publish a packaged artifact. The key is to retain a reviewable chain from source change through selected revision to the state observed by the reconciler.

:::predict Production reports revision `c41e90`, but the release ticket approves `d28b11`. The configured source follows the production branch, and a later unreviewed commit is now at its head. Staging and production also use different directory paths in one repository. Which fact should be investigated first to explain the mismatch?
Compare the revision actually observed by the reconciler with the approved revision, then inspect the production source reference and its history. A branch is a moving reference, so a branch name alone cannot establish what production consumed. The different paths may be intentional environment overlays and do not by themselves prove an error. Preserve the observed commit identifier and determine how the unreviewed commit became reachable by the production reference. Correct the promotion and review boundary in the source workflow, then verify the controller selects the intended revision. Do not edit the live cluster to conceal the source discrepancy.
:::

:::warning Common pitfalls
- **Calling the cluster the state store.** The cluster contains live state; the source holds the declared target used for comparison.
- **Assuming a directory is an access boundary.** Check actual repository permissions and policy enforcement.
- **Promoting by copying files manually.** Use a reviewed, traceable revision change so the tested configuration is the one promoted.
- **Following a moving reference without recording what was applied.** Capture the observed commit or digest in deployment records.
- **Putting credentials in ordinary manifests.** Use the approved secret workflow and restrict access to keys and decryption authority.
- **Keeping a backup without testing restoration.** Rehearse recovery and verify that the controller can fetch the restored source.
:::

:::exam-lens Exam focus
- Explain that the state store supplies desired configuration while the cluster holds observed live resources.
- Compare repository layouts by access, ownership, and promotion requirements.
- Select a moving or fixed revision reference according to update and traceability needs.
- Recognize Git and OCI as possible source and distribution choices in supported tooling.
- Include secret handling, source availability, retention, and recovery in state-store operations.
:::

## Summary

- A GitOps state store supplies the desired configuration that a reconciler compares with live state.
- Repository layout should reflect real ownership, access control, and promotion boundaries.
- Revision selection affects how updates arrive and how operators identify deployed configuration.
- Git and OCI artifacts can both serve as configuration sources in supporting systems.
- Keep secrets out of ordinary source content and test source recovery procedures.
