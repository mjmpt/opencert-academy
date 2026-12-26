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

:::brief Scenario
A regional hospital group runs three Kubernetes clusters for its appointment service. A release engineer had been applying manifests from a laptop, so the production replica count no longer matched the approved configuration. The platform team needs a workflow where changes are reviewable, traceable, and restored from a controlled source after drift.
:::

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

### Worked case: restore the approved replica count

The appointment service in the production cluster should run four replicas. At 09:20, the service dashboard shows two ready replicas and higher request latency than usual. The Git repository's production overlay still declares four replicas. A release engineer also reports applying a one-off manifest from a laptop the previous evening. The team must determine whether this is ordinary scheduling delay, a resource shortage, or drift from an imperative edit.

The on-call checks the GitOps source revision and the live Deployment. The source revision is current and its rendered manifest requests four replicas. The Deployment specification also requests four, while status reports only two available. This rules out a simple mismatch between the tracked declaration and the Deployment's desired replica field. The ReplicaSet has four desired Pods; two are ready, one is Pending, and one is repeatedly failing its readiness probe. Events for the Pending Pod report insufficient CPU on eligible nodes. Logs from the other Pod show the health endpoint failing because its configuration references an unavailable dependency.

Two competing explanations now describe different replicas. Capacity explains why one Pod cannot be scheduled, but it does not explain the readiness failure on the other. The team first checks whether the declared resource request can fit on any eligible node and confirms that none has the needed free CPU. The capacity owner identifies a node pool change that reduced available capacity. Separately, the application owner compares the failing Pod's rendered configuration with the prior healthy revision and finds that a staging-only endpoint entered the production overlay. Treating the incident as one generic GitOps failure would hide two separate causes.

The commander splits work. The platform operator prepares a reviewed capacity correction. The application owner reverts the environment-specific endpoint in Git and confirms the diff changes only production configuration. The team applies one correction at a time and watches the Pod conditions. Once the endpoint is corrected, the failing Pod becomes ready. After capacity is restored, the Pending Pod schedules and becomes ready. The service dashboard returns to its normal latency range, and a synthetic appointment lookup succeeds.

The laptop edit was a reasonable suspicion because it violated the intended workflow, but current evidence did not show a replica-count drift. The team still closes that process gap: production credentials are removed from routine operator laptops, and the incident review documents the approved pull-based path. The source remains the place to propose intended state, while the controller continuously reconciles the cluster. Follow-up actions address capacity visibility and overlay review separately. This avoids a broad manual patch that could be overwritten by reconciliation or conceal the real configuration error.

:::predict The live Deployment requests four replicas, the source revision is current, and status shows two ready, one Pending for insufficient CPU, and one failing readiness because of a wrong endpoint. What should the team conclude before editing anything?
There are at least two distinct blockers, not evidence that the replica declaration is being ignored. Assign capacity and configuration investigations separately, inspect the exact rendered production change, and verify each correction with Pod conditions and service behavior. A laptop edit is worth reviewing, but the current spec does not support changing the replica count as the first fix.
:::


```oca-lab
{
  "id": "cnpa-l-017-gitops-branch-v1",
  "type": "branch",
  "title": "Restore the appointment service from desired state",
  "start": "classify",
  "nodes": {
    "classify": {
      "prompt": "Evidence is visible: Git declares four replicas, the live Deployment also requests four, one Pod is Pending for insufficient CPU, and one fails readiness due to a staging endpoint. What is the best next action?",
      "choices": [
        {
          "label": "Keep the two blockers separate, assign capacity and endpoint checks to their owners, and inspect the rendered production overlay before proposing scoped changes.",
          "next": "verify",
          "verdict": "best",
          "outcome": "Each symptom has an evidence-based owner",
          "explain": "The Deployment declaration matches Git. Scheduling evidence and the readiness failure identify separate constraints. A broad replica edit would not resolve either demonstrated cause."
        },
        {
          "label": "Patch the live Deployment to six replicas from a laptop and assume reconciliation will preserve the patch.",
          "verdict": "avoid",
          "outcome": "The live edit conflicts with the reviewed source",
          "explain": "The requested count is already four and the symptoms show capacity and configuration issues. An imperative patch can be overwritten and makes the source history misleading."
        }
      ]
    },
    "verify": {
      "prompt": "The production overlay endpoint is corrected in a reviewed commit and node capacity is restored. Evidence is visible: the pending Pod is scheduled, all four Pods report Ready, and a synthetic appointment lookup succeeds. What should the team do next?",
      "choices": [
        {
          "label": "Remove the GitOps controller so no future reconciliation can change the recovered Pods.",
          "verdict": "avoid",
          "outcome": "The continuous control loop is disabled",
          "explain": "The controller is applying the reviewed source and the service is healthy. Disabling reconciliation removes the mechanism that maintains the approved state."
        },
        {
          "label": "Record the source revision, Pod conditions, and service check, then track separate capacity visibility and overlay review follow-ups.",
          "verdict": "best",
          "outcome": "Convergence and customer behavior are both confirmed",
          "explain": "GitOps evidence links the reviewed desired state to observed resources. The successful lookup verifies the user path, while distinct follow-ups address the two contributing conditions."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Calling any repository-based deployment GitOps.** Check for an agent that pulls state and continuously reconciles it. A webhook that triggers a one-time push lacks that continuing control loop.
- **Using a moving artifact reference.** A mutable tag can point to new content without a source change. Pin releases to an immutable or otherwise controlled version.
- **Making emergency edits without a follow-up record.** A reconciler may undo the edit. Follow the incident process and commit the accepted desired state.
- **Giving the agent broad cluster permissions.** Limit its scope to the resources and namespaces it owns, and keep source credentials read-only where possible.
- **Enabling deletion before ownership is clear.** Pruning can remove objects that disappear from the rendered source. Review inventory and resource boundaries before enabling it.
- **Assuming a successful apply means a healthy service.** Check controller conditions and workload readiness. Application health and user impact require operational signals too.
:::

:::exam-lens Exam focus
- Identify declarative state, versioned history, automatic pull, and continuous reconciliation as separate but related GitOps properties.
- Distinguish an external push deployment from an agent that pulls and reconciles state.
- Explain why a manual change can be reverted when it conflicts with the declared source.
- Describe a safe rollback as a change to the versioned source followed by reconciliation.
- Recognize that controllers report reconciliation outcomes, while operators still verify application health.
:::

## Summary

- GitOps uses declarative desired state as the operational source for managed configuration.
- Version history makes changes reviewable and supports controlled rollback.
- A pull agent obtains approved configuration without relying only on an external push event.
- Continuous reconciliation compares desired and actual state and responds to drift.
- CI can build and test artifacts while a GitOps controller handles final application to the cluster.
- Permissions, pruning, secrets, and incident procedures need explicit ownership boundaries.
