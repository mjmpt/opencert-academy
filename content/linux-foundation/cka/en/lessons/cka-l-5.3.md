---
id: cka-l-5.3
exam: cka
exam_version: "CKA Curriculum v1.37 competencies; exam environment Kubernetes v1.37"
objective_ids: [cka-5.3]
lang: en
title: "Monitoring resource usage with metrics and top"
summary: "Monitor node and pod resource usage with metrics server, kubectl top, and describe allocated resources."
origin: ai-draft
sources:
  - url: https://v1-37.docs.kubernetes.io/docs/tasks/debug/debug-cluster/resource-metrics-pipeline/
    title: "Resource metrics pipeline (Kubernetes v1.37)"
    checked: 2026-12-23
    expect: ["working set", "average core usage"]
  - url: https://v1-37.docs.kubernetes.io/docs/reference/kubectl/generated/kubectl_top/kubectl_top_pod/
    title: "kubectl top pod (Kubernetes v1.37 CLI reference)"
    checked: 2026-12-23
    expect: ["--containers", "--sort-by"]
  - url: https://v1-37.docs.kubernetes.io/docs/concepts/configuration/manage-resources-containers/
    title: "Resource Management for Pods and Containers (Kubernetes v1.37)"
    checked: 2026-12-23
    expect: ["resource request", "kube-scheduler"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief A report queue grows while the node average looks normal
During the monthly close, the reporting service finishes fewer requests per minute and one Pod restarts. The incident ticket contains a cluster-wide average from earlier in the day. Take a current snapshot of resource usage, identify the containers contributing to it, and compare those readings with the actual requests and limits. Determine whether the next check belongs to application monitoring, scheduling, container limits or the metrics pipeline.
:::

## Interpret what the metrics API reports

Metrics Server collects resource measurements from kubelets and exposes them through the Metrics API. `kubectl top` reads that API. The [Kubernetes resource metrics reference](https://v1-37.docs.kubernetes.io/docs/tasks/debug/debug-cluster/resource-metrics-pipeline/) shows how measurements move between the runtime, kubelet and Metrics Server. That path is also used by components such as a HorizontalPodAutoscaler when configured to use resource metrics. An API can be serving application objects while the separate metrics path is unavailable.

CPU usage is an average rate over the measurement window. A reading of 350 millicores represents an average of 0.35 CPU cores during that window. It does not stand for 35 percent of a Pod request unless the relevant request is one core. The clock timestamp and window can matter when a batch Pod cycles between a short burst and idle time. Compare readings during the period of the actual symptom. One sample after the backlog fell can hide the earlier burst.

Memory usage in the resource metrics API is the observed working set at collection time. It estimates memory in use and can include some cached data. It need not match a host process list or the application's heap exactly. A later working set for a restarted container also does not tell you how much memory its previous process held. Look up the container's last termination reason and exit details, then use historical monitoring if your environment captures it. The API does not provide disk, latency, request throughput, or CPU throttling history through `kubectl top`.

| Evidence | What it answers | What you still need |
|---|---|---|
| `kubectl top node` | Snapshot of node CPU and memory | Node health, pressure, and allocatable resources |
| `kubectl top pod --containers` | Current usage for containers in a Pod | Actual resources from admitted Pod spec and previous termination state |
| Pod spec requests | Values used in scheduling and some utilization calculations | Observed workload usage and headroom |
| Pod spec limits | Configured limits for the resource | Runtime evidence that a specific limit affected the workload |
| Application metrics | Latency, error rate and work processed | Correlation with the exact replicas and measurement windows |

## Compare the active report Pod with its request and limit

These commands adapt the [kubectl top pod examples](https://v1-37.docs.kubernetes.io/docs/reference/kubectl/generated/kubectl_top/kubectl_top_pod/#examples). The Pod name and namespace are from the reporting ticket. Read the named Pod's admitted configuration, since a LimitRange or another admission component can change resource fields when the Pod is created. Keep the measurements and Pod ID together.

```bash
kubectl top node
kubectl -n reports top pod --sort-by=cpu
kubectl -n reports top pod report-worker-6f7d --containers
kubectl -n reports get pod report-worker-6f7d -o yaml
kubectl -n reports describe pod report-worker-6f7d
```

Suppose the report container reports 600m CPU during a sample and requests 200m. The measured value is three times the request. The container could be using spare CPU on its node. If its configured CPU limit is 800m, that sample alone provides no proof of throttling. Verify throttle metrics and slowdown during load if those metrics are available. Meanwhile, compare the Pod's CPU and memory requests with the node's allocatable resources and scheduled workload. The scheduler relies on requests and constraints when placing Pods. It does not use a snapshot of spare CPU as permission to ignore those requests.

A 450 MiB working set paired with a 512 MiB memory limit leaves limited headroom in this particular measurement, but the metric does not reconstruct the moment of a restart. In the example ticket, read the previous termination status to see whether it reports `OOMKilled`. Compare it with the container's memory limit and the Node's conditions. An application exit or failed liveness probe can also cause restarts. Fix the issue that matches the timestamps and status, avoiding a blanket increase to every Pod limit. Raising requests may also reduce placement options, which matters if the rollout already has Pending replicas.

## Diagnose an unavailable metrics path separately

When top cannot fetch data, note whether all namespace and node requests fail or only metrics for one newly created Pod are missing. Newly started workloads may not have a measurement yet. If several older Pods across namespaces lack measurements, inspect the configured metrics API registration first. When your cluster uses the aggregated Metrics API, the APIService shows whether requests can reach it. Query the authorized status for `v1beta1.metrics.k8s.io` and check its conditions. Look up the installed metrics component through your cluster inventory rather than assuming a Deployment name or namespace.

```bash
kubectl get apiservice v1beta1.metrics.k8s.io
kubectl describe apiservice v1beta1.metrics.k8s.io
kubectl get --raw='/apis/metrics.k8s.io/v1beta1/namespaces/reports/pods'
```

A missing APIService can indicate Metrics Server was never installed. A registered yet unavailable API can indicate routing, readiness, or configuration problems. Confirm the configured Service and backing Pods are reachable. If the API works but a particular node lacks metrics, inspect the collection errors from the metrics component for that node and verify the expected kubelet endpoint and credentials under the cluster's standard trust configuration. Compare a working node with the affected node and use the messages to decide whether collection or the workload itself requires attention.

The raw response includes measurement timestamps and windows for returned Pods. Use those fields when comparing sample times across nodes. Collect the Pod inventory separately, since the absence of a Pod in the metrics response is distinct from a Pod reporting low usage. A permission error is also a separate result. Review access to the metrics API with the account running the check before drawing conclusions about the collection service.

## Recheck at the workload's actual operating point

Reproduce the observed load with approved inputs in staging, or use measurements collected during a representative production window. Record the request rate, latency or queue time, actual CPU usage, requests, memory measurements and any termination reason. A higher CPU number could mean the newly healthy worker is processing more reports. Correlate that number with throughput and error rates before interpreting it as a regression. If a fix changes scheduling requests, verify replacement Pods still land on eligible nodes. If it changes limits, verify the restart pattern and the application's work complete within its expected time.

Compare several samples taken during the same kind of workload. Include the affected sidecar when its resource usage competes with the application container or brings its own limit into play. Close the ticket with the application outcome and the observed resource changes, rather than substituting a single utilization reading for the service result.

:::exam-lens Compare usage, requests and limits
Use the correct level of metrics for the question. Verify Metrics API access when samples are missing, then use Pod state and workload evidence to interpret the readings.
:::
