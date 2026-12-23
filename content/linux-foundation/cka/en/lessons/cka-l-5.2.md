---
id: cka-l-5.2
exam: cka
exam_version: "CKA Curriculum v1.37 competencies; exam environment Kubernetes v1.37"
objective_ids: [cka-5.2]
lang: en
title: "Troubleshooting cluster components: control plane health"
summary: "Check API server, scheduler, controller manager, and etcd health and localise component failures."
origin: ai-draft
sources:
  - url: https://v1-37.docs.kubernetes.io/docs/reference/using-api/health-checks/
    title: "Kubernetes API health endpoints (Kubernetes v1.37)"
    checked: 2026-12-23
    expect: ["readyz?verbose", "livez"]
  - url: https://v1-37.docs.kubernetes.io/docs/tasks/configure-pod-container/static-pod/
    title: "Create static Pods (Kubernetes v1.37)"
    checked: 2026-12-23
    expect: ["mirror Pod", "crictl ps"]
  - url: https://v1-37.docs.kubernetes.io/docs/tasks/debug/debug-cluster/
    title: "Troubleshooting Clusters (Kubernetes v1.37)"
    checked: 2026-12-23
    expect: ["kube-scheduler", "journalctl"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief A release is stalled before it reaches any worker
A reporting Deployment already has three old replicas serving traffic. Its replacement ReplicaSet has created new Pods, but they have not been assigned to nodes. Some operators can read other API objects while a colleague sees slow responses. Identify whether the failing path is the client connection, API readiness, scheduling, reconciliation, or the backing datastore. Record evidence before changing any control plane component.
:::

## Test the API entry point first

Check the current context and the exact symptom. A transport timeout, an authentication error, a forbidden response, and an API readiness failure give different leads. Use the same context as the failing command if it is the intended cluster. Compare responses from a second approved client when they disagree. An HTTP authorization error indicates that a server responded. It does not show that the API is ready to handle the intended operation with your account. Resolve the host or credentials through the normal authorized path.

The [Kubernetes API health reference](https://v1-37.docs.kubernetes.io/docs/reference/using-api/health-checks/) documents a liveness route and a readiness route. Liveness indicates whether the API server is in a state that may require restart. Readiness indicates whether the API server can currently receive traffic. Startup or a datastore dependency can stop readiness while the process remains live. Read the verbose output for the named failing check. Use the endpoint status for programmatic decisions since verbose check names and text are for diagnostics and can change.

```bash
kubectl config current-context
kubectl --request-timeout=8s get --raw='/livez'
kubectl --request-timeout=8s get --raw='/readyz?verbose'
kubectl --request-timeout=8s get nodes
```

These read-only commands adapt the vendor's authenticated `kubectl get --raw` example. Adjust the request deadline to the operating constraints in your environment. If the context uses a virtual endpoint serving multiple API instances, a successful request establishes health over the path taken by that request. It does not verify each backend. When investigating a partial failure, compare the health evidence per control plane instance through your provider or load balancer's supported diagnostics.

## Find the point where work stopped progressing

| What you can observe | Likely component to inspect | Evidence to collect |
|---|---|---|
| Client cannot open an API connection | Client configuration, endpoint, API server process or load balancer | Specific error, time, and server or provider health |
| Verbose readiness reports an etcd check failure | API server and datastore path | API server readiness and the etcd member's connectivity and health |
| New Pod objects exist without a node assignment | Scheduler or scheduling constraints | Pod events and scheduler availability |
| Workload specification is saved but expected child resources are missing | Reconciliation controller | Deployment or controller events and relevant component status |
| Assigned Pod fails once it reaches a node | Kubelet, runtime, volume, or node networking | Pod events and assigned node logs |

The Deployment controller observes a Deployment and coordinates ReplicaSets. The scheduler binds unscheduled Pods to feasible Nodes. Existing Pods can still serve while a component responsible for new work is temporarily unavailable. The stalled rollout creates evidence in both layers. If the ReplicaSet already created its Pods, inspect those Pods before assuming the Deployment controller never ran. A `FailedScheduling` event pointing to a missing usable node or insufficient requested memory is evidence that the scheduler evaluated the Pod. Compare one failing application with another authorized test workload before treating one placement constraint as a control plane outage.

When the terminal can still reach the API, read the workload state and a Pod that should already be assigned. Check `spec.nodeName`, Pod events, and which scheduler is referenced by the workload if the cluster uses more than one.

```bash
kubectl -n reports get deployments,replicasets,pods -o wide
kubectl -n reports describe pod report-worker-6f7d
kubectl -n kube-system get pods -o wide
```

Names in this example are for the incident ticket. Match the names to your environment before reading logs and select the component that corresponds to the evidence. In highly available setups, one scheduler or controller-manager instance normally owns the active leader Lease. Another component instance can appear Running while on standby. Check leadership evidence where the installation exposes it, and compare the health of the API and datastore. Do not equate any single component Pod's existence with overall progress.

The age of an event matters during a staggered rollout. A Pod created fifteen minutes before the symptom may show a successful assignment while its newer sibling is still unscheduled. Start with a Pod created after the incident began and record its owner, creation time, and node assignment. If it is scheduled and the kubelet reports a volume or image problem, follow that node or dependency. If there are no recent Pods at all for the new template, examine the Deployment and ReplicaSet status, their conditions, and relevant events before investigating the scheduler.

## Use node-local evidence when the Kubernetes API is unavailable

In installations that host control plane components as static Pods, the kubelet manages each component from its local configuration. Kubernetes displays mirror Pods when that kubelet can create them in the API. The mirror object gives visibility. Changes to the local manifest and runtime, rather than deleting the mirror object, determine the node's static Pod state. The [static Pod guide](https://v1-37.docs.kubernetes.io/docs/tasks/configure-pod-container/static-pod/#observe-static-pod-behavior) illustrates checking the actual containers on their owning node.

Where you have authorized access to a self-managed systemd host, inspect the kubelet log and ask the configured CRI endpoint for running and exited containers. On managed Kubernetes, use the provider's control plane logs and status path instead of assuming SSH access. The first example command below reads a bounded log window from a systemd-managed kubelet. The other uses the vendor's CRI list form.

```bash
sudo journalctl -u kubelet --since '15 minutes ago' --no-pager
sudo crictl ps -a
```

Check whether containers are repeatedly exiting and whether the name corresponds to the failing API, scheduler or controller. The static Pod documentation shows reading a selected container with `crictl logs`. Use the intended container ID from that node and compare its exit time with the incident. Capture only the evidence needed for diagnosis. If etcd readiness fails, verify the approved datastore runbook before any attempt to change membership or recover volumes. An API server's readiness failure supplies context about its dependency, not a basis for rebuilding the datastore.

## Verify the original operation through the recovered API path

Repeat the failing readiness check from the same authorized client and verify the original API operation type. If the request took several different backend paths before, verify that each configured backend that should receive traffic now passes its readiness probe. For the reporting release, the next observable outcomes are node assignment, Pod readiness and the Deployment rollout reaching its expected replica count. Check that the application's actual request succeeds and record timestamps for both the component fix and the workload's first healthy response. That sequence distinguishes restoring the API from restoring the end-to-end rollout.

:::exam-lens Tie each symptom to the responsible component
Use the API health endpoints, Pod placement and controller evidence to locate the failure. If the API is unreachable, use the supported node-local or managed control plane diagnostic path.
:::
