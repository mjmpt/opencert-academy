---
id: kcn-l-fund-2c
exam: kcna
exam_version: Updated KCNA domains and competencies, effective no earlier than 2025-11-24
objective_ids:
- kcn-fund-2
lang: en
title: Resource quotas, limits, and administrative safeguards
summary: ResourceQuota constrains aggregate namespace consumption or object counts.
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/concepts/overview/working-with-objects/
  title: Working with Kubernetes Objects
  checked: '2026-12-12'
  expect:
  - ResourceQuota
  - LimitRange
  - namespace
- url: https://kubernetes.io/docs/reference/kubectl/quick-reference/
  title: kubectl Quick Reference
  checked: '2026-12-12'
  expect:
  - kubectl describe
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
A research namespace can no longer create Pods after several teams added test workloads. The cluster still has nodes, so the first response should determine whether the namespace quota, individual resource requests, or node placement is the actual constraint. The administrator also needs to keep the fix within the approved namespace boundary.
:::

## What you need to know


### Quota limits aggregate namespace use

A ResourceQuota constrains aggregate consumption of resources or object counts in a namespace. Depending on its configuration, it can limit requests and limits for CPU and memory, storage requests, or counts of API objects such as Pods and Services. The quota applies to the namespace, not to the whole cluster. A create or update can be rejected when it would exceed a hard quota.

A quota is an administrative guardrail, not a scheduler reservation. Increasing a namespace quota does not add node capacity. A workload can pass quota admission and still remain Pending because no eligible node has enough allocatable resources or because taints and affinity rules exclude available nodes. Conversely, available nodes do not let an object exceed a quota. Read the precise error and inspect both namespace quota usage and node conditions.

When a quota limits CPU or memory requests, containers may need to specify requests before admission. This encourages explicit resource planning. Quota status shows hard limits and current usage. `kubectl describe quota` is useful because it presents both, while `kubectl get resourcequota -o yaml` shows configured details. Compare the requested object with remaining quota before changing limits.

Object-count quotas can prevent a test loop from creating unbounded Pods or Services. This is different from resource consumption quotas. A namespace can have sufficient CPU quota but reject another Pod because the object count is at its maximum. The error message usually identifies the resource or count that crossed the limit.

### LimitRange sets defaults and bounds

A LimitRange can set default requests or limits for containers created in a namespace and constrain minimum or maximum values. It can also apply constraints to requests relative to limits. Defaults help workloads that omit resource values, while bounds reject values outside the configured range. They operate at object admission and are distinct from aggregate quotas.

If a manifest omits a request and the namespace supplies a default, the admitted Pod may show a value that was not written in the file. Inspect the live Pod specification when scheduling behavior surprises you. A small default may make a workload unschedulable or throttled; an unexpectedly high request can consume quota and reduce placement options. Defaults should match the platform’s workload profile and be documented for teams.

LimitRange does not guarantee that the node has capacity. It ensures submitted values conform to namespace rules. The scheduler still evaluates placement against node resources and constraints. Quota, LimitRange, and node allocatable capacity answer related but different questions: aggregate allowance, per-container bounds or defaults, and actual placement capacity.

A change to quota or defaults should be reviewed with both tenant demand and cluster headroom. Raising every quota to remove an admission error can shift the failure to scheduling or overcommit the cluster. Lowering a default without testing can create resource pressure and unstable applications. Fix the specific constraint demonstrated by evidence.

### Separate admission, scheduling, and runtime failures

Admission occurs when the API server evaluates whether a request can be stored. Quota violations and schema errors can reject an object before a Pod exists. Scheduling occurs after a Pod exists and looks for a node that meets resource and placement constraints. Runtime work occurs after assignment, when the kubelet and container runtime start containers. Similar user reports such as “deployment failed” can refer to any of these boundaries.

A quota error returned immediately from apply points to admission. A Pod in Pending with a `FailedScheduling` event points toward scheduling. A Pod assigned to a node with image pull errors points toward the runtime prerequisites. The remedy differs: adjust a valid quota or request, address node capacity or constraints, or fix image access. Do not increase quota in response to every Pending Pod.

Readiness and liveness probes also have different operational effects. Readiness reports whether a container should receive service traffic. Liveness can trigger a restart when the process is considered unhealthy. A failed readiness probe can remove a Pod from service endpoints without restarting it. A liveness failure can cause repeated restarts. Probe design should match application semantics and startup behavior; overly aggressive checks can create an outage from the health mechanism itself.

Administrative safeguards include scoped permissions, explicit namespace selection, change review, and post-change observation. Quotas protect shared capacity, while RBAC limits who can change the protection. A user who can edit ResourceQuota may defeat a namespace guardrail, so permissions over administrative resources need deliberate review.

### Diagnose with measured evidence

Start with the exact command error. If object creation was rejected, inspect quota and LimitRange before looking at nodes. If a Deployment exists but has fewer Pods than desired, inspect ReplicaSet status and namespace events. If Pods are Pending, examine scheduler events, requests, node allocatable resources, taints, and affinity. If Pods are running but unavailable, inspect readiness conditions, probe configuration, logs, and endpoints.

Resource requests should be based on observed workload behavior and capacity plans. Metrics can inform requests and limits, but a single quiet interval is not enough to represent peak demand. Use the organization’s resource review process and consider neighboring workloads. Kubernetes values describe scheduling and enforcement decisions; they do not remove the need for capacity planning.

When a namespace is shared, identify its owner before changing quotas. A quota adjustment can affect every team in that namespace. If independent teams need independent limits and permissions, separate namespaces can provide clearer administrative scopes, subject to the cluster’s isolation policies. Namespace creation is a design decision, not an automatic fix for a single rejected object.

The research namespace ticket should close with the exact constraint and the observed result. For example: quota had no remaining Pod count, one obsolete test workload was approved for cleanup, and a new test Pod then passed admission and scheduling. That evidence is stronger than “raised quota and it worked,” because it explains what resource was constrained and what changed.

## How it works in practice

The administrator checks quota and LimitRange state before changing either. The commands below inspect the namespace boundary and recent Pod events. They do not reveal Secret values or alter workloads.

```bash
kubectl describe resourcequota -n research
kubectl get limitrange -n research -o yaml
kubectl get pods -n research -o wide
kubectl get events -n research --sort-by=.metadata.creationTimestamp
kubectl describe pod analysis-worker-6c8c4f5c5b-rx9kn -n research
kubectl describe node worker-07
```

Interpret the earliest failure. An API rejection naming a quota resource means the object was not admitted. A Pending Pod with a scheduling event already exists and needs placement diagnosis. A node assignment followed by image or mount errors points later in the lifecycle. The right administrative adjustment depends on which stage failed.

| Mechanism | Scope of constraint | Diagnostic question |
|---|---|---|
| ResourceQuota | Aggregate namespace usage or object count | Is the namespace at its configured hard limit? |
| LimitRange | Per-object defaults or value bounds | Was a request defaulted or rejected by a bound? |
| Scheduler | Placement on eligible nodes | Can any node satisfy resources and constraints? |
| Readiness probe | Service eligibility | Should this running container receive traffic? |
| Liveness probe | Container restart decision | Is the process failing its configured health test? |

## Comparison

| Observation | Boundary | Next check |
|---|---|---|
| Create rejected with quota message | Admission | Quota hard value and current usage |
| Pod exists but has no node | Scheduling | Requests, allocatable capacity, taints, affinity |
| Pod assigned, image unavailable | Node runtime prerequisites | Image name, registry access, credentials |
| Pod running but not Ready | Application health and readiness | Probe path, container state, logs |
| Ready Pod absent from endpoints | Service selection or endpoint conditions | Labels, selector, readiness, EndpointSlice |

:::warning Common pitfalls
- **Raising quota when the scheduler has no suitable node.** Diagnose admission and scheduling separately.
- **Treating LimitRange as aggregate capacity.** It sets defaults and bounds for objects.
- **Ignoring object-count quota because CPU remains available.** Check the quota resource named in the error.
- **Making namespace-wide quota changes without identifying affected owners.**
- **Using readiness and liveness probes as synonyms.** One controls traffic eligibility; the other can restart containers.
- **Setting resource values from a quiet period without checking representative demand and cluster headroom.**
:::

:::predict A namespace team reports that a new Pod is rejected even though its YAML is valid. The namespace already has a ResourceQuota, and the request adds one more Pod plus CPU and memory requests. Which evidence distinguishes quota rejection from malformed resource syntax?
Read the API response and namespace events, then inspect the ResourceQuota usage and hard limits with kubectl describe quota. A quota admission error naming exhausted Pods or requested resources explains rejection after parsing. If the API instead reports a schema or quantity error, correct the manifest. Do not remove the quota to make the request pass.
:::

```oca-lab
{
  "id": "kcna-fund-2c-quota-review",
  "type": "branch",
  "title": "Resolve a namespace quota rejection",
  "prompt": "A deployment request is rejected after admission reports exhausted quota. Gather the exact limit evidence, then choose a bounded remediation.",
  "start": "evidence",
  "nodes": {
    "evidence": {
      "prompt": "The namespace event names requests.cpu as over quota. The quota shows hard 4, used 4. A draft asks to delete the ResourceQuota. What is the next action?",
      "choices": [
        {
          "label": "Delete the quota and retry the deployment.",
          "verdict": "avoid",
          "outcome": "Admission control is removed without review",
          "explain": "Deleting the quota bypasses the namespace guardrail and does not establish that the request is appropriate."
        },
        {
          "label": "Review the workload requests and quota usage with the namespace owner, then submit a right-sized request or approved quota change.",
          "next": "review",
          "verdict": "best",
          "outcome": "The limit and usage identify the constrained resource",
          "explain": "The event and quota status provide concrete evidence. A measured request change or authorized quota adjustment preserves the control and addresses the named resource."
        }
      ]
    },
    "review": {
      "prompt": "The owner confirms one obsolete workload can be scaled down during the change window. What should be verified after the adjustment?",
      "choices": [
        {
          "label": "Confirm quota usage and the new Pod request, then observe admission and readiness before closing the change.",
          "verdict": "best",
          "outcome": "The capacity change is checked at admission and runtime",
          "explain": "Quota availability permits admission, while readiness confirms the workload actually starts. Record both results in the change ticket."
        },
        {
          "label": "Assume the request is fixed because the YAML applied successfully.",
          "verdict": "avoid",
          "outcome": "API acceptance is mistaken for service health",
          "explain": "Successful admission does not prove scheduling or application readiness."
        }
      ]
    }
  }
}
```

:::exam-lens Exam focus
- Explain the difference between ResourceQuota and LimitRange.
- Distinguish admission rejection from Pending scheduling and runtime failure.
- Use events, quota status, Pod conditions, and node information to locate the boundary.
- Relate readiness and liveness probe outcomes to traffic and restarts.
:::

## Summary

- ResourceQuota constrains aggregate namespace consumption or object counts.
- LimitRange applies defaults and bounds to individual objects or containers.
- Passing admission does not prove a Pod can be scheduled or run.
- Readiness and liveness probes drive different operational actions.
