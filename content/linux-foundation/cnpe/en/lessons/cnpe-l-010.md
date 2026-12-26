---
id: cnpe-l-010
exam: cnpe
objective_ids:
- cnpe-2.1
lang: en
title: Repository authority and reconciliation
summary: Trace a change from reviewed Git commit to live Kubernetes objects, and establish clear ownership when
  an operator makes an emergency edit.
origin: ai-draft
sources:
- url: https://argo-cd.readthedocs.io/en/stable/user-guide/auto_sync/
  title: Automated Sync Policy (Argo CD)
  checked: '2026-12-13'
  expect:
  - automatically sync an application
  - desired manifests in Git
  - live state in the cluster
- url: https://kubernetes.io/docs/concepts/workloads/management/
  title: Managing Workloads (Kubernetes)
  checked: '2026-12-13'
  expect:
  - Managing Workloads
  - Kubernetes
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
exam_version: Current CNCF CNPE curriculum, unversioned
---

:::brief Scenario
A regional online retailer runs checkout in two Kubernetes clusters. A release engineer merged a memory limit change after review, but one cluster still shows the previous value. During the same window, an on-call operator raised replicas manually to protect a traffic spike. The platform team needs to determine which state is authoritative and how to preserve the temporary capacity safely.
:::

## What you need to know

### Desired state and observed state

GitOps is an operating approach in which version-controlled configuration describes a desired system, and an in-cluster or authorized controller compares that declaration with live objects. The repository provides an auditable change history. The cluster provides observed state, including values defaulted or changed by API admission and other controllers. Reconciliation repeatedly compares the two and acts according to policy. A green sync result does not prove that an application is healthy, and a Git commit does not prove that every target cluster applied it.

Argo CD models an application with a source revision, a manifest path or chart, destination cluster and namespace, and synchronization policy. Its controller renders the source, compares desired objects with live objects, and reports sync and health separately. Flux uses source and reconciliation controllers with Kubernetes custom resources such as `GitRepository` and `Kustomization`. Both make Git the normal change record, but their APIs and operational commands differ. Do not mix their resource schemas in a runbook.

An application should have an explicit owner and a bounded resource set. A repository layout can separate shared platform configuration from team workloads. Access to a production branch should require review. The controller's credentials should only reach the intended clusters and namespaces. This reduces the impact of a compromised repository token or a mistaken path selection. A manifest can still contain a dangerous change, so review must consider the effects on data, availability, and neighboring tenants.

### Reconciliation and ownership

Reconciliation is a control loop, not a one-time deployment command. A controller periodically refreshes source and live information, computes differences, then may synchronize. Event notifications can prompt an earlier refresh. A controller may be healthy while an application is out of sync, or the application can be synchronized while a workload is degraded. Check both the desired revision and workload health when investigating a release.

Ownership must be clear when multiple controllers touch one field. Kubernetes controllers commonly update status, assign defaults, or adjust scale. GitOps tools should manage fields intended to be declared in Git. For example, an autoscaler may own replica count while a deployment template owns image and resource requests. If both GitOps and an autoscaler continually write the same scale field, the system can oscillate or report persistent differences. Decide ownership at the field level and configure comparisons narrowly where needed.

The operator's emergency replica increase is useful evidence, but it is not durable intent. If it should remain, capture the desired capacity in version control and review the change. If it was temporary, restore the normal setting through a deliberate change after demand falls. Otherwise, a later reconciliation can undo the manual edit. With automatic self-healing disabled, the edit may remain until another event or sync, which can create a false sense of permanence.

### Source revision and deployment evidence

Pinning a release to a commit provides reproducible source identity. A mutable branch such as `main` is convenient for continuous delivery, while a release tag or immutable commit can make promotion across environments easier to audit. Record which revision each cluster tracks. Do not assume that a successful build or test means the cluster has consumed that revision.

Keep build and deployment evidence connected. A useful release record includes the source commit, artifact digest, manifest change, target, sync result, and health check outcome. For a container, prefer an immutable image digest when the supply chain supports it. A mutable tag can point to different bytes at different times, making the Git declaration less precise than it appears. Access to artifacts and the repository should use scoped identities rather than a developer's personal credential.

## How it works in practice

The checkout team uses Argo CD to track a directory that contains a Deployment and Service. The pull request changes the image digest and memory request. Reviewers inspect the diff, validate the rendered manifests, and merge. The application controller notices the new revision. It compares the desired objects with the cluster and reports the application as out of sync until synchronization completes.

During the traffic spike, the operator changes the Deployment replica count. The team first checks whether a HorizontalPodAutoscaler owns that field. If so, editing replicas directly can conflict with the autoscaler. If no autoscaler is present, the team documents whether the increase should persist. For a lasting capacity increase, it updates the correct declarative source and submits a reviewed change. For temporary protection, it records a time-bound operational exception and an explicit restoration action.

For Flux, a conceptual source and reconciliation record might look like this:

```yaml
apiVersion: source.toolkit.fluxcd.io/v1
kind: GitRepository
metadata:
  name: checkout
  namespace: flux-system
spec:
  interval: 1m
  url: https://git.example.invalid/platform/checkout-config
  ref:
    branch: main
```

This example identifies a source. A `Kustomization` resource separately selects a path, target namespace, and reconciliation behavior. Validate API versions against the installed Flux release before applying examples in a real cluster. The general workflow remains: verify source identity, inspect rendered configuration, inspect controller status, and confirm the workload's health.

When a cluster lags, check repository access, the source revision, controller events, and the application destination. Compare the cluster's reported revision with the merged commit. Then inspect whether rendering failed, sync was blocked, or a resource became unhealthy after apply. Do not rerun an operation blindly if it might replace a stateful object. Preserve relevant events and controller logs before they expire.

### Comparison

| Record or state | What it tells you | What it does not prove |
|---|---|---|
| Git commit | Reviewed desired configuration and change history | That a controller applied it |
| Controller sync status | Whether declared resources match observed resources | That the service is healthy for users |
| Workload health | Whether Kubernetes reports workload readiness | That the running image matches the approved artifact |
| Incident ticket | Why an exception was made and who owns follow-up | That the repository now reflects the intended state |

### Diagnostic follow-up: locate the reconciliation boundary

A pull request changes the checkout image digest and memory request, then merges successfully. The application remains out of sync. First compare the controller's reported source revision with the merged commit and confirm that the configured source identity and path point to the intended repository content. Then inspect source access, controller events, render or build status, and the target namespace. A merge proves that Git contains the reviewed desired change; it does not prove that the controller fetched, rendered, or applied it.

If the reported revision is current but rendering fails, investigate the manifest or build output. If synchronization is blocked, inspect the controller's reason and the relevant policy. If the resource applied but became unhealthy, separate reconciliation from workload readiness and application health. Do not rerun sync blindly if the change could replace a stateful object. Preserve controller events and logs before they expire, and verify any restoration through the same declared source and review path.

A temporary replica increase is a different case. Confirm whether an HPA owns the field before editing it. If the exception must be time-bound, record owner, start time, restoration action, and follow-up. For a permanent change, update the correct declarative source and verify the applied revision. This prevents a live patch from silently diverging from the repository and being reverted by reconciliation.

:::predict The pull request is merged, but the controller still reports the application out of sync. What should be compared before retrying reconciliation, and what does the merged commit not prove?
Compare the controller's source revision, repository and path, source access, render status, events, and target destination with the merged commit. The merge does not prove the controller fetched, rendered, or applied the change, nor that the workload is healthy.
:::

:::warning Common pitfalls
- **Treating a merged commit as a completed deployment.** Confirm the controller revision and target cluster.
- **Treating sync status as service health.** Check readiness, probes, and user-facing signals separately.
- **Leaving console changes undocumented.** Decide whether to codify or reverse every emergency edit.
- **Allowing two controllers to own the same field.** Assign ownership and inspect repeated diffs.
- **Using broad controller credentials.** Scope repository and cluster access to the application boundary.
:::

:::exam-lens Exam focus
- Trace desired configuration from Git to a Kubernetes reconciliation controller.
- Distinguish source, synchronization, and workload health evidence.
- Explain why out-of-band changes need an explicit resolution.
- Identify field ownership conflicts between automation controllers.
:::

## Summary

- Git provides versioned desired state and a reviewable change record.
- Reconciliation compares a selected source revision with live resources.
- Sync state and workload health answer different operational questions.
- Emergency edits require a decision to codify or deliberately reverse them.
- Scoped identities and clear field ownership reduce platform risk.
