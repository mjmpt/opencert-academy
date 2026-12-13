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
  - url: https://kubernetes.io/docs/concepts/configuration/manage-resources-containers/
    title: "Resource Management for Pods and Containers (Kubernetes)"
    checked: 2026-12-13
    expect: ["Requests and limits", "cpu limits are enforced by CPU throttling"]
  - url: https://kubernetes.io/docs/concepts/policy/resource-quotas/
    title: "Resource Quotas (Kubernetes)"
    checked: 2026-12-13
    expect: ["Resource quotas are a tool for administrators", "aggregate resource consumption per namespace"]
  - url: https://kubernetes.io/docs/concepts/scheduling-eviction/node-pressure-eviction/
    title: "Node-pressure Eviction (Kubernetes)"
    checked: 2026-12-13
    expect: ["usage relative to requests"]
  - url: https://kubernetes.io/docs/concepts/workloads/pods/pod-qos/
    title: "Pod Quality of Service Classes (Kubernetes)"
    checked: 2026-12-13
    expect: ["Guaranteed", "Burstable", "BestEffort"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

One noisy team consumes every node CPU and starves neighbours. The scheduler happily packs pods because requests are tiny guesses. The administrator sets honest requests and limits per workload, adds a LimitRange defaulting missing values, and caps the namespace with a ResourceQuota. Admission and scheduling resource fields are explicit CKA competency territory. The audit compares kubectl top output against declared requests and finds production pods using three times their request while staging pods use a tenth of theirs.

## What you need to know

### Requests schedule, limits constrain

CPU and memory requests are scheduling reservations: the scheduler places pods where allocatable capacity covers requests. Limits are ceilings enforced by the runtime: CPU limits throttle, memory limits can lead to reactive OOM kills. Requests should reflect normal usage; limits should reflect tolerable maximums. Undersized requests cause contention that limits cannot fix. The scenario audits workloads whose requests sum far below real usage, causing node overcommit and throttling storms. Honest numbers come from metrics history, not template copy-paste. Measurement starts with the metrics pipeline. When metrics-server is installed, kubectl top pod and kubectl top node show current usage per workload, and kubectl describe pod repeats the requests and limits the runtime actually received. Set the request near the level the container holds during normal load, with modest headroom for bursts, and set the limit at the level where throttling or a kill is preferable to letting the workload consume the node. CPU is expressed in cores or millicores, so 500m means half a core and 100m means one tenth of a core. Memory uses binary suffixes such as Mi and Gi, and case matters because m alone means millibytes. The scheduler compares the sum of pod requests on a node against node allocatable capacity, which already subtracts system reservations from raw capacity. When that sum exceeds allocatable, new pods stay Pending with FailedScheduling events even though the node looks idle. A container may use more than its request when spare capacity exists, a behaviour called bursting, but the scheduler never promises that spare capacity. Undersized requests therefore do not save resources. They only move the shortage from admission time to runtime contention, where the symptoms arrive as throttling, latency, and kills instead of a clean scheduling refusal.

Requests reserve placement. Limits enforce ceilings. Both need measured values.

### LimitRange defaults missing values

A LimitRange in a namespace supplies default requests and limits, and min or max bounds enforced at admission. Pods omitting resources inherit defaults instead of running unbounded guesses. Admission rejects pods violating min or max constraints. The administrator adds production defaults matching platform standards so new services start sane. LimitRange applies per container or pod level depending on type. Exam tasks create LimitRanges and verify pod specs after admission by describing created pods, because defaults materialise on objects rather than manifest files. The defaults only exist where a LimitRange object exists, because the admission plugin that applies them works namespace by namespace. A LimitRange can carry a Container entry with default, defaultRequest, min, and max fields, a Pod entry that bounds the whole pod, and a PersistentVolumeClaim entry for storage requests. The maxLimitRequestRatio field adds a ratio rule, rejecting a container whose limit exceeds its request by more than the configured factor. That ratio rule is the usual answer when a team sets honest requests and then removes the ceiling to fix throttling. Because defaults are applied by the API server at admission, the stored pod object shows the effective values even when the manifest omitted them. Read the pod back with kubectl get pod -o yaml and compare the resources block against the LimitRange shown by kubectl describe limitrange. Expect a mismatch between the manifest in Git and the live object whenever defaults fired. That mismatch is normal admission behaviour, not drift, but it confuses reviewers who diff files instead of reading cluster state. Teams that use GitOps pipelines should document the namespace defaults next to the manifests so reviewers know where the extra numbers came from.

Defaults appear on admitted pods. Verify specs, not just manifests.

### ResourceQuota caps namespace consumption

ResourceQuota limits aggregate namespace resources: total CPU requests, memory, pod counts, PVC counts, and object counts. Admission rejects creations exceeding quota with clear errors. Quotas give teams predictable ceilings independent of node capacity. The scenario caps staging namespace pods and CPU so experiments cannot consume the production node pool. Quota status tracks used versus hard values. Combining LimitRange floors with ResourceQuota ceilings creates sane workload envelopes per namespace. Quota keys name exactly what is counted, such as requests.cpu, requests.memory, limits.cpu, limits.memory, count/pods, or requests.storage for persistent volume claims. When a quota exists for cpu or memory, every new pod in that namespace must carry requests or limits for that resource, and admission rejects pods that omit them. The rejection arrives as a 403 error stating that the pod exceeded quota and naming the constrained resource. That error is the enforcement working, not a cluster fault. Read the current position with kubectl describe quota, which shows Used against Hard for every tracked resource, before changing any limit. Quota never evicts or resizes pods that already run. It only refuses new creations, so a namespace can sit over its intended level until workloads restart or are deleted. Quotas are also independent of node capacity. Adding nodes does not raise a namespace quota, and a quota can be far below or far above what the nodes could supply. Scope selectors can narrow a quota to pods of one PriorityClass, which lets a platform team reserve a separate envelope for critical system workloads inside a shared namespace.

Quotas bound namespaces. LimitRanges shape individual pods. Use both.

### Quality of service derives from requests and limits

Pods receive Guaranteed, Burstable or BestEffort QoS classes. For the container-level configuration in this example, Guaranteed requires every container to have matching requests and limits for both CPU and memory. BestEffort means no container has CPU or memory requests or limits. Other pods are Burstable.

Under memory pressure, kubelet first considers pods using more than their requests. Within each group it considers lower priority first, then usage relative to requests. QoS can help estimate the outcome. The kubelet does not sort pods by QoS class. Compare memory use and requests for each candidate before you explain a particular eviction.

Distinguish a container termination from a pod eviction. A container that exceeds its memory limit may be killed by the kernel. Whether it restarts depends on its restart policy. A kubelet eviction ends the pod. A controller may create a replacement if the workload still needs one. Check container termination reasons and pod status separately.

QoS class helps explain eviction risk. Check request overage and Priority before predicting a victim.

Verification means reading cluster state back through a second command rather than remembering the apply you issued. For the noisy neighbour saturation, describe the object with kubectl get and kubectl describe, then check the fields that grade the task: image, replicas, ready count, endpoints, bindings, or conditions. Watch rollout and readiness settle instead of assuming the API accepted equals the cluster converged, because controllers reconcile asynchronously and exam snapshots wait for ready state. Check neighbours too: a Service with the wrong selector, a PVC bound to the wrong PV, or a NetworkPolicy selecting the wrong pods all pass apply while failing behaviour. Record the exact kubectl output with timestamps in the ticket, since on a performance exam the controller-visible state is the only evidence that counts, and behaviour after your fix is what the grader simulates. Treat the noisy neighbour saturation as a convergence problem rather than a single command: the API server accepting your manifest is the starting pistol, not the finish line, because controllers, kubelets, and cloud integrations each need their own reconciliation passes before the desired state becomes observable behaviour. Build second-source checks matched to the object type. Deployments converge through ReplicaSet counts and rollout status. Services prove themselves through DNS answers and endpoint slices, never through Service YAML alone. Storage claims prove themselves through Bound status and successful pod mounts in sequence. Nodes prove themselves through conditions returning to Ready with kubelet logs free of the original fault. When two sources disagree, the controller-visible runtime state wins over configuration intentions, and the fix belongs at the source layer feeding the mistaken view. Record command output with timestamps in the ticket, enrol a peer to reproduce your checks without your narration, and only then declare completion. That discipline converts lucky applies into defensible operations, and on a timed performance exam it also stops the most expensive failure mode of all: moving to the next task while the previous one quietly never converged. Under time pressure, run the fastest read-only proof first and the slowest convergence watch second, so partial progress is banked in evidence before the clock forces a decision about where attention earns the most marks.

## How it works in practice

Bound a namespace with requests, limits, LimitRange, and ResourceQuota.

1. Audit current pod requests against actual usage from metrics.
2. Set requests and limits on containers per measured usage.
3. Apply a LimitRange with production defaults and bounds.
4. Apply a ResourceQuota capping namespace CPU, memory, and pod count.
5. Verify admission defaults on new pods and quota rejections on excess.

The first document is a container fragment. Place it inside a container specification. Apply only the second document as a standalone LimitRange.

```yaml
resources:
  requests: {cpu: "250m", memory: "256Mi"}
  limits: {cpu: "500m", memory: "512Mi"}
---
apiVersion: v1
kind: LimitRange
metadata: {name: defaults, namespace: production}
spec:
  limits:
  - type: Container
    default: {cpu: "500m", memory: "512Mi"}
    defaultRequest: {cpu: "250m", memory: "256Mi"}
    max: {cpu: "2", memory: "2Gi"}
```

Container resources separate reservation from ceiling in milliCPU and MiB units exam tasks expect fluently. LimitRange defaults materialise on pods omitting resources, while max bounds reject greedy specs at admission. The LimitRange pairs with a namespace ResourceQuota in the full workflow, bounding individual pods and aggregate consumption together.

| Mechanism | Scope | Enforced by |
|---|---|---|
| requests | Per container scheduling | Scheduler placement |
| limits | Per container ceiling | Runtime throttling or kill |
| LimitRange | Namespace defaults and bounds | Admission controller |
| ResourceQuota | Namespace aggregates | Admission controller |

## Common pitfalls

- **Copy-paste resource guesses.** Overcommit and kills follow. Measure usage first.
- **Limits without requests.** Scheduling ignores reality. Set both deliberately.
- **Tiny requests to fit nodes.** Scheduler packs lies. Honest requests place truthfully.
- **Treating QoS as a fixed eviction order.** QoS class alone does not determine every victim. Review requests and Priority too.
- **Quota without LimitRange.** Pods still start unbounded within cap. Pair mechanisms.

## Exam focus

- Set requests and limits from measured usage.
- Apply LimitRanges for defaults and bounds.
- Apply ResourceQuotas bounding namespaces.
- Explain QoS classes and eviction implications.

## Summary

- The noisy neighbour saturation comes first: read current cluster state before changing anything.
- **Requests schedule, limits constrain**: CPU and memory requests are scheduling reservations: the scheduler places pods where allocatable capacity covers requests.
- **LimitRange defaults missing values**: A LimitRange in a namespace supplies default requests and limits, and min or max bounds enforced at admission.
- **ResourceQuota caps namespace consumption**: ResourceQuota limits aggregate namespace resources: total CPU requests, memory, pod counts, PVC counts, and object counts.
- **Quality of service derives from requests and limits**: Pods receive Guaranteed, Burstable, or BestEffort QoS classes from their requests and limits. Under memory pressure, kubelet eviction ranking considers whether usage exceeds requests, pod priority, and usage relative to requests. QoS class is a useful guide to that ranking, not the complete ranking rule.
- Prove controller-visible state with describe output and ready counts, not apply success alone.
