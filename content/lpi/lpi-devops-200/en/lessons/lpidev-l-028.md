---
id: lpidev-l-028
exam: lpi-devops-200
exam_version: 2.0 (objectives 2.0.0)
objective_ids:
- lpi-devops-200-703.2
lang: en
title: Reconcile an application through a Deployment
summary: Use a Deployment and its ReplicaSets to keep an application at its declared replica count and roll out
  a reviewed image change.
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/concepts/workloads/controllers/deployment/
  title: Deployments (Kubernetes)
  checked: '2026-12-13'
  expect:
  - A Deployment provides declarative updates for Pods and ReplicaSets
- url: https://kubernetes.io/docs/tutorials/kubernetes-basics/deploy-app/
  title: Deploy an App (Kubernetes)
  checked: '2026-12-13'
  expect:
  - Deploy an App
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
A regional payroll provider receives a ticket after one of its API replicas disappears during a node maintenance window. The service should run three interchangeable copies, and the next release must replace the container image without an operator deleting Pods by hand. The on-call engineer needs to understand which Kubernetes object expresses that intent and how to inspect whether the controller has achieved it.
:::

## What you need to know

### Workload intent and controllers

A Pod is the smallest Kubernetes object that runs one or more tightly coupled containers. A Pod has a lifecycle tied to the node and the object instance. If a standalone Pod is deleted or its node fails, Kubernetes does not infer that a replacement is required. A higher-level controller supplies that desired behavior.

A Deployment manages a set of Pods through a ReplicaSet. The Deployment records the desired Pod template and replica count. Its controller creates or updates a ReplicaSet, and the ReplicaSet creates Pods until the observed count matches the desired count. If a Pod fails, the ReplicaSet notices the shortfall and asks the API server to create a replacement. This is reconciliation: repeated comparison of desired and observed state, followed by corrective action.

Use a Deployment for stateless application replicas that can be replaced without preserving a particular Pod identity. Examples include web front ends, API workers, and request handlers that keep durable data in an external database or mounted persistent storage. A Deployment is not a scheduler instruction. It expresses workload intent; the scheduler selects a suitable node for each Pod based on cluster state and constraints.

### Selectors and Pod templates

The Deployment selector identifies which Pods belong to its ReplicaSet. The labels in the Pod template must satisfy that selector. A mismatch prevents the controller from managing the intended Pods. Select labels that describe the application and role, such as `app: payroll-api`, rather than values that change for every release. A stable selector lets new and old Pods participate in the rollout without changing the Deployment's identity.

The Pod template contains container images, ports, resource requests, environment settings, and probes. A change to the template creates a new revision and usually a new ReplicaSet. Changing the replica count alone scales the current ReplicaSet without changing the image revision. The replica count is a target, not a guarantee that capacity, image availability, or application health will permit that many ready Pods.

### Updates, readiness, and history

Deployments use a rolling update strategy by default. The controller gradually creates Pods from the new template and removes Pods from the prior ReplicaSet, subject to availability settings. Readiness matters: a Pod that is running but not ready should not receive normal Service traffic. If a new Pod cannot become ready, rollout progress can stall while old replicas remain available, depending on strategy and capacity.

An image tag such as `stable` can be moved by a registry. For reproducible releases, teams commonly use immutable tags or digests and record the selected image in source control. The Kubernetes API accepts an image reference; it does not verify that the application behavior is safe. A successful rollout means the controller met rollout conditions, not that business transactions are correct.

Deployment history allows an operator to inspect revisions and, when policy permits, roll back to an earlier Pod template. A rollback is a new desired state operation. It does not erase database migrations, external side effects, or configuration changes outside the template. Before reverting, check compatibility between the prior application and the current data schema.

| Object or setting | Responsibility | Useful operational question |
|---|---|---|
| Pod | Runs containers on one node | Is this particular instance healthy and ready? |
| ReplicaSet | Maintains a number of matching Pods | Is the requested replica count present? |
| Deployment | Owns rollout history and Pod template revisions | Which version should the controller converge on? |
| Service | Provides a stable network endpoint for selected Pods | How do clients reach ready backends? |

## How it works in practice

The payroll team stores the workload manifest in its deployment repository. The sample below uses an illustrative image name. In a real cluster, the image must exist in a registry reachable by the nodes, and the namespace must be selected deliberately.

```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: payroll-api
  namespace: payroll
spec:
  replicas: 3
  selector:
    matchLabels:
      app: payroll-api
  template:
    metadata:
      labels:
        app: payroll-api
    spec:
      containers:
      - name: api
        image: registry.example.invalid/payroll/api:2026.12.13
        ports:
        - name: http
          containerPort: 8080
        readinessProbe:
          httpGet:
            path: /ready
            port: http
```

First, review the namespace, selector, image, replica target, and probe with the change request. The `containerPort` documents the port used by the container; it does not create external access. The readiness probe asks the kubelet whether this container should be treated as ready. The application must implement the endpoint with semantics appropriate to receiving traffic.

Apply the reviewed file and then inspect the controller rather than assuming that a successful API response means the workload is ready:

```sh
kubectl apply -f payroll-api.yaml
kubectl -n payroll get deployment payroll-api
kubectl -n payroll rollout status deployment/payroll-api
kubectl -n payroll get replicasets -l app=payroll-api
kubectl -n payroll get pods -l app=payroll-api -o wide
```

If the Deployment shows fewer ready replicas than desired, inspect Pod conditions and events. `kubectl describe deployment` can show rollout details; `kubectl describe pod` can reveal scheduling, image-pull, mount, or probe failures. Container logs help when a process starts and exits or returns an application error. Keep these questions separate: a Pod can be scheduled but not started, started but not ready, or ready while the application still has a logical defect.

For a release, update the image in the manifest and submit it through the normal review path. After applying it, compare the Deployment's updated and available counts, inspect the new ReplicaSet, and verify application-level health. If progress is blocked, do not repeatedly delete Pods: the controller will recreate them from the same template. Fix the cause, or use an approved rollback after checking data compatibility.

To scale temporarily, change `spec.replicas` in the source of truth and apply the reviewed manifest. A direct `kubectl scale` changes the live object, but a later source-based apply can restore the value from the file. If an autoscaler owns the replica count, avoid having a separate manual process continuously overwrite its target. Establish one authoritative controller for each field.

### Diagnostic follow-up

A Deployment requests three replicas and reports three updated replicas, but only two are available. The new Pod is `Running` and fails its readiness probe. This is not evidence that the controller forgot the desired replica count: it created the Pod, but the readiness contract prevents it from counting as available. Inspect the Pod events, probe configuration, and application response for the endpoint, then compare the deployed template with the last known healthy release. Do not delete the Pod repeatedly; the ReplicaSet will recreate the same failing template. If the probe or application changed in the release, use the reviewed source manifest and the normal rollout or rollback process. Confirm a ready replica count and representative request after remediation.

:::predict The Deployment has three updated replicas but only two available; the third Pod is Running and fails readiness. What evidence should be checked before changing replica count?
Inspect Pod conditions, readiness events, probe path and port, application logs, and the changed template. The controller already created the desired Pod. Fix or roll back the evidenced readiness defect, then verify availability and an application request.
:::

:::warning Common pitfalls
- **Creating standalone Pods for a replicated service.** A Pod has no replacement controller. Define a Deployment when the service needs a maintained set of interchangeable replicas.
- **Using a selector that does not match template labels.** The ReplicaSet cannot adopt the intended Pods. Compare the selector and template labels before applying.
- **Treating `Running` as healthy.** A process can be running but not ready. Check readiness conditions and application behavior before declaring a rollout complete.
- **Changing the image tag without checking what it resolves to.** A mutable tag can point to different content later. Record the release artifact consistently and verify the image policy.
- **Deleting a failing Pod repeatedly.** A controller recreates it with the same configuration. Inspect events, logs, scheduling constraints, and probes to find the cause.
- **Rolling back without checking persistent data changes.** The prior application may not understand a newer schema. Verify compatibility and the recovery plan first.
:::

:::exam-lens Exam focus
- Distinguish a Pod's runtime role from the ReplicaSet's replica maintenance and the Deployment's rollout role.
- Read a manifest to identify replica count, selector, template labels, and container image.
- Explain why readiness affects whether a new replica is considered available for rollout.
- Choose controller inspection commands that reveal desired versus observed state.
- Recognize that deleting a controller-managed Pod does not change the desired replica count.
:::

## Summary

- A Deployment declares a Pod template and desired replica count.
- A ReplicaSet maintains Pods that match the Deployment's selector.
- Kubernetes controllers repeatedly reconcile observed state toward declared intent.
- Readiness, image availability, scheduling, and capacity affect rollout progress.
- A rollback changes workload intent but does not reverse database or external side effects.
- Use one authoritative workflow for replica count and other controller-managed fields.
