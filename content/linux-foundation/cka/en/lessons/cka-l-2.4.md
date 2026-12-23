---
id: cka-l-2.4
exam: cka
exam_version: "CKA Curriculum v1.37 competencies; exam environment Kubernetes v1.37"
objective_ids: [cka-2.4]
lang: en
title: "Self-healing primitives: probes and restart policies"
summary: "Use liveness, readiness, and startup probes plus restart policies to keep deployments robust."
origin: ai-draft
sources:
  - url: https://v1-37.docs.kubernetes.io/docs/concepts/workloads/pods/probes/
    title: "Liveness, readiness, and startup probes (Kubernetes v1.37)"
    checked: 2026-12-23
    expect: ["EndpointSlices", "failureThreshold"]
  - url: https://v1-37.docs.kubernetes.io/docs/tasks/configure-pod-container/configure-liveness-readiness-startup-probes/
    title: "Configure liveness, readiness and startup probes (Kubernetes v1.37)"
    checked: 2026-12-23
    expect: ["Protect slow starting containers", "failureThreshold"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Incident: slow initialization restarts the reporting API
A new build of the reporting API spends up to 75 seconds loading its index. The kubelet starts a liveness check while the process is still preparing its HTTP listener. The container gets restarted before it can finish. After the rollout recovers, the team also wants the service to withhold traffic whenever the app can no longer accept a report request. Distinguish the startup, traffic and restart decisions before changing the probe settings.
:::

## Assign one question to each probe

The kubelet runs probes against containers. A startup probe asks whether initialization completed. When configured, it gates both liveness and readiness probing until it succeeds. A readiness probe asks whether the container is ready for traffic. A liveness probe asks whether the container is healthy enough to keep running or should be restarted. They can use different endpoints or commands because they answer different questions.

| Probe | Example signal | Effect of sustained failure |
|---|---|---|
| `startupProbe` | Startup initialization has completed | The kubelet treats the container as unhealthy and restarts it according to restart policy |
| `readinessProbe` | The process can receive and answer requests | The Pod is not ready for ordinary Service traffic. The probe does not kill the container |
| `livenessProbe` | The process can make progress after it has started | The kubelet terminates the unhealthy container and applies the restart policy |

A Deployment's Pod template uses `restartPolicy: Always`. A failed liveness probe restarts the affected container in the existing Pod. A new Pod created by a controller is a different event, with a different Pod identity. Check the Pod name, history and restart count before describing an incident as a rollout. A Pod can be Running while a container in it is not Ready. That distinction explains why a process can still expose logs and health diagnostics while the Service stops sending normal traffic to it.

Probe endpoints should be cheap and reliable. Liveness should identify a failure that restarting the container can plausibly fix, such as a stuck process. Including an intermittent dependency in that check can spread an external outage into repeated local restarts. Readiness can include the dependencies necessary to serve the intended traffic, but evaluate what happens when every Pod fails readiness at once. If partial service is safe, design the health signal around the requests the app can still handle and verify the application's behavior.

## Adapt the upstream startup-protection example

The Kubernetes [startup probe example](https://v1-37.docs.kubernetes.io/docs/tasks/configure-pod-container/configure-liveness-readiness-startup-probes/#protect-slow-starting-containers-with-startup-probes) pairs a startup check with a liveness check. This adaptation separates readiness, uses a named port, and gives the reporting API roughly 120 seconds of startup budget. The image and paths are examples. Substitute the approved image and health endpoints for the actual workload. Apply the container configuration through the Deployment manifest in the authorized sandbox, rather than trying to create this fragment by itself.

```yaml
containers:
  - name: reports
    image: registry.example.com/reports/api:v2
    ports:
      - name: http
        containerPort: 8080
    startupProbe:
      httpGet:
        path: /health/startup
        port: http
      periodSeconds: 5
      failureThreshold: 24
    readinessProbe:
      httpGet:
        path: /health/ready
        port: http
      periodSeconds: 5
      failureThreshold: 2
    livenessProbe:
      httpGet:
        path: /health/live
        port: http
      periodSeconds: 10
      failureThreshold: 3
```

Calculate startup budget from the failure threshold and check interval as a planning estimate. In practice, initial-delay settings, request timeouts and the kubelet's timing also affect when the container is stopped. A startup check that succeeds ends the startup phase. It does not cover later failures after liveness and readiness have begun running. If an app legitimately takes longer than the old startup budget, measure initialization on a loaded node before setting the new threshold. Keep failure handling quick enough to expose a genuinely stuck initialization.

## Interpret what changes during a failed check

```oca-lab
{
  "id": "cka-l-2-4-probe-decisions",
  "type": "branch",
  "title": "Diagnose a Pod with failed probes",
  "prompt": "Choose the action that matches the status in the incident record.",
  "trademark": "Browser simulation based on Kubernetes documentation. Kubernetes is a trademark of The Linux Foundation. OpenCert Academy is not affiliated with The Linux Foundation.",
  "start": "initialize",
  "nodes": {
    "initialize": {
      "prompt": "The process needs 75 seconds to start. A liveness check kills it after 30 seconds. Which change lets the process finish initializing before liveness and readiness begin?",
      "choices": [
        {
          "label": "Use a startup probe with a measured startup budget",
          "next": "traffic",
          "verdict": "best",
          "outcome": "The startup check succeeds",
          "explain": "Liveness and readiness can now run independently."
        },
        {
          "label": "Rely on readiness alone to stop liveness restarts",
          "verdict": "avoid",
          "outcome": "The restarts continue",
          "explain": "A readiness failure affects traffic. It does not delay a liveness check after startup."
        }
      ]
    },
    "traffic": {
      "prompt": "After startup, the process is healthy but temporarily unable to accept report requests. What should the checks do?",
      "choices": [
        {
          "label": "Fail readiness while continuing to pass liveness",
          "verdict": "best",
          "outcome": "The Pod is unready while the process remains live",
          "explain": "The Pod can resume serving traffic when readiness recovers."
        },
        {
          "label": "Fail liveness on every failed report request",
          "verdict": "avoid",
          "outcome": "Repeated restarts can disrupt healthy processes",
          "explain": "Reserve liveness failure for a fault the process cannot recover from without a restart."
        }
      ]
    }
  }
}
```

An incorrect path, named port or response status can cause a failed probe even when the process is working. Compare the configured HTTP port to the listener in the container. `containerPort` documents the declared port. It does not open a socket on behalf of the application. Review response times as well as result codes. If the threshold is correct but the check is too slow on a busy node, consider whether the endpoint implementation or node capacity needs attention.

## Collect evidence before changing the delay

```bash
kubectl -n stage get pods -l app=reports
pod_name="reports-example"
kubectl -n stage describe pod "$pod_name"
kubectl -n stage logs "pod/$pod_name" -c reports --previous
kubectl -n stage get endpointslices -l kubernetes.io/service-name=reports
```

Replace the example `pod_name` value with the actual name returned by the first command before running the examples. `describe` can show which type of probe failed and when. `logs --previous` helps recover evidence from the prior terminated instance of a container, if one is available. The EndpointSlice read is useful when checking a Service that selects the application. Inspect endpoint conditions and the Service selector, because a Ready Pod with the wrong labels is also absent from the intended backend set.

Check that the startup probe succeeds, the restart count stops climbing, and the Pod becomes Ready. Send the original reporting request through the Service and record its result. If the Pod is unready while the app process stays live, use readiness evidence rather than treating the absence of traffic as proof of a restart. Independent checks of startup, endpoints and requests keep the correction focused on the observed failure.

## Check the failure path after the fix

A successful rollout verifies that the new configuration starts. It does not show that the three checks respond correctly to the failures they were designed for. In a sandbox, ask the application team for its documented test hooks or prepare a controlled test build. Start with the slow startup case. Check that the process is allowed to initialize without being restarted repeatedly and that the Service does not send normal traffic while it is unready. Once the Pod becomes ready, confirm the normal request still works.

Then test temporary refusal of new work without blocking the process itself. The application might be draining or at its internal concurrency limit. Expect readiness to fail while liveness stays healthy. Observe the EndpointSlice's ready condition and the container restart count through the test. The Pod's restart count should remain stable through a readiness-only problem. When the test condition is removed, check that readiness can recover and verify the service request again.

Finally, when a controlled liveness failure is available, check that the container restart appears and the same Pod eventually becomes ready again. Collect the earlier container's logs, if still available. Avoid interpreting a process that never starts as a failed application-level liveness contract. First check whether the image, command and startup probe are correct. Conversely, a long startup budget should not mask an application process that becomes unresponsive after it was already serving traffic.

Write down the probe type, expected response, observed state transition and test time. If the application has no safe way to trigger a fault, collect operational records for that case and label it as untested in the change report. The timing budget and restart evidence should both come from the test configuration you actually used.

:::exam-lens Choose the control that matches the symptom
Use startup protection for a slow initialization phase, readiness for traffic admission and liveness for a stuck process that needs intervention. Read container state and events after the change to verify which action happened.
:::
