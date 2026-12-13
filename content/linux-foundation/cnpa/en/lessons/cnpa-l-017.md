---
id: cnpa-l-017
exam: cnpa
exam_version: Current CNCF CNPA curriculum, unversioned
objective_ids:
- cnpa-3.4
lang: en
title: Apply GitOps principles to platform delivery
summary: Use a reviewed, versioned source of desired state and an in-cluster agent to deliver and reconcile platform
  configuration.
origin: ai-draft
sources:
- url: https://opengitops.dev/
  title: OpenGitOps principles
  checked: '2026-12-13'
  expect:
  - Declarative
  - Versioned and Immutable
  - Pulled Automatically
  - Continuously Reconciled
- url: https://fluxcd.io/flux/concepts/
  title: Flux core concepts
  checked: '2026-12-13'
  expect:
  - Source
  - Kustomization reconciliation
  - ensuring that a given state
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

## Scenario

A regional hospital group runs three Kubernetes clusters for its appointment service. A release engineer had been applying manifests from a laptop, so the production replica count no longer matched the approved configuration. The platform team needs a workflow where changes are reviewable, traceable, and restored from a controlled source after drift.

## What you need to know

### Desired state and declarative configuration

GitOps describes the intended system in declarative configuration. A declaration says what the result should be, such as a Deployment with a particular image and resource limits. It does not prescribe every command to reach that result. A controller compares actual cluster state with the declaration and takes actions to close the difference.

The OpenGitOps principles describe desired state as declarative, versioned and immutable, pulled automatically, and continuously reconciled. These properties work together. A YAML file in a repository is not sufficient by itself. A one-time script that pushes a file after a commit has version history, but does not continuously observe or correct the live system.

Declarative descriptions let operators reason about outcomes. For example, an application team requests three replicas rather than issuing three separate imperative create commands. Controllers and Kubernetes APIs determine the operations needed to move the objects toward that target. The desired state should cover the configuration needed to run the application, while application data such as appointment records remains managed by its data service.

### Versioned and immutable history

Store changes in a version control system that preserves history and supports review. A commit identifies a particular desired configuration. That provides a stable point for investigation and rollback. A mutable reference such as an image tag named `latest` weakens reproducibility because the same configuration may resolve to different bytes later. Prefer a versioned tag or, where supported by the delivery tooling, an image digest.

Immutable does not mean nobody may change configuration. It means published versions remain identifiable instead of being silently rewritten. Teams can propose a new commit, review its diff, approve it, and record who made the change. If production behaves incorrectly, operators can compare the deployed revision with the previous approved revision and revert through the same review path.

### Pull and reconciliation

With a pull model, an agent inside or near the target environment obtains desired state from a repository or other configured source. The cluster does not need to expose an inbound deployment endpoint for an external CI job. The agent still needs carefully scoped credentials to read the source and permission to apply the objects it owns.

Continuous reconciliation means the agent observes both the source revision and live objects over time. A new approved revision causes it to build and apply the declared configuration. A manual change that conflicts with the declaration is drift. The controller detects that difference and may restore the declared value. This is expected behavior, so teams must establish where legitimate emergency changes are recorded.

Push based CI and GitOps can coexist. CI commonly builds and tests an artifact, then publishes an immutable image reference or updates a deployment repository. The in-cluster agent pulls that approved reference and deploys it. The distinction is the final delivery control: an external job directly changing live resources is a push, while a cluster agent continuously pulling and reconciling declared state follows GitOps.

### Sources, controllers, and boundaries

In Flux, a source object identifies where configuration is obtained. A Kustomization object tells the controller which path to build and reconcile. Similar concepts exist in other GitOps systems, but names and fields vary by product. The core workflow remains: fetch a revision, render configuration, validate it, apply it, assess the result, and report status.

The repository boundary should be deliberate. Separate application configuration from platform services when different teams own them. Development, staging, and production overlays can share a base with environment-specific values. Restrict production approvals and protect secrets through an approved secret management method.

Reconciliation is a control loop, not a transaction that guarantees the whole service changes at once. Read controller conditions, then inspect workload readiness. A commit proves that desired state was recorded, not that the intended cluster fetched it or that the application became ready.

Protect production branches and restrict who can change controller definitions, source URLs, and credentials. GitOps enforces declared state; it does not decide whether that declaration is safe. Code review and identity controls remain necessary.

## How it works in practice

The hospital platform team creates a repository with a base declaration and environment overlays. CI tests manifests and builds the application image. A Flux source tracks the approved branch, and a Kustomization targets production. This example omits credentials and policy.

```yaml
apiVersion: source.toolkit.fluxcd.io/v1
kind: GitRepository
metadata:
  name: appointments-config
  namespace: flux-system
spec:
  interval: 1m
  url: https://git.example.org/platform/appointments-config
  ref:
    branch: main
---
apiVersion: kustomize.toolkit.fluxcd.io/v1
kind: Kustomization
metadata:
  name: appointments-prod
  namespace: flux-system
spec:
  interval: 5m
  path: ./clusters/region-a/appointments/production
  prune: false
  sourceRef:
    kind: GitRepository
    name: appointments-config
```

The intervals are illustrative settings, not universal defaults. The platform team chooses intervals and failure behavior based on service needs and controller documentation. The `path` makes the production scope explicit. `prune: false` is a conservative teaching choice: deletion behavior should be enabled only after teams understand inventory and ownership implications for their controller and resources.

For example, a developer proposes changing the image reference from `registry.example.org/appointments:2.7.4` to `registry.example.org/appointments:2.7.5`. Checks validate syntax and policy. A reviewer checks the production overlay. After merge, the source agent observes the revision and the Kustomization controller applies its path. Operators inspect status and workload health.

If an operator uses `kubectl scale` to reduce replicas during an incident, reconciliation may later restore the declared replica count. The operator should either change the declaration through an emergency-reviewed commit or suspend the relevant reconciliation under the documented incident procedure. Once the incident ends, resume reconciliation and ensure the repository reflects the accepted state. A temporary manual workaround without a handoff can be overwritten or leave the repository misleading.

For rollback, revert the image change in version control and merge the reviewed change. The agent then reconciles the previous image reference. Editing only the live Deployment leaves the source unchanged, so the controller can reapply the newer declaration.

## Comparison

| Delivery method | Who initiates the final change | Drift handling | Best fit |
| --- | --- | --- | --- |
| Imperative `kubectl apply` from a workstation | Individual operator | Depends on later manual checks | One-off diagnostics or a controlled bootstrap |
| CI job pushes manifests to the API | External pipeline identity | Usually reacts to pipeline runs | Teams with a deliberate push deployment architecture |
| GitOps pull and reconciliation | Agent watching a declared source | Agent detects and corrects divergence | Repeatable environment delivery with reviewable desired state |

The comparison is about the control loop, not whether CI exists. A pipeline can test artifacts and update a GitOps source while the cluster agent remains responsible for applying and reconciling workload state.

## Common pitfalls

- **Calling any repository-based deployment GitOps.** Check for an agent that pulls state and continuously reconciles it. A webhook that triggers a one-time push lacks that continuing control loop.
- **Using a moving artifact reference.** A mutable tag can point to new content without a source change. Pin releases to an immutable or otherwise controlled version.
- **Making emergency edits without a follow-up record.** A reconciler may undo the edit. Follow the incident process and commit the accepted desired state.
- **Giving the agent broad cluster permissions.** Limit its scope to the resources and namespaces it owns, and keep source credentials read-only where possible.
- **Enabling deletion before ownership is clear.** Pruning can remove objects that disappear from the rendered source. Review inventory and resource boundaries before enabling it.
- **Assuming a successful apply means a healthy service.** Check controller conditions and workload readiness. Application health and user impact require operational signals too.

## Exam focus

- Identify declarative state, versioned history, automatic pull, and continuous reconciliation as separate but related GitOps properties.
- Distinguish an external push deployment from an agent that pulls and reconciles state.
- Explain why a manual change can be reverted when it conflicts with the declared source.
- Describe a safe rollback as a change to the versioned source followed by reconciliation.
- Recognize that controllers report reconciliation outcomes, while operators still verify application health.

## Summary

- GitOps uses declarative desired state as the operational source for managed configuration.
- Version history makes changes reviewable and supports controlled rollback.
- A pull agent obtains approved configuration without relying only on an external push event.
- Continuous reconciliation compares desired and actual state and responds to drift.
- CI can build and test artifacts while a GitOps controller handles final application to the cluster.
- Permissions, pruning, secrets, and incident procedures need explicit ownership boundaries.
