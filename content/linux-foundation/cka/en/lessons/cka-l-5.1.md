---
id: cka-l-5.1
exam: cka
exam_version: "CKA Curriculum v1.37 competencies; exam environment Kubernetes v1.37"
objective_ids: [cka-5.1]
lang: en
title: "Troubleshooting clusters and nodes: conditions and events"
summary: "Diagnose node NotReady conditions, kubelet failures, and cluster health from describe output and events."
origin: ai-draft
sources:
  - url: https://v1-37.docs.kubernetes.io/docs/tasks/debug/debug-cluster/
    title: "Debugging Clusters (Kubernetes)"
    checked: 2026-12-23
    expect: ["kubectl describe node kube-worker-1"]
  - url: https://v1-37.docs.kubernetes.io/docs/reference/node/node-status/
    title: "Node Status (Kubernetes v1.37)"
    checked: 2026-12-23
    expect: ["SchedulingDisabled", "node.kubernetes.io/unreachable"]
  - url: https://v1-37.docs.kubernetes.io/docs/concepts/architecture/leases/
    title: "Leases (Kubernetes v1.37)"
    checked: 2026-12-23
    expect: ["kube-node-lease", "spec.renewTime"]
  - url: https://v1-37.docs.kubernetes.io/docs/concepts/overview/working-with-objects/field-selectors/
    title: "Field Selectors (Kubernetes v1.37)"
    checked: 2026-12-23
    expect: ["spec.nodeName", "involvedObject.name"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief A worker stopped reporting during a rollout
A reporting rollout is waiting for new replicas. Monitoring shows one worker, `worker-east-2`, as NotReady, but neighboring workers still serve traffic and `kubectl` can list Nodes. The incident commander asks for the last heartbeat, the impact on the reporting workload, and evidence that identifies which layer to investigate before restarting services.
:::

## Separate missing status from reported unhealthiness

Begin by confirming which cluster your terminal is using. A working API response for this context means you can investigate Node objects from the control plane. If the context instead points to the wrong cluster or every API request fails, a NotReady hypothesis is premature. Record the current context and the exact Node name. Compare the affected node with a healthy peer in the same environment. One stale worker and many stale workers present different incident scopes.

The Node `Ready` condition conveys more detail than the short STATUS column. `True` means the node is healthy and can accept Pods. `False` means the node is reporting an unhealthy status. `Unknown` can indicate the control plane has stopped receiving timely heartbeats. Look at the reason, message and transition time. A stale heartbeat can occur after kubelet failure or a break in connectivity between the node and API server. A single status line cannot distinguish those causes. The [Node status reference](https://v1-37.docs.kubernetes.io/docs/reference/node/node-status/) describes these conditions and the related node taints.

A node has a matching Lease in the `kube-node-lease` namespace. The kubelet updates its `spec.renewTime` as part of the heartbeat described in the [Lease reference](https://v1-37.docs.kubernetes.io/docs/concepts/architecture/leases/#node-heartbeats). Compare the most recent renewal with an unaffected worker, then read it again after an interval. A renewing timestamp establishes recent API updates. It does not show that the container runtime works or the node can start a Pod. A healthy Lease alongside `Ready=False` is a reason to inspect the message from the node and check the failing component directly.

| Evidence | Likely meaning | Check next |
|---|---|---|
| `Ready=Unknown` and stale Lease | A recent heartbeat did not reach the control plane | Kubelet process and node-to-API path |
| `Ready=False` and recently renewed Lease | The node can report, but some required condition or component is unhealthy | Reason and message, kubelet logs, and the named dependency |
| `Ready=True` and `SchedulingDisabled` | Node is healthy but scheduling is administratively disabled | `spec.unschedulable`, maintenance ticket, and any taints |
| `DiskPressure=True`, or memory or PID pressure | A resource shortage on the node affects placement or running Pods | The specific resource and its consumers |
| Nodes healthy but a Pod is Pending | Node health alone may be unrelated to this Pod | Scheduler events, requests, affinities and volumes |

`SchedulingDisabled` is a human-readable marker, not a Node condition. It reflects the node's `spec.unschedulable` field. Read taints separately. The control plane can add `node.kubernetes.io/unreachable` for `Ready=Unknown` and `node.kubernetes.io/not-ready` for `Ready=False`. A taint's effect and the Pod's tolerations determine whether it can schedule or be evicted. Do not remove a condition-related taint to paper over the underlying incident.

## Reproduce the vendor example with the ticket's worker name

The [Kubernetes cluster troubleshooting example](https://v1-37.docs.kubernetes.io/docs/tasks/debug/debug-cluster/#example-debugging-a-downunreachable-node) compares a Node listing with `kubectl describe node` on an unreachable worker. These read-only variants extend it with the heartbeat and workload placement. Use commands in a context you administer and substitute the actual Node name.

```bash
kubectl config current-context
kubectl get nodes -o wide
kubectl describe node worker-east-2
kubectl -n kube-node-lease get lease worker-east-2 -o jsonpath='{.spec.renewTime}{"\n"}'
kubectl get pods -A --field-selector spec.nodeName=worker-east-2 -o wide
```

The Node describe output gives conditions, taints, allocatable resources and recent events. The Pod field selector returns workloads assigned to that node across namespaces. Keep the affected workload separately identified by the namespace and Pod name so the system DaemonSets do not obscure a failing application. Read events on the affected Pod and identify its controller before making any change. During recovery a Deployment may create a different Pod on another node. Resolve that Pod's owner and readiness before treating an unchanged replica count as recovery.

The list above does not include Pods that have yet to be assigned. If the reporting Pod has no node name, use that Pod's `kubectl describe` output to find its scheduling events. Check requests against allocatable resources and compare the workload's selectors and tolerations with the eligible Nodes. A Node can be missing from the feasible set even when it reports Ready. The claim that a particular failed worker caused the rollout only holds if replacing its capacity or restoring that path lets this workload schedule.

When a worker is unreachable, API data about running containers can lag behind what is happening on that worker. Verify the fate of workloads with persistent storage or a single-writer requirement before using a forced recovery procedure. A replacement serving traffic on another worker is evidence for application recovery, while a stale old Pod record still requires investigation. Compare the Node condition's transition timestamp with the Lease renewal and the time of the incident alert. Those timestamps have different meanings. Their sequence helps identify whether the alert followed a lost connection or a newly reported component failure.

:::warning Keep evidence from before a restart
A symptom that disappears briefly after a restart still needs a diagnosis. Save the Node condition, last heartbeat, and time-bounded logs before resetting kubelet or its runtime. On an authorized node with a systemd-managed kubelet, use the node journal and service configuration to confirm what failed. Restrict log access to the authorized incident team.
:::

## Verify that the node and the workload both recover

After the repair, check that the Lease advances and that the Node returns to `Ready=True` without the original message reappearing. If the node was cordoned during the work, keep that administrative state in mind when reading the Node listing. Only return it to scheduling when the maintenance plan allows it. Check the original worker and the healthy peer again to confirm there is no growing pattern among nodes that use the same network or image.

Next confirm that the relevant controller can place a replacement replica and that it becomes Ready. If a Service fronts the rollout, check that the appropriate endpoint appears and that a real request from the reporting client succeeds. When the incident involves no evictions, verify service on the existing worker as well. If the Lease resumes but new Pods still fail to start, follow the Pod events and inspect the runtime or CNI status instead of repeating the repair.

Record the first failed condition, last observed heartbeat before recovery, repair time, renewed Lease and readiness confirmation. The time sequence makes it possible to connect the repair to the result and distinguish a recurring fault from old events that remain visible.

:::exam-lens Follow the failing evidence
Use Node conditions and its Lease to distinguish an unreachable worker from a worker which reports a fault. Use Pod scheduling and readiness events to prove the application effect before and after the repair.
:::
