---
id: cgoa-l-002
exam: gitops-cgoa
exam_version: Current public CGOA outline checked 2026-12-13
objective_ids:
- gitops-cgoa-terminology-1
lang: en
title: Diagnosing reconciliation and feedback
summary: Trace reconciliation feedback across source, controller, cluster, and health signals, then choose a safe
  correction.
origin: ai-draft
sources:
- url: https://fluxcd.io/flux/faq/
  title: Frequently asked questions, Flux
  checked: '2026-12-13'
  expect:
  - What is a Kustomization reconciliation?
  - applying changes on the cluster
- url: https://fluxcd.io/flux/concepts/
  title: Core Concepts, Flux
  checked: '2026-12-13'
  expect:
  - Reconciliation refers to ensuring that a given state
  - desired state declaratively defined somewhere
- url: https://opengitops.dev/
  title: OpenGitOps Principles
  checked: '2026-12-13'
  expect:
  - Software agents continuously observe actual system state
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

A software company operates a customer portal in two Kubernetes clusters. A developer changes a service image with a direct patch to diagnose a release issue. One cluster returns to the repository version after a few minutes; the other remains on the patched image and is marked out of sync. The on-call engineer must explain the difference without disabling the controls that protect production.

## What you need to know

### Reconciliation compares inputs and outcomes

A reconciler needs a desired input, a target system, and enough authority to observe and change that target. It evaluates the current source revision and compares the resulting resources with live state. Depending on the controller, it may calculate changes, apply them, run health checks, and record a status or event. A later observation checks whether the system remains aligned.

The phrase continuous reconciliation describes an ongoing responsibility. It does not mean that every change is instantaneous, that all errors are retried forever, or that all differences are automatically overwritten. Polling cadence, event handling, retry policy, suspension, field ownership, and automated sync settings shape actual behavior. A team must inspect configuration and status to know what is active.

Flux Kustomization reconciliation can react to a source revision change and also requeue based on an interval. Its FAQ explains that the interval can undo manual changes by reapplying the latest commit. Its controller documentation describes readiness conditions and failure cases such as a missing source, an unavailable artifact, unmet dependencies, a missing path, build failure, or failed garbage collection. These conditions help distinguish a controller that observed drift from one that cannot act.

Argo CD separates detecting differences from automatically applying them. Automated sync is a policy that can apply desired changes when differences are detected. Self-heal configures response to live changes without a new Git revision. Pruning governs deletion of resources no longer represented in the source. These settings carry different consequences. A team should not infer that one enabled feature implies every other action is enabled.

### Feedback should lead to a safe correction

A feedback loop is useful when it closes the path from observation to action and back to verification. The controller reports a failed build or a not-ready resource; an operator examines the cause, updates the source or repairs access, and then checks a fresh reconciliation result. Merely seeing an alert is not convergence. Nor is changing the live object if the source remains inconsistent.

A safe correction starts by identifying the authoritative source and resource owner. If a production patch is intended to become permanent, encode the approved result in the repository. If it was only an emergency experiment, document and remove it through the normal workflow. Suspending a reconciler can be justified during a controlled incident, but suspension creates a period in which automatic correction is paused. Set an owner, a reason, and a resumption check.

Controllers also need bounded authority. Read access is needed to observe resources. Write access should cover only the intended managed scope. A failed authorization is not repaired by making the controller cluster administrator by default. Diagnose the denied operation and grant the smallest role that allows the declared task.

### Reconciliation does not replace release judgment

A commit can be syntactically valid and still be operationally wrong. Validation can catch schema or policy errors, but it does not guarantee capacity, compatibility, or business acceptance. Progressive delivery and health gates may add safeguards, but their existence and configuration must be verified. Rollback usually means changing the declared source to a known safe revision or configuration, then allowing the reconciler to apply it. A live manual rollback alone may be undone by the next cycle.

## How it works in practice

The engineer compares both clusters using the GitOps controller's own status and the Deployment's image. The investigation avoids repeatedly patching live resources because that hides the source of truth.

A practical triage sequence is:

1. Identify the application object, its source, tracked revision, target cluster, namespace, and path. Confirm that both clusters use the intended source and revision.
2. Compare the desired image in the repository with each live Deployment. Note which image field differs and when it changed.
3. Read sync or reconciliation status, conditions, and recent events. Look for source retrieval failures, manifest build errors, permission denials, unmet dependencies, and health-check failures.
4. Determine whether automated sync and self-healing are enabled. Check pruning separately before assuming deleted declarations will remove live objects.
5. If the patch is approved, submit it to the protected repository with the incident reference and required review. If it is not approved, restore the source-defined image through the standard correction path.
6. Confirm the new revision was observed, the controller completed the action, the resource reports ready, and application-level telemetry is acceptable.
7. Close the incident with the cluster-specific result. A successful controller condition does not prove that the portal's customer portal works.

For Flux, a platform operator can inspect the Kustomization and related source objects with `kubectl get` and `kubectl describe`. For example:

```sh
kubectl -n flux-system get gitrepositories,kustomizations
kubectl -n flux-system describe kustomization portal
kubectl -n portal get deployment portal -o wide
```

These commands are read-only inspections. Namespaces and object names vary by installation. The engineer should use the configured namespaces and avoid assuming that a resource called `portal` exists. The `describe` output can show conditions and events, while the Deployment output shows the live object. The source revision and manifest still need to be inspected in the repository.

If the failure is an authorization error, inspect the service account and its role bindings before changing them. If the source is missing, verify repository credentials and network access. If the build fails, reproduce the manifest generation in a controlled environment and correct the committed files. If a health check fails after apply, troubleshoot the workload. Repeating reconciliation without fixing the cause can create noise and consume controller capacity.

| Observation | Likely layer to inspect | Safer next action |
|---|---|---|
| Source revision has not advanced | Source configuration or credentials | Verify repository URL, selector, and access |
| Revision is current, build fails | Path, manifests, or dependencies | Correct source and review the generated resources |
| Build succeeds, apply is denied | Controller identity and RBAC | Grant only the required scoped permission |
| Apply succeeds, health is failing | Workload behavior or dependency | Use application health signals and rollback criteria |
| Live edit is reverted | Managed field differs from desired state | Submit intended value to source |
| One cluster differs from another | Target or revision configuration | Compare cluster destination and source revision |

## Common pitfalls

- **Treating detected drift as proof of successful correction.** Read the later condition and compare live state again.
- **Changing controller permissions broadly to clear an error.** Find the denied resource and action, then scope the grant.
- **Assuming identical repository URLs mean identical deployments.** Compare revision selectors, paths, overlays, destinations, and credentials.
- **Confusing pruning with self-healing.** One concerns removal of resources absent from source; the other concerns live divergence, and configuration may differ.
- **Leaving a reconciler suspended after an incident.** Record an owner and resume only after the source and live state are ready to converge.
- **Using controller readiness as the only release signal.** Check application health and the user-facing service objective too.

## Exam focus

- Trace a feedback loop from source observation through apply and later verification.
- Distinguish reconciliation failure from an application health failure.
- Explain how direct edits interact with continuous correction.
- Recognize the separate roles of automated sync, self-heal, and pruning.
- Identify the source, target, status, and permissions to inspect when convergence stops.

## Summary

- Continuous reconciliation repeatedly observes the source and managed system.
- Events and polling intervals can both affect when work begins.
- A controller may detect a difference yet fail to build, apply, or verify the desired result.
- Safe recovery addresses the authoritative source and the actual failure layer.
- Controller suspension and temporary access need deliberate scope and follow-up.
- Confirm resource state and application health after the controller reports success.
