---
id: lpidev-l-026
exam: lpi-devops-200
exam_version: 2.0 (objectives 2.0.0)
objective_ids:
- lpi-devops-200-703.1
lang: en
title: Diagnosing workloads through Kubernetes object evidence
summary: Follow resource status, events, and container logs to narrow a workload incident.
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/tasks/debug/debug-application/debug-running-pod/
  title: Debug Running Pods
  checked: '2026-12-13'
  expect:
  - kubectl describe
  - kubectl logs
- url: https://kubernetes.io/docs/concepts/overview/components/
  title: Kubernetes Components
  checked: '2026-12-13'
  expect:
  - kubelet
  - control plane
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
A media company deploys a new API version before a scheduled event. The deployment reports fewer ready replicas than desired, and users receive intermittent errors. The incident lead asks the operator to gather evidence without restarting Pods or editing the workload while the application team checks the release.
:::

## What you need to know

### Start with the object hierarchy

Kubernetes resources describe both desired configuration and current status. A Deployment declares a desired replica count and a Pod template. A controller works to reconcile the observed cluster toward that desired state, usually through ReplicaSets and Pods. A Pod is the unit scheduled onto a node, while containers inside it run the application processes. This chain helps locate the right layer. If a Deployment has the expected replica count but Pods are failing, inspect the Pods and their events. If no Pods exist, inspect the controller and its selector or template before assuming a node problem.

`kubectl get` gives a concise list and selected status fields. `kubectl describe` presents detailed object information and recent events. These views complement one another. A status such as `Pending` or `CrashLoopBackOff` is a clue, not a complete diagnosis. Events can explain scheduling failures, image pull errors, mount problems, or repeated restarts. Events have retention limits and may disappear, so capture relevant output during an incident rather than treating it as permanent audit history.

### Pods, containers, and logs

One Pod may contain more than one container. `kubectl logs` reads a container's standard output and standard error as exposed by the Kubernetes API. Specify `-c` when a Pod has multiple containers. For a container that has restarted, `--previous` requests the preceding container instance's logs when available. Logs can reveal application startup errors, but they do not prove why the scheduler selected a node or why an image could not be pulled. Match each signal to its layer.

`kubectl exec` starts a process in a running container when the caller has sufficient permission and the image includes a suitable executable. It is an interactive diagnostic path, not a default fix. A minimal image may have no shell. Running arbitrary commands in a live container can alter evidence or state. Prefer application metrics, logs, and a reviewed ephemeral debugging method where available. Do not copy secrets from the process environment into incident records.

### Scheduling and node observations

A Pod can remain Pending because of unsatisfied resource requests, node selectors, taints, persistent storage, or other scheduling constraints. `kubectl describe pod` often includes a scheduling event that identifies the immediate constraint. `kubectl get nodes` summarizes node readiness, and `kubectl describe node` exposes conditions, capacity, allocatable resources, and assigned workload information. Node status is reported through cluster components, including the kubelet on each node. A `NotReady` node is evidence to investigate, but its cause may involve networking, runtime health, resource pressure, or communication with the control plane.

| Observation | Useful next read | Avoid assuming |
|---|---|---|
| Pod Pending | Describe Pod and inspect events | That the application process crashed |
| Container restarting | Container logs, including previous instance | That deleting the Pod addresses root cause |
| Node NotReady | Describe Node and compare other nodes | That every workload on the node has failed |
| Ready count below desired | Inspect Deployment, ReplicaSet, Pods | That the Deployment controller itself is broken |

## How it works in practice

The operator first confirms the namespace and target context as covered in the access workflow. They list the Deployment and Pods using labels rather than guessing Pod names. The example selector is the application's stable `app` label.

```sh
kubectl get deployment -n event-api
kubectl get pods -n event-api -l app=stream-api -o wide
kubectl describe deployment stream-api -n event-api
kubectl describe pod stream-api-7c9f8d7b6f-abcde -n event-api
```

The `-o wide` view includes additional placement information such as the node. The exact columns depend on resource type and client output. The operator reads the desired and ready replica values, then the Pod's conditions and events. Suppose events show a failure to pull a referenced image. That points toward image name, registry access, or pull credentials rather than node CPU saturation. The operator records the event text and timestamp, then asks the release owner to confirm the image reference and registry permissions.

If a container has restarted, inspect the logs without changing the Pod:

```sh
kubectl logs stream-api-7c9f8d7b6f-abcde -n event-api -c api --previous
kubectl logs stream-api-7c9f8d7b6f-abcde -n event-api -c api --tail=100
```

The first command targets the previous instance when it is available. The second limits output for a current instance. If the Pod has one container, `-c` can be omitted. Logs are only one evidence source. Correlate timestamps with Pod events and application telemetry, because buffered output and collection delays can make ordering unclear.

For scheduling symptoms, inspect the relevant Node and compare it with a healthy peer. A node with a pressure condition may reject new scheduling or evict workloads according to Kubernetes behavior. A node being Ready does not mean every workload can fit there; resource requests and placement constraints still matter. The operator should avoid cordoning or draining the node unless the incident plan authorizes it. Those actions affect scheduling and workload placement and can create a second incident.

Use field selection and label selection carefully. A label selector matches object labels and is usually the clearest way to target an application group. A field selector filters by supported object fields, such as a Pod phase in commands that support it. Neither is a substitute for checking the selected object names before a later write operation. Save the selected names in the incident notes, but do not assume generated Pod names stay stable after a rollout.

## Comparison

| Tool | Best use | Limitation |
|---|---|---|
| `get` | Quick inventory and status comparison | Shows selected fields only |
| `describe` | Object details, conditions, and events | Events are time limited and may be noisy |
| `logs` | Application process output | Does not explain all scheduling or control-plane decisions |
| `exec` | Targeted inspection inside a running container | Can change live state and may be unavailable in minimal images |

### Diagnostic follow-up

The Deployment has four desired replicas but only two ready Pods. Both unready Pods show `ImagePullBackOff`, while healthy replicas run the prior image digest. The node list shows available capacity, so scaling the Deployment or draining a node would not address the evidence. Record the exact image reference and Pod event, then ask the release owner to confirm that the tag exists and that the workload's pull credentials can read it. Compare the failed Pods' timestamps and revisions with the release record. If one container has restarted, inspect its previous logs separately; an image pull failure occurs before that container can produce application logs. Keep the incident read-only until the approved owner confirms the corrective manifest.

:::predict The Deployment has four desired replicas, two ready Pods, and two new Pods with `ImagePullBackOff`; nodes show capacity. What should the operator verify next, and why is node maintenance not the first response?
Capture the failed image reference, Pod events, and release revision, then verify registry availability and pull access with the release owner. Capacity is present and the evidence points to image retrieval, so draining a node adds risk without addressing the failure.
:::

```oca-lab
{
  "id": "lpidev-l-026-gather-read-only-workloa",
  "type": "branch",
  "title": "Gather read-only workload evidence",
  "prompt": "Follow the incident evidence before proposing a workload change.",
  "trademark": "Illustrative Kubernetes, Helm, or Prometheus administration exercise based on public project documentation. OpenCert Academy is independent of these projects.",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "The Deployment has four desired replicas, two ready, and two Pods report ImagePullBackOff. What should the operator do first?",
      "choices": [
        {
          "label": "Capture the exact failed image reference and Pod events, then ask the release owner to verify tag and registry access.",
          "verdict": "best",
          "outcome": "The investigation follows evidence at image retrieval and does not mutate the workload.",
          "explain": "An image pull failure occurs before application logs. Preserve event details and revision.",
          "next": "second"
        },
        {
          "label": "Drain a node to force the Pods onto different capacity.",
          "verdict": "avoid",
          "outcome": "The action changes placement without evidence of a node capacity issue.",
          "explain": "Nodes have capacity and the event identifies image retrieval as the current failure."
        },
        {
          "label": "Delete both Pods repeatedly until the rollout becomes ready.",
          "verdict": "avoid",
          "outcome": "The controller recreates Pods with the same image reference.",
          "explain": "Find and correct the pull cause through the approved release path."
        }
      ]
    },
    "second": {
      "prompt": "Registry access is confirmed and the referenced tag is missing from the approved repository. What is the safe next step?",
      "choices": [
        {
          "label": "Point the Deployment at an arbitrary public image with a similar name.",
          "verdict": "avoid",
          "outcome": "The substitute is unreviewed and may not be the intended artifact.",
          "explain": "Use the approved artifact identity and release workflow."
        },
        {
          "label": "Increase replicas to six so two more attempts might succeed.",
          "verdict": "avoid",
          "outcome": "Scaling does not make an unavailable image retrievable.",
          "explain": "Resolve the image reference before changing desired capacity."
        },
        {
          "label": "Ask the release owner to correct the image reference in the reviewed manifest, then observe the new rollout and capture readiness evidence.",
          "verdict": "best",
          "outcome": "The fix changes the declared release input and verifies convergence.",
          "explain": "Do not hand-edit a running Pod. Compare the new revision and ready replicas after the approved deployment."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Reading only the Pod phase.** Inspect conditions, events, container state, and timestamps for a useful cause.
- **Assuming the first container.** Name the container when a Pod has sidecars or init containers.
- **Ignoring previous-instance logs.** Use `--previous` when the current process has restarted and prior output is available.
- **Deleting a failing Pod as diagnosis.** A controller may recreate it while the underlying cause remains.
- **Treating a Ready node as proof of capacity.** Check requests, allocatable capacity, taints, and placement rules.
- **Using `exec` as an automatic remedy.** Gather evidence first and preserve the application owner's state.
:::

:::exam-lens Exam focus
- Select `get`, `describe`, and `logs` for the evidence each provides.
- Interpret the relationship between Deployment, ReplicaSet, Pod, node, and container.
- Distinguish application failures from scheduling and node symptoms.
- Use namespaces, labels, and container names to scope observations precisely.
:::

## Summary

- Kubernetes controllers reconcile declared desired state with observed resources.
- `get` is a summary, while `describe` exposes detail and recent events.
- Pod logs help explain process behavior but do not explain every cluster decision.
- Node and Pod conditions should be correlated with events and workload constraints.
- Read-only evidence gathering preserves options during an incident.
