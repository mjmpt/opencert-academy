---
id: cnpe-l-029
exam: cnpe
objective_ids:
- cnpe-4.3
lang: en
title: Triage Kubernetes incidents from workload to cluster
summary: Separate application failures from node and cluster faults, then gather evidence before changing production
  resources.
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/tasks/debug/debug-application/
  title: Troubleshooting Applications
  checked: '2026-12-13'
  expect:
  - common issues with Kubernetes resources
  - ways to debug running containers
- url: https://kubernetes.io/docs/tasks/debug/debug-cluster/
  title: Troubleshooting Clusters
  checked: '2026-12-13'
  expect:
  - Troubleshooting Clusters
  - kubectl cluster-info dump
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
exam_version: Current CNCF CNPE curriculum, unversioned
---

:::brief Scenario
A regional retail platform reports a rise in checkout errors after a routine deployment. Some replicas respond while others fail, and the on-call engineer has a short change window before the morning traffic peak. The platform operator must decide whether the fault belongs to the application, its dependencies, or the Kubernetes cluster before restarting or rolling back anything.
:::

## What you need to know

### Start with scope and impact

Incident diagnosis begins with a precise description of impact. Record the affected service, namespace, start time, user-visible symptom, and whether the problem affects every replica or only a subset. A dashboard alert that says “checkout unavailable” is not enough to justify a cluster-wide action. Compare the observed failure with the last known healthy period and identify what changed, such as a rollout, node maintenance, a configuration update, or dependency outage.

Use Kubernetes objects to narrow the failure domain. `kubectl get deployments,pods,services -n checkout` provides a compact inventory. A Deployment with the desired and available replica counts equal suggests the controller has created available Pods, but it does not prove that the application is serving correct responses. A Service can have no usable endpoints even while Pods exist. A Pod can be Running but not Ready. Therefore, status is evidence to combine with events, logs, readiness, and an external or in-cluster request.

### Distinguish workload faults from cluster faults

A workload problem usually follows one application, one revision, or one dependency. Examples include a container exiting after a bad configuration, failed readiness checks, an image pull error, or requests timing out to a database. Cluster problems tend to affect unrelated workloads on the same node, multiple namespaces, scheduling, or control-plane access. This distinction is not absolute. A network fault can affect one service path, while a faulty application can overload shared nodes. Treat it as a working hypothesis and update it as evidence arrives.

Check the cluster inventory early when several workloads or nodes appear affected. `kubectl get nodes` shows whether expected nodes are present and Ready. `kubectl describe node NODE` adds conditions, taints, capacity observations, and recent events. A NotReady node can explain why Pods stop receiving service or cannot be scheduled. A healthy node list does not prove every cluster component or network path is healthy, but it reduces the likelihood of a broad node availability incident.

### Use the event trail carefully

`kubectl describe pod POD -n NAMESPACE` shows details for a Pod and a recent Events section. Events can explain scheduling failures, image pulls, mount failures, probe failures, or container restarts. Read timestamps and the involved object. An old warning may no longer explain the current symptom. Events are operational signals, not a durable audit record; retention and aggregation depend on the cluster setup. Capture relevant event output during the incident if it may be needed later.

A Pod's owner reference matters. A Pod created by a Deployment is normally replaced by its controller when deleted. Editing or deleting a child Pod can conceal the actual configuration problem and may only produce a new failing Pod. Trace the chain from Pod to ReplicaSet and Deployment, then inspect the desired template and rollout status. For a StatefulSet or DaemonSet, use the matching controller's semantics instead of assuming every workload is a Deployment.

### Separate symptom from cause

A restart count is a clue, not a diagnosis. Inspect the current and previous container logs when a process has restarted. `kubectl logs POD -n NAMESPACE -c CONTAINER --previous` requests the preceding container instance's logs when available. Specify the container in a multi-container Pod so that the output corresponds to the component under investigation. A crash may leave useful output only in the prior instance.

Readiness and liveness have different operational consequences. Readiness affects whether a Pod is considered ready to serve traffic. Liveness is used to determine whether a container should be restarted. A failing readiness probe may remove a backend from service without restarting it. A failing liveness probe can cause repeated restarts. Check the probe definition, its recent events, and application logs together. Do not weaken a probe just to make a status field green. Confirm whether the probe tests the intended condition and whether the application can recover within its configured behavior.

### Preserve evidence and choose a reversible action

Before remediation, save the relevant object descriptions, event context, logs, rollout revision, and timestamps. Follow the organization's access and data handling rules. Avoid copying secrets or customer data into a ticket. Then choose the smallest action that addresses a supported cause. If one bad rollout is implicated, pausing or rolling back the affected workload may be safer than restarting every node. If a node is NotReady, investigate node health and scheduling impact before draining or rebooting it.

A remediation should have an expected result and a verification step. For example, after a controlled rollback, confirm the new ReplicaSet becomes available, Service endpoints recover, and representative requests succeed. If the action changes no relevant signal, stop repeating it and revise the diagnosis. Record the decision, operator, time, and observed effect so the next shift can distinguish an attempted action from a confirmed fix.

## How it works in practice

The checkout alert begins at 09:14 UTC. The operator uses read-only inspection first and limits output to the affected namespace.

```shell
kubectl get deploy,rs,pods,svc -n checkout
kubectl get pods -n checkout -o wide
kubectl describe pod checkout-7c9f8b7b9d-4m2jk -n checkout
kubectl logs checkout-7c9f8b7b9d-4m2jk -n checkout -c web --previous
kubectl get nodes
```

Suppose four Pods are present, three are Ready, and one has restarted twice. The failing Pod's Events show repeated liveness probe failures, while its previous logs show that it cannot load a required configuration key. All nodes are Ready and other workloads on those nodes are healthy. This evidence points first to the checkout revision or its configuration, not to a cluster-wide node failure.

The operator compares the active Deployment template with the last approved revision and checks the configuration object name and mount. They avoid printing Secret values. If the change introduced the wrong reference, the incident lead follows the team's deployment procedure to restore the known-good revision. The operator then watches controller convergence and verifies service endpoints and a synthetic checkout request. The ticket records the failed revision, the observed error, the corrective change, and the post-change checks.

If instead several unrelated Pods on one node fail, the operator compares their node placement, describes that node, and checks its conditions and events. If multiple expected nodes are missing or NotReady, the incident is escalated as a cluster or infrastructure problem. The documented Kubernetes cluster troubleshooting guide recommends checking the node inventory and using a cluster information dump when a broader diagnostic bundle is needed. A dump can contain sensitive operational detail, so follow local handling policy before storing or sharing it.

### Interpret the result

A useful incident note links each conclusion to evidence. “One application revision has a missing configuration reference” is stronger than “Kubernetes is broken.” “Three unrelated workloads on node worker-7 have scheduling or runtime symptoms, and the node reports NotReady” justifies a node investigation. Maintain uncertainty when the evidence is incomplete. An application and cluster fault can coexist, so validate the proposed fix against the original symptom and adjacent workloads.

## Evidence comparison

| Signal | Supports a workload investigation | Supports a node or cluster investigation |
| --- | --- | --- |
| Scope | One application, revision, or dependency | Unrelated workloads or multiple namespaces |
| Pod events | Image, mount, probe, or scheduling details tied to one Pod | Repeated scheduling or runtime failures across Pods on a node |
| Node state | Expected nodes are present and Ready | Expected node missing, NotReady, or reporting pressure conditions |
| Logs | Application configuration or dependency error | Similar failures across distinct applications, alongside node evidence |
| Remediation | Correct the affected controller template or dependency | Escalate node or cluster repair through the responsible process |

No single row is decisive in isolation. Use correlated timestamps and the ownership chain to support the diagnosis.

### Worked diagnostic: let impact scope drive the first branch

One checkout Pod has restarted twice and reports liveness failures. Other applications on its node are healthy, and the expected nodes are Ready. The available evidence favors a workload or configuration investigation over a node restart. Capture the Pod description, events, current and previous container logs, owner reference, and rollout revision before changing anything. If the logs identify a missing configuration key, compare the Deployment template with the approved revision and correct the reference through the owning controller. If instead unrelated Pods on the same node are failing, widen the investigation to node conditions and scheduling. Do not delete the child Pod as a permanent repair: its controller can recreate the same failing template.

```oca-lab
{
  "id": "cnpe-l-029-workload-cluster-triage",
  "type": "branch",
  "title": "Scope a Kubernetes incident from evidence",
  "prompt": "Choose the next inspection based on the number and placement of affected workloads.",
  "start": "scope",
  "nodes": {
    "scope": {
      "prompt": "One Deployment-managed checkout Pod has restarted twice. Other applications on its node are healthy and all expected nodes are Ready. What should be inspected first?",
      "choices": [
        {"label": "Reboot the node because a restart count increased on a Pod scheduled there.", "verdict": "avoid", "outcome": "Escalate beyond the evidence", "explain": "One workload's restart count does not establish a node fault. Peer workloads and node state do not support a cluster-wide action."},
        {"label": "Capture the Pod's events and current or previous logs, then trace its owner to the Deployment template and revision.", "next": "remediation", "verdict": "best", "outcome": "Keep the investigation at workload scope", "explain": "The impact is isolated to one application, so inspect its lifecycle and configuration before widening scope."}
      ]
    },
    "remediation": {
      "prompt": "The previous log reports a missing configuration key in the active revision. Which remediation and confirmation fit the evidence?",
      "choices": [
        {"label": "Correct the owning template through the reviewed release path, then verify rollout, ready endpoints, and a representative request.", "verdict": "best", "outcome": "Fix the supported workload cause and verify recovery", "explain": "The log and revision support a configuration correction. Endpoint and request checks confirm the original service path recovers."},
        {"label": "Delete the child Pod and close the incident if the replacement shows Running once.", "verdict": "avoid", "outcome": "Leave the controller template unchanged", "explain": "The controller can recreate the same faulty template, and Running alone does not establish readiness or user-facing recovery."}
      ]
    }
  },
  "trademark": "Illustrative, simulated Kubernetes incident triage exercise."
}
```

:::predict One checkout Pod has liveness failures and a previous log names a missing configuration key. Other workloads on its node are healthy and nodes are Ready. Should the team restart the node or inspect the workload owner and revision?
Inspect the workload owner, Deployment template, configuration reference, events, and previous logs first. The evidence is isolated to one workload and points to a configuration boundary. Use the reviewed deployment path for a scoped correction, then verify rollout, endpoints, and a representative request.
:::

:::warning Common pitfalls
- Restarting every Pod before collecting logs destroys useful transient evidence. Capture current and previous logs first, then make a scoped change.
- Treating Running as equivalent to Ready can hide a traffic exclusion. Inspect readiness and Service endpoints as well as phase.
- Treating every restart as an application crash ignores probe failures, resource pressure, and node conditions. Correlate the Pod's events with node status.
- Deleting a Deployment-managed Pod as a permanent fix leaves its template unchanged. Find and correct the controller configuration or roll back the faulty revision.
- Running a cluster dump for a narrow application fault can create unnecessary sensitive output. Use targeted inspection first and handle broad bundles under policy.
- Declaring a node fault because one Pod fails ignores application-specific evidence. Compare other workloads and the node's conditions before escalating.
:::

:::exam-lens Exam focus
- Use impact scope to form, and then test, a workload or cluster hypothesis.
- Select `describe`, `get`, and `logs` commands that expose the relevant object state and event history.
- Recognize why a Pod's controller owner is important before changing the child object.
- Distinguish node readiness evidence from application process and probe evidence.
- Choose a scoped, reversible remediation and define how to verify recovery.
:::

## Summary

- Establish the impact window and affected scope before changing resources.
- Combine Pod state, owner references, events, logs, readiness, and node conditions.
- Use previous container logs when a restart may have removed the useful output.
- Keep diagnostic evidence focused and protect sensitive output.
- Remediate the smallest supported cause and verify the original symptom clears.
