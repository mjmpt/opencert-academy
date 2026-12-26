---
id: cnpe-l-030
exam: cnpe
objective_ids:
- cnpe-4.3
lang: en
title: Diagnose failing containers and verify recovery
summary: Use Pod details, container logs, probes, and controller state to identify a failure mechanism and confirm
  a safe fix.
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/tasks/debug/debug-application/
  title: "Troubleshooting Applications"
  checked: '2026-12-13'
  expect:
  - "Troubleshooting Applications"
  - "Troubleshooting Applications"
- url: https://kubernetes.io/docs/concepts/cluster-administration/logging/
  title: Logging Architecture
  checked: '2026-12-13'
  expect:
  - logs are particularly useful for debugging problems
  - use kubectl logs --previous to retrieve logs from a previous instantiation of a container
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
A media company deploys a new API version before a scheduled content release. Its Pods alternate between restarting and appearing healthy, while the Service has too few ready backends. The incident commander asks the platform engineer to identify whether the process, its configuration, or its health checks are responsible, and to restore capacity without discarding useful evidence.
:::

## What you need to know

### Treat Pod status as a summary

Kubernetes reports Pod phase and container state, but those fields do not explain the underlying failure by themselves. `Pending` may reflect scheduling or volume constraints. `Running` means the Pod is bound and at least one container is running or starting; it does not mean the application is ready to serve. `CrashLoopBackOff` indicates a container is repeatedly failing and Kubernetes is delaying another restart. Read the Pod's conditions, container state, restart count, and Events to find the mechanism behind the status.

`kubectl describe pod POD -n NAMESPACE` is a useful first inspection because it combines identifying details, container state, probes, mounts, and recent events. Check the `Controlled By` field. If a Deployment owns the Pod, the relevant desired configuration is usually in the Deployment's Pod template. Inspect that template and its rollout history rather than repeatedly editing a disposable child. For a StatefulSet, also account for stable identity and storage; replacing a Pod can have different operational consequences than replacing a stateless replica.

### Read logs from the right container instance

Container logs are often the clearest evidence of an application-level failure. Kubernetes exposes logs written to standard output and standard error through `kubectl logs`. Select the namespace, Pod, and container explicitly when names are ambiguous. In a multi-container Pod, omitting the container can return the default container's output and lead to a false conclusion about a sidecar or proxy.

A restart can replace the active container instance. If the current logs begin at startup or are empty, use `kubectl logs POD -n NAMESPACE -c CONTAINER --previous` to request logs from the previous instance when they are available. Compare the final error with the restart time and events. A message such as “connection refused” can indicate a dependency endpoint or listener issue. A missing file error can point to an image path, volume mount, or configuration reference. Logs are evidence, not proof: confirm the referenced object and configuration before changing them.

Kubernetes node-local container log handling does not by itself provide a complete cluster-level log archive. If operators must retrieve logs after a Pod is evicted or a node becomes unavailable, the organization needs a logging design that stores and indexes records independently of short-lived workloads and nodes. Do not assume a `kubectl logs` command can recover data that the runtime no longer has.

### Understand the effect of health checks

A readiness probe checks whether a container should receive traffic. When the check fails, the Pod can remain running while becoming unready. A liveness probe indicates whether the container should be restarted. Repeated liveness failures can produce a restart pattern even when the process would have recovered from a brief slow dependency. A startup probe can give a slow-starting container time to initialize before liveness checking takes over. The probe type, path or command, thresholds, and timing must match the application's behavior and the Kubernetes API version in use.

Probe symptoms should be examined with application events and logs. A connection refusal could mean the process is not listening on the expected port. A timeout may point to a slow startup, an overloaded application, or a bad probe target. Raising thresholds can be appropriate when measurements show a legitimate initialization period, but it can also mask a real failure and delay detection. Correct the probe only after confirming its target and the expected healthy response.

### Check dependencies and configuration boundaries

A container can be healthy at the process level and still fail requests because a dependency is unavailable. Verify DNS name, Service endpoints, credentials references, mounted configuration keys, and network policy through approved read-only checks. Do not print secret values while investigating. Confirm that the object is in the expected namespace and that the Pod template references its current name. A rollout can leave Pods with mixed configuration if it is in progress, so inspect ReplicaSets and revision state as well.

A useful diagnosis links the observed error to a specific boundary. “The process exits with code 1” is only a symptom. “The previous log reports the required config key missing, and the active template references a different ConfigMap name than the approved manifest” is a testable cause. Make one scoped correction, then observe whether it changes the corresponding signal. Avoid changing image, configuration, probe timing, and resource limits together because that makes the result difficult to interpret.

### Remediation and confirmation

Choose remediation based on the fault mechanism. A bad rollout may require a controlled rollback through the team's release process. A wrong ConfigMap key may require correcting the reference and allowing the controller to roll out new Pods. An unhealthy dependency requires escalation to its owner or a documented failover path. If a liveness probe causes repeated restarts, establish whether the application can serve safely before changing the probe. Do not force a Pod to Ready or bypass a safety check to restore a dashboard count.

Define success before the change. Track desired, updated, ready, and available replicas; observe restart counts and events; confirm the Service has ready endpoints; and issue a representative request from an approved probe or test client. Also check that unrelated workloads remain stable. If the service recovers only briefly and the same error returns, the incident is not resolved. Preserve timestamps and results so the application owner can continue from the evidence rather than repeating discovery.

## How it works in practice

The API deployment has four desired replicas. Two are ready, one is in CrashLoopBackOff, and one is running but unready. The operator checks controller and Pod state before making a change.

```shell
kubectl rollout status deployment/catalog-api -n media
kubectl get pods -n media -o wide
kubectl describe pod catalog-api-6c8c9f64bd-7k2pd -n media
kubectl logs catalog-api-6c8c9f64bd-7k2pd -n media -c api --previous
kubectl get rs -n media -l app=catalog-api
kubectl get endpointslice -n media -l kubernetes.io/service-name=catalog-api
```

Assume the previous log ends with a configuration key lookup failure. The Pod description shows that the new Deployment revision references `catalog-api-settings-v4`, while the approved change ticket names `catalog-api-settings-v3`. The unready Pod reports a failed readiness check, which is consistent with the API not completing initialization. The evidence supports a revision configuration error. It does not support a cluster-wide restart or a probe bypass.

The change owner compares the Deployment template with the reviewed manifest, corrects the reference using the normal release path, and watches the controller create replacement Pods. The operator checks that all four replicas become available, the restart count stops increasing, the EndpointSlice contains ready backends, and an authorized request succeeds. They keep the prior logs and event timestamps attached to the incident ticket, with no Secret contents included.

If the logs instead show successful startup and describe reports readiness timeouts, the next step is to validate the probe target against the application's actual listener and health endpoint. If several applications on the same node fail similarly, shift to node-level investigation from the preceding triage lesson. Keep each branch tied to observable evidence.

### Interpret the result

Recovery is a set of converging signals, not one green status. Controller counts confirm desired capacity, readiness determines traffic eligibility, and a request confirms the user-facing path. Events and logs should stop showing the same failure mechanism. Record any remaining degraded replicas and the follow-up owner rather than closing an incident solely because the latest request succeeded.

## Comparison

| Signal or tool | What it helps establish | What it does not establish alone |
| --- | --- | --- |
| Pod phase and container state | Whether scheduling, running, or restart behavior is occurring | Whether application requests succeed |
| `describe pod` and Events | Probe, scheduling, mount, and lifecycle clues | A durable record of every historical event |
| Current `kubectl logs` | Output from the current container instance | What the process emitted before a restart |
| `kubectl logs --previous` | Output from the prior instance when available | Logs already removed from node runtime storage |
| Readiness probe | Whether a Pod should receive service traffic | Whether the container should be restarted |
| Liveness probe | Whether Kubernetes should restart an unhealthy container | Whether a dependency or request path is healthy |

Combine these signals with controller state and a real service check before declaring the incident resolved.

### Worked diagnostic: distinguish readiness loss from restart cause

The catalog Deployment has four desired replicas: one container is in `CrashLoopBackOff`, one is Running but unready, and two are available. Previous logs from the restarting container report a missing configuration key. The unready container's probe failure is consistent with incomplete initialization, but it is not the root cause by itself. Compare the active Deployment template and referenced ConfigMap name with the approved manifest, and avoid printing Secret data. Correct the owning template through the normal release process, then watch the controller replace Pods. Recovery requires converging replica counts, stable restart counts, ready Service endpoints, and a representative request. If the same log error returns, keep the incident open and revise the diagnosis rather than treating one successful request as resolution.

:::predict The Deployment has two of four replicas available. One Pod is in `CrashLoopBackOff`; its previous log reports a missing config key. Another Pod is Running but fails readiness. What is the best first correction and how should recovery be verified?
Compare the Deployment template's configuration reference with the approved manifest, then correct it through the controller's release path. Verify all desired replicas become available, restarts stop increasing, the Service has ready endpoints, and a representative request succeeds. The readiness symptom alone does not justify bypassing the probe.
:::

:::warning Common pitfalls
- Reading only the current log stream after a restart can miss the failure. Query the previous instance and align its output with restart events.
- Treating a running container as a serving backend ignores readiness. Check the Pod's readiness and the Service's ready endpoints.
- Increasing probe delays without measuring startup behavior can hide a broken process. Confirm the probe target and application response first.
- Editing a generated Pod does not correct its controller template. Locate the owner and make the reviewed change at the source of truth.
- Changing several settings in one emergency patch weakens causal evidence. Make one scoped correction and compare the expected signal.
- Assuming Kubernetes retains all logs indefinitely can leave an incident without history. Use the organization's cluster-level logging service for durable retention.
:::

:::exam-lens Exam focus
- Select the correct command and container to inspect current or prior logs.
- Explain how readiness and liveness affect traffic and restart behavior.
- Trace a failing Pod to its controller and inspect the desired template.
- Distinguish application, configuration, dependency, and probe symptoms.
- Verify recovery through controller health, ready endpoints, and a representative request.
:::

## Summary

- Pod status identifies a condition but rarely supplies the full cause.
- Describe output, Events, and current or previous logs provide complementary evidence.
- Readiness controls traffic eligibility, while liveness can trigger restarts.
- Correct configuration at the owning controller and keep secrets out of incident notes.
- Confirm recovery with capacity, endpoint, log, and request signals.
