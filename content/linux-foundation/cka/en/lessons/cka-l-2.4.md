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
  - url: https://kubernetes.io/docs/concepts/workloads/controllers/deployment/
    title: "Deployments (Kubernetes)"
    checked: 2026-12-11
    expect: ["Create a Deployment to rollout a ReplicaSet"]
  - url: https://kubernetes.io/docs/tasks/debug/debug-cluster/
    title: "Debugging Clusters (Kubernetes)"
    checked: 2026-12-11
    expect: ["Debugging"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A deadlocking container passes TCP checks while serving errors, and its pods stay in rotation indefinitely. Users suffer while Kubernetes thinks everything is healthy. The administrator adds HTTP readiness and liveness probes against a health endpoint that reflects real dependency state. Self-healing primitives are explicit CKA curriculum language, and probe design separates healthy fleets from zombie pods.

## What you need to know

### Readiness controls traffic membership

Readiness probes determine whether a pod receives Service traffic. Failing readiness removes endpoints while the container keeps running for recovery. Exec, HTTP GET, TCP socket, and gRPC probe types cover different checks. Readiness should verify the application can serve, including critical dependency health where appropriate. The deadlocking app fails readiness on its health endpoint and leaves rotation before liveness kills anything. Probe timings: initialDelaySeconds, periodSeconds, timeoutSeconds, success and failure thresholds shape detection speed versus stability.

Readiness is traffic membership. Design it as an honest serving check.

### Liveness restarts broken containers

Liveness probe failures cause kubelet to restart the container, invoking restartPolicy behaviour. Liveness checks must reflect internal deadlock, not downstream dependency outages, or one sick dependency restarts every pod in a storm. The administrator uses liveness against a shallow internal health endpoint while readiness checks deeper dependency state. Restart policies at pod level govern Job and bare pod behaviour: Always for Deployments, OnFailure and Never mainly for Jobs. Container restart counts in describe output reveal liveness activity.

Liveness kills containers. Keep it shallow and internal to avoid restart storms.

### Startup probes protect slow starters

Applications with long JVM or cache warm-up fail liveness before finishing bootstrap if timings are naive. Startup probes disable liveness and readiness until first success, granting grace proportional to period times failureThreshold. The scenario adds a startup probe when the API adoption of slow connection pool warming caused restart loops. Probe combination order matters: startup gates the others until success. Exam tasks create pods with probe fields and verify restart behaviour in logs and describe output.

Slow starters need startup probes before liveness can judge them.

### Probes need endpoints that tell truth

Health endpoints returning static OK forever defeat every probe type. Honest endpoints check deadlock flags, dependency reachability, and queue saturation per probe purpose. Exec probes calling application scripts must exist in image and stay fast. Probe timeouts overlapping slow dependencies create flapping. The administrator aligns health endpoint semantics with probe roles and load tests failure detection time. Self-healing is designed detection plus controller action, not wishful YAML fields.

Static OK endpoints make probes theatre. Endpoints must reflect real liveness and readiness.

Verification means reading cluster state back through a second command rather than remembering the apply you issued. For the deadlocking zombie pods, describe the object with kubectl get and kubectl describe, then check the fields that grade the task: image, replicas, ready count, endpoints, bindings, or conditions. Watch rollout and readiness settle instead of assuming the API accepted equals the cluster converged, because controllers reconcile asynchronously and exam snapshots wait for ready state. Check neighbours too: a Service with the wrong selector, a PVC bound to the wrong PV, or a NetworkPolicy selecting the wrong pods all pass apply while failing behaviour. Record the exact kubectl output with timestamps in the ticket, since on a performance exam the controller-visible state is the only evidence that counts, and behaviour after your fix is what the grader simulates. Treat the deadlocking zombie pods as a convergence problem rather than a single command: the API server accepting your manifest is the starting pistol, not the finish line, because controllers, kubelets, and cloud integrations each need their own reconciliation passes before the desired state becomes observable behaviour. Build second-source checks matched to the object type. Deployments converge through ReplicaSet counts and rollout status. Services prove themselves through DNS answers and endpoint slices, never through Service YAML alone. Storage claims prove themselves through Bound status and successful pod mounts in sequence. Nodes prove themselves through conditions returning to Ready with kubelet logs free of the original fault. When two sources disagree, the controller-visible runtime state wins over configuration intentions, and the fix belongs at the source layer feeding the mistaken view. Record command output with timestamps in the ticket, enrol a peer to reproduce your checks without your narration, and only then declare completion. That discipline converts lucky applies into defensible operations, and on a timed performance exam it also stops the most expensive failure mode of all: moving to the next task while the previous one quietly never converged. Under time pressure, run the fastest read-only proof first and the slowest convergence watch second, so partial progress is banked in evidence before the clock forces a decision about where attention earns the most marks.

## How it works in practice

Add startup, readiness, and liveness probes matched to application behaviour.

1. Add a startup probe with generous failure threshold for slow warm-up.
2. Add HTTP readiness checking dependency-aware health.
3. Add shallow internal liveness for deadlock detection only.
4. Break the application health and observe endpoint removal then restart.
5. Restore health and verify endpoints and restart counts stabilise.

```yaml
readinessProbe:
  httpGet: {path: /ready, port: 8080}
  periodSeconds: 5
  failureThreshold: 3
livenessProbe:
  httpGet: {path: /live, port: 8080}
  periodSeconds: 10
  failureThreshold: 3
startupProbe:
  httpGet: {path: /live, port: 8080}
  periodSeconds: 2
  failureThreshold: 30
```

Three probe roles share one port with distinct paths and timings. Startup tolerates sixty seconds of warm-up before other probes judge. Readiness polls faster because traffic membership must react quickly. Liveness stays shallow and slower because restarts are expensive. Describe output and restart counts prove each layer acting on its designed failure.

| Probe | Acts on failure | Endpoint honesty needed |
|---|---|---|
| startup | Delays other probes | Bootstrap completion eventually true |
| readiness | Removes Service endpoints | Can serve real traffic now |
| liveness | Restarts container | Process internally healthy |

## Common pitfalls

- **Static OK health endpoints.** Probes detect nothing. Return real state per purpose.
- **Liveness checking downstream deps.** Restart storms follow outages. Keep liveness internal.
- **No startup probe for slow apps.** Restart loops before ready. Grant bootstrap grace.
- **Aggressive periods on slow endpoints.** Timeouts flap membership. Match timing to endpoint cost.
- **Readiness equals liveness copy.** Different decisions need different signals. Separate semantics.

## Exam focus

- Configure startup, readiness, and liveness probes.
- Match probe types and timings to application behaviour.
- Design honest health endpoints per probe role.
- Verify restart counts and endpoint membership after failures.

## Summary

- The deadlocking zombie pods comes first: read current cluster state before changing anything.
- **Readiness controls traffic membership**: Readiness probes determine whether a pod receives Service traffic.
- **Liveness restarts broken containers**: Liveness probe failures cause kubelet to restart the container, invoking restartPolicy behaviour.
- **Startup probes protect slow starters**: Applications with long JVM or cache warm-up fail liveness before finishing bootstrap if timings are naive.
- **Probes need endpoints that tell truth**: Health endpoints returning static OK forever defeat every probe type.
- Prove controller-visible state with describe output and ready counts, not apply success alone.
