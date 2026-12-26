---
id: ckad-l-3.5
exam: ckad
exam_version: "CKAD curriculum v1.37; exam environment Kubernetes v1.37"
objective_ids: [ckad-3.5]
lang: en
title: "Troubleshooting a workload from symptoms to cause"
summary: "Troubleshooting a workload from symptoms to cause. Follow a repeatable workflow grounded in observable Kubernetes state."
origin: ai-draft
sources:
  - url: https://kubernetes.io/docs/tasks/debug/debug-application/
    title: "Debugging common containerized application issues"
    checked: 2026-12-12
    expect: [Debugging common containerized application issues]
  - url: https://kubernetes.io/docs/tasks/debug/debug-cluster/
    title: "Debugging common cluster issues"
    checked: 2026-12-12
    expect: [Debugging common cluster issues]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A regional online retailer deploys a checkout API before a seasonal campaign. The Deployment reports three desired replicas, but only one is Ready. The Service exists and DNS resolves, yet requests intermittently return errors. The incident ticket includes a recent image change and a node replacement. The application team asks for a restart, while the platform engineer needs evidence that distinguishes a bad container, a failed probe, a scheduling issue, and a network path problem.
:::

## What you need to know

### Start with the narrowest observable symptom

Kubernetes troubleshooting is a process of moving from an externally visible symptom toward the component that owns it. A failed request does not prove that the container is unhealthy. The Service may have no endpoints, the Pod may not be Ready, the process may listen on a different port, or a NetworkPolicy may block traffic. Begin with the namespace and object named in the ticket. `kubectl get` gives a compact status view, while `kubectl describe` adds conditions, events, selectors, and recent state changes.

Use the object’s status as a map. A Pod in `Pending` has not reached normal container execution. Check scheduling events, resource fit, node selectors, taints, and PVC binding. `ContainerCreating` often points to image retrieval, volume mount, or sandbox setup. `ImagePullBackOff` indicates repeated image retrieval failure. `CrashLoopBackOff` describes repeated container exits with increasing restart delay. It is not a diagnosis by itself. Read the previous container log and termination state before changing the workload.

### Follow the controller chain

A Deployment manages ReplicaSets, and ReplicaSets create Pods. If the Deployment has fewer available replicas than desired, inspect the ReplicaSet and then its Pods. A rollout can be accepted by the API server while new Pods fail to become Ready. `kubectl rollout status` reports convergence, while `kubectl rollout history` helps identify revisions. Avoid deleting Pods as a first response: a controller can recreate the same failing specification and erase useful evidence.

For a Service failure, compare the Service selector with Pod labels and inspect EndpointSlices. A Service can exist with zero ready backends. Confirm the target port matches the process listener, and test from a Pod in the same namespace when appropriate. DNS success proves name resolution, not endpoint health or application correctness. Keep the tests layered: name, connection, HTTP response, then application behavior.

### Read events and logs in context

Events are a time-ordered clue stream, not a durable audit record. Filter to the affected namespace and inspect the involved object. A `FailedScheduling` event may report insufficient CPU, an unmatched node selector, or an untolerated taint. An image pull event may identify an invalid tag or registry authorization problem. Volume events can expose a missing claim or mount error. Compare timestamps with the rollout and node replacement in the incident timeline.

Container logs answer a different question: what did the process write to standard output and standard error? Use `kubectl logs` for the current instance and `kubectl logs --previous` after a restart. For a multi-container Pod, name the container explicitly. Logs can reveal a missing environment variable or an application startup exception. They cannot show a kernel-level failure that occurred before the process started, so combine them with Pod events and node condition checks.

### Distinguish application faults from cluster faults

When several unrelated workloads on the same node fail together, suspect a node or shared dependency before editing each workload. Inspect node readiness, pressure conditions, and recent events. When only one application fails across healthy nodes, inspect its image, command, configuration, probes, and resource settings. When all Pods in a namespace lose access to one backend, inspect Service selectors, EndpointSlices, and network policy. A useful diagnosis explains the scope of impact as well as the immediate error.

`kubectl debug` can create an ephemeral debugging container or a copy of a Pod for investigation, subject to cluster version and policy. It is useful when the application image lacks shell tools. A debug container has its own image and security context; it does not magically repair the application container. Use it to inspect connectivity or shared namespaces, and remove temporary resources according to the team’s operational process.

## How it works in practice

The checkout incident has one Ready replica and two new Pods restarting. First capture state without changing it:

```sh
kubectl -n shop get deploy,rs,pods -o wide
kubectl -n shop describe deploy checkout
kubectl -n shop get events --sort-by=.lastTimestamp
kubectl -n shop describe pod checkout-7c9f8b6d9f-km2r4
kubectl -n shop logs checkout-7c9f8b6d9f-km2r4 -c api --previous
```

Suppose the previous log shows that the process cannot read `/etc/checkout/config.yaml`, and the Pod event says the projected ConfigMap volume mounted successfully. This narrows the cause to the path expected by the application, not scheduling or image pull. Inspect the Pod template and ConfigMap keys:

```sh
kubectl -n shop get deploy checkout -o yaml
kubectl -n shop get configmap checkout-config -o yaml
kubectl -n shop get pods -l app=checkout --show-labels
kubectl -n shop get endpointslices -l kubernetes.io/service-name=checkout
```

If the volume mounts a key as `settings.yaml` while the process expects `config.yaml`, correct the source manifest or application setting through the normal change path. Then observe convergence:

```sh
kubectl -n shop rollout status deploy/checkout --timeout=120s
kubectl -n shop get pods -l app=checkout
kubectl -n shop get endpointslices -l kubernetes.io/service-name=checkout
```

The second check matters. Ready Pods that do not appear in the EndpointSlice suggest a selector or readiness issue. A successful rollout proves the Deployment’s availability condition, not that every user request path works. Finish with a controlled request from an approved client or test Pod, and record the status code and timestamp in the ticket.

| Observation | Likely layer to inspect | Useful next check |
|---|---|---|
| Pod remains Pending | Scheduler, PVC, node constraints | Pod events and claim status |
| Container repeatedly exits | Process startup or configuration | Previous logs and termination state |
| Pod Ready, Service has no backends | Labels, readiness, selector | EndpointSlice and Service selector |
| Many workloads fail on one node | Node or shared runtime | Node conditions and node events |
| DNS resolves, connection fails | Port, endpoint, policy | Listener, targetPort, NetworkPolicy |

:::warning Common pitfalls
- **Treating a backoff label as the root cause.** Read termination state, events, and previous logs first.
- **Restarting before collecting evidence.** A restart can clear the most useful failure context. Capture status and logs first.
- **Assuming a Service object means traffic has a destination.** Inspect EndpointSlices and readiness.
- **Using logs as the only evidence.** Scheduling and mount failures can happen before the application process writes anything.
- **Changing several variables at once.** Make one targeted correction, then compare the same status indicators.
- **Confusing API acceptance with recovery.** Wait for rollout convergence and exercise the real request path.
:::

:::exam-lens Exam focus
- Choose commands that separate scheduling, image, process, probe, and service symptoms.
- Use events and previous container logs to identify recent failures.
- Trace a Deployment through ReplicaSets and Pods before editing it.
- Verify Services through selectors and ready endpoints, not object existence alone.
:::

For this checkout incident, two plausible explanations compete. The application may read the wrong configuration filename, or the Service may route to Pods that are not ready. A successful ConfigMap mount says Kubernetes attached the volume, but it does not prove that the mounted key has the name expected by the process. The previous application log identifies the missing path. The Pod template and ConfigMap contents show whether that filename exists. Separately, a ready Pod absent from the EndpointSlice would keep the traffic path broken even after the process starts. Verify both process configuration and selected backends before closing the ticket. This is stronger than treating a passing rollout as end-to-end recovery.

Failure scope also changes the likely cause. If only new replicas fail after a Deployment revision, compare the new template, image, environment, volume mounts, and probe settings with the last known healthy revision. If old and new replicas fail together, look for a shared dependency, node condition, or namespace policy. If application logs are silent, that is not proof that the process did nothing. Scheduling, image retrieval, volume setup, and sandbox creation can fail before application output exists. Use events for those stages. Preserve object names and timestamps so observations can be matched against rollout history.

An operational correction should be narrow and reversible. Fix a confirmed filename mismatch in the maintained source and follow the team's change path. Do not edit a live Pod by hand when its controller will recreate it from a template. After applying the reviewed change, check rollout status, Pod readiness, EndpointSlices, and a controlled request. If the endpoint list remains empty, return to selector and readiness evidence instead of repeating the same configuration change. This sequence makes each result useful for deciding the next step.

:::predict The checkout rollout is Ready, but its Service EndpointSlice contains no addresses; what evidence should you inspect before declaring the user request path recovered?
Compare the Service selector with ready Pod labels, then verify the target port and perform a controlled request through the approved path.
:::

## Summary

- Start at the affected namespace and read status before changing objects.
- Treat `CrashLoopBackOff` as a symptom that needs log and event evidence.
- Compare selectors, labels, readiness, and EndpointSlices for traffic failures.
- Use node scope and workload scope to distinguish cluster faults from application faults.
- Confirm recovery with rollout status and a request-path check.
