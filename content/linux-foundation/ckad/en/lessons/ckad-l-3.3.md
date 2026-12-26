---
id: ckad-l-3.3
exam: ckad
exam_version: CKAD curriculum v1.37; exam environment Kubernetes v1.37
objective_ids:
- ckad-3.3
lang: en
title: Using kubectl to diagnose a busy checkout service
summary: Using kubectl to diagnose a busy checkout service. Covers operational decisions,
  command use, verification, and common failure modes.
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/tasks/debug/debug-cluster/resource-metrics-pipeline/
  title: Kubernetes documentation
  checked: '2026-12-12'
  expect:
  - resource usage for node and pod
- url: https://kubernetes.io/docs/tasks/debug/debug-application/
  title: Kubernetes documentation
  checked: '2026-12-12'
  expect:
  - common issues with Kubernetes resources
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
A meal delivery company sees intermittent latency in its checkout Deployment after a new catalog import. The on-call engineer has terminal access to a Kubernetes cluster and needs to determine whether one Pod is consuming unusual CPU or memory, whether a node is under pressure, and whether the problem affects the whole namespace. The task calls for built-in command-line inspection, not a new monitoring stack.
:::

## What you need to know

### Start with a scoped snapshot
`kubectl get` is the quickest way to establish what objects exist and their current summary state. Use the namespace from the ticket and add `-o wide` when node placement or Pod IP matters. A command scoped to the wrong namespace can look like an empty system. If context is uncertain, inspect `kubectl config current-context` and query the namespace explicitly. In a timed task, make scope visible in every command rather than relying on a remembered default namespace.

For a Deployment, inspect desired and available replicas, then inspect Pods selected by its labels. `kubectl get deployment checkout -n orders` shows rollout counts. `kubectl get pods -l app=checkout -n orders -o wide` shows individual readiness, restarts, age, IP, and node. `kubectl describe` adds conditions and recent events. These views answer different questions: a Deployment summary can show a replica deficit, while the Pod view identifies the specific replica and placement associated with it.

## How it works in practice

### Resource metrics with top
When the cluster has the resource metrics pipeline available, `kubectl top pod` and `kubectl top node` report current CPU and memory consumption. For example:

```sh
kubectl top pods -n orders
kubectl top pod checkout-7c9f8b6d5f-k4m2p -n orders --containers
kubectl top nodes
```

The first command compares Pods in the workload namespace. The container view breaks a Pod total down by container, which matters when a sidecar contributes materially to usage. The node view compares current node usage. These commands do not show historical graphs, request and limit configuration, or every metric exposed by a full observability system. They are point-in-time resource views.

Metrics may be unavailable if the metrics API or its provider is not installed or not healthy. An error saying the metrics API is unavailable is different from a Pod using zero CPU. Check API discovery and the cluster's metrics component before interpreting absence as a low-usage result. Do not install a provider during an exam task unless asked. Use the data sources already supplied by the environment.

CPU is reported as a rate over a recent window, commonly shown in millicores. Memory is a current working-set measure. A reading of 250m means a quarter of one CPU core over the measurement window, not 250 cores. A memory value should be compared with the container's configured request and limit, but `top` does not display those settings. Inspect the Pod specification or use `kubectl describe pod` to see resource declarations and events such as an OOM kill.

### A repeatable investigation sequence
For the checkout ticket, first record the scope and workload state:

```sh
kubectl get deploy checkout -n orders
kubectl get pods -n orders -l app=checkout -o wide
kubectl top pods -n orders --containers
kubectl top nodes
```

Suppose two checkout Pods show ordinary usage while one has high CPU. That pattern points toward a replica-specific workload, data, or code path. If all checkout replicas are high but neighboring workloads are ordinary, investigate the application change or traffic pattern. If several unrelated Pods on one node have higher latency and that node is near its allocatable capacity, node pressure becomes more plausible. `kubectl top` helps form that comparison, but it does not prove causation.

Next inspect the specific object that diverges:

```sh
kubectl describe pod checkout-7c9f8b6d5f-k4m2p -n orders
kubectl get events -n orders --sort-by=.metadata.creationTimestamp
kubectl get deployment checkout -n orders -o yaml
```

Look for restarts, readiness failures, scheduling events, image changes, resource requests, and limits. Events are short-lived and can be crowded by unrelated activity, so filter by namespace and correlate the event object name with the Pod under review. The live Deployment YAML confirms what the API server currently stores. It is not necessarily byte-for-byte identical to the source file because defaulting and controllers can alter fields.

### Comparison: top, describe, and logs
| Tool | Best for | It does not answer by itself |
|---|---|---|
| `kubectl top pod` | Current Pod or container resource consumption | Why the process uses that amount or what happened earlier |
| `kubectl top node` | Current node-level resource consumption | Which workload caused a node condition |
| `kubectl describe` | Conditions, configured resources, and related events | A time series or application-level trace |
| `kubectl get` | Fast object inventory and status comparison | Detailed event history or container output |

A high number is not automatically a fault. CPU consumption can rise during useful work. Memory close to a limit can be a risk, but the limit and restart evidence must be inspected. Compare like with like: container-to-container, replica-to-replica, or node-to-node. Comparing a Pod aggregate to one container reading can lead to a false conclusion.

### Efficient CLI patterns
`-l` selects objects by labels. `-n` narrows the namespace. `-o wide` adds useful placement details. `--sort-by` can order output by a field when the task benefits from a stable view. Use `kubectl get pods -A` only when the symptom crosses namespace boundaries or the task explicitly asks for a cluster-wide inventory. Broad output wastes time and can obscure the object named in the ticket.

If a command returns no objects, verify namespace, labels, and context before changing the workload. If `top` returns no metrics, distinguish API availability from resource consumption. If output is too large, select one object by name and inspect it. Read-only inspection should precede edits, especially when a task asks only for diagnosis.

### From symptom to a useful comparison
A productive monitoring command is one that creates a comparison. Capture the target Pod list and current resource readings close together in time. If the task mentions one delayed replica, compare its CPU and memory with the other replicas of the same application. If all replicas are affected, compare a nearby workload that shares the node or dependency. This does not replace tracing or application metrics, but it can separate a local outlier from a broader cluster condition.

Resource requests influence scheduling and provide a baseline for resource allocation. Limits constrain certain resource use. A current reading can be above a request and still be valid. A reading near a memory limit deserves attention, but inspect the container termination state and events before calling it an OOM failure. CPU throttling is not shown as an explanation in the simple top output. The exam may ask you to monitor usage, while a production diagnosis may need node-level telemetry and historical data that the built-in command does not provide.

Keep terminal work reproducible. Save the exact namespace, resource name, and time at which the readings were observed in the incident notes. Use stable labels supplied by the workload rather than selecting a Pod by a partial name that may change on rollout. If the Pod is replaced between commands, refresh the list and ensure the name still identifies the same replica. Kubernetes object names are not a durable identity for an application instance.

When output must fit a small terminal, select only relevant columns with supported output formats or narrow the query by label. The objective emphasizes provided CLI tools, so basic `get`, `describe`, and `top` commands are the dependable starting points. Avoid introducing shell pipelines that obscure errors or require utilities absent from the exam environment. If sorting is useful, choose a field supported by the resource output and verify the resulting order rather than assuming a custom metric exists.

:::warning Common pitfalls
- Running `top` without checking whether metrics are available, then treating an API error as zero usage.
- Comparing a multi-container Pod total with one container rather than enabling `--containers` consistently.
- Forgetting the namespace and investigating a similarly named workload elsewhere.
- Treating a single CPU or memory sample as a trend. The command is a current snapshot.
- Blaming a node because one Pod is slow without comparing other Pods on that node.
- Editing requests or limits before the evidence shows that configuration is the requested fix.
:::

:::exam-lens Exam focus
Use the built-in tools to answer the task's specific monitoring question. `kubectl top` is for current resource use when the metrics API is available. `get` gives a quick state and placement view. `describe` provides configuration, conditions, and events. Scope each command to the named namespace and object. State what the evidence supports, and do not claim that a point-in-time metric proves the cause.
:::

:::predict Checkout Pod `checkout-7c9f8b6d5f-k4m2p` reads 780m CPU, its peers read about 220m, and other Pods on the node look ordinary; what is the next useful diagnostic move?
Inspect that Pod’s container breakdown and compare its request volume and recent rollout context with a peer before assigning a cause.
:::

## Summary

A disciplined CLI investigation starts with context, namespace, and workload state. Compare replicas and nodes with `kubectl top`, then inspect the outlier with `describe`, events, and live configuration. Metrics are snapshots and require a working metrics API. Use them to narrow the investigation, not to infer history or causation.

- Use explicit context and namespace scope before interpreting workload status.
- `kubectl top` reports current CPU and memory usage when the resource metrics API is available.
- Compare containers, replicas, and nodes at the same time to locate an outlier.
- `describe`, events, and live manifests add configuration and recent failure evidence.
- Treat resource readings as snapshots that narrow investigation, not proof of cause or history.
