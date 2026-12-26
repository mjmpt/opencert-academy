---
id: cgoa-l-001
exam: gitops-cgoa
exam_version: Current public CGOA outline checked 2026-12-13
objective_ids:
- gitops-cgoa-terminology-1
lang: en
title: Continuous reconciliation as a control loop
summary: Explain how a GitOps reconciler observes desired and live state, detects drift, and repeatedly works toward
  convergence.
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

:::brief Scenario
A regional health provider runs a patient scheduling service on Kubernetes. During a night shift, an operator raises the Deployment replica count from three to six with a direct command to handle a traffic spike. The dashboard looks better, but the next controller cycle returns the count to three. The platform team needs to explain why this happened and establish a safe path for future changes.
:::

## What you need to know

### Reconciliation is a repeated control loop

Continuous reconciliation means an agent repeatedly compares an observed system with a declared target and takes actions to reduce the difference. It is not a one-time deployment command. A controller observes inputs, computes what those inputs describe, observes the running system, and acts when the result diverges. It then observes again. This cycle lets a system recover after a temporary failure or an out-of-band edit.

In GitOps, a version-controlled source commonly holds the desired configuration. A source controller retrieves a revision or artifact. Another reconciler builds or interprets it and applies the resulting resources. The cluster remains the observed system. These are separable responsibilities: retrieving a new commit does not itself prove that resources were applied or became healthy.

The loop does not imply that every tool behaves identically. A reconciler may poll on an interval, react to a source event, or do both. The interval sets a normal recheck cadence. Events can prompt earlier work. A missed event should not permanently strand the system when periodic observation remains enabled. Flux describes source changes as triggers and Kustomization reconciliation as work that may include building, applying, checking health, and reporting results.

### Desired state and observed state

Desired state is the configuration the team intends the managed system to have. Observed state is what the system currently reports. The difference is often called drift. Drift can be caused by a manual edit, a failed operation, an external actor, or an incomplete controller action. Reconciliation is the corrective process, not the name of the difference itself.

A declared field is an instruction to the reconciler. If the Deployment manifest specifies three replicas, a direct edit to six creates disagreement. A reconciler that owns that field can restore three. If a separate autoscaler is expected to control replica count, the ownership model must be designed accordingly. Teams should not declare a field in one controller and expect another actor's edits to persist without an explicit coordination approach.

### Convergence has boundaries

A control loop can only act on resources it can identify, access, and manage. A missing source, invalid manifest, authorization failure, or unavailable API can prevent convergence. A successful apply also does not necessarily mean an application is healthy. Some systems perform a health assessment after applying resources; others report only completion of their own operation. Inspect the controller's status and the workload's health signal separately.

Automatic correction is powerful and therefore requires a deliberate desired state. A bad commit may be applied repeatedly just as reliably as a good commit. Review, validation, access controls, and a rollback plan remain necessary. Reconciliation removes the need to manually repeat routine correction; it does not decide whether the declared intent is safe.

## How it works in practice

The provider team first checks which actor owns the replica field. Their Git repository declares the baseline:

```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: scheduler
  namespace: scheduling
spec:
  replicas: 3
  selector:
    matchLabels:
      app: scheduler
  template:
    metadata:
      labels:
        app: scheduler
    spec:
      containers:
      - name: scheduler
        image: registry.example.invalid/scheduler:2.4.1
```

This is illustrative Kubernetes configuration. Before applying a real manifest, the team validates it against its cluster version, policies, and repository conventions. The key fact is that `replicas: 3` is an explicit target. The operator's command changed the live object, not the reviewed source. The controller later compared the object with the source and restored the declared value.

A safe operational sequence is:

1. Inspect the reconciliation resource and its source revision. Confirm the repository, path, and target namespace.
2. Read its conditions, recent events, and controller logs. Identify whether the latest attempt fetched, built, applied, and passed its configured checks.
3. Check the live Deployment and the replica controller. Determine whether the field is owned by GitOps, an autoscaler, or another manager.
4. If six replicas are required beyond the immediate incident, propose the intended configuration change through the protected repository process. Include capacity and cost review.
5. Observe the source revision and reconciliation result after merge. Confirm the live count and application health independently.
6. Record any temporary incident action and remove it from the runbook if direct edits are no longer part of the approved process.

Flux exposes reconciliation through Kubernetes resources and controller status. A Kustomization can refer to a source and a path. The source controller makes an artifact available, and the Kustomize controller builds and applies the desired resources. A changed source revision can trigger work before the ordinary interval. The Flux FAQ also describes validation, application, health checking, garbage collection, event reporting, and metrics as possible parts of reconciliation. Teams should check their actual resource configuration instead of assuming every optional behavior is enabled.

Argo CD presents a related model. It compares manifests in Git with live cluster resources and reports whether an application is in sync. Automated sync determines whether detected desired changes are applied automatically. Self-heal controls correction for live-only changes when configured. These are policy choices around the reconciliation model. An application can show drift without an automatic correction policy applying it immediately.

| Situation | What the reconciler sees | Operational response |
|---|---|---|
| New reviewed commit | Desired revision changed | Verify build, sync, and health result |
| Manual replica edit | Live field differs from declared field | Check ownership, then restore through source |
| Invalid manifest | Desired input cannot be built or accepted | Fix source and inspect failed condition |
| API unavailable | Controller cannot complete an action | Restore dependency, then observe retry |
| Workload applied but unhealthy | Resource exists, health check fails | Troubleshoot application health separately |

:::predict gitops-cgoa-001: The scheduling Deployment was manually raised from three to six replicas, traffic improved, then the controller restored three. The repository still declares three and the controller reports a successful apply of that revision. What is the evidence-led interpretation and next action?
The observed return to three is consistent with the controller applying the declared value. The successful apply and matching repository revision make a broken reconciliation loop less likely. The traffic improvement does not by itself establish that six is the correct steady state. Check workload and database capacity evidence, then propose a reviewed change to the desired replica count if the higher value is approved. If six was only an incident measure, record the temporary action and its expiry. Do not repeatedly scale the live object because the controller will continue restoring the declared value.
:::

:::warning Common pitfalls
- **Treating a one-time apply as continuous reconciliation.** A command may finish and exit. Confirm a controller continues observing the target.
- **Calling every discrepancy a failed deployment.** Drift can arise after a successful deployment. Inspect the revision and the subsequent live change.
- **Editing Git-owned fields during an incident without recording intent.** The controller may reverse the change. Use the approved source workflow or a documented suspension procedure.
- **Assuming an event is the only trigger.** Events speed reaction, while a configured interval can provide another observation opportunity.
- **Assuming apply means healthy.** Check readiness or application telemetry required by the service objective.
- **Enabling automatic pruning without reviewing ownership.** Deletion behavior can affect resources removed from a source. Confirm the intended inventory and policy.
:::

:::exam-lens Exam focus
- Explain reconciliation as repeated compare-and-correct work.
- Distinguish a source revision, an applied resource, and a healthy workload.
- Identify drift as a difference between desired and observed state.
- Explain why a direct edit to a managed field can be reverted.
- Recognize that controllers need source access and permissions to converge.
:::

## Summary

- A GitOps reconciler repeatedly observes a managed system and compares it with declared intent.
- Reconciliation may fetch, build, validate, apply, assess health, and report results.
- Drift is a mismatch; reconciliation is the process that may correct it.
- A controller can only manage resources and fields within its configured scope and authority.
- Review the declared change because automation can repeatedly apply an unsafe target.
- Verify controller status and workload health as separate signals.
