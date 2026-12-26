---
id: cnpe-l-022
exam: cnpe
exam_version: Current CNCF CNPE curriculum, unversioned
objective_ids:
- cnpe-3.3
lang: en
title: Operate controllers through failure, deletion, and change
summary: Diagnose stalled reconciliation and manage operator permissions, cleanup, and upgrades safely.
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/concepts/architecture/controller/
  title: Controllers (Kubernetes)
  checked: '2026-12-13'
  expect:
  - Controllers are control loops that watch the state of your cluster
  - controllers for your cluster are running and able to make useful changes
- url: https://kubernetes.io/docs/concepts/extend-kubernetes/operator/
  title: Operator pattern
  checked: '2026-12-13'
  expect:
  - Operator pattern
  - Operator pattern
- url: https://kubernetes.io/docs/tasks/extend-kubernetes/custom-resources/custom-resource-definitions/
  title: CustomResourceDefinitions (Kubernetes)
  checked: '2026-12-13'
  expect:
  - Finalizers allow controllers to implement asynchronous pre-delete hooks
  - Once the list of finalizers is empty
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
A retail platform team receives an alert that dozens of managed cache resources have not changed status for an hour. The operator Deployment is running, but a recent release changed a watched API version and expanded its permissions. Teams have also reported that deleting a cache request leaves cloud resources behind. The incident lead needs to restore reconciliation, protect data, and plan a safe operator upgrade.
:::

## What you need to know

### Reconciliation is an operational dependency

A controller watches Kubernetes resources and attempts to move current state toward desired state. The loop can update cluster resources or communicate with an external system, then report observations through the API. A controller process being Running does not prove that it can reconcile successfully. It may lack permissions, fail to list a resource version, be unable to reach a provider, or repeatedly encounter invalid input.

A useful incident response starts with scope and evidence. Determine which custom resource kinds, namespaces, and generations are affected. Compare their status conditions and observed generation. Inspect controller logs and events around the first failure. Check the controller Deployment's rollout, service account, RBAC bindings, watched API versions, and network access to dependencies. A controller may be healthy at the process level while its work queue is blocked or every reconcile is returning an error.

Avoid patching many custom resources to force a desired condition. The controller owns observed status. Manual edits can mislead platform users, mask the original failure, and be overwritten on the next reconciliation. Preserve the request and repair the control loop or its dependency. If the controller has created unsafe child resources, apply a controlled mitigation that records which objects are affected and preserves any data required for recovery.

### Permissions and deployment

An operator commonly runs as a workload such as a Deployment, outside Kubernetes control plane components. Its service account needs permission to watch its custom resources, manage the child resources it owns, and update status. Grant only the verbs and resource types required. Namespace-scoped service automation can often use a Role and RoleBinding. Cluster-scoped resources or cross-namespace behavior require broader authority and should be justified explicitly.

A CRD has API-level effects beyond its controller. Removing or changing a CRD can affect every custom object of that type. Keep a clear installation and upgrade sequence: serve a schema that can accept the objects, ensure a compatible controller is available, then enable clients to use new fields. During rollback, the older controller must still understand the objects stored by the newer version. A successful Deployment rollout alone does not demonstrate schema compatibility or correct service behavior.

| Symptom | Likely investigation | Safer response |
|---|---|---|
| New resources stay Pending | Controller logs, status reason, watched namespace, API access | Correct the permission or dependency and observe a fresh reconcile |
| Controller is Running but no status moves | Queue errors, RBAC, API version, external connectivity | Restore the failed dependency; avoid editing status by hand |
| Delete request remains terminating | Finalizer owner, cleanup logs, external API reachability | Restore the responsible controller or follow its documented cleanup process |
| Upgrade succeeds but old objects fail | CRD schema, served versions, conversion and stored fields | Roll out a compatible schema and controller sequence |

### Deletion and finalizers

Deleting a custom resource can require asynchronous cleanup. A controller may add a finalizer before creating an external database, cloud disk, or backup schedule. When deletion is requested, Kubernetes records a deletion timestamp. The object remains while finalizers are present. The responsible controller performs its cleanup and removes its finalizer when complete. This protects against losing the API record while a dependent resource still exists.

A finalizer is not a timer or an automatic cleanup mechanism. If the controller is offline or cannot reach the external service, deletion can remain pending. Removing the finalizer manually may allow the Kubernetes object to disappear while external resources remain. First determine what the finalizer promises to clean up, whether the external object still exists, and whether data retention applies. Use the vendor or platform's documented recovery process. Remove a finalizer only when an authorized operator has confirmed the cleanup consequence and accepted the remaining orphan risk.

### Safe upgrades and rollback

Treat the CRD schema and controller image as a compatibility unit. Review release notes and migration steps, test representative existing objects, and deploy to a canary cluster or namespace when the controller supports scoping. Observe reconcile errors, readiness conditions, and external outcomes before widening rollout. Back up or export critical custom resource definitions and data using a tested procedure. Kubernetes object backups are not substitutes for application-consistent database backups.

Controllers should make repeated actions safe. A retry after a transient API timeout must not create another external database if the first request succeeded but the response was lost. Use stable identity, idempotent provider calls, and recorded external identifiers where appropriate. Apply backoff to transient failures so an unavailable dependency does not cause a tight request loop. Expose useful condition reasons and metrics without logging credentials or customer data.

Rollback can be more complex than restoring an image tag. The new controller might have written fields that the old schema rejects, changed external resources, or completed an irreversible migration. Before rollback, establish which version of the CRD and objects is stored, whether old software can read them, and what recovery action is supported. Preserve an audit trail of the release, changed schema, controller image, and remediation steps.

## How it works in practice

During the cache incident, the on-call engineer first checks a representative object and controller status:

```sh
kubectl get cacheclusters -A
kubectl describe cachecluster inventory-cache -n commerce
kubectl -n platform-system get deploy cache-operator
kubectl -n platform-system logs deploy/cache-operator --since=30m
kubectl get events -n commerce --sort-by=.metadata.creationTimestamp
```

Suppose logs show `forbidden` when updating `cacheclusters/status`. The team inspects the service account and its RoleBinding, then compares them with the operator release's required permissions. It restores the narrowly scoped status update rule through the reviewed deployment configuration. It does not grant cluster-admin as a quick fix. After rollout, it watches an affected resource until `observedGeneration` matches its current `metadata.generation` and a Ready condition reflects the latest request.

Next, the team checks a terminating resource. Its deletion timestamp and finalizer identify the controller responsible for cleanup. Logs show the operator cannot authenticate to the cache provider. The team restores its workload identity through the approved secret or identity configuration, then confirms the external cache was removed or retained according to the request's data policy. Only after the controller completes cleanup does it remove the finalizer. The API object disappearing is not considered proof that provider-side cleanup occurred.

For the upgrade, the team stages the CRD and controller changes in a test cluster with representative older resources. It tests creation, an in-place configuration change, a simulated provider timeout, controller restart, and deletion. It verifies the old resource version remains readable during rollout and checks that retries do not duplicate provider resources. The production rollout starts with a limited scope. The team monitors API errors, controller reconcile failures, readiness conditions, and provider health before expanding.

At closeout, the incident record includes the affected object names, failed permission, corrected policy revision, operator image digest, CRD revision, external cleanup outcome, and verification signals. It does not include credentials. This record lets the next on-call engineer distinguish a controller outage from an application problem and provides a specific rollback point if the same failure returns.

### Worked diagnostic: repair the loop before handling deletion

Several cache resources remain unchanged, while the operator process is Running. Logs show a forbidden error on a status update, and a terminating resource still carries the operator's finalizer. Process health alone does not explain either symptom. First restore the least-privilege permission required for status reconciliation and confirm that a current generation is processed. Then inspect the terminating object's finalizer and the external cache record. If cleanup is still blocked by provider authentication, restore the approved identity and let the responsible controller finish cleanup. Do not remove the finalizer just to make the Kubernetes object disappear: that can leave the external cache behind. Keep upgrade and cleanup evidence tied to the controller version and CRD schema used during the incident.

```oca-lab
{
  "id": "cnpe-l-022-controller-recovery",
  "type": "branch",
  "title": "Restore controller reconciliation safely",
  "prompt": "Use status, logs, and deletion state to select the next controlled action.",
  "start": "reconcile",
  "nodes": {
    "reconcile": {
      "prompt": "The operator is Running, cache objects have stale observed generations, and logs show `forbidden` on a status update. What should happen first?",
      "choices": [
        {"label": "Grant the service account cluster-admin so every reconciliation can proceed.", "verdict": "avoid", "outcome": "Overgrant controller authority", "explain": "The evidence identifies a missing status permission. Broad administrator access exceeds the supported need and increases blast radius."},
        {"label": "Compare the service account's current Role and RoleBinding with the required status permission, then apply the narrow correction through the release owner.", "next": "deletion", "verdict": "best", "outcome": "Repair the specific reconciliation dependency", "explain": "A scoped permission correction addresses the logged failure while preserving least privilege and the change record."}
      ]
    },
    "deletion": {
      "prompt": "Reconciliation resumes, but a deleting cache object remains with the operator's finalizer and the provider call still fails authentication. What is the safe next step?",
      "choices": [
        {"label": "Restore the approved provider identity, confirm the external cache and retention state, and let the responsible controller complete its documented cleanup.", "verdict": "best", "outcome": "Complete owner-managed cleanup", "explain": "A finalizer represents pending cleanup. Restoring the dependency lets the controller finish while the operator verifies any external resource."},
        {"label": "Remove the finalizer immediately so the Kubernetes object disappears and the alert clears.", "verdict": "avoid", "outcome": "Risk leaving an external resource orphaned", "explain": "Removing a finalizer can delete the API record while the external cache remains. Confirm cleanup consequences before any authorized manual removal."}
      ]
    }
  },
  "trademark": "Illustrative, simulated Kubernetes operator operations exercise."
}
```

:::predict Cache objects have stale observed generations, the controller logs show `forbidden` on status writes, and a deleting object still has its finalizer. What should be repaired before deciding whether finalizer removal is safe?
Restore the controller's narrowly scoped status permission and confirm reconciliation resumes. Then identify what the finalizer owns, verify the external cache state and provider access, and use the documented cleanup process. Do not manually remove the finalizer until an authorized owner has confirmed the orphan and data-retention consequences.
:::

:::warning Common pitfalls
- **Equating Running with healthy reconciliation.** Check errors, conditions, permissions, and dependency access.
- **Granting broad RBAC to clear a forbidden error.** Add only the needed verbs and resource types at the narrowest scope.
- **Deleting a finalizer to clear a stuck object.** Determine and complete the external cleanup obligation first.
- **Upgrading controller code without compatible CRDs.** Test schema and controller versions together against existing resources.
- **Rolling back only the container image.** Verify that the old controller can read stored objects and tolerate completed external changes.
- **Treating a vanished custom resource as proof of data cleanup.** Confirm the provider-side outcome independently.
:::

:::exam-lens Exam focus
- Diagnose a controller that is running but cannot make progress.
- Relate service accounts and RBAC scope to operator actions.
- Explain why finalizers delay deletion and what risk manual removal creates.
- Plan a CRD and controller rollout that preserves compatibility.
- Distinguish Kubernetes object deletion from external resource cleanup.
:::

## Summary

- A healthy process can still fail to reconcile because of permissions, APIs, or dependencies.
- Operators need narrowly scoped access to observed resources, status, and managed children.
- Finalizers preserve an object until asynchronous cleanup completes.
- CRD schema and controller changes require compatibility planning and representative tests.
- Verify external effects and preserve an incident trail before closing an operator event.
