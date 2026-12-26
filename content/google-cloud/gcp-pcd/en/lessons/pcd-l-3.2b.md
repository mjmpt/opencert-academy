---
id: pcd-l-3.2b
exam: gcp-pcd
exam_version: "English exam guide PDF, no version number or date printed"
objective_ids: [gcp-pcd-3.2]
lang: en
title: "Use Kubernetes probes to control startup and traffic readiness"
summary: "Configure startup, readiness, and liveness probes so slow startup does not cause restarts and unhealthy Pods stop receiving traffic."
origin: ai-draft
sources:
  - url: https://cloud.google.com/kubernetes-engine/docs/troubleshooting/crashloopbackoff-events
    title: "Troubleshoot CrashLoopBackOff events in GKE"
    checked: 2026-12-19
    expect: ["CrashLoopBackOff", "liveness probe"]
  - url: https://kubernetes.io/docs/concepts/configuration/liveness-readiness-startup-probes/
    title: "Kubernetes probes"
    checked: 2026-12-19
    expect: ["startup probe", "readiness probe"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A document conversion service takes several minutes to load language models during a cold start. Kubernetes begins restarting new Pods because the liveness check fails before initialization completes. At the same time, a separate instance with a stuck worker continues receiving requests because its check only confirms that the process exists. The team separates startup, readiness, and liveness concerns.
:::

## What you need to know

### The three probes answer different questions

A startup probe determines whether an application has finished starting. While a startup probe is configured and has not succeeded, Kubernetes does not run readiness or liveness checks for that container. This gives a slow-starting application a bounded startup window without making its liveness rule overly permissive for its entire life.

A readiness probe indicates whether a container is ready to receive traffic. If readiness fails, the Pod is removed from the ready endpoints used by a Service. The process can continue running while it recovers. Readiness is the right signal when the application should stop receiving new work but does not need a restart.

A liveness probe indicates whether the container should be restarted. If it fails enough times according to the probe configuration, the kubelet restarts the container. A liveness check should detect a deadlock or irrecoverable process state. If it depends on an optional remote service, a temporary outage can restart every Pod and worsen the incident.

### Probe design should reflect application failure modes

An HTTP probe checks an endpoint, while TCP or command probes test other conditions. A health endpoint should be cheap and deterministic. It should not return success merely because the web server accepts connections if the application cannot handle any requests. Conversely, it should not fail because a noncritical dependency is temporarily unavailable if the service can still serve useful work.

Set initial delays, timeouts, periods, and failure thresholds based on observed startup and recovery behavior. Kubernetes probe configuration includes timing controls. A timeout that is shorter than normal application startup or load can cause false failures. A very long period can delay detection. Load test the probe endpoint under peak traffic so health checks do not become a source of load.

Probe behavior interacts with rolling updates. A readiness probe helps keep new Pods out of Service endpoints until they can serve traffic. A deployment's rollout strategy determines how many Pods can be unavailable during an update. Probe success does not prove that the new release is correct, so include smoke tests and user-facing metrics in the release process.

### Avoid cascading restart loops

If a liveness probe calls a database, and the database is temporarily unavailable, all Pods may fail liveness and restart. This can prevent recovery and create connection spikes when they return. Keep liveness checks focused on local process health. Use readiness for temporary inability to serve requests and monitoring alerts for dependency availability.

For worker processes, readiness may mean the worker can accept a new message. A liveness check may verify that the event loop is not blocked. Do not have a probe perform the same expensive operation as the worker. Use an internal health state updated by the application.

| Probe | Question | Failure response |
|---|---|---|
| Startup | Has initialization completed? | Delay other probes until startup succeeds |
| Readiness | Should this Pod receive new traffic? | Remove it from ready Service endpoints |
| Liveness | Is the container irrecoverably unhealthy? | Restart the container |

## How it works in practice

The conversion service exposes `/startup`, `/ready`, and `/live` endpoints with distinct meanings. Startup remains unsuccessful until models load. Readiness fails while the worker is draining or its local queue is at capacity. Liveness checks that the event loop continues to make progress. Dependency checks are monitored separately and do not automatically restart every replica.

```yaml
startupProbe:
  httpGet:
    path: /startup
    port: 8080
  periodSeconds: 10
  failureThreshold: 30
readinessProbe:
  httpGet:
    path: /ready
    port: 8080
  periodSeconds: 5
livenessProbe:
  httpGet:
    path: /live
    port: 8080
  periodSeconds: 10
```

The values are illustrative. The team measures startup time and recovery behavior before selecting thresholds. It tests a slow startup, a blocked worker, a full local queue, and a database interruption. It confirms startup delays readiness and liveness checks, readiness removes the Pod from service, and liveness restarts only a genuinely stuck process.

During a rollout, the team watches ready replica count, restart count, request errors, and latency. It checks events when a Pod is not ready. If probe failures occur, it distinguishes configuration errors from application failures before changing thresholds. It does not simply increase every threshold until the rollout appears green.

For an HTTP probe, the route should return a small status without waiting on a user transaction. For a command probe, the command should be present in the image and behave consistently under the container user. For TCP probes, a listening port only shows that a socket accepts connections; it does not prove the application can parse requests. Select the probe type and path that match the signal Kubernetes needs.

Probe thresholds should be reviewed with the deployment's minimum healthy replica requirement. A rollout that marks every replica unready can stop serving traffic even if each process is recoverable. Conversely, a permissive readiness check can send work to a broken revision. Test probe behavior with one Pod at a time and observe Service endpoints before applying a change across the deployment.

If the application has a long initialization period, the startup probe should give it a measured window and fail when initialization is genuinely stuck. The probe must not allow an infinite start loop. Alert on repeated startup failures and inspect logs for dependency or configuration errors. Raising the startup threshold can mask a slow dependency that should instead be fixed, so compare start duration across versions.

### Resolve the competing evidence

A new Pod restarts during model loading, while an older Pod stays running but receives requests despite queue saturation. A startup window that is too short and a readiness signal that ignores capacity are distinct explanations. Inspect event times, logs, probe results, and endpoint membership. Increase a threshold only if measurements show healthy startup exceeds it. A genuinely stuck initialization needs diagnosis, not a longer delay. Readiness should stop new traffic during saturation; liveness should detect unrecoverable process health. Test one Pod and observe ready endpoints before broad rollout.

```oca-lab
{
  "id": "gcp-pcd-gke-probe-triage",
  "type": "branch",
  "title": "Separate startup and traffic health",
  "start": "diagnose",
  "nodes": {
    "diagnose": {
      "prompt": "A Pod restarts during model loading while a saturated peer remains in endpoints.",
      "choices": [
        {
          "label": "Lengthen liveness timing for every Pod and leave readiness unchanged.",
          "verdict": "avoid",
          "outcome": "Readiness removes an overloaded Pod from traffic.",
          "explain": "Broad liveness changes can delay detection while saturated Pods continue receiving work."
        },
        {
          "label": "Measure startup duration and set a bounded startup probe; make readiness fail while saturated.",
          "next": "verify",
          "verdict": "best",
          "outcome": "Slow startup gets a measured allowance.",
          "explain": "Startup and readiness represent different conditions and need separate evidence."
        }
      ]
    },
    "verify": {
      "prompt": "The model now loads before the startup limit. When the test Pod reports that it cannot accept traffic, which observation confirms the readiness behavior?",
      "choices": [
        {
          "label": "New service requests stop reaching that Pod while the process remains alive.",
          "verdict": "best",
          "outcome": "The Pod has time to recover without a restart.",
          "explain": "Readiness controls service eligibility. A functioning process can temporarily be unavailable for new work."
        },
        {
          "label": "The container restarts each time the readiness check fails.",
          "verdict": "avoid",
          "outcome": "The result suggests a different failure mechanism.",
          "explain": "A readiness failure alone should not restart the container. Check liveness and termination records."
        }
      ]
    }
  }
}
```

A probe endpoint should be cheap and deterministic under normal load. Review its response semantics with the application owner so a dependency outage does not trigger a restart storm. Alert on repeated failures and inspect events before changing thresholds.

:::warning Common pitfalls
- **Using liveness to wait for slow startup.** Use a startup probe for initialization time.
- **Using readiness as a restart trigger.** Readiness removes traffic; liveness restarts the container.
- **Making liveness depend on a remote database.** Avoid cascading restarts during dependency outages.
- **Probing an endpoint that does expensive work.** Keep checks cheap and representative.
- **Setting thresholds from guesswork.** Measure startup and recovery time under load.
- **Treating probe success as proof of feature correctness.** Add end-to-end smoke tests and metrics.
:::

:::predict One Pod restarts while loading and another saturated Pod receives traffic. Which signals matter?
Use measured startup allowance, readiness for traffic eligibility, and liveness for irrecoverable health.
:::

:::exam-lens Exam focus
- Distinguish startup, readiness, and liveness probe purposes.
- Select the probe response that matches an application failure mode.
- Explain how readiness affects Service routing and liveness affects restarts.
- Avoid dependency-based liveness loops.
- Tune probe timing from observed startup and service behavior.
:::

## Summary

- Startup protects slow initialization from premature health checks.
- Readiness controls whether a Pod receives service traffic.
- Liveness restarts a container that cannot recover in place.
- Probes should be cheap and aligned with local application state.
- Validate probes with failure tests and monitor rollout health.
