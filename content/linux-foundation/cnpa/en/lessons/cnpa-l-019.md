---
id: cnpa-l-019
exam: cnpa
exam_version: Current CNCF CNPA curriculum, unversioned
objective_ids:
- cnpa-4.1
lang: en
title: Reconcile declared state with observed state
summary: Trace a controller loop from an API object through observation, comparison, and corrective action.
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/concepts/architecture/controller/
  title: Kubernetes Controllers
  checked: '2026-12-13'
  expect:
  - control loop
  - desired state
- url: https://kubernetes.io/docs/concepts/overview/working-with-objects/
  title: Kubernetes Objects
  checked: '2026-12-13'
  expect:
  - actual state to match the desired state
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

A regional retailer reports that an application deployment has two ready replicas when its release request specifies four. The platform team finds that a node was drained during maintenance, and one replacement Pod is still pending. The operator must explain how Kubernetes responds and distinguish a reconciliation delay from a failed declaration.

## What you need to know

### Desired state and observed state

Kubernetes objects are declarations stored through the API. A Deployment specification can request a replica count and a Pod template. Its status reports observations about the object. The control plane and its controllers use those declarations to manage actual cluster state toward the requested state. The distinction matters during incidents: a specification describes intent, while status and related objects show what the system currently observes.

Reconciliation is a repeated process, not a single command that guarantees immediate completion. A controller observes objects, compares relevant current conditions with desired conditions, and takes actions that move the system closer to the declaration. It may create or update dependent objects, then observe again. If a node lacks capacity, the request remains visible but the controller cannot make a Pod run there. The system can keep retrying while the underlying constraint remains.

### Controllers watch resources and act

A controller is a control loop associated with resources. It may use one resource as desired state and manage another kind to make that state happen. For example, a Deployment controller handles a Deployment and creates or updates ReplicaSets; a ReplicaSet controller maintains matching Pods. This layering divides responsibilities. The operator should inspect the chain rather than assume that one object directly performs every action.

Controllers generally react to changes they observe through the Kubernetes API and also perform ongoing checks. An event or watch notification can prompt work, but it is not the durable source of truth. If a notification is missed or processing is delayed, the controller can observe the current object again and continue. This is why reconciliation is often described as level-based: the important question is what state exists now, not merely which event occurred earlier.

The loop is asynchronous. A successful API write means the API server accepted the object, not that every requested workload is ready. Readiness depends on scheduling, image retrieval, startup, probes, storage, network policy, and application behavior. A platform API should communicate this difference clearly. Callers need an accepted declaration and observable progress, not a promise that every external condition has already converged.

### Reconciliation does not mean blind overwriting

Controllers act within their ownership and permissions. A Deployment controller manages ReplicaSets for its Deployment; it does not repair arbitrary node configuration. Another controller may own nodes or storage. When a resource is changed by a user, an admission policy, or another controller, the responsible controller evaluates the resulting current state. Competing controllers that attempt to own the same field can cause repeated changes and confusing status.

Many controllers are designed to tolerate repeated evaluation. The same desired state may be reconciled more than once, and transient errors can cause retries. A controller should therefore make actions safe to repeat and avoid assuming that one invocation runs exactly once. Operators should still review logs and status for persistent errors, such as a missing image, authorization failure, or unavailable external API.

Reconciliation is also not a universal repair mechanism. If the declared template requests an invalid image or impossible resource allocation, the controller may faithfully keep trying while the workload remains unavailable. The right remediation may be to correct the desired state or remove an environmental constraint, not repeatedly restart the controller. Status conditions and events help identify which boundary is blocking progress.

### Inspect the chain of evidence

Start with the object's specification and status. Then follow owner references and labels to the dependent objects, such as ReplicaSets and Pods. Compare the number requested with the number created, scheduled, and ready. Events can explain recent failures, while controller logs can expose repeated API or provider errors. A single status field rarely explains the entire path.

For example, four desired replicas with only three created suggests an issue in the controller or its ability to create objects. Four created Pods with one pending suggests scheduling or resource constraints. Four running Pods with only three ready points toward startup or readiness behavior. These are diagnostic clues, not absolute diagnoses; inspect the related conditions and events before changing configuration.

The API server stores and serves objects, while controllers implement much of the behavior that moves related resources toward desired state. The API server accepting a request does not itself imply that a controller has completed downstream work. This separation is central to reading a Kubernetes incident correctly.

## How it works in practice

The on-call engineer checks a Deployment after a node maintenance window. The declaration asks for four replicas. The following commands show the parent object's summary and the Pods that belong to its workload:

```shell
kubectl get deployment checkout -n retail
kubectl describe deployment checkout -n retail
kubectl get pods -n retail -l app=checkout -o wide
kubectl get events -n retail --sort-by=.metadata.creationTimestamp
```

Suppose the Deployment reports four desired and three available replicas. The Pod listing shows three ready Pods and one pending Pod. The latest event says the scheduler cannot place the pending Pod because no node has enough requested CPU. This points to a capacity constraint rather than an incorrect replica count. The team checks node allocatable capacity and the Pod's requests before changing the deployment or scaling the cluster.

The controller loop can be represented as:

```text
read Deployment and related objects
compare requested replicas with current ReplicaSet and Pod state
create or update dependent objects when needed
observe the result and publish status
retry or wait for another change when progress is blocked
```

The operator then checks the Pod's owner and events. If it is owned by the expected ReplicaSet, the chain is working up to scheduling. After capacity is restored, the scheduler can bind the Pod to a node. The kubelet starts its containers and reports readiness through the control plane. The Deployment's available count can then move toward four. The operator watches that progression rather than manually creating an unrelated Pod, which would not be part of the controller's desired replica set.

## Comparison

| Observation | Likely boundary to inspect | Evidence to collect |
|---|---|---|
| Fewer Pods created than requested | Workload controller or API admission | Deployment events, ReplicaSet count, controller errors |
| Pod exists but remains pending | Scheduler, capacity, constraints, or storage | Pod events, requests, node capacity, volume events |
| Pod runs but is not ready | Container startup or readiness behavior | Container state, probe events, application logs |
| Desired state changes back repeatedly | Multiple writers or an upstream source | Audit trail, GitOps controller, field ownership |

This table narrows the next investigation step. It does not replace checking the actual status and event text. Once a cause is found, make the smallest correction at the owning boundary and confirm that the relevant controller observes and converges on it.

## Common pitfalls

- Treating an accepted API request as proof that the workload is ready. Check status and the dependent objects because reconciliation is asynchronous.
- Creating a Pod manually to fill a replica gap. It may not be owned by the expected ReplicaSet and will not correct the Deployment's control loop.
- Reading only the event stream. Events are useful clues, but compare them with current specifications, status, and object ownership.
- Repeatedly restarting a controller when a resource request cannot fit. Resolve the constraint or adjust the intended request after review.
- Assuming every controller owns every related field. Identify which controller or team is authoritative before editing a field that another reconciler manages.

## Exam focus

- Explain that controllers repeatedly compare observed state with declared desired state and act toward convergence.
- Distinguish an API object being accepted from its dependent workload becoming ready.
- Trace a workload through the responsible controllers and related resource kinds.
- Use status, events, and dependent objects to locate a blocked stage in reconciliation.

## Summary

- Kubernetes declarations express desired state; status and related objects expose observations.
- Controllers reconcile resources through asynchronous control loops.
- A controller may manage different resource kinds from the one expressing intent.
- Capacity, invalid configuration, or external dependencies can block convergence.
- Diagnose the relevant boundary before changing desired state or restarting components.
