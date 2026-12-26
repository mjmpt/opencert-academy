---
id: ckad-l-3.2
exam: ckad
exam_version: CKAD curriculum v1.37; exam environment Kubernetes v1.37
objective_ids:
- ckad-3.2
lang: en
title: Probe design for a delayed inventory API
summary: Probe design for a delayed inventory API. Covers operational decisions, command
  use, verification, and common failure modes.
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/concepts/configuration/liveness-readiness-startup-probes/
  title: Kubernetes documentation
  checked: '2026-12-12'
  expect:
  - define probes to continuously monitor the health
- url: https://kubernetes.io/docs/tasks/configure-pod-container/configure-liveness-readiness-startup-probes/
  title: Kubernetes documentation
  checked: '2026-12-12'
  expect:
  - configure liveness, readiness and startup probes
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
A regional pharmacy chain deploys an inventory API that takes about 70 seconds to load its local index after a node restart. The deployment currently has a short liveness check against the root path. During a routine rollout, Kubernetes kills each new container before initialization finishes, and the old replicas become overloaded. The incident ticket asks for health behavior that distinguishes initialization, traffic eligibility, and a process that has stopped making progress.
:::

## What you need to know

### Three questions, three probe types
A probe is a repeated test performed by the kubelet against a container. A startup probe answers whether initial startup has completed. A readiness probe answers whether the container should receive new Service traffic now. A liveness probe answers whether restarting the container is the appropriate recovery action. These answers are related but not interchangeable. A process can be alive while it is not ready to serve requests. A process can also be ready for traffic even though an optional background task is unhealthy.

The first decision is what failure the test can detect and what Kubernetes should do after it detects that failure. A failed readiness probe removes that Pod from matching Service endpoints while the container continues running. It can recover by passing a later readiness check. A failed liveness probe eventually causes the kubelet to restart the affected container. A failed startup probe suppresses the other probes until startup succeeds, then the normal liveness and readiness checks take over. This makes startup probes useful for slow but bounded initialization without granting every container an indefinitely long liveness delay.

Use a probe that tests the application behavior relevant to the objective. An HTTP probe checks an endpoint and accepts a successful HTTP status in the documented success range. A TCP socket probe checks whether a connection can be established. An exec probe runs a command inside the container and uses its exit status. A gRPC probe can check a gRPC health service when the application implements the protocol and the cluster version supports that probe. A listening port is a weak test if the handler is deadlocked. Conversely, an HTTP path that depends on a downstream system can restart a healthy application because the database is temporarily unavailable. Choose a narrow health endpoint with a deliberate contract.

### Timing fields and failure threshold
`initialDelaySeconds` postpones the first check. `periodSeconds` sets the interval between checks. `timeoutSeconds` bounds one check. `failureThreshold` is the number of consecutive failures that trigger the probe's failure action. `successThreshold` controls how many consecutive successes are needed to mark a probe successful again; readiness can use this to avoid flapping, while liveness and startup require the normal one-success behavior. These fields answer different timing questions. A timeout does not mean “retry this many times,” and a period does not extend an individual check's timeout.

A rough liveness budget after checking begins is related to `failureThreshold` multiplied by `periodSeconds`, with each check also bounded by its timeout. Startup time can be budgeted using a startup probe's period and failure threshold. For example, a startup probe with a 10-second period and a 12-failure threshold allows roughly two minutes for successful startup. Do not copy a large threshold automatically. Use observations from the actual startup path and allow a modest margin for normal variance. A readiness probe with a small threshold can withdraw a replica quickly, while a liveness probe should tolerate short scheduling delays and transient pauses.

## How it works in practice

### A worked Deployment fragment
The following fragment gives the inventory process time to build its index. The endpoint `/health/startup` returns success only after initialization. The readiness endpoint checks whether this instance can serve inventory reads. The liveness endpoint checks process progress without depending on the external database.

```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: inventory-api
spec:
  replicas: 3
  selector:
    matchLabels:
      app: inventory-api
  template:
    metadata:
      labels:
        app: inventory-api
    spec:
      containers:
      - name: api
        image: registry.example.invalid/inventory-api:2.4.1
        ports:
        - name: http
          containerPort: 8080
        startupProbe:
          httpGet:
            path: /health/startup
            port: http
          periodSeconds: 10
          timeoutSeconds: 2
          failureThreshold: 12
        readinessProbe:
          httpGet:
            path: /health/ready
            port: http
          periodSeconds: 5
          timeoutSeconds: 2
          failureThreshold: 2
          successThreshold: 2
        livenessProbe:
          httpGet:
            path: /health/live
            port: http
          periodSeconds: 10
          timeoutSeconds: 2
          failureThreshold: 3
```

This YAML is a template example. In an exam task, use the provided image, labels, namespace, and required paths rather than inventing values. Apply the manifest and inspect the resulting Pod conditions and events. `kubectl describe pod` shows probe failures and restart counts. `kubectl get pods` gives a quick readiness snapshot. A successful apply only proves the API server accepted the object, not that the health behavior works.

### Choosing a probe without causing an outage
A readiness endpoint should represent the instance's ability to handle the traffic routed to it. If the service requires a local cache to answer correctly, readiness may depend on the cache being populated. If a third-party analytics endpoint is down but core requests remain safe, readiness should not fail solely because analytics is unavailable. A failed readiness check reduces available endpoints. If every replica checks the same shared dependency and that dependency fails, all replicas can disappear from Service routing at once.

Liveness should be stricter about a failure that the process cannot recover from by itself. A temporary database timeout is usually not evidence that restarting every API process will help. Restart loops consume resources and can hide the original symptom. A liveness endpoint that always returns success is equally unhelpful because it cannot detect a stuck process. Design a local progress signal or use a command with a clear, bounded check.

Startup probes are especially useful when startup time varies by data size or node conditions. When a startup probe exists, Kubernetes does not run liveness or readiness probes until startup succeeds. This prevents a liveness check intended for a stable process from terminating a process that is still performing legitimate initialization. After startup succeeds, liveness and readiness operate on their own settings. The startup probe is not a permanent replacement for those checks.

### HTTP details and command checks
HTTP probes target a Pod IP by default and can specify a path, port, scheme, headers, and host behavior. The endpoint should avoid redirects or authentication flows that make the health result ambiguous. A named container port can make the manifest easier to maintain when the numeric port changes. A probe does not send normal Service traffic through the ClusterIP; it checks the container endpoint directly.

For an exec probe, the command runs in the container. Keep it short and ensure the image actually contains the utility. A probe such as checking a process name can be brittle when process names differ across images. Shell pipelines can mask failure if the shell returns the status of the last successful command. Prefer a direct executable with explicit exit behavior. TCP checks are useful when the application has no HTTP endpoint, but they prove only that a connection can be opened, not that a request will complete correctly.

### Comparison table
| Question | Probe | Failure effect | Typical use |
|---|---|---|---|
| Has initialization finished? | Startup | Startup remains incomplete; other probes wait | Index build, migrations, warm-up |
| Should Services send traffic here? | Readiness | Pod becomes unready for endpoint selection | Dependency initialization or drain state |
| Is restart a useful recovery? | Liveness | Container is restarted after threshold | Deadlock or unrecoverable local stall |

### Rollout verification in practice
After changing a probe, inspect the rollout rather than relying on the manifest diff. `kubectl rollout status deployment/inventory-api -n pharmacy` waits for the rollout condition. In a separate command, `kubectl get pods -n pharmacy -l app=inventory-api` shows whether new replicas become Ready. If they do not, `kubectl describe pod` gives the latest events, and logs show whether the application reached its own initialization messages. A probe path typo, wrong port, or endpoint that returns an unexpected status can look similar to a slow startup until you inspect the event detail.

During a rollout, readiness determines when a new replica is eligible to receive Service traffic. This is a key safety property: the container can be running while it is still warming its cache. A successful readiness response should mean that the instance is prepared for the requests its Service will send. It should not be used as a substitute for deployment rollout limits or replica capacity. A three-replica workload with only one available replica has little room for a further failure, even if the remaining Pod is Ready.

When a probe command is requested in an imperative task, check the exact syntax supported by the installed kubectl version and inspect the generated object before applying it. Declarative YAML is often easier to review for several probes because each action and timing field is visible together. Avoid making unrelated image, label, and resource changes while addressing health checks. A narrow patch is easier to validate and less likely to introduce a second fault.

The operational tradeoff is between detection speed and false positives. A very short period and low threshold detect a stuck process quickly but can mistake CPU starvation or node pressure for application failure. A very long threshold delays recovery from a genuine deadlock. Readiness can generally react more quickly because a later successful check restores traffic eligibility without a restart. Liveness should have enough tolerance for expected pauses while still bounding an unrecoverable stall. Use the incident's measured latency and startup distribution to choose values, then observe the result under representative load.

:::predict The inventory API startup probe succeeds, readiness remains successful, and liveness begins failing only when the shared database is unavailable. Should liveness depend on that database if restarting the API cannot restore the database?
No. The evidence links liveness failure to a shared dependency that the container cannot repair. Keep liveness focused on local process progress, and define readiness according to whether this instance can safely serve inventory requests during the outage. This avoids turning a database incident into synchronized API restarts.
:::

:::warning Common pitfalls
- Reusing one path for all three checks without considering their different actions.
- Making liveness depend on a database, DNS service, or remote API. A shared outage can restart every replica.
- Setting `initialDelaySeconds` to an arbitrary large value instead of using a startup probe for variable initialization.
- Treating one failed check as an immediate restart. The failure threshold and timing fields determine when the action occurs.
- Treating a listening TCP port as proof that the application can serve correct responses.
- Applying a Deployment and stopping there. Inspect Pod readiness, events, and restart counts after rollout.
:::

:::exam-lens Exam focus
Given a symptom, identify the requested action first. Use readiness when the instance should temporarily stop receiving traffic. Use liveness only when restart can recover an unhealthy process. Use startup to protect slow initialization and defer the other probes. Then select a probe mechanism that tests the required behavior and configure realistic timing. In a command task, verify the live result after applying the change rather than assuming valid YAML means a healthy rollout.
:::

## Summary

Startup protects legitimate initialization, readiness controls endpoint eligibility, and liveness triggers restart after persistent failure. Their timing fields shape detection delay and tolerance. Keep checks local, bounded, and aligned with the failure action. Verify conditions and events after the workload changes.

- Startup probes defer liveness and readiness checks until initialization succeeds.
- Readiness controls Service endpoint eligibility, while liveness restarts persistently unhealthy containers.
- HTTP, TCP, exec, and gRPC probes test different signals and have different limits.
- Set periods, timeouts, thresholds, and startup budgets from observed application behavior.
- Verify Pod conditions, events, and rollout status after changing a probe.
