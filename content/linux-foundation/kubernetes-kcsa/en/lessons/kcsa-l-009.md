---
id: kcsa-l-009
exam: kubernetes-kcsa
exam_version: Current public CNCF KCSA Curriculum (unversioned)
objective_ids:
- kubernetes-kcsa-2.3
lang: en
title: Scheduler decisions and the control plane boundary
summary: Trace how kube-scheduler filters and scores candidate nodes, then binds a Pod through the API server.
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/concepts/scheduling-eviction/kube-scheduler/
  title: Kubernetes Scheduler
  checked: '2026-12-13'
  expect:
  - the scheduler finds feasible Nodes for a Pod
  - runs a set of functions to score the feasible Nodes
- url: https://kubernetes.io/docs/reference/scheduling/config/
  title: Scheduler Configuration
  checked: '2026-12-13'
  expect:
  - You can customize the behavior of the kube-scheduler
  - A scheduling Profile allows you to configure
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
A regional payments provider adds a latency-sensitive reporting service to a Kubernetes cluster. The Pod stays Pending even though every node appears healthy, and a deployment engineer proposes setting `spec.nodeName` to force it onto a nearby worker. The platform team needs to determine whether the scheduler is rejecting the nodes, ranking them poorly, or unable to complete its API interaction. The team must preserve policy and avoid bypassing placement controls during the incident.
:::

## What you need to know

### Scheduler responsibility

The scheduler is a control plane component. It watches for Pods that have no assigned Node, evaluates their requirements against the cluster's current view, and asks the API server to record a placement. It does not start the container. The kubelet on the selected node observes the assignment and works with the container runtime to make the Pod run. This division matters during diagnosis: a successful binding means placement was recorded, not that image pull, volume mount, or application startup succeeded.

For each pending Pod, the scheduler first identifies feasible nodes. It checks hard constraints such as resource requests, node selectors, required node affinity, taints without matching tolerations, volume topology, and other enabled filters. If no node passes, the Pod remains unscheduled. A scheduler event usually describes a constraint or resource shortage. Investigate the Pod's requests and placement rules alongside node labels, allocatable capacity, taints, and storage topology. A healthy Node condition alone does not mean that node is feasible for every workload.

### Filtering, scoring, and binding

Filtering answers whether a candidate is allowed to run the Pod. Scoring ranks the candidates that survived. A score is relative to the configured scoring behavior, not a promise that a node is globally best for application performance. Resource balancing, topology spread, affinity, image locality, and plugin configuration can affect ranking. If two nodes tie, the scheduler may choose either. Avoid reading a placement as evidence that the scheduler knows application latency or business priority unless those properties are represented by constraints or plugins.

After selecting a node, kube-scheduler binds the Pod through the API server. That write makes the placement visible to other components. Network controls and API authentication therefore protect the scheduler's control-plane communication. The scheduler uses a kubeconfig to connect to the API server and needs only the rights required by its role. Protect the kubeconfig and its credentials as control-plane assets. A compromised scheduler identity can affect placement or related objects according to its granted permissions.

### Configuration and security boundaries

The scheduler supports profiles that select plugin behavior at scheduling extension points. A profile is a configuration mechanism, not a separate security boundary. Multiple profiles in one scheduler process share its queue and cache. Separate scheduler processes do not coordinate placement decisions automatically, so operators need to prevent them from competing for the same nodes. A Pod chooses a profile through its scheduler name. Incorrect naming can leave it pending if no matching scheduler handles it.

Keep scheduler configuration and kubeconfig under controlled ownership. Review changes to enabled or disabled plugins, plugin weights, scheduler names, and API endpoints. Restrict access to control-plane hosts and the scheduler's files. For an incident, use API events and scheduler logs to distinguish a rejected candidate from an API connection or authorization failure. Do not solve a policy mismatch by granting broad cluster permissions or by assigning the Pod directly to a node.

| Stage | Question answered | Useful evidence |
|---|---|---|
| Queue and filtering | Which nodes satisfy hard requirements? | Pod events, requests, labels, taints, volume constraints |
| Scoring | Which feasible node ranks highest under active rules? | Scheduler profile, plugin settings, candidate node properties |
| Binding | Was the selected node recorded through the API? | Pod `spec.nodeName`, scheduler logs, API audit records |
| Node execution | Did the assigned node start the workload? | Kubelet events, image and volume status, container state |

## How it works in practice

The on-call engineer first inspects the exact Pod and its events. A command such as `kubectl describe pod report-worker-7c8d9 -n reporting` can show that a required label has no matching node. The team compares the Pod's node selector to node labels rather than guessing from node health:

```sh
kubectl get pod report-worker-7c8d9 -n reporting -o yaml
kubectl get nodes --show-labels
kubectl describe pod report-worker-7c8d9 -n reporting
```

Suppose the Pod requires `topology.kubernetes.io/zone: zone-b`, but all reporting nodes are labeled `zone-a`. The scheduler correctly finds no feasible node. The fix is to correct the approved placement rule or provide capacity in the intended zone. Setting `nodeName` would skip normal scheduler placement for that Pod and can hide the actual mismatch. It also forfeits the scheduler's ordinary evaluation of constraints for that assignment.

If two or more nodes pass filtering, the operator then checks scoring inputs. A topology spread constraint may prefer a less populated zone. A resource scoring plugin may prefer a different allocation pattern. These are placement choices, not security decisions by themselves. If the required policy is mandatory, express it as a hard constraint. A soft preference should remain a preference, so that the Pod can still schedule when the preferred node is unavailable.

For a cluster that needs a distinct profile, an administrator reviews the scheduler configuration and ensures the Pod's `schedulerName` matches a profile. For example, the configuration API uses `kubescheduler.config.k8s.io/v1` and a `KubeSchedulerConfiguration` object. The administrator checks the active profile, its plugins, and the control-plane deployment's `--config` argument. They then roll out the change under the cluster's control-plane procedure and verify scheduling events. They do not edit the live Pod's `nodeName` to force a desired outcome.

If the Pod appears feasible but never binds, the incident shifts to scheduler health and API access. Inspect scheduler logs, leader status where applicable, the configured API endpoint, certificate trust, and authorization. A filtering problem produces candidate-related evidence. An API problem produces connection, authentication, or forbidden errors. Treat those as distinct failure classes, since changing node labels will not repair an invalid scheduler credential.

Once the Pod is bound, the node's kubelet owns the next part of the lifecycle. Check `kubectl get pod -o wide` and the Pod's events for image pull errors, volume attachment failures, or container startup problems. Those conditions happen after placement, so repeatedly tuning scheduler scores will not fix them. This stage distinction makes the response faster and keeps incident changes narrow.

```oca-lab
{
  "id": "kubernetes-kcsa-009-case-branch",
  "type": "branch",
  "title": "Scheduler diagnosis",
  "start": "step1",
  "nodes": {
    "step1": {
      "prompt": "Events show zero feasible nodes because the Pod requires zone-b and all eligible nodes are zone-a. What is the best action?",
      "choices": [
        {
          "label": "Set nodeName to a healthy zone-a node to get past Pending.",
          "outcome": "The workload could run outside its approved zone.",
          "verdict": "avoid",
          "explain": "Direct assignment ignores the scheduling decision the team needs to validate."
        },
        {
          "label": "Resolve the approved zone requirement or provide eligible capacity in zone-b, then observe normal scheduling.",
          "outcome": "The workload has a path to eligible capacity.",
          "verdict": "best",
          "explain": "A required zone constraint filters candidates before scoring. Verify that a suitable node in the approved zone can accept the Pod.",
          "next": "step2"
        }
      ]
    },
    "step2": {
      "prompt": "After nodes match the required zone, events show feasible candidates but placement favors one node. What should be reviewed?",
      "choices": [
        {
          "label": "Review active scoring inputs and distinguish preference from mandatory policy.",
          "outcome": "The placement can be compared with the configured preferences.",
          "verdict": "best",
          "explain": "Several eligible nodes may receive different scores. A preference does not exclude other candidates."
        },
        {
          "label": "Change the Pod API credentials because scoring chose an unexpected candidate.",
          "outcome": "Placement remains unexplained.",
          "verdict": "avoid",
          "explain": "Client authentication does not determine the relative scores of eligible nodes."
        }
      ]
    }
  }
}
```

:::predict Scheduler case: A Pod remains Pending. Events report zero feasible nodes because the Pod requires zone-b, while every eligible node label shows zone-a. The scheduler is healthy. What should the on-call engineer change?

Resolve the approved zone requirement or provide eligible capacity in zone-b. The event and node labels show a hard feasibility mismatch, so changing scoring weights or scheduler API credentials cannot help. Preserve the workload’s intended availability and data locality requirements while confirming which is authoritative with the service owner. After correction, verify a normal scheduling event and binding. Assigning nodeName would bypass the scheduler’s evaluation and hide the mismatch.
:::

:::warning Common pitfalls
- **Treating a healthy node as feasible.** Check requests, selectors, affinity, taints, and storage requirements.
- **Confusing scoring with filtering.** A low ranking does not mean a candidate was rejected.
- **Using `nodeName` as a routine repair.** Correct the constraint or capacity issue and retain normal scheduling.
- **Assuming the scheduler starts containers.** The kubelet acts after the API server records the binding.
- **Running independent schedulers over the same nodes.** Give separate instances disjoint node pools or use profiles in one process.
- **Granting broad API rights to fix a forbidden response.** Verify the scheduler identity and intended role first.
:::

:::exam-lens Exam focus
- Explain the scheduler's role in assigning a Pod to a Node.
- Distinguish the filtering stage from scoring and binding.
- Identify common hard constraints that can leave a Pod pending.
- Recognize that API access protects scheduler operations and kubelet execution follows binding.
- Compare profiles with independent scheduler instances when configuration isolation is needed.
:::

## Summary

- kube-scheduler evaluates Pods that do not yet have an assigned Node.
- Filtering removes candidates that violate hard requirements.
- Scoring ranks the feasible candidates under active rules.
- Binding records the selected node through the API server.
- The kubelet starts the assigned workload, so post-binding failures need node-level diagnosis.
- Scheduler profiles configure behavior but do not replace control-plane access security.
