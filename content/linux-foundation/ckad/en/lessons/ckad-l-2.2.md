---
id: ckad-l-2.2
exam: ckad
exam_version: CKAD curriculum v1.37; exam environment Kubernetes v1.37
objective_ids:
- ckad-2.2
lang: en
title: Manage Deployments and rolling updates
summary: Change a Deployment template safely, monitor rollout progress, and recover
  from a bad revision.
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/concepts/workloads/controllers/deployment/
  title: Deployments (Kubernetes)
  checked: '2026-12-12'
  expect:
  - A Deployment provides declarative updates for Pods and ReplicaSets
  - maxUnavailable
- url: https://kubernetes.io/docs/concepts/workloads/controllers/replicaset/
  title: ReplicaSets (Kubernetes)
  checked: '2026-12-12'
  expect:
  - maintain a stable set of replica Pods running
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
A payments team changes the API image during a scheduled maintenance window. The manifest applies cleanly, but new Pods fail readiness because the image uses a renamed health endpoint. The administrator needs to recognize the Deployment and ReplicaSet relationship, inspect rollout status, and return to the last working revision without deleting healthy Pods by hand. This lesson uses declarative updates and controller evidence to make the change reviewable.
:::

## What you need to know

### The Deployment template is the revision boundary

A Deployment describes the desired state for a set of Pods. It manages ReplicaSets, which maintain a stable set of matching replicas. When a Pod template field changes, the Deployment creates a new ReplicaSet and scales it while scaling the prior ReplicaSet down. A change to the replica count alone does not change the Pod template revision. Changing the container image, command, labels, or another template field does.

The Pod template is the unit to review. A Deployment selector must match the labels in its Pod template and should not be changed after creation. An update that changes only the image still creates a new template revision. A label added to the template can affect Services and other selectors, so inspect the complete diff rather than focusing only on the image string. Use declarative manifests to keep the desired state visible and reproducible.

### Rolling updates balance availability and speed

For a Deployment using the RollingUpdate strategy, `maxSurge` limits how many Pods may exist above the desired replica count during an update. `maxUnavailable` limits how many replicas can be unavailable during the update. These values can be absolute numbers or percentages. If omitted, the API defaults apply; inspect the rendered object instead of relying on remembered defaults. A zero value for both is not valid because the controller would have no room to add or remove a Pod.

Availability depends on replica count, scheduling capacity, image pull time, readiness probes, and application behavior. A rollout may pause while new Pods fail readiness. The Deployment controller continues to reconcile, but progress deadlines can cause a stalled condition to be reported. The command `kubectl rollout status` waits for the rollout condition; it does not repair the failing image or probe. Diagnose the new ReplicaSet and Pods when progress stops.

### Revision history supports controlled rollback

The Deployment controller records revisions when the Pod template changes. `kubectl rollout history` lists revisions, and `kubectl rollout undo` reverts to a previous template revision. Undo creates a new update toward the earlier template; it does not erase the incident history. Verify the resulting image and rollout status. A rollback is not an application data rollback. If the new version wrote incompatible persistent data, restoring the old container may not restore service.

A rollout can also be paused while multiple template edits are assembled, then resumed so the controller applies the combined change. Pausing should be deliberate and short-lived. A paused Deployment will not make the expected progress, so a change process must record who owns resumption. For a small exam task, a direct image update and status check is usually clearer than pausing unless the prompt requires grouped edits.

### Diagnose the controller chain in order

Start with the Deployment's desired and available replica counts, strategy, and conditions. Then inspect its ReplicaSets to identify old and new revisions. Finally inspect the Pods owned by the new ReplicaSet for scheduling failures, image pull errors, container exits, and readiness failures. This sequence follows the ownership chain and narrows the cause. Deleting a failing Pod usually causes the ReplicaSet to create another Pod with the same failing template.

The old ReplicaSet may remain scaled down after success so the Deployment can support rollback. Do not mistake its presence for duplicate active workload. Compare desired, current, ready, and available counts, and watch the rollout until the controller settles. If capacity prevents a surge Pod from scheduling, adjust the update strategy only with an understanding of availability impact. A rushed increase in unavailable replicas can turn a recoverable bad release into an outage.

## How it works in practice

Inspect the current image and rollout state, then update the template through the Deployment interface. The example uses an existing Deployment named `payments-api` in namespace `prod`.

```bash
kubectl -n prod get deployment payments-api -o wide
kubectl -n prod rollout status deployment/payments-api
kubectl -n prod set image deployment/payments-api api=registry.example.invalid/payments/api:v12
kubectl -n prod rollout status deployment/payments-api --timeout=120s
kubectl -n prod get deployment,replicaset,pods -l app=payments-api
```

If the rollout stalls, inspect the events and the new Pod before deciding whether to undo.

```bash
kubectl -n prod describe deployment payments-api
kubectl -n prod get pods -l app=payments-api
kubectl -n prod describe pod <new-pod-name>
kubectl -n prod rollout history deployment/payments-api
kubectl -n prod rollout undo deployment/payments-api
kubectl -n prod rollout status deployment/payments-api --timeout=120s
```

The undo command restores a prior Pod template. Confirm that the resulting image is the known working image and that available replicas recover. If the failure was a probe path mismatch, the events and container logs point to that cause. Keep the failed revision evidence for the change record; controller history and timestamps support the incident review.

| Strategy | Replacement behavior | Useful when |
|---|---|---|
| `RollingUpdate` | Adds and removes Pods within surge and unavailable bounds | Normal updates where versions can coexist briefly |
| `Recreate` | Terminates old Pods before creating new ones | Versions cannot safely run concurrently and downtime is accepted |
| Manual Pod deletion | Controller recreates a Pod from the same template | Recovery from an individual Pod fault, not a template rollback |

Changing a Deployment image updates the template and creates a rollout. Deleting one unhealthy Pod does not change the template or fix the image, command, or probe. A Recreate strategy can avoid overlap but causes a gap while the replacement starts. A rolling strategy can preserve availability but requires capacity and backward compatibility during overlap.

The controller acts on a desired state, not on a release ticket or an image registry event. Updating the Pod template creates a new ReplicaSet and starts reconciliation. Scaling the Deployment changes the desired replica count, but does not by itself create a new revision. A rollout can pause when progress stops, for example when new Pods cannot become ready or a quota prevents scheduling. Inspect the Deployment conditions and ReplicaSet events before changing the strategy. `maxUnavailable` and `maxSurge` bound the temporary availability and extra-Pod tradeoff for a rolling update. Their values must fit the workload's replica count and available cluster capacity. A zero value for one field has specific behavior, so use the API documentation rather than assuming it means the same thing for both fields.

:::predict The new Deployment revision is available in the ReplicaSet list, but its Pods are not Ready and the rollout has stopped progressing. The image pull succeeds and events show readiness probe failures. Is rolling back the first diagnostic step?
No. The evidence points to a running revision whose readiness contract is failing, rather than a missing image. Inspect the Pod events, configured path and port, and application response first. If the revision is confirmed bad or the change window requires recovery, roll back deliberately and then correct the template. A revision number alone does not explain the failure.
:::

:::warning Common pitfalls
- **Treating a successful apply as a successful rollout.** Wait for rollout status and inspect available replicas.
- **Deleting failed Pods repeatedly.** Their ReplicaSet recreates them with the same faulty template.
- **Undoing without checking data effects.** Template rollback does not reverse database or queue changes.
- **Assuming history revisions map to every edit.** Template changes create revisions; scale changes alone do not.
- **Setting aggressive availability bounds to speed release.** More unavailable replicas can reduce service capacity.
- **Changing a Deployment selector during an update.** Selectors are a stable ownership contract and should not be mutated.
:::

:::exam-lens Exam focus
- Trace Deployment ownership through ReplicaSets to Pods.
- Identify which edits create a new Pod template revision.
- Explain how surge and unavailable bounds affect a rolling update.
- Use rollout status and history to verify or recover an update.
- Distinguish deleting a Pod from reverting the Deployment template.
:::

## Summary

- A Deployment manages ReplicaSets, and ReplicaSets maintain matching Pods.
- Template changes trigger a new revision and replacement process.
- Rolling update bounds trade rollout speed against availability.
- Rollout status reports progress; events and Pod details explain failures.
- Undo restores a template revision, not external application data.
