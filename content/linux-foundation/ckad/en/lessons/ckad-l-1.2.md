---
id: ckad-l-1.2
exam: ckad
exam_version: CKAD curriculum v1.37; exam environment Kubernetes v1.37
objective_ids:
- ckad-1.2
lang: en
title: Selecting a controller for a regional log collector
summary: Controllers express different desired states. Apply the pattern to a concrete
  Kubernetes workload and verify its runtime behavior.
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/concepts/workloads/controllers/deployment/
  title: Kubernetes documentation
  checked: '2026-12-12'
  expect:
  - A Deployment manages a set of Pods
- url: https://kubernetes.io/docs/concepts/workloads/controllers/daemonset/
  title: Kubernetes documentation
  checked: '2026-12-12'
  expect:
  - A DaemonSet ensures that all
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
A media company runs Kubernetes nodes in three availability zones. A log collector must run on every eligible node, while the customer-facing API needs a controlled number of interchangeable replicas and a nightly report must run once on schedule. The team needs to choose controllers based on desired behavior rather than choosing Deployment for every process.
:::

## What you need to know

### Match the controller to the lifecycle

Kubernetes controllers compare a declared desired state with observed cluster state and make changes to reduce the difference. Select a controller by asking what must remain true after the initial create request. A continuously available API needs a target number of interchangeable Pods. A node agent needs coverage tied to eligible nodes. A report needs a bounded task that exits. A recurring report needs a schedule that creates bounded task runs.

A Deployment manages ReplicaSets, and a ReplicaSet maintains its requested Pod count. That chain supports rollout and replacement for stateless application workloads. The Deployment's replica field describes concurrent desired Pods, not a number of executions over time. If one Pod exits, the ReplicaSet seeks a replacement. A client should reach the API through a Service or another stable endpoint, since Pod identities are replaceable.

A DaemonSet schedules a Pod copy for each node selected by its placement rules. The word “each” is conditional. Node selectors, affinity, taints, tolerations, and resource availability determine which nodes can receive a Pod. This makes it suitable for a log collector that must observe local node activity. It also means the rollout affects a fleet, and resource requests multiplied across eligible nodes matter during capacity planning.

A Job runs Pods until the required completion condition is met. It is designed for finite work such as generating an export or reconciling records. A CronJob creates Jobs on a schedule. Its schedule does not make the job itself continuously available, nor does it guarantee that a run completes before the next scheduled time. Job retry behavior and CronJob concurrency policy should fit the task's idempotency and overlap tolerance.

These controllers solve different dimensions. Deployment expresses replica count. DaemonSet expresses node coverage. Job expresses completion. CronJob expresses recurring creation of Jobs. If a scheduled task must run once immediately, a Job can be created directly. If it must run every night, a CronJob is the scheduling parent and each child Job has its own status and Pods.

### Placement and ownership

A Pod created by a controller is an owned child. Editing that Pod directly is temporary because the parent reconciles it back to its template. Change the parent specification, then observe the replacement. For a Deployment, inspect its ReplicaSet and rollout state. For a DaemonSet, inspect desired, current, and ready counts alongside node eligibility. For a CronJob, inspect the schedule and the Jobs it created.

Selectors connect controller intent to Pods. A Deployment selector must match labels in its Pod template. Service selectors independently choose backend Pods. Keep labels meaningful and sufficiently specific. If two workloads share an overly broad Service label, traffic can reach the wrong Pods even when both controllers are healthy. Controller ownership and network selection are separate relationships.

Scheduling constraints should reflect the collector's supported nodes. A node selector can restrict placement to workers with a chosen label. Tolerations allow placement across specified taints, but they do not force placement onto a node. Do not copy a broad toleration set simply to make a pending Pod schedule. First identify why the node is excluded and whether the collector belongs there.

A Deployment update changes the Pod template and creates a rollout through a new ReplicaSet. Existing Pods are replaced according to the rollout strategy. A DaemonSet update also changes the template for its managed Pods, with update behavior controlled by its strategy. The Pod template inside a CronJob applies to Jobs created afterward. A running Job is not rewritten when its CronJob template changes. During a repair, identify whether the failed work belongs to an old child or a future run.

### Observability and operational checks

A healthy parent object does not prove that the application is ready or the task output is correct. Read controller status, Pod conditions, events, and logs. A Deployment can have the requested replica count while readiness probes keep endpoints unavailable. A DaemonSet can be partially ready because a node lacks resources or fails a placement rule. A Job can reach a terminal state while its process reports an application-level failure through its exit code.

The API's Service endpoints are useful evidence that ready Pods match the selector. The collector's node coverage should be compared with the eligible node set, not blindly with total cluster nodes. The report's completion should be checked in the Job condition and in its output destination. Each check answers a different question: created, scheduled, ready, completed, or useful result.

For scheduled work, the schedule is only one part of correctness. A task may run longer than its interval. Decide whether simultaneous executions are safe, whether missed schedules should be started later, and how much completed history helps operators. A task that changes inventory should be safe to retry or should use an application-level lock or checkpoint. Kubernetes cannot infer whether repeating a business operation duplicates its effects.

A node-level collector can consume CPU, memory, disk, and network on every eligible node. Estimate the fleet cost before increasing requests or enabling extra buffers. A rolling change can reduce coverage temporarily, so readiness should represent whether the agent can actually collect and deliver data. Keep privileges limited to the host access the collector needs, and review that access separately from controller selection.

## How it works in practice

The change ticket calls for one collector per labeled worker, three API replicas, and a report that runs nightly. The following excerpt shows only the collector. The selector and template labels match, and the node selector makes the intended worker population explicit. Replace the image with the approved registry reference before applying it.

```yaml
apiVersion: apps/v1
kind: DaemonSet
metadata:
  name: node-log-agent
  namespace: operations
spec:
  selector:
    matchLabels:
      app: node-log-agent
  template:
    metadata:
      labels:
        app: node-log-agent
    spec:
      nodeSelector:
        observability: enabled
      containers:
        - name: agent
          image: registry.example.invalid/ops/log-agent:2.4
          resources:
            requests:
              cpu: 50m
              memory: 64Mi
```

This is a structural example, not a recommendation to deploy a reserved example domain. The production image must come from the organization's trusted registry. The node label must be applied through the cluster's normal node management process. This sample intentionally adds no toleration: the team should add only those taints the approved collector is meant to tolerate.

Inspect the intended node set before applying, then examine the DaemonSet after it reconciles:

```bash
kubectl get nodes -l observability=enabled
kubectl apply -f node-log-agent.yaml
kubectl rollout status daemonset/node-log-agent -n operations
kubectl get daemonset node-log-agent -n operations
kubectl get pods -l app=node-log-agent -n operations -o wide
kubectl describe daemonset node-log-agent -n operations
```

The status counts should be interpreted against the selected nodes. If a selected node has no Pod, inspect events and node conditions. If a Pod exists but is not ready, inspect its container state and logs. Do not broaden the selector until the team has confirmed that the extra nodes are supported.

| Requirement | Controller | Evidence to inspect |
|---|---|---|
| Keep a chosen number of service Pods | Deployment | ReplicaSet, rollout, ready replicas, Service endpoints |
| Run an agent on selected nodes | DaemonSet | Eligible nodes, desired and ready counts, Pod placement |
| Finish one bounded operation | Job | Job conditions, retries, Pod exit status, output |
| Start bounded operations repeatedly | CronJob | Schedule, concurrency policy, child Job history |

For the API, verify the Deployment rollout and then confirm the Service selects ready replicas. For the report, inspect the CronJob and its latest Job rather than counting long-running Pods. A single `kubectl get pods` result cannot tell whether the process type matches the business requirement.

:::predict The operations DaemonSet reports `DESIRED=5` and `READY=4`; the fifth node is labeled `observability=enabled` but has a `maintenance=reserved:NoSchedule` taint, and no Pod exists there. Should the team increase replicas or inspect placement eligibility first?
Inspect the DaemonSet's tolerations, node conditions, and events for the fifth node first. A DaemonSet's desired coverage is derived from eligible nodes, and a `NoSchedule` taint can exclude a node without a matching toleration. The count gap may therefore reflect placement rules rather than insufficient replica count. Confirm that the reserved node is intended to run this agent and that the taint is an approved boundary. Only then make a narrowly scoped placement change and verify desired and ready counts against the approved node set.
:::

:::warning Common pitfalls
- **Treating a DaemonSet as a fixed replica pool.** Its count follows eligible nodes. Compare the node selection rules with the requested coverage.
- **Assuming every node is eligible.** Selectors and taints can exclude nodes. Check the desired population before diagnosing a missing Pod.
- **Using a Deployment for a task that should exit.** The Deployment replaces completed Pods. Use a Job for bounded work or a CronJob for scheduled work.
- **Editing a controller-owned Pod.** The parent replaces it from its template. Update the owning controller and observe its rollout.
- **Equating Pod creation with service availability.** Readiness and Service endpoints determine whether traffic can reach the API.
- **Assuming CronJob timing prevents duplicate side effects.** Design the task to tolerate retries and possible overlap, and select concurrency behavior deliberately.
:::

:::exam-lens Exam focus
- Distinguish replica maintenance, per-node placement, finite execution, and scheduled execution.
- Trace Deployment to ReplicaSet and Pods, and CronJob to Job and Pods.
- Read DaemonSet status in relation to node selectors and taints.
- Identify whether a change belongs in a parent template or in a separate Service selector.
- Verify readiness and completion conditions instead of relying on object existence.
:::

## Summary

- A Deployment maintains a target count of application Pods through a ReplicaSet.
- A DaemonSet targets eligible nodes, subject to placement constraints.
- A Job represents bounded work, while a CronJob schedules Jobs.
- Parent templates define controller-owned Pods and later replacements.
- Validate node coverage, readiness, completion, and task output separately.
