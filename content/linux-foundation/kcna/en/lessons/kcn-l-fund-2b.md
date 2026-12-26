---
id: kcn-l-fund-2b
exam: kcna
exam_version: Updated KCNA domains and competencies, effective no earlier than 2025-11-24
objective_ids:
- kcn-fund-2
lang: en
title: Applying and managing resources safely
summary: A manifest supports review and repeatable desired state.
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/concepts/overview/working-with-objects/
  title: Working with Kubernetes Objects
  checked: '2026-12-12'
  expect:
  - kubectl apply
  - kubectl diff
  - desired state
- url: https://kubernetes.io/docs/reference/kubectl/quick-reference/
  title: kubectl Quick Reference
  checked: '2026-12-12'
  expect:
  - kubectl apply
  - kubectl get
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
A release engineer receives a YAML bundle for a new campus scheduling service. A previous release used manual edits and left the live objects different from the repository. This change window needs an inspectable plan, an API-aware apply, and post-change checks that prove the objects and their controllers reached the intended state.
:::

## What you need to know


### Manifests make change intent reviewable

A manifest records an object’s API version, kind, metadata, and desired fields. Keeping manifests in source control provides history, peer review, and a way to reproduce a deployment. `kubectl apply -f` submits the file to the API server for creation or update. The API server validates the request against the served schema and admission policy. Successful submission confirms acceptance, not service health.

Before applying a bundle, inspect its namespace, object names, selectors, image references, and dependencies. `kubectl diff -f` previews differences between local configuration and live objects when the client can retrieve the current state. Treat the diff as a review aid; admission defaults, controllers, and server-side behavior may affect the stored object. A peer can spot a production namespace typo that schema validation will not consider an error.

Declarative updates allow the operator to state a target configuration repeatedly. Imperative commands such as `kubectl create` and `kubectl scale` can be useful for quick operations, but the desired long-term source should remain understandable. If an imperative change is made during incident response, reconcile it back into the managed manifest or another source of truth. Otherwise the next release can restore an older value unexpectedly.

Use a namespace in the manifest or command deliberately. A manifest with no namespace may be applied to the command context’s default. Different resources in one file should have consistent intended scope. Review every document in a multi-document YAML file; one correct Deployment does not make an accidental second object harmless.

### Apply and observe controller progress

After an apply, read the object back. `kubectl get` confirms that the API serves the object and displays selected fields. `kubectl describe` adds conditions and events. For Deployments, `kubectl rollout status` waits for rollout progress. For Jobs, inspect completion conditions. For a Service, inspect the selected endpoints. The right verification depends on the object’s purpose.

Controller convergence can take time and can stop for a reason. A Deployment can fail to progress because Pods cannot schedule, an image cannot be pulled, a startup probe fails, or a quota blocks replica creation. Read the actual condition and events before changing fields. A second apply of the same broken intent does not fix a missing image or insufficient capacity.

The observed state can differ from the manifest because the API server applies defaults or admission changes fields, and controllers update status. Compare the fields that matter rather than expecting byte-for-byte equality between the local file and live output. For a workload, verify image, replicas, ready count, and rollout revision. For service discovery, check selectors and endpoint addresses. For configuration references, confirm names and namespace.

A completion record should identify what changed and how the team verified it. Save the command and relevant output in the approved change system, not in an unprotected public repository. This lets a second operator reproduce the check and keeps credentials or sensitive object values out of the evidence.

### Patch, scale, and rollout choices

A patch changes selected fields on a live object. It can be appropriate for a narrowly scoped operational correction, but it can create drift if source control remains unchanged. A scale operation changes a workload’s replica count. A rollout restart triggers replacement of Pods from the existing template. These operations have different effects and should not be used interchangeably.

Changing a container image in the Pod template creates a new Deployment revision and normally drives a rolling update according to rollout settings. A restart does not change the image or other template fields. Scaling alters desired replica count without changing the Pod template. Knowing which field needs correction prevents an unnecessary restart or deployment revision.

Rollback can restore an earlier Deployment revision if history is available. It is a response to a bad rollout, not a general undo system for every API object. Before rolling back, identify the revision and check whether external dependencies changed too. A reverted workload can still fail if a referenced ConfigMap or database schema is incompatible.

Use server-side apply when managing field ownership across tools, according to team convention. Field ownership can prevent one manager from silently overwriting another manager’s fields. For an entry-level exam, recognize that multiple actors managing the same fields create conflicts and unexpected drift. The practical answer is a clear owner for each resource and field, plus review of changes before rollout.

### Safe operational sequence

A controlled change proceeds in stages. First identify cluster, identity, and namespace. Then inspect current objects and dependencies. Prepare or review the manifest, check API compatibility, and preview the diff. Apply only the reviewed change. Finally, inspect rollout and application evidence, then document the result. If a step fails, stop and diagnose the first failed condition rather than stacking speculative edits.

Dry-run options can validate request handling without persisting an object, depending on client and server support. They are useful for catching schema or admission problems early, but they do not prove a future apply will succeed under changed conditions or that a workload can run. A dry-run does not replace post-apply checks.

Least privilege applies to administration as well as workload identities. Use an account with the permissions required for the change. Avoid placing cluster-admin credentials in scripts or shell history. Keep kubeconfig permissions protected according to the host operating system and organizational policy. Do not paste credentials into manifests or course examples.

When a change includes several dependent resources, order can matter. A ConfigMap or Secret might need to exist before a Pod references it, though applying a bundle can create objects in one operation and controllers reconcile asynchronously. A CRD must be served before custom resources using it can validate. Read API errors and events to determine whether a dependency is missing rather than repeatedly submitting the same bundle.

## How it works in practice

For the campus release, the operator confirms the target, reviews a diff, applies the file, and checks both controller and service state. This sequence is intentionally explicit, so the change record shows which cluster and namespace were used.

```bash
kubectl config current-context
kubectl get deployment,service -n campus-apps
kubectl diff -f scheduling.yaml
kubectl apply -f scheduling.yaml
kubectl rollout status deployment/scheduling-api -n campus-apps
kubectl get deployment,pods,service -n campus-apps -l app=scheduling-api
kubectl get endpointslice -n campus-apps -l kubernetes.io/service-name=scheduling-api
```

If rollout status fails, use `kubectl describe deployment` and `kubectl describe pod` to read conditions and events. If the Deployment is ready but the Service has no endpoints, compare labels and readiness. If endpoints exist but clients fail, check DNS, network policy, port mapping, and application listener in that order. Each check narrows a different boundary.

The file should remain the durable source of intended configuration. If an emergency patch changes a managed field, record it and update the repository after validation. Otherwise a later apply may overwrite the fix, or the next operator may not understand why live state differs from the reviewed release.

## Comparison

| Operation | Changes | Useful verification |
|---|---|---|
| Apply manifest | Creates or updates declared fields | Read object and status back |
| Scale | Desired replica count | Deployment desired and ready counts |
| Change Pod template | Workload revision and rollout | Revision and rollout status |
| Restart rollout | Recreates Pods from current template | New Pods and readiness |
| Roll back Deployment | Selects an earlier stored revision | Rollout status plus application checks |
| Dry run | Validates request without persisting, when supported | Review response; still verify after apply |

:::warning Common pitfalls
- **Assuming apply means the application is serving traffic.** Verify rollout and endpoint state.
- **Using restart to change an image.** Update the Pod template field that is actually wrong.
- **Patching live state without updating the source of truth.** Reconcile the approved manifest.
- **Treating dry run as proof of capacity, image access, or runtime health.**
- **Applying repeated speculative changes before reading the first failure condition.**
- **Putting credentials into manifests or command history.** Use the approved secret handling process.
:::

:::predict During a checkout change, the manifest diff shows only a container image tag change, but the live Deployment has two replicas and the change ticket names a third. What evidence should the operator compare before applying the manifest, and why is the ticket count alone insufficient?
Compare the live Deployment and its Pod template with the proposed manifest, then confirm the intended replica count with the workload owner. The ticket is evidence of intent, while the live object and reviewed diff show current state and the actual proposed change. Apply only after resolving the count discrepancy, then verify rollout status and ready replicas.
:::

:::exam-lens Exam focus
- Describe the manifest and API server roles in resource management.
- Use diff and read-only inventory before applying a change.
- Choose between scale, template update, restart, and rollback based on intended change.
- Verify controller progress and the application path after the API accepts a request.
:::

## Summary

- A manifest supports review and repeatable desired state.
- Apply acceptance and workload health are separate checks.
- Live patches should be reconciled with the declared source of truth.
- Diff, dry run, rollout status, and endpoint inspection answer different questions.
