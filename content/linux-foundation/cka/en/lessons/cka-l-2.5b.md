---
id: cka-l-2.5b
exam: cka
exam_version: "CKA Curriculum v1.37 competencies; exam environment Kubernetes v1.37"
objective_ids: [cka-2.5]
lang: en
title: "Affinity, anti-affinity, and taints for placement control"
summary: "Steer scheduling with node selectors, affinity rules, pod anti-affinity, and taints with tolerations."
origin: ai-draft
sources:
  - url: https://v1-37.docs.kubernetes.io/docs/concepts/scheduling-eviction/assign-pod-node/
    title: "Assigning Pods to Nodes (Kubernetes v1.37)"
    checked: 2026-12-23
    expect: ["requiredDuringSchedulingIgnoredDuringExecution", "topologyKey"]
  - url: https://v1-37.docs.kubernetes.io/docs/concepts/scheduling-eviction/taint-and-toleration/
    title: "Taints and Tolerations (Kubernetes v1.37)"
    checked: 2026-12-23
    expect: ["NoSchedule", "NoExecute", "tolerationSeconds"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scheduling ticket: reserve fast storage nodes for batch processing
A cluster has two worker pools. One pool has a local SSD tier approved for an intensive report-indexing job. The general-purpose pool should keep serving other workloads. The team labels the SSD nodes and adds a taint to discourage unrelated placement. The first job Pod stays Pending because the label requirement is present but its template lacks the matching toleration. The change ticket asks you to enforce the node choice and verify what happens if eligible capacity runs out.
:::

## Separate eligibility, preference and repulsion

A node label describes an attribute. `nodeSelector` requires that the chosen node have every label specified in the selector. Required node affinity can express more complex rules through match expressions. Preferred affinity influences the score of eligible nodes but does not guarantee placement on a matching node. When your job requires a particular disk tier, use a requirement. When the property is an optimization, use a preference and plan for a node that does not match it.

A taint on a node repels Pods that do not tolerate it. A toleration removes that barrier for an eligible Pod. It does not attract the Pod to the tainted node. A workload that must use the dedicated pool needs both a rule selecting that pool and a toleration for its taint. A workload with a toleration but no placement rule can still run on an untainted node. This difference is visible when both pools have spare capacity.

| Requirement | Control | Consequence if the target is unavailable |
|---|---|---|
| Require labels on a node | `nodeSelector` or required `nodeAffinity` | The Pod remains unscheduled until a node satisfies the rule and other constraints |
| Prefer a faster or nearer node | Preferred `nodeAffinity` | The scheduler can pick another eligible node |
| Keep conflicting workloads apart | Pod anti-affinity with the requested topology | A hard anti-affinity constraint can prevent placement if every matching topology is occupied |
| Repel unrelated placement | A taint and narrowly scoped tolerations | A Pod without a matching toleration cannot schedule on a `NoSchedule` node |

`IgnoredDuringExecution` means a label change does not cause the corresponding affinity rule to evict a running Pod after scheduling. It does not cancel other eviction mechanisms. A `NoSchedule` taint normally affects new placement. `PreferNoSchedule` is a soft avoidance. `NoExecute` can affect both new scheduling and Pods already bound. A matching `NoExecute` toleration can specify `tolerationSeconds`, which determines how long the Pod can remain bound while that taint persists. Review the impact on existing workloads before changing taints on a shared node.

## Reuse the upstream affinity example on the intended pool

The Kubernetes [required node affinity sample](https://v1-37.docs.kubernetes.io/docs/concepts/scheduling-eviction/assign-pod-node/#node-affinity) filters nodes by label. The [dedicated nodes example](https://v1-37.docs.kubernetes.io/docs/concepts/scheduling-eviction/taint-and-toleration/#example-use-cases) pairs a taint with a label. This sandbox adaptation uses a `storage-tier=fast-ssd` label and a `dedicated=reporting:NoSchedule` taint already applied by the cluster owner. Inspect node settings first. Do not label or taint shared nodes as part of this exercise. Use a disposable Pod in an authorized `stage` namespace to test the scheduling behavior.

```yaml
apiVersion: v1
kind: Pod
metadata:
  name: report-placement-check
  namespace: stage
  labels:
    app: report-placement-check
spec:
  affinity:
    nodeAffinity:
      requiredDuringSchedulingIgnoredDuringExecution:
        nodeSelectorTerms:
          - matchExpressions:
              - key: storage-tier
                operator: In
                values:
                  - fast-ssd
  tolerations:
    - key: dedicated
      operator: Equal
      value: reporting
      effect: NoSchedule
  containers:
    - name: check
      image: registry.k8s.io/busybox:1.27.2
      command: ["/bin/sh", "-c", "sleep 300"]
      resources:
        requests:
          cpu: "100m"
          memory: "64Mi"
```

This Pod still needs a node with enough allocatable capacity and without other unmatched taints. The selection terms in required node affinity are alternatives: a node can satisfy any term. Expressions within a term are combined. If a Pod also has `nodeSelector`, the node has to satisfy both the selector and the required affinity. Review the admitted Pod when investigating a mismatch, as policy or a controller can add defaults that were absent from the source snippet.

Save the manifest as `report-placement-check.yaml`. In the sandbox, inspect nodes with the required label and then check the assigned node or scheduler event. A label query shows candidate nodes. It does not guarantee they are schedulable or that resources are available.

```bash
kubectl get nodes -l storage-tier=fast-ssd
kubectl apply -f report-placement-check.yaml
kubectl -n stage get pod report-placement-check -o wide
kubectl -n stage describe pod report-placement-check
```

Check the exact taint key, value and effect on the selected node. `operator: Equal` in the example restricts this toleration to `dedicated=reporting`. A broader `Exists` operator on the same key can tolerate values the team did not intend to allow. If the Pod is Pending, inspect the scheduling event before adding a broader toleration. The event can name an untolerated taint, a label mismatch, or insufficient resources. A Pod sometimes has multiple unsatisfied constraints at once, so verify all the requirements after making the first correction.

## Spread workloads at the topology level that matters

Node affinity evaluates node labels. Pod affinity and anti-affinity look at other Pods' labels and a `topologyKey`. With `kubernetes.io/hostname`, for example, Pod anti-affinity can discourage two matching replicas from being on the same host. A zone topology can express a stronger failure-domain requirement in a suitably configured cluster. For user-facing workloads, decide whether the rule is a hard availability requirement or an acceptable preference during a capacity shortage. A required anti-affinity rule can block a requested replica if there is no eligible topology distinct from the existing matches.

Check topology labels across the intended nodes before updating a production workload. If host spreading is intended but the new Pod still lands next to another replica, confirm the Pod label selector, the topology key and whether the term is required or preferred. If a workload remains Pending after a correct toleration was added, investigate the remaining affinity and capacity requirements. Adding more permissive placement terms without reading that evidence can defeat the reason the dedicated pool exists.

:::predict A Pod tolerates the dedicated pool's taint. It has no node selector or affinity. Must the scheduler place it on an SSD node?
No. The toleration permits placement on a node with the matching taint, subject to all other constraints. It does not require the SSD label. Add a placement requirement when the workload cannot run on another pool.
:::

## Verify the negative case as well as successful placement

In the dedicated sandbox, compare two Pod templates with equivalent resource requests and the same hard requirement for the SSD label. Give the first template the matching toleration and omit it from the second. If there are no other matching nodes and the SSD node has capacity, only the first should be able to schedule. Inspect the event for the second Pod to confirm the taint is the actual reason. A test that only proves correct placement of the first Pod does not demonstrate that the pool repels unrelated Pods.

Test the other direction with a Pod that tolerates the taint but has no hard node requirement. It may land on an untainted node. That is permitted placement, even if a particular test happens to land on an SSD node instead. The rule syntax and scheduler event provide stronger evidence than reproducing a specific scoring outcome. Keep tests scoped to the sandbox and remove their disposable Pods after capturing results.

:::exam-lens Read eligibility and eviction as separate requirements
Use labels to select the intended nodes, tolerations to admit the Pod past matching taints, and topology rules to control placement relative to other Pods. Verify the assigned node or the precise scheduling event before closing the task.
:::
