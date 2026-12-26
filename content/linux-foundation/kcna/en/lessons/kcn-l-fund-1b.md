---
id: kcn-l-fund-1b
exam: kcna
exam_version: Updated KCNA domains and competencies, effective no earlier than 2025-11-24
objective_ids:
- kcn-fund-1
lang: en
title: Kubernetes architecture and component responsibilities
summary: The scheduler assigns a Pod to a node; the kubelet on that node manages its
  containers.
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/concepts/overview/components/
  title: Kubernetes Components
  checked: '2026-12-12'
  expect:
  - Control Plane Components
  - Node Components
  - kubelet
- url: https://kubernetes.io/docs/concepts/overview/what-is-kubernetes/
  title: What is Kubernetes?
  checked: '2026-12-12'
  expect:
  - control plane
  - worker nodes
  - container runtime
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
A media company reports that new Pods stay Pending after a node maintenance window. The application team suspects its container image, while the infrastructure team sees a healthy API server. The incident lead needs a component map that separates API acceptance, scheduling, node execution, and network or storage behavior before assigning the next diagnostic step.
:::

## What you need to know


### The control plane coordinates the cluster

The Kubernetes control plane exposes and coordinates the cluster API. The API server is the front door for Kubernetes API requests. It authenticates and authorizes callers, validates objects, and serves the API. Controllers watch API state and reconcile resources. The scheduler selects a suitable node for Pods that have not yet been assigned. These components have separate responsibilities, so a response from one does not prove that the others completed their work.

The backing store holds cluster state used by the API server. In a self-managed cluster, etcd is the consistent, highly available key-value store used by Kubernetes. Managed Kubernetes services may operate this layer for the customer, but the logical role remains: accepted object state must be stored and made available to control-plane components. The exam expects the function of a component, not a particular cloud provider’s service branding.

The scheduler watches for Pods that lack a node assignment, evaluates resource requests and constraints, and binds a Pod to a suitable node. A Pending Pod may therefore indicate no eligible node, insufficient requested CPU or memory, a taint without a matching toleration, affinity constraints, or storage constraints. The scheduler does not pull the image or start the container. Those are node-side tasks after assignment.

Controllers are control loops, not a single central process that manually handles each object. A controller observes desired state and current state, then takes actions to narrow the gap. A Deployment controller creates or updates ReplicaSets; a ReplicaSet controller maintains Pods. Seeing a ReplicaSet exist does not mean the node has started its Pods. Each stage has its own observable object status and events.

### Nodes execute assigned workloads

A node is a machine that runs Pods. The kubelet on the node communicates with the API server and makes sure containers described by assigned Pods are running and healthy according to the Pod specification. The container runtime pulls and starts containers. Kubernetes uses the Container Runtime Interface (CRI) to integrate with compatible runtimes. The kubelet is not the scheduler; it receives work for a node and manages the local Pod lifecycle.

The network proxy component, commonly kube-proxy depending on cluster implementation, maintains network rules for Service traffic. Some clusters implement Service routing with other components. Do not infer that a Service has healthy backends merely because a proxy process exists. Service endpoint selection, network implementation, DNS, and application listening behavior are distinct checks.

A node can be Ready while a particular Pod cannot run. Ready communicates a node condition, not that every image, volume, or application is healthy. Conversely, a scheduler may assign a Pod to a node and then the kubelet can report image pull or volume mount errors. Read Pod conditions and events to determine the boundary where progress stopped.

The container runtime runs containers; Kubernetes schedules and manages Pods. A container is not the scheduling unit. Kubernetes assigns Pods to nodes, and a Pod can contain one or more tightly coupled containers that share networking and selected volumes. This distinction helps explain why commands and status generally refer to Pods even when the immediate symptom is a container process.

### Follow the request path by evidence

A user submits a manifest through kubectl. The client sends an API request to the API server, which validates and persists the object. Controllers observe changes and create dependent objects. The scheduler assigns eligible Pods. The kubelet on the selected node asks the runtime to create containers and reports status. Networking and storage components then provide the configured data path and mounts. The precise implementation varies, but these responsibilities provide a useful diagnostic sequence.

For an unscheduled Pod, inspect its `spec.nodeName`, Pod conditions, and events. If no node is assigned, look at scheduler events and node capacity or constraints. If a node is assigned, inspect kubelet-related events and container state. `kubectl describe pod` gives events associated with the Pod. `kubectl get nodes` shows node conditions and allocatable resources, while `kubectl describe node` exposes taints, capacity, and recent events. These read operations do not alter the incident.

Control-plane components may be deployed as static Pods in kubeadm-based clusters, but that is an implementation detail of a deployment approach, not the definition of the components. A managed service can hide host access while exposing the same Kubernetes API concepts. KCNA focuses on architectural roles and interactions rather than assuming a single installation layout.

The API server is the supported interface for cluster state. Directly editing etcd data or changing node files is not a normal response to an application scheduling incident. Those actions bypass validation and controller expectations. Start from the API objects and events, then involve the team responsible for the component indicated by evidence.

### Observability and component boundaries

Events provide a time-ordered account of notable object transitions, but they are not a permanent application log store. Pod logs report container output and help diagnose process-level faults. Metrics describe numeric behavior over time, such as resource use or request rates. A good incident investigation selects the signal that matches the suspected layer. Scheduler events answer why placement failed; container logs do not explain why a Pod never reached a node.

A healthy control plane can coexist with a broken data plane. API reads may work while a node network path, DNS lookup, or volume mount fails. Likewise, an application can serve traffic while a controller has not yet reached the desired replica count. Separate control-plane coordination from workload execution and user-visible service behavior.

Use a layered check. Confirm the object exists and is accepted. Confirm a controller created the expected child object. Confirm the Pod was scheduled. Confirm the kubelet and runtime started containers. Confirm readiness and service endpoints. Finally, test the actual application path from a relevant client. Each result narrows the failure boundary and prevents an unrelated component from receiving a speculative change.

In the media incident, the initial symptom is Pending rather than CrashLoopBackOff. That points first toward scheduling and prerequisites, not application code. If events later report image pull backoff, responsibility moves to registry connectivity, credentials, or image naming. Evidence changes the hypothesis; the initial status is a clue, not a complete diagnosis.

## How it works in practice

The on-call engineer inspects the exact Pod before paging the application developer. The namespace and name below are examples; substitute values from the incident ticket. `describe` provides events, and the node inspection helps distinguish placement constraints from node health.

```bash
kubectl get pod transcoder-7f6d8d9c9b-k2m4p -n media-prod -o wide
kubectl describe pod transcoder-7f6d8d9c9b-k2m4p -n media-prod
kubectl get nodes
kubectl describe node worker-03
kubectl get events -n media-prod --sort-by=.metadata.creationTimestamp
```

If `spec.nodeName` is empty and events show no eligible nodes, compare Pod requests and scheduling constraints with node allocatable values and taints. If a node is assigned but the container has not started, inspect image and volume events. If the container runs but is unready, inspect readiness conditions and application logs. Do not restart the API server because one workload cannot schedule; the successful API read already shows that a narrower investigation is warranted.

| Symptom boundary | Likely component area | First useful evidence |
|---|---|---|
| Object rejected | API server request path | kubectl error and schema |
| Pod has no node | Scheduler and constraints | Pod events, requests, taints |
| Pod assigned, container absent | Kubelet, runtime, image or volume | Pod events and container state |
| Pod ready, no Service endpoints | Labels, readiness, endpoint controller | Pod labels and EndpointSlices |
| API reads fail across cluster | API server or backing control plane | API error and cluster health signals |

## Comparison

| Component | Main responsibility | Does not establish |
|---|---|---|
| API server | Kubernetes API validation and access | That a workload is running |
| Controller manager | Reconciliation of watched resources | That a Pod has a node |
| Scheduler | Assigning eligible Pods to nodes | That the container image starts |
| kubelet | Managing Pods assigned to its node | That all cluster Services route correctly |
| Container runtime | Creating and running containers | Kubernetes desired state by itself |
| etcd | Persisting cluster state in self-managed control planes | Application health |

:::warning Common pitfalls
- **Treating API server health as proof that workloads are healthy.** Follow the request through each layer.
- **Asking the scheduler to fix a Pod already assigned to a node.** Read node-side events instead.
- **Blaming the runtime for a Pod with no node assignment.** Placement occurs first.
- **Assuming every Kubernetes cluster uses kube-proxy in the same way.** Learn the Service function and verify the implementation.
- **Using application logs to explain an object that was never scheduled.** Start with events and conditions.
:::

:::predict After node maintenance, new media Pods remain Pending. The API server accepts the Deployment, and the scheduler event says no node satisfies the requested CPU and memory. The image team reports that the tag exists. Which component’s decision best explains the evidence, and what should be checked next?
The scheduler’s placement decision best matches the event: the Pod has not been assigned because eligible node capacity does not satisfy its requests. An accepted API object shows that the API server stored the request, while the confirmed image tag does not resolve a scheduling constraint. Review requests, node allocatable resources, taints, and placement rules with the infrastructure team. Image retrieval belongs to node startup after placement, so changing the tag is not supported by this evidence.
:::

:::exam-lens Exam focus
- Identify the API server, scheduler, controllers, etcd, kubelet, and runtime roles.
- Trace how a Pod moves from accepted object to scheduled and running workload.
- Match Pending, image, mount, and readiness symptoms to the relevant layer.
- Distinguish control plane coordination from node execution and application behavior.
:::

## Summary

- The scheduler assigns a Pod to a node; the kubelet on that node manages its containers.
- API acceptance, scheduling, container start, readiness, and traffic are separate milestones.
- Component names can vary in deployment, while their Kubernetes responsibilities remain recognizable.
- Events and conditions are useful for locating the first failed transition.
