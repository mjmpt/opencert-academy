---
id: cnpe-l-007
exam: cnpe
exam_version: Current CNCF CNPE curriculum, unversioned
objective_ids:
- cnpe-1.3
lang: en
title: Set resource budgets for shared namespaces
summary: Use namespace quotas to bound aggregate consumption, protect cluster capacity, and diagnose rejected workloads.
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/concepts/policy/resource-quotas/
  title: Resource Quotas (Kubernetes)
  checked: '2026-12-13'
  expect:
  - resource quotas
  - quotas are a tool for administrators to address this concern
- url: https://kubernetes.io/docs/concepts/overview/working-with-objects/namespaces/
  title: Namespaces (Kubernetes)
  checked: '2026-12-13'
  expect:
  - namespaces are intended for use in environments with many users spread across multiple teams, or projects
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
A media company hosts six product teams on one Kubernetes cluster. A batch indexing job from one team consumed most of the schedulable CPU requests, and two unrelated deployments could not scale during a release. The platform group needs enforceable namespace budgets and a process that lets teams see their remaining capacity before submitting changes.
:::

## What you need to know

### Tenant boundaries and resource accounting

A namespace is a logical scope for namespaced objects. It helps organize teams and provides a place to attach policies and accounting, but it does not by itself create a hard security boundary or reserve physical nodes. Cluster-scoped objects, node capacity, network isolation, and authorization require their own controls. Treat the namespace as one layer in a tenant design, not as a miniature cluster.

A ResourceQuota limits aggregate consumption of selected resources in a namespace. For compute, an administrator can account for requested CPU and memory, or for limits, depending on the policy. Requests are scheduler inputs and represent the amount a workload asks the scheduler to place. Limits constrain resource use at runtime according to the resource's behavior. These measures answer different questions. A quota on requests controls the amount of capacity tenants can reserve; a quota on limits controls the sum of declared ceilings. Neither is a bill nor a promise that the cluster has that much free capacity.

Quotas can also constrain counts of objects such as Pods, Services, or persistent volume claims, and storage requests for supported resource types. A count quota can prevent an accidental controller from creating unbounded objects. It cannot determine whether those objects are useful or healthy. Quota design should follow the failure or fairness risk being controlled.

### Quota enforcement and workload admission

Quota enforcement happens when the API server evaluates object creation or updates that affect counted resources. If a request would exceed a hard quota, the API operation is rejected. Existing objects are not automatically deleted to make room. A controller may continue retrying a rejected creation, so the operational signal can appear as pending or unavailable replicas rather than a direct quota dashboard alarm.

For CPU and memory quotas, administrators should decide whether tenant workloads must specify requests and limits. Kubernetes documents that a quota for these resources can require the relevant values on incoming Pods. LimitRange can set defaults and per-container bounds; ResourceQuota controls namespace totals. Without an explicit policy, a tenant may submit a Pod that cannot be counted against the intended budget, or a default may assign a surprising request. Test the combination in a non-production namespace.

A quota is a cap on aggregate declared or counted usage. It does not choose which team gets priority once the cluster is congested. Scheduling uses requests and node capacity, while priority and preemption have separate behavior. Do not promise that a team can always use its entire quota. A high quota can still exceed current allocatable capacity if many teams use their allowances at once.

### Resource dimensions and object counts

A common design sets hard values for `requests.cpu`, `requests.memory`, `limits.cpu`, `limits.memory`, and a maximum number of Pods. Set only dimensions that match the operating contract. If requests are capped too tightly, teams cannot place legitimate workloads even when actual CPU usage is low. If only limits are capped, the scheduler may not have a useful reservation signal. If the Pod count cap is too low, a rollout surge can be blocked even though steady-state replicas fit.

Quotas apply to namespace totals, so rollout strategy matters. A Deployment can temporarily create extra Pods while replacing old ones. Budget for that temporary overlap or configure rollout behavior to remain within the intended ceiling. Review DaemonSets, Jobs, and platform agents that share the namespace because they consume the same accounting pool. A namespace owned by a tenant should not silently contain centrally managed workloads that take away the tenant's allowance.

### Visibility and ownership

A useful platform API exposes quota usage alongside the configured hard values. Teams need to know which resource dimension is close to its cap, whether the reading is current, and which objects contribute to it. A generic message such as “quota exceeded” is not enough for a developer to decide whether to reduce replicas, request an approved increase, or correct a missing request.

Set an owner and review cadence for each quota. A quota that is never revisited becomes either a production blocker or an ineffective ceiling. Use usage history and workload changes to decide whether to adjust it. Avoid automatically increasing quotas in response to every rejected request, since an application bug that creates objects repeatedly should be corrected rather than granted more capacity.

## How it works in practice

The platform team creates a budget for a new `catalog` namespace. The numbers below are an example policy, not universal sizing guidance. The team first checks cluster allocatable capacity and the service's observed usage. Then it applies a namespace quota and confirms that the intended workloads can be admitted.

```yaml
apiVersion: v1
kind: ResourceQuota
metadata:
  name: catalog-budget
  namespace: catalog
spec:
  hard:
    requests.cpu: "12"
    requests.memory: 24Gi
    limits.cpu: "20"
    limits.memory: 40Gi
    pods: "80"
```

The operator reviews the namespace and quota before a deployment window:

```sh
kubectl get resourcequota -n catalog
kubectl describe resourcequota catalog-budget -n catalog
kubectl get pods -n catalog --show-labels
```

Suppose the quota reports 11 of 12 CPU cores requested and the Deployment wants four more replicas, each requesting 500 millicores. The request would raise aggregate requests by 2 cores and exceed the cap. The API server rejects the additional Pod creation. The operator checks whether the planned replicas are required, whether stale workloads can be removed, and whether cluster capacity supports a carefully reviewed quota adjustment. If the workload does not declare CPU requests consistently, the team investigates admission requirements and defaults rather than assuming the quota is broken.

After a controlled change, the team checks the quota's `Used` and `Hard` values again, then checks Deployment availability. This separates object admission from application health. A successfully admitted Pod can still fail readiness, and a quota increase alone does not guarantee a node has room to schedule it.

### Decision table

| Control | What it constrains | Tenant question it answers | Operational limit |
|---|---|---|---|
| `requests.cpu` quota | Aggregate requested CPU | How much schedulable CPU can this namespace reserve? | Does not reserve a particular node |
| `limits.memory` quota | Aggregate declared memory limits | How large can total memory ceilings become? | Does not measure current working set |
| Pod count quota | Number of counted Pods | Can a controller create unbounded Pod objects? | Rollout overlap can use extra slots |
| Namespace boundary | Namespaced object scope | Where do names and quota accounting apply? | Does not isolate cluster-scoped resources or network traffic |

### Diagnostic follow-up: distinguish quota rejection from scheduling failure

A Deployment requests four additional replicas at 500 millicores each. The namespace already uses 11 of its 12 CPU cores, so the additional requests would exceed the quota by 1 core. The API server rejects Pod creation. This is an admission result, not a scheduler decision. First confirm that the reported quota and namespace are the intended ones, then check whether stale workloads can be removed or whether the service owner needs the extra replicas. Compare cluster allocatable capacity and the application's measured usage before proposing a quota change.

If the API admits a Pod but it remains Pending, quota is no longer the immediate blocker. Read its scheduler events and compare requests with allocatable resources on eligible nodes, plus selectors, taints, affinity, topology, and storage constraints. A quota increase does not reserve a node or guarantee scheduling. Record the admission result separately from Pod readiness and application health.

:::predict The API server rejects four additional replicas because aggregate CPU requests would exceed the namespace quota. What should be confirmed before changing the quota, and what would an increased quota still not guarantee?
Confirm the namespace and quota, ownership and need for the replicas, cluster capacity, and measured workload behavior. A larger quota permits the declared aggregate request but does not reserve a node or guarantee that Pods can be scheduled.
:::

```oca-lab
{
  "id": "cnpe-l-007-quota-admission-review",
  "type": "branch",
  "title": "Review a quota rejection",
  "prompt": "Separate API admission from node scheduling before changing a namespace budget.",
  "trademark": "Illustrative Kubernetes administration exercise based on Kubernetes documentation. OpenCert Academy is independent of the Kubernetes project.",
  "start": "quota",
  "nodes": {
    "quota": {
      "prompt": "The namespace uses 11 of 12 CPU cores in requests. A Deployment asks for four more replicas at 500 millicores each, and Pod creation is rejected. What should be checked first?",
      "choices": [
        {"label": "Increase every namespace quota so the Deployment can proceed.", "verdict": "avoid", "outcome": "The change exceeds the documented workload need and skips capacity review.", "explain": "Confirm the namespace, quota, owner need, measured behavior, and cluster capacity before proposing a scoped budget change."},
        {"label": "Check the intended quota and namespace, replica need, existing requests, and cluster allocatable capacity with the owner.", "verdict": "best", "outcome": "The admission rejection is reviewed as a quota and ownership decision.", "explain": "Four replicas at 500 millicores add 2 CPU cores to an aggregate request already at 11 of 12. A quota change needs a reviewed capacity and ownership basis.", "next": "placement"},
        {"label": "Drain a worker because a quota rejection means no node is available.", "verdict": "avoid", "outcome": "The response confuses API admission with scheduler placement.", "explain": "The API server rejected Pod creation against the namespace quota. No Pod reached the scheduler in this event."}
      ]
    },
    "placement": {
      "prompt": "The owner approves a scoped quota increase, and the Pod is now admitted but remains Pending. What should be investigated next?",
      "choices": [
        {"label": "Assume the quota is still too low and keep increasing it.", "verdict": "avoid", "outcome": "The new symptom is a scheduling issue, not another admission rejection.", "explain": "Quota permits aggregate requests; it does not provide free capacity on eligible nodes."},
        {"label": "Delete the Pod repeatedly until it lands on a node.", "verdict": "avoid", "outcome": "Repeated recreation does not identify the placement constraint.", "explain": "Read the Pod events and inspect eligible capacity, selectors, taints, affinity, topology, and storage constraints."},
        {"label": "Read scheduler events and compare requests with allocatable capacity and placement constraints.", "verdict": "best", "outcome": "The operator investigates the separate scheduling boundary.", "explain": "A Pod can pass quota admission and still be unschedulable. Diagnose the reported node-fit or constraint reason before another change."}
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Treating a namespace as complete isolation.** Add authorization, network, and cluster-scoped controls where the threat model needs them.
- **Setting a quota without checking requests.** Verify that workloads declare the resources the budget counts and that defaults are intentional.
- **Assuming the cap is reserved capacity.** Compare all tenant budgets with allocatable cluster capacity and actual demand.
- **Forgetting rollout overlap.** Include surge Pods and batch jobs in the operating calculation.
- **Raising a quota on every rejection.** Inspect usage and the requesting controller first, then approve a change against capacity.
:::

:::exam-lens Exam focus
- Distinguish namespace organization from stronger isolation controls.
- Choose quota dimensions that match the intended fairness or safety control.
- Explain why an over-quota object request is rejected without evicting existing Pods.
- Interpret `Used` and `Hard` values as accounting, not as a capacity reservation.
:::

## Summary

- ResourceQuota bounds aggregate counted use inside a namespace.
- Requests, limits, storage, and object counts represent different resource dimensions.
- A quota rejection affects admission; it does not evict existing workloads.
- Namespaces help scope names and accounting, but need complementary tenant controls.
- Budget for temporary rollout and batch demand, then review observed usage regularly.
