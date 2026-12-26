---
id: kcn-l-fund-3b
exam: kcna
exam_version: Updated KCNA domains and competencies, effective no earlier than 2025-11-24
objective_ids:
- kcn-fund-3
lang: en
title: 'Scheduling: spreading and workload relationships'
summary: Use topology and Pod relationships to keep replicas available during routine
  failures.
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/concepts/scheduling-eviction/kube-scheduler/
  title: Kubernetes Scheduler
  checked: '2026-12-12'
  expect:
  - newly created Pods that have no Node assigned
- url: https://kubernetes.io/docs/concepts/scheduling-eviction/assign-pod-node/
  title: Assigning Pods to Nodes
  checked: '2026-12-12'
  expect:
  - topology spread constraints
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
A small online retailer has three API replicas, but all three landed in one rack after a node pool was rebuilt. A rack switch failure removed the entire service even though the cluster still had healthy capacity elsewhere. The platform ticket asks for a distribution policy that survives a single topology failure without pinning each replica to a particular machine. You must distinguish spreading, anti-affinity, and simple node selection.
:::

## What you need to know

### Topology labels define failure domains

Kubernetes scheduling policies need a way to understand which nodes share a location. Nodes commonly carry topology labels for zones and regions, and operators can use their own labels for racks or hardware domains. A topology key names the label that groups nodes into domains. The label is metadata, so its accuracy and consistent application remain operational responsibilities.

Topology spread constraints describe how matching Pods should be distributed across those domains. A selector identifies the Pods whose counts matter. `maxSkew` sets the allowed difference between the most and least populated eligible domains. `whenUnsatisfiable` determines whether a violation blocks scheduling or is only a preference. `DoNotSchedule` is a hard constraint. `ScheduleAnyway` allows placement and favors a placement that reduces skew.

A spread policy does not create capacity. If a domain has no eligible nodes, or requests cannot fit there, the scheduler may still leave a Pod Pending under a hard rule. The operator must make sure the selected nodes share the intended topology key and that each domain can serve the workload. A policy based on a missing or inconsistent label can produce confusing behavior.

### Anti-affinity and spread constraints answer related questions

Pod anti-affinity can prevent matching Pods from sharing a topology domain. It is useful when co-location is unacceptable, such as separating replicas across nodes. But required anti-affinity can become restrictive as replica count grows or topology becomes uneven. A strict one-Pod-per-node rule also requires enough eligible nodes for every replica.

Topology spread constraints express a balance objective and can cover more than one failure domain. They make it possible to allow some co-location while keeping the replica counts within a defined skew. This can be more flexible than a strict anti-affinity rule. Neither mechanism is an autoscaler, and neither guarantees service availability if application replicas are unhealthy or their storage and network dependencies fail.

Node affinity selects nodes based on node labels. Pod affinity and anti-affinity compare a Pod with other Pods. Topology spread counts matching Pods across domains. These mechanisms can be composed, but each adds a condition that may reduce the feasible set. Start from the failure scenario and use the smallest set of rules that protects it.

### Selector accuracy matters

The spread selector should match the labels on the Pods in the workload template. If it selects too many unrelated Pods, their counts distort distribution. If it selects no Pods, the scheduler has no useful population to balance. Labels on the workload's selector, Pod template, and topology constraint should be reviewed together during a change.

A deployment rolling update can temporarily create additional Pods. Think about whether old and new replicas share the selector and how those Pods affect skew. For a service with three replicas, a rollout can mean more than three matching Pods briefly exist. The policy must tolerate that ordinary change if uninterrupted rollout is expected.

## How it works in practice

This Deployment asks the scheduler to keep matching replicas reasonably balanced across zones. The selector matches the application label in the Pod template. `ScheduleAnyway` expresses that the team values balance but prefers a running replica over a strict placement block when zone capacity is uneven.

```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: store-api
spec:
  replicas: 3
  selector:
    matchLabels:
      app: store-api
  template:
    metadata:
      labels:
        app: store-api
    spec:
      topologySpreadConstraints:
      - maxSkew: 1
        topologyKey: topology.kubernetes.io/zone
        whenUnsatisfiable: ScheduleAnyway
        labelSelector:
          matchLabels:
            app: store-api
      containers:
      - name: api
        image: registry.example.net/store-api:5.2.0
        resources:
          requests:
            cpu: 200m
            memory: 192Mi
```

Before applying it, check node topology labels with `kubectl get nodes -L topology.kubernetes.io/zone`. Confirm there is more than one eligible zone and that requests fit in the target zones. After rollout, inspect Pod placement using `kubectl get pods -l app=store-api -o wide`, then count replicas by zone. If the spread is unexpected, check the label selector and node labels before changing `maxSkew`.

A strict availability policy could instead use `DoNotSchedule`, but that changes the failure mode. If one zone lacks eligible capacity, replacement replicas may remain Pending. This may be correct when a replica in the wrong location violates a requirement. The service owner must accept the tradeoff between strict distribution and scheduling availability.

## Comparison

| Policy | Question it answers | Operational tradeoff |
|---|---|---|
| Node affinity | Which nodes qualify or rank higher? | Can narrow the node set sharply |
| Pod anti-affinity | Should matching Pods avoid sharing a domain? | Required rules may block replicas when capacity is scarce |
| Topology spread | How balanced should matching Pods be among domains? | Strict mode can leave Pods Pending |
| No topology policy | Where can each Pod fit? | Replicas may cluster in one failure domain |

### Capacity planning for topology rules

Count eligible nodes and estimate requested capacity in each domain before enforcing strict distribution. Three replicas across three zones require an eligible placement opportunity in every zone if exact evenness is the goal. A maintenance window that removes one zone reduces the available domains and may cause a strict policy to hold a replacement Pod. The policy can preserve the distribution invariant while reducing the number of running replicas, so availability objectives must be considered together.

Topology labels should reflect real failure boundaries. If two zones share a power dependency but the policy treats them as independent, the distribution may look balanced without surviving the targeted event. Conversely, labeling every rack as a separate domain can overconstrain a small cluster. Validate the map with the infrastructure team and periodically compare labels to actual topology.

Observe distribution after both normal scheduling and rollout. A steady-state count can look correct while a rolling update temporarily concentrates new Pods. Inspect the Pod template, selector, rollout strategy, and events as one change. If the scheduler cannot satisfy the policy, decide whether to add capacity, change the rollout pace, or alter the availability requirement. Avoid editing the constraint first simply to make the warning disappear.

:::warning Common pitfalls
- **Assuming the topology label exists everywhere.** Inspect node labels and repair inconsistent metadata before relying on the constraint.
- **Selecting the wrong Pods.** A selector mismatch means the scheduler counts the wrong population or none at all.
- **Treating `ScheduleAnyway` as a guarantee.** It influences ranking; it does not force an exact distribution.
- **Making every rule strict.** Required spread plus required anti-affinity can leave no feasible node during rollout.
- **Expecting scheduling policy to replace resilience design.** Health checks, capacity, application behavior, and dependencies still determine service recovery.
:::

:::predict A team sees one new Pod remain Pending while existing replicas serve traffic. Its event reports an untolerated taint, and a separate dashboard shows moderate CPU use on that node. What evidence determines whether to change placement policy or the Pod specification?
Inspect node taints, the Pod tolerations, and the workload’s documented placement intent. Moderate CPU use does not explain an untolerated taint. If the workload is approved for that node pool, add the narrowly scoped matching toleration through the reviewed workload change. Otherwise preserve the taint and use an eligible node.
:::

```oca-lab
{
  "id": "kcna-fund-3b-taint-triage",
  "type": "branch",
  "title": "Triage a tainted node pool",
  "prompt": "A workload is Pending with an untolerated taint. Decide whether policy allows placement, then verify the resulting placement.",
  "start": "intent",
  "nodes": {
    "intent": {
      "prompt": "Events name node-role.kubernetes.io/isolated:NoSchedule. The service owner says this batch worker may use the isolated pool, but the deployment has no toleration. What should the change propose?",
      "choices": [
        {
          "label": "Add the exact approved toleration to the worker template and review the change with the pool owner.",
          "next": "verify",
          "verdict": "best",
          "outcome": "The workload intent matches a specific protected pool",
          "explain": "The event identifies the blocker, and owner confirmation establishes intended placement. A narrow toleration preserves the node taint for other workloads."
        },
        {
          "label": "Remove the node taint so every pending workload can schedule.",
          "verdict": "avoid",
          "outcome": "A node-wide boundary is removed to solve one workload issue",
          "explain": "Removing the taint broadens access for all workloads and exceeds the evidence for this service."
        }
      ]
    },
    "verify": {
      "prompt": "The updated Pod is scheduled on the isolated node. What confirms the change completed safely?",
      "choices": [
        {
          "label": "Close the ticket when kubectl get shows a node name.",
          "verdict": "avoid",
          "outcome": "Scheduling is treated as proof of healthy operation",
          "explain": "Placement proves only that scheduling succeeded; readiness and workload evidence remain necessary."
        },
        {
          "label": "Check the Pod node, readiness, worker logs, and the expected batch result, then record the change.",
          "verdict": "best",
          "outcome": "Placement and service behavior are both confirmed",
          "explain": "A scheduled state alone does not establish that the worker is ready or processing correctly."
        }
      ]
    }
  }
}
```

:::exam-lens Exam focus
- Identify the topology key and label selector in a spread constraint.
- Contrast hard spread with best-effort balancing.
- Choose between avoiding co-location and limiting count skew.
- Recognize why capacity and label quality affect placement.
:::

## Summary

- Topology labels group nodes into failure domains.
- Spread constraints balance matching Pods across those domains.
- `DoNotSchedule` can block a Pod when it would violate skew.
- Anti-affinity prevents co-location, while spread controls balance.
- Validate selectors, labels, and available capacity before diagnosing the scheduler.
