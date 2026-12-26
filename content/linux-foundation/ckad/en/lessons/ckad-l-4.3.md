---
id: ckad-l-4.3
exam: ckad
exam_version: CKAD curriculum v1.37; exam environment Kubernetes v1.37
objective_ids:
- ckad-4.3
lang: en
title: Requests, limits, and namespace quotas
summary: Distinguish container resource settings from namespace quota admission and
  node scheduling.
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/concepts/policy/resource-quotas/
  title: Resource Quotas
  checked: '2026-12-12'
  expect:
  - Resource quotas are a tool for administrators
  - provides constraints that limit aggregate resource consumption per namespace
- url: https://kubernetes.io/docs/concepts/configuration/manage-resources-containers/
  title: Resource Management for Pods and Containers
  checked: '2026-12-12'
  expect:
  - the kube-scheduler uses this information to decide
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
A regional retailer runs separate development teams in one Kubernetes namespace while a migration is underway. A batch of new Pods remains Pending, and the namespace team also reports that their deployment pipeline cannot create another Service. The platform engineer must distinguish per-container resource requests and limits from namespace-wide quotas before changing manifests or cluster capacity.
:::

## What you need to know

### Three controls answer three different questions

A request describes the amount of a resource that a container asks the scheduler to reserve when placing its Pod. A CPU or memory limit describes the maximum resource use enforced for that container. A ResourceQuota constrains aggregate consumption or object counts in a namespace. These controls operate at different scopes. Changing one does not automatically change the others.

For scheduling, Kubernetes considers requests from the containers in a Pod. A Pod whose requested resources cannot fit on any eligible node can remain Pending even when its current usage would be low. The scheduler does not promise to place the Pod based on an estimate of its future behavior. A low CPU request may permit dense placement, but a very high memory request can still prevent placement on nodes with insufficient allocatable memory.

A limit is about runtime use. CPU limits are enforced through throttling when a container tries to exceed its allowance. A memory limit is enforced reactively: if the container exceeds it and the node cannot reclaim enough memory, the container can be terminated for exceeding memory. A limit is not a reservation. A container can have room under its limit while scheduling still fails because its request cannot fit.

A namespace quota is an aggregate policy. It can constrain requested or limited CPU and memory, and it can constrain counts of objects such as Pods, Services, or persistent volume claims. A quota does not reserve a fixed slice of a particular node for a team. It controls what can be admitted in the namespace, not where admitted Pods will run.

### Quota admission and resource declarations

When a namespace has a quota for a resource such as `requests.cpu`, new or updated objects that consume that resource must provide the relevant request. A LimitRange can supply defaults for containers that omit requests or limits. Defaults can make a workload admissible, but they can also change the effective values from what an author expected. Inspect both namespace policy objects before diagnosing a rejection.

For example, a quota might cap total requested memory at `24Gi`, total CPU requests at `12`, and the number of Pods at `40`. If existing workloads account for `23Gi` of memory requests, a new Deployment with three replicas requesting `512Mi` each would exceed the memory quota by `512Mi`. The API server can reject the replica creation even if nodes have free memory. Conversely, a Deployment can be admitted under quota but its Pods can remain Pending because no node has enough allocatable capacity.

Quota accounting is based on declared resources and object usage in the namespace. It is not a live meter that changes each Pod's request when the application uses less CPU. A quota can also limit object count without any CPU or memory requirement. This matters when an incident looks like a capacity issue but actually comes from a namespace object ceiling.

### Read the signals in order

Start with the exact failure. A `FailedScheduling` event that reports insufficient CPU or memory points toward node placement and requests. A create or scale operation rejected with a quota message points toward namespace aggregate usage. A container repeatedly restarting with an `OOMKilled` termination reason points toward memory use relative to its limit or node pressure. These findings are related, but they require different corrections.

Use the namespace as an explicit scope in every inspection command:

```sh
kubectl get resourcequota -n checkout
kubectl describe resourcequota checkout-budget -n checkout
kubectl get limitrange -n checkout
kubectl describe pod checkout-api-7c9f9 -n checkout
kubectl get events -n checkout --sort-by=.lastTimestamp
```

The quota description reports hard ceilings and current usage. Compare each current value with the matching hard value. Check the resource name carefully. `requests.memory` and `limits.memory` are separate dimensions. A quota may impose one, both, or neither. Also inspect object counts such as `services` or `persistentvolumeclaims` if the rejected operation creates one of those kinds.

A Pod inspection shows the effective requests and limits after admission. The Pod spec is useful evidence when a LimitRange supplied defaults or a workload template changed. Events add the scheduler or API server's reason. Avoid using `kubectl top` as a substitute for quota accounting: it reports observed usage, while quota resource entries such as `requests.cpu` are based on declared requests.

## Worked example

A team has a quota with `requests.cpu: 8`, `requests.memory: 16Gi`, and `pods: 30`. Current namespace usage is `7` CPU, `15Gi` memory, and `28` Pods. A rollout is configured for four replicas, each with a request of `250m` CPU and `512Mi` memory. The total additional requests are `1` CPU and `2Gi`; the rollout also needs four Pod objects.

The rollout exceeds each remaining allowance: only `1` CPU is left, so CPU fits exactly; only `1Gi` remains, so memory exceeds the quota by `1Gi`; only two Pod objects remain, so the object count exceeds by two. The API server cannot admit the full requested addition under the current quota. Lowering a CPU limit would not fix the memory request or Pod count. Lowering requests might change quota accounting and scheduling, but only if the resulting values remain truthful for the workload. The platform engineer can instead coordinate a quota change, reduce rollout replicas, or remove obsolete objects after confirming they are safe to remove.

After an adjustment, inspect the quota again and watch the rollout. A quota increase permits admission; it does not guarantee successful placement. If the Pods are admitted but Pending, inspect scheduling events and node allocatable capacity separately. This separation prevents an operator from raising a namespace quota to solve a node-level placement problem.

## Comparison: quota, request, and limit

| Setting | Scope | Main decision | Typical evidence |
| --- | --- | --- | --- |
| Request | Container, aggregated for Pod scheduling | What capacity should placement account for? | Pod spec and `FailedScheduling` event |
| Limit | Container | How much CPU or memory may the container use? | Pod spec, throttling, or termination state |
| ResourceQuota | Namespace aggregate | May this namespace consume or create more? | Quota hard and used values, admission message |

A ResourceQuota can protect a shared cluster from unbounded namespace growth, but it does not replace node capacity planning. Requests help the scheduler make placement decisions, but they do not impose an upper runtime bound. Limits impose runtime constraints, but they do not reserve capacity. In a troubleshooting ticket, name the scope of the failing control before proposing a change.

:::warning Common pitfalls
- Treating a Pending Pod as proof that the quota is exhausted. Check the event and quota usage independently.
- Treating free node memory as proof that a namespace can create more requested memory. Quota admission and node scheduling are separate checks.
- Lowering a limit when the error refers to `requests.memory`. The quota tracks the named resource dimension.
- Reading `kubectl top` as the quota's used value. Observed usage and declared requests answer different questions.
- Forgetting object-count quotas. A namespace may have CPU headroom and still be unable to create another Service or Pod.
- Assuming a quota reserves node capacity. It constrains aggregate namespace use, while scheduler placement remains node-specific.
- Changing a quota without checking LimitRange defaults. Defaulted values can affect what new Pods request and whether they fit the quota.
:::

:::exam-lens Exam focus
For this objective, identify whether a task concerns per-container behavior, Pod placement, or namespace admission. Requests influence scheduling and may be charged against quota. Limits bound runtime use. ResourceQuota controls aggregate namespace consumption or object counts. When a question includes an API rejection, inspect quota; when it includes a scheduler event, inspect requests and eligible node capacity. The exam can test the distinction without requiring a cluster-wide capacity redesign.

Requests inform scheduling, limits constrain container use, and ResourceQuota limits aggregate namespace use or object counts. A quota rejection happens at admission; a scheduling failure happens when the scheduler cannot find a suitable node. Confirm the exact resource key and scope before changing a manifest, quota, or cluster capacity. A quota increase alone does not ensure that newly admitted Pods can run.
:::

:::predict A Deployment scale is rejected with a `requests.memory` quota message, while node metrics show spare memory; which scope should the operator investigate first?
Compare the namespace quota’s hard and used `requests.memory` values and inspect effective Pod requests before considering node capacity.
:::

```oca-lab
{
  "id": "ckad-43-quota-scale-decision",
  "type": "branch",
  "title": "Resolve a rejected checkout scale request",
  "start": "admission",
  "nodes": {
    "admission": {"prompt": "Scaling checkout is rejected for `requests.memory`. Nodes have free memory. Which evidence comes first?", "choices": [
      {"label": "Compare namespace quota hard and used values, then inspect effective requests and LimitRange defaults", "verdict": "best", "outcome": "You test the admission constraint that returned the error.", "explain": "A quota rejection occurs before scheduling. Node capacity does not change namespace aggregate accounting, and defaults can affect admitted request values.", "next": "remedy"},
      {"label": "Raise every container memory limit", "verdict": "avoid", "outcome": "This may increase quota consumption and does not address the named request dimension.", "explain": "The error identifies `requests.memory`. Limits and requests are distinct quota dimensions."}
    ]},
    "remedy": {"prompt": "Quota usage leaves only 1Gi, but the proposed replicas request 2Gi total. What is a sound next proposal?", "choices": [
      {"label": "Increase the namespace quota without checking node fit", "verdict": "avoid", "outcome": "Admission may succeed while Pods remain unschedulable.", "explain": "Quota and node placement are separate checks. A quota adjustment alone creates no node capacity."},
      {"label": "Coordinate a reviewed quota adjustment or smaller replica change, then separately watch scheduling events", "verdict": "best", "outcome": "The proposal addresses admission and preserves a distinct placement check.", "explain": "Choose a truthful request and approved namespace allowance. After admission, scheduler events determine whether eligible nodes can fit the Pods."}
    ]}
  }
}
```

## Summary

- ResourceQuota constrains aggregate namespace consumption or object counts at admission.
- Requests influence scheduling, while limits constrain container resource use.
- Quota rejection, unschedulable Pods, and runtime resource failures have different evidence.
- Inspect quota scope, resource keys, and current usage before proposing a change.
- A larger quota permits admission but does not create node capacity.
