---
id: cka-l-2.5
exam: cka
exam_version: "CKA Curriculum v1.37 competencies; exam environment Kubernetes v1.37"
objective_ids: [cka-2.5]
lang: en
title: "Admission and scheduling limits: requests, limits, and quotas"
summary: "Set resource requests and limits, apply LimitRanges and ResourceQuotas, and understand admission effects."
origin: ai-draft
sources:
  - url: https://v1-37.docs.kubernetes.io/docs/concepts/configuration/manage-resources-containers/
    title: "Resource management for Pods and containers (Kubernetes v1.37)"
    checked: 2026-12-23
    expect: ["cpu throttling", "requests and limits"]
  - url: https://v1-37.docs.kubernetes.io/docs/concepts/policy/limit-range/
    title: "Limit Ranges (Kubernetes v1.37)"
    checked: 2026-12-23
    expect: ["Default", "403 Forbidden"]
  - url: https://v1-37.docs.kubernetes.io/docs/concepts/policy/resource-quotas/
    title: "Resource Quotas (Kubernetes v1.37)"
    checked: 2026-12-23
    expect: ["aggregate resource consumption per namespace", "403 FORBIDDEN"]
  - url: https://v1-37.docs.kubernetes.io/docs/concepts/workloads/pods/pod-qos/
    title: "Pod Quality of Service Classes (Kubernetes v1.37)"
    checked: 2026-12-23
    expect: ["BestEffort", "Burstable", "Guaranteed"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Capacity ticket: a new ReplicaSet cannot create all its Pods
A team applies a Deployment for an image worker in `stage`. The Deployment exists, but the ReplicaSet cannot create its fourth Pod. An earlier incident in the same service involved Pods that were created successfully and stayed Pending. The operator must tell a quota rejection from a scheduling restriction and from a running container exceeding a resource limit.
:::

## Locate the resource decision in the workload lifecycle

The API server handles admission before persisting a Pod. A LimitRange can supply defaults for missing requests and limits and reject values outside its constraints. A ResourceQuota can reject an operation when it would exceed a namespace budget. After admission, the scheduler uses the Pod's requests, along with other constraints, to find an eligible node. The kubelet and runtime enforce relevant limits once containers run. These decisions leave different evidence.

| Stage | Example control | Evidence of failure |
|---|---|---|
| Admission | `LimitRange` minimum or maximum, `ResourceQuota` hard limit | API rejection or ReplicaSet `FailedCreate` events |
| Scheduling | Pod requests versus node allocatable capacity and already assigned requests | An admitted Pod remains Pending with scheduling events |
| Runtime | CPU and memory limits | CPU throttling or a container termination such as `OOMKilled` |

A request estimates capacity the container needs and lets the scheduler account for placement. CPU and memory requests use separate resource quantities. `250m` CPU means a quarter of one CPU. `256Mi` is a binary memory quantity. The runtime can throttle a container that tries to exceed its CPU limit, even if the node has spare CPU capacity. A process using excessive memory can instead be killed. A memory limit is not a reservation. The scheduler accounts for the requests, and a request that leaves no eligible capacity is a scheduling problem even if the namespace has spare quota.

## Budget for the old and new Pods during a rollout

The upstream [ResourceQuota documentation](https://v1-37.docs.kubernetes.io/docs/concepts/policy/resource-quotas/#requests-vs-limits) distinguishes request totals from limit totals. The [LimitRange guide](https://v1-37.docs.kubernetes.io/docs/concepts/policy/limit-range/) explains defaulting and validation. This example applies a namespace-wide request budget and provides default container requests and limits. It uses a sandbox namespace named `stage`. In a real shared namespace, inspect existing quota and discuss any new policy with the owners before applying it.

```yaml
apiVersion: v1
kind: LimitRange
metadata:
  name: worker-defaults
  namespace: stage
spec:
  limits:
    - type: Container
      defaultRequest:
        cpu: "250m"
        memory: "256Mi"
      default:
        cpu: "500m"
        memory: "512Mi"
---
apiVersion: v1
kind: ResourceQuota
metadata:
  name: worker-budget
  namespace: stage
spec:
  hard:
    requests.cpu: "1"
    requests.memory: "1Gi"
    pods: "4"
```

If there are no other workloads charged against the quota, four single-container Pods with the default requests use the full budget. Their requests sum to one CPU and 1,024 MiB. A fifth such Pod would exceed both request budgets and the object-count limit. In the actual namespace, check existing resource usage and sidecar requests before doing this calculation. A budget expressed as `requests.cpu` is separate from a budget expressed as `limits.cpu`. This manifest does not declare a namespace total for limits, although the LimitRange supplies individual container defaults.

During a rolling update, the old and new ReplicaSets can temporarily have live Pods at the same time. If three old Pods are already present and a rollout creates one more, there is room in this empty-namespace example. If four old Pods occupy the quota and the controller attempts a surge without reducing availability, the extra Pod can be rejected. Check both the rollout settings and quota usage. Do not promise that setting `maxSurge: 1` can overcome admission or add node capacity. Choose an approved quota change or rollout strategy that preserves the service's availability requirement.

## Compare the admitted Pod with its template

People often inspect a Deployment's Pod template and assume it is identical to the admitted Pod. Default admission values can be present in the Pod even when they were absent from the submitted template. Read the actual Pod's requests and limits in an investigation. When changing defaults, test a newly created Pod in an authorized namespace. Existing containers do not retroactively get new resource settings from a changed LimitRange. Also compare init-container and sidecar settings in workloads where those components affect scheduling calculations.

```bash
kubectl -n stage describe resourcequota worker-budget
kubectl -n stage describe limitrange worker-defaults
kubectl -n stage get replicasets
kubectl -n stage get pods -o wide
kubectl -n stage get events --sort-by=.metadata.creationTimestamp
```

If the ReplicaSet repeated `FailedCreate`, look for the actual admission response in its events. A quota error usually states the limited resource and the attempted request. Raising a node's capacity will not satisfy that API policy. If the Pod exists and reports `FailedScheduling`, inspect the node's allocatable resources and scheduled requests. Reducing a limit may have no effect when the request is the part that prevents placement. If the container ran and then terminated with `OOMKilled`, inspect the limit, observed memory, and whether the workload changed. This evidence belongs to the runtime stage.

## Apply QoS labels to the right question

In the common container-level model, a Guaranteed Pod has CPU and memory requests and limits set and equal for each container. A BestEffort Pod lacks CPU and memory requests and limits. Other combinations are generally Burstable. You can read the assigned class from `status.qosClass`. QoS influences how Kubernetes considers Pods during resource pressure. It does not put resources on a node where the Pod cannot be scheduled, and it does not override namespace quota. Review the admitted resource configuration if the observed class is different from what the team expected.

:::predict A ReplicaSet reports that creating the surge Pod would exceed `requests.cpu`, but the cluster has idle nodes. Will adding a node fix the rollout?
An idle node does not change namespace quota. Check the quota, the requests on all concurrent Pods, and the permitted rollout strategy before changing cluster capacity.
:::

## Reconcile a capacity change with the service requirement

A quota increase is a change to the limits agreed with the namespace owners. First calculate both the steady-state budget and the largest temporary count the chosen rollout creates. For example, three replicas at `250m` CPU use `750m` in steady state. A fourth replica of equal size reaches the example's CPU request quota. An added sidecar or already running worker consumes part of that budget as well. If the surge is rejected despite idle nodes, gather the total requested CPU for the namespace and include the value from the admission event in the change request.

If quota has room and Pods are Pending instead, compare each admitted Pod's request with the resources of a single eligible node. Adding unused capacity to a different node pool cannot help a Pod pinned to a dedicated pool. Use the event's placement reason together with the Pod's selector and node taints. When a running container instead shows throttling, measure progress under load and check its CPU limit separately. The same symptom of slow throughput can involve quite different fixes, and each requires different verification evidence.

Once the change is applied, follow the ReplicaSet until the requested number of Pods has been admitted, scheduled and made Ready. Record the namespace budget and actual running request values together so the next rollout can account for the same headroom.

:::exam-lens Verify the specific layer named by the task
Read the namespace budget and per-container values separately. Use the actual Pod and controller events to distinguish rejection, Pending placement, and runtime enforcement.
:::
