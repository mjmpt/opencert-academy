---
id: kcn-l-fund-1
exam: kcna
exam_version: Updated KCNA domains and competencies, effective no earlier than 2025-11-24
objective_ids:
- kcn-fund-1
lang: en
title: Kubernetes objects describe desired application state
summary: A Deployment’s replica count is requested state, while its status is evidence
  of controller progress.
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/concepts/overview/working-with-objects/
  title: Working with Kubernetes Objects
  checked: '2026-12-12'
  expect:
  - Kubernetes objects
  - desired state
  - spec
- url: https://kubernetes.io/docs/concepts/overview/what-is-kubernetes/
  title: What is Kubernetes?
  checked: '2026-12-12'
  expect:
  - Kubernetes is a
  - declarative configuration
  - declarative configuration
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
A regional health provider is moving appointment services from manually managed virtual machines to Kubernetes. During the first deployment, an operator changes a running Pod by hand, but the next rollout replaces it and the repair disappears. The platform team needs a reliable way to describe what should run and understand which Kubernetes component keeps that state converged.
:::

## What you need to know


### Objects are the API’s durable vocabulary

Kubernetes objects are persistent records of intent and current state. A Pod, Service, Deployment, Namespace, and ConfigMap each has a defined kind and fields accepted by the API. The API server validates requests and stores accepted objects. Controllers observe those records and take action to make actual cluster state match the requested state. The object is therefore more than a command result. It is the shared record that operators, controllers, and clients can read.

Most object descriptions have metadata and a specification. Metadata identifies and organizes an object. The spec expresses desired state for that kind. Status, when provided by the API, reports observed state. For a Deployment, replicas in spec is the requested number, while status reports how many replicas the controller has observed as available or ready. A mismatch is operationally useful evidence: it tells you convergence is incomplete, not that the API forgot the request.

A manifest is a serialized object description, commonly YAML. `apiVersion` selects the API group and version, `kind` selects the resource type, `metadata` names and scopes it, and `spec` carries kind-specific settings. The API server remains the authority on whether the schema and referenced resources are accepted. A file can be syntactically valid YAML and still fail API validation or express a workload that cannot become ready.

Labels and annotations both attach metadata, but serve different purposes. Labels are queryable and are commonly used by selectors to associate objects. Annotations hold extra non-identifying data for tools or people. A Service selector matching Pod labels is a live relationship, not a reference to a Deployment name. If the labels do not match, the Service can exist successfully while routing to no Pods.

### A controller reconciles a declaration

A controller repeatedly compares observed state with an object’s desired state and performs actions to reduce the difference. A Deployment controller manages ReplicaSets, and a ReplicaSet controller maintains the requested Pod count. This division lets a Deployment express rollout intent while lower-level controllers handle replica creation. The operator normally changes the Deployment rather than editing a generated Pod, because the controller will recreate managed Pods from the parent template.

Reconciliation is asynchronous. A successful `kubectl apply` means the API accepted the request. It does not mean an image was pulled, a process started, a readiness probe passed, or traffic reached the new Pod. The object may pass through several states while controllers and kubelets act. Check the relevant status and events after a write. For a Deployment, inspect rollout status and the Pods it owns. For a Service, inspect EndpointSlices or endpoints and test name resolution from an appropriate client.

Declarative management records a desired configuration and asks Kubernetes to make it true. Imperative commands can create or modify objects too, and are useful for short investigations or generated manifests. The distinction is operational: a written declaration can be reviewed, diffed, stored with application code, and applied repeatedly. A one-off command may leave no durable explanation of why the running state differs from the intended state. Teams often generate an imperative starting point, inspect it, and then manage the resulting manifest declaratively.

`kubectl apply` creates or updates resources from a file. `kubectl diff` previews differences against the live object where supported by the client and configuration. `kubectl get -o yaml` shows the object as stored, including defaults and status. These views answer different questions. The local manifest is what you propose, the live spec is what the API holds, and status is what controllers report they have observed.

### Names, namespaces, labels, and selectors

A name identifies an object within its scope. Namespaced objects with the same name can exist in different namespaces, while cluster-scoped resources such as Nodes are not placed inside a namespace. A namespace provides a partition for namespaced resources and a useful boundary for organization and policy. It does not by itself guarantee network isolation or prevent access. Access controls and network policy need their own configuration.

Labels make sets of objects addressable. A Deployment’s Pod template labels are copied onto Pods, and a Service selector can select the resulting Pods. Labels should describe stable attributes such as app name and component. Avoid using labels as a place for secrets or long descriptions. An annotation is a better place for non-selector metadata, such as a change ticket reference.

A selector is an executable relationship. If an operator changes `app: booking` to `app: appointments` on a Pod template but does not update a Service selector, the Deployment may be healthy while the Service has no backends. Before changing labels, inspect all consumers. `kubectl get pods --show-labels` and `kubectl get service -o yaml` reveal the two sides. `kubectl get endpointslice -l kubernetes.io/service-name=booking` shows whether endpoint discovery found matching backends.

Object references can also connect resources, such as a Pod using a ConfigMap or a Deployment’s selector identifying its ReplicaSets. A reference does not generally copy the referenced data. If a referenced ConfigMap key is missing, a Pod can fail to start even though both objects exist. Diagnose relationships by following the reference from the consumer and checking the referenced object in the same namespace.

### Why this matters during change control

For the health provider, the correct source of truth is the versioned Deployment manifest. The on-call operator should not patch an owned Pod as the final repair. A direct patch to a managed Pod either fails for immutable fields or gets overwritten when its owner replaces the Pod. Instead, update the Pod template in the Deployment, review the diff, and observe rollout. That sequence leaves an auditable record and lets the controller perform the replacement.

Before a change, identify the object kind and its owner. `kubectl get pod appointment-api-... -n production -o yaml` includes owner references when present. `kubectl describe` adds events and a readable summary. Then inspect the owning Deployment and its template. If the Pod is created directly without a higher-level controller, document that fact because deleting it will not cause a replacement. This ownership check prevents a common incident response mistake: changing a child while the parent keeps recreating the old configuration.

After applying, verify the desired and observed values separately. A Deployment can report the intended replica count while its available count remains lower. The Pods may be pending due to scheduling, image pull failures, or missing configuration. Read events and Pod conditions before making a second change. Repeatedly applying a manifest without understanding the failed condition adds noise and can hide the original cause.

A reviewed manifest also supports rollback planning. Keep the prior known-good version or use the Deployment’s rollout history for a controlled rollback. Rollback is not a substitute for checking why the new revision failed. If the underlying ConfigMap or image tag remains broken, simply creating another revision can reproduce the outage. Record the exact revision and evidence in the change ticket.

## How it works in practice

For a service change ticket, the team owns a Deployment with three replicas in namespace `clinic-prod`. The manifest below defines the workload and a Service that selects its Pods. The image tag is fixed for review, and labels are repeated consistently in the Pod template and Service selector.

```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: appointment-api
  namespace: clinic-prod
spec:
  replicas: 3
  selector:
    matchLabels:
      app: appointment-api
  template:
    metadata:
      labels:
        app: appointment-api
    spec:
      containers:
        - name: api
          image: registry.example.org/clinic/appointment-api:2.4.1
          ports:
            - containerPort: 8080
---
apiVersion: v1
kind: Service
metadata:
  name: appointment-api
  namespace: clinic-prod
spec:
  selector:
    app: appointment-api
  ports:
    - name: http
      port: 80
      targetPort: 8080
```

First validate the file shape locally, then ask the API server to preview and apply it. The commands below use the same namespace so the resources and selector relationship are easy to inspect.

```bash
kubectl diff -f appointment-api.yaml
kubectl apply -f appointment-api.yaml
kubectl rollout status deployment/appointment-api -n clinic-prod
kubectl get deployment,pods,service -n clinic-prod -l app=appointment-api
kubectl get endpointslice -n clinic-prod -l kubernetes.io/service-name=appointment-api
kubectl get deployment appointment-api -n clinic-prod -o yaml
```

The Service is expected to route to selected Pods only after endpoints are discovered. If the endpoint list is empty, compare the selector to labels on ready Pods before changing ports. A matching selector establishes membership; port settings control where selected traffic is sent. The deployment rollout status checks the controller’s progress, while the EndpointSlice check tests service discovery output. Both are needed to distinguish a running application from a reachable one.

## Comparison

| Item | What it records | How to verify |
|---|---|---|
| Manifest | Proposed object configuration | Review file and `kubectl diff` |
| Live spec | Accepted desired fields | `kubectl get ... -o yaml` |
| Status | Controller-observed progress | `kubectl get` and rollout status |
| Labels | Queryable object attributes | `kubectl get --show-labels` |
| Selector | Membership rule between objects | Compare selector and labels, then inspect endpoints |

:::warning Common pitfalls
- **Editing a controller-owned Pod as the final fix.** Change the owning workload template instead.
- **Treating API acceptance as readiness.** Check conditions, rollout status, and events.
- **Assuming a namespace provides network or access isolation by itself.** Configure the relevant policies separately.
- **Changing labels without checking selectors.** Inspect Services and other consumers before rollout.
- **Confusing annotations with labels.** Selectors match labels, not arbitrary annotation values.
:::

:::predict The appointment platform’s live Pod was edited by hand, but a later reconciliation restored the image recorded in the Deployment template. The ticket also shows the desired replica count is three while only two Pods are Ready. What should the operator treat as desired state, and what evidence is still needed before calling the rollout healthy?
Treat the Deployment’s declared template and replica setting as desired state, then compare them with the live Deployment, ReplicaSet, Pod conditions, and rollout status. The manual Pod edit changed an instance, not the controller’s durable template, so reconciliation replaced that change. A desired count of three does not prove three usable replicas. Inspect why the third is not Ready and confirm the controller has observed the intended revision before reporting success.
:::

```oca-lab
{
  "id": "kcna-fund1-appointment-state-branch",
  "type": "branch",
  "title": "Trace the appointment deployment state",
  "prompt": "Distinguish a hand-edited instance from controller intent, then verify rollout progress.",
  "start": "template",
  "nodes": {
    "template": {
      "prompt": "A hand-edited Pod image reverted after reconciliation. Which record should be changed to make the intended image durable?",
      "choices": [
        {
          "label": "Review and update the Deployment template through the approved declarative change, then observe its rollout.",
          "verdict": "best",
          "next": "health",
          "outcome": "The durable workload specification becomes the change target",
          "explain": "The controller creates Pods from the Deployment template. Editing one Pod does not update that desired template and can be lost when the Pod is replaced."
        },
        {
          "label": "Edit each current Pod again and rely on those instance changes to survive reconciliation.",
          "verdict": "avoid",
          "outcome": "Instance edits remain vulnerable to replacement",
          "explain": "Managed Pods can be recreated from the controller specification. A repeated manual edit does not establish durable desired state."
        }
      ]
    },
    "health": {
      "prompt": "The Deployment requests three replicas but only two are Ready. What evidence is needed before reporting a healthy rollout?",
      "choices": [
        {
          "label": "Inspect rollout status, the current ReplicaSet, all Pod conditions and events, and the intended revision until three replicas are Ready.",
          "verdict": "best",
          "outcome": "Reported health is based on observed controller progress",
          "explain": "The requested count is desired state. Pod readiness and revision status show whether the controller has reached it and where progress is blocked."
        },
        {
          "label": "Report success because the Deployment spec contains replicas set to three.",
          "verdict": "avoid",
          "outcome": "Requested state is mistaken for observed health",
          "explain": "A spec records intent, while status and Pod conditions record observed progress. Two Ready replicas do not satisfy the requested three."
        }
      ]
    }
  }
}
```

:::exam-lens Exam focus
- Explain spec, status, metadata, and the controller reconciliation loop.
- Choose declarative manifests when changes need review and repeatability.
- Trace ownership before editing or deleting a Pod.
- Use labels and selectors to explain object relationships and service backends.
:::

## Summary

- A Deployment’s replica count is requested state, while its status is evidence of controller progress.
- A Service selecting no Pods can be valid API state and still fail the application path.
- A repeatable change includes a reviewed manifest and a post-apply check of observed state.
- Object ownership tells you which resource should receive a durable workload change.
