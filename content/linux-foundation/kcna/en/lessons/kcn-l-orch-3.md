---
id: kcn-l-orch-3
exam: kcna
exam_version: Updated KCNA domains and competencies, effective no earlier than 2025-11-24
objective_ids:
- kcn-orch-3
lang: en
title: Diagnosing Kubernetes workload failures
summary: Use Pod state, events, probes, and container logs to isolate workload failures
  before changing the cluster.
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/tasks/debug/debug-application/
  title: Debugging Applications
  expect:
  - kubectl describe
  - kubectl logs
  - events
  checked: '2026-12-12'
- url: https://kubernetes.io/docs/concepts/workloads/pods/pod-lifecycle/
  title: Debug Pods
  expect:
  - CrashLoopBackOff
  - exponential backoff delay
  - container in the Pod fails to start properly
  checked: '2026-12-12'
- url: https://kubernetes.io/docs/tasks/debug/debug-application/debug-init-containers/
  title: Debug Init Containers
  expect:
  - CrashLoopBackOff
  - Init:CrashLoopBackOff
  - initContainerStatuses
  checked: '2026-12-12'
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
A logistics company deploys a new inventory API during a scheduled release. The Deployment reports available replicas below its target, and one Pod repeatedly restarts while another remains Pending. The on-call operator needs to distinguish scheduling, startup, health-check, and application failures using evidence from the API before changing resource limits or restarting the whole namespace.
:::

## What you need to know

### Start with the object and its current state

Troubleshooting starts by narrowing the question. Identify the namespace, owning workload, affected Pod, and time window. A name from an alert may refer to a short-lived Pod that has already been replaced. Begin with a read-only inventory and record the exact object names before acting. `kubectl get` presents current API state. It is a snapshot, not an event history, so use it to identify candidates rather than infer the whole cause.

A Deployment manages ReplicaSets, and a ReplicaSet manages Pods. The Deployment's desired replica count can differ from available replicas while scheduling or readiness is incomplete. Inspect the controller chain. A rollout status can show whether a rollout has completed, while `kubectl describe` on the Deployment or ReplicaSet exposes conditions and recent events. Then inspect an affected Pod. This keeps the investigation connected to the controller that will recreate it.

Use explicit namespaces in commands. The current context can point at a different cluster or namespace than the operator expects. `kubectl config current-context` and `kubectl get pods -n inventory` make that assumption visible. Avoid changing context during an incident unless the destination is confirmed. Read-only inspection is usually low impact, but an accidental command against production can still be harmful if it changes state.

### Read Pod phase, conditions, and container state separately

A Pod phase is a broad lifecycle summary. `Pending` means the Pod has not completed scheduling or setup, `Running` means at least one container is running or starting, and `Succeeded` or `Failed` describe terminal outcomes. A `Running` phase does not prove that the application is ready to receive traffic. Readiness is represented separately by conditions and container readiness. This difference explains why a Pod can appear Running while a Service has no usable backend.

Container state gives more specific clues. `Waiting` includes a reason such as image pull failure or a back-off before another start. `Running` includes a start time. `Terminated` includes an exit code, reason, and timestamps. Restart count provides useful context, but it does not identify why a process exited. A `CrashLoopBackOff` display is a waiting condition between repeated starts. It points toward examining termination details and prior logs, not toward a special resource that must be repaired.

The desired state and observed state can differ for several independent reasons. A scheduler may be unable to place a Pod due to resource requests, node selectors, taints, or affinity. A kubelet may fail to pull an image or mount a volume after scheduling. The process may start and exit. A readiness probe may fail even when the process remains alive. Keep these stages distinct because the remedy for each is different.

### Use events as a timeline, not a diagnosis by themselves

Events are short-lived reports associated with API objects. They often reveal scheduling failures, image pull errors, failed mounts, probe failures, and controller actions. `kubectl describe pod` displays related events near the bottom, which is useful for a first pass. For repeated investigations, sort events by timestamp and filter to the namespace and object. Events may expire, and several unrelated objects can emit similar messages, so preserve the involved object name and time.

A warning event is evidence of a symptom at a point in time. It may not explain the underlying reason. For example, an image pull error can be caused by an incorrect image reference, unavailable registry, missing credentials, or network policy outside the Pod. Compare the event text with the Pod specification and recent deployment change. If an event says a container failed its readiness probe, inspect the probe path, port, timing, and application listener rather than simply removing the probe.

Events are not a durable audit record. Clusters can aggregate or expire them, and event messages may be rate limited. A production incident process should capture relevant event output while it is available and use the organization’s central logs and monitoring for longer history. Do not treat the absence of an event as proof that an operation succeeded.

### Separate startup, liveness, and readiness behavior

A startup probe gives a slow-starting container time to initialize before liveness and readiness checks take over. A liveness probe asks whether a container should be restarted. A readiness probe asks whether it should receive Service traffic. They solve different problems. A failed readiness probe normally removes the Pod from ready endpoints but does not itself restart the container. A failed liveness probe can cause a restart. A failed startup probe can trigger a restart before the application has completed startup.

Probe configuration must match real application behavior. An HTTP probe checks an endpoint on the Pod. A TCP probe checks whether a connection can be established. An exec probe runs a command inside the container. Success at the transport layer does not prove that every business operation works, and a shallow endpoint can report healthy while a dependency is unavailable. Health endpoints should be designed to express the intended condition without making transient downstream failures cause restart storms.

Timing fields control how often checks run, how long they wait, and how many failures are tolerated. Increasing thresholds may be appropriate for a known startup characteristic, but it also delays detection. Removing a failing probe can route traffic to a broken process or conceal a deadlock. Compare configured thresholds with measured startup duration and application logs, then change one relevant field in a controlled rollout.

### Use logs to understand process behavior

Container logs describe what the process writes to standard output and standard error. `kubectl logs` retrieves the current container's output. When a container has restarted, `kubectl logs --previous` requests output from the prior instance, if it is still available. For a multi-container Pod, specify the container with `-c`; otherwise the command can select a default container or be ambiguous. Logs are often the fastest way to connect a termination event to an application exception, configuration error, or failed dependency call.

Logs have limits. The kubelet manages container log files, and local retention is finite. A replaced Pod may no longer be available, and a previous container's output can disappear after another restart or node cleanup. Cluster logging systems collect and retain logs separately when configured. Applications should write structured, useful records without credentials or sensitive payloads. An operator should avoid pasting entire logs into an unrestricted ticket when a short, redacted excerpt and timestamp are enough.

Correlate the log timestamp with Pod events and the rollout history. A startup exception immediately before termination suggests a different path than a readiness failure with a healthy process. If the process emits no useful log, inspect its command, arguments, environment references, mounted configuration, and exit status. Lack of output is itself limited evidence: the application may log elsewhere, fail before logger initialization, or have been terminated before flushing output.

### Check configuration and resources only after evidence points there

A Pod can fail because configuration does not match the application. Inspect references to ConfigMaps and Secrets, mounted file paths, environment variable names, and command arguments. The object manifest shows references, not necessarily the secret values, and troubleshooting output should not expose credentials. A missing referenced object can prevent container startup. An incorrect value can allow startup but cause the application to fail later. Compare the current Pod template with a known-good revision and the change record.

Resource requests affect scheduling. A request that cannot fit on eligible nodes can leave a Pod Pending. Limits affect the maximum CPU or memory available to a container. CPU throttling can slow response times. A memory limit can result in termination when the process exceeds available memory, often reflected by a termination reason such as `OOMKilled`. Raising a limit without measuring usage can move the failure or create pressure for other workloads. Check the actual state, events, and node conditions first.

A disciplined sequence prevents random changes. Record the observed symptom, gather the controller and Pod state, inspect events, review current and previous logs, compare the Pod template, then test one hypothesis. A change should specify the expected observation that would confirm it. If the evidence points to a code defect, route it to the application owner with the relevant timeline rather than altering cluster-wide policy.

## How it works in practice

The inventory API rollout is owned by a Deployment named `inventory-api` in the `inventory` namespace. The operator first verifies context and captures controller state, then inspects one Pending Pod and one restarting Pod. These commands do not change cluster resources.

```sh
kubectl config current-context
kubectl get deployment,replicaset,pods -n inventory -o wide
kubectl rollout status deployment/inventory-api -n inventory
kubectl describe pod inventory-api-7c9f8d6b7f-k2m4p -n inventory
kubectl get events -n inventory --sort-by=.metadata.creationTimestamp
```

The Pending Pod's event reports that its requested CPU does not fit on eligible nodes. The restarting Pod shows a prior container termination and a probe failure. The operator retrieves prior output and the exact container state:

```sh
kubectl get pod inventory-api-7c9f8d6b7f-r8v2q -n inventory \
  -o jsonpath='{range .status.containerStatuses[*]}{.name}{" restarts="}{.restartCount}{" last="}{.lastState.terminated.reason}{" exit="}{.lastState.terminated.exitCode}{"\n"}{end}'
kubectl logs inventory-api-7c9f8d6b7f-r8v2q -n inventory -c api --previous
kubectl get pod inventory-api-7c9f8d6b7f-r8v2q -n inventory -o yaml
```

Suppose the previous log records a configuration parse error, while the probe event begins later because the process never opened its listener. The appropriate hypothesis is a bad configuration reference or value. The operator compares the template and ConfigMap revision, avoids printing Secret values, and asks the service owner to correct the changed key. Separately, the Pending Pod's request is compared with node capacity and scheduling constraints. These are two distinct failures, so one resource-limit edit would not solve both.

After an approved narrow fix, observe the new ReplicaSet and Pod conditions. Confirm the application is ready and verify that the Service has ready endpoints. Keep the prior evidence with the deployment revision and time. If the corrected process becomes Ready but requests still fail, continue into Service and network diagnosis rather than assuming the workload investigation proved end-to-end connectivity.

## Comparison

| Evidence | What it can establish | What it cannot establish alone |
|---|---|---|
| Pod phase | Broad lifecycle stage | Application health or traffic readiness |
| Container state and exit details | Current or last process outcome | Why the process chose that outcome |
| Events | Recent API and node reported symptoms | Durable history or complete root cause |
| Current or previous logs | Process output for an available container instance | Output already rotated or never emitted |
| Readiness condition | Whether Kubernetes currently considers the Pod ready | Whether every user request succeeds |
| Restart count | Repeated container starts occurred | Whether a probe, application exit, or node event caused them |

:::warning Common pitfalls
- Treating `Running` as proof that a Pod can serve requests. Check readiness and the Service backend state separately.
- Responding to `CrashLoopBackOff` by deleting the Pod before capturing previous logs and termination details.
- Increasing memory or CPU limits without checking requests, usage, exit reason, or node capacity.
- Removing a failing health probe to make a rollout appear green. Determine what the probe tests and why it fails.
- Assuming events persist indefinitely. Capture relevant output during the incident and use centralized history for longer retention.
- Copying Secret values or complete sensitive logs into chat and tickets. Redact credentials and retain only the evidence needed.
:::

:::exam-lens Exam focus
- Distinguish Pod phase from container state and readiness.
- Use controller status, Pod details, events, and current or previous logs in a deliberate order.
- Explain how startup, liveness, and readiness probes affect a workload.
- Recognize scheduling, image, mount, configuration, and process failures as different stages.
- Select a narrow corrective action that matches evidence instead of making a broad cluster change.
:::

```oca-lab
{
  "id": "kcna-orch-3-init-config-triage",
  "type": "branch",
  "title": "Trace an init container failure",
  "start": "stage",
  "nodes": {
    "stage": {
      "prompt": "The new Pod is `Init:CrashLoopBackOff`. Its init container exits 1 and logs say `/etc/task/input.yaml` is missing. The application container has not started. What do you inspect first?",
      "choices": [
        {
          "label": "Compare the init container's expected path with its declared volume mounts and configuration source",
          "verdict": "best",
          "next": "source",
          "outcome": "The operator can identify whether the file source is absent or mounted at a different path.",
          "explain": "The init container log and Pod phase localize the failure before application startup."
        },
        {
          "label": "Increase the application container readiness probe delay",
          "verdict": "avoid",
          "outcome": "The init container still exits before the application starts.",
          "explain": "A readiness probe cannot repair a missing init input, and the application container has not begun running."
        }
      ]
    },
    "source": {
      "prompt": "The manifest mounts ConfigMap `task-settings` at `/etc/task/config`, but the init command expects `/etc/task/input.yaml`; the ConfigMap has key `settings.yaml`. What is the smallest evidence-based fix?",
      "choices": [
        {
          "label": "Delete the Pod repeatedly until it starts with the existing configuration",
          "verdict": "avoid",
          "outcome": "The replacement Pod receives the same inconsistent configuration and repeats the failure.",
          "explain": "A retry does not change the declared key or expected path."
        },
        {
          "label": "Align the command or item path with the existing key and mount, then observe the new Pod events",
          "verdict": "best",
          "outcome": "The declared source and the init process agree, allowing the next startup stage to be evaluated.",
          "explain": "The file path mismatch is directly established by the manifest and ConfigMap contents."
        }
      ]
    }
  }
}
```

:::predict A release Pod remains in `Init:CrashLoopBackOff`. Events show the application container has not started, the init container exits with status 1, and its logs report that a required configuration file is absent. A separate readiness probe failure appears in an older ReplicaSet. Which evidence should drive the first investigation in this release?
Inspect the current Pod’s init container command, mounted configuration source, and init container logs. The current state identifies initialization as the blocker. The older ReplicaSet probe event is a competing but stale explanation, and changing the application readiness probe cannot supply the missing file.
:::

## Summary

- A Pod phase is a summary; inspect conditions and container state for detail.
- Events provide recent clues, while logs show process output when retained.
- Readiness controls traffic eligibility, while liveness can cause restarts.
- Preserve evidence before a restart or rollout replaces the affected container.
- Test one evidence-based hypothesis and verify the resulting Pod and controller state.
