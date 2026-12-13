---
id: cka-l-5.4
exam: cka
exam_version: "CKA Curriculum v1.37 competencies; exam environment Kubernetes v1.37"
objective_ids: [cka-5.4]
lang: en
title: "Container output streams: logs and events in practice"
summary: "Read current and previous container logs, follow streams, and evaluate output across containers and restarts."
origin: ai-draft
sources:
  - url: https://kubernetes.io/docs/concepts/cluster-administration/logging/
    title: "Logging Architecture (Kubernetes)"
    checked: 2026-12-13
    expect: ["Log rotation", "Only the contents of the latest log file are available through kubectl logs"]
  - url: https://kubernetes.io/docs/reference/kubectl/generated/kubectl_logs/
    title: "kubectl logs (Kubernetes)"
    checked: 2026-12-13
    expect: ["previous", "timestamps"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A crashing application loses its error trail every restart, and multi-container pods scatter logs across sidecars. The administrator reads previous container logs, follows streams during live faults, timestamps output, and collects logs from init and app containers in order. Managing output streams is an explicit CKA troubleshooting competency.

## What you need to know

### kubectl logs reads container stdout and stderr

Containers write logs to stdout and stderr captured by the runtime and surfaced through kubectl logs pod -c container. With --tail, --since, --since-time, --timestamps, and -f follow flags, operators slice streams during incidents. Init containers log separately addressable by name. The scenario crashing app writes fatal errors seconds before exit, which may still be available after a restart. Log access needs pod and container names precise, labels selecting pods where needed with -l selectors.

Use --previous for a retained, terminated instance of the same container. It cannot retrieve rotated files. Only the latest log file for the selected instance is available through kubectl logs.

### Multi-container pods fragment the story

Sidecars, proxies, and main containers each emit separate streams. Effective debugging reads each container stream in dependency order: proxy errors before app theories. kubectl logs with container names, or all-containers options in newer kubectl, collect complete pod pictures. The scenario envoy sidecar logs show upstream resets the application blamed on its own code. Stream separation literacy prevents single-container tunnel vision during incidents.

Read sidecar streams before theorising about application code.

### Log rotation and retention bound history

Kubelet works with the container runtime to manage container log rotation. The retention limits are configurable and depend on the kubelet settings and runtime integration; do not assume one fixed size or file count across clusters. By default the kubelet retains one terminated instance and its logs after a restart. Evicting the pod removes its local container logs. Node log files under /var/log/pods and /var/log/containers hold underlying records inspectable on hosts. The scenario rotation fix from node pressure lessons also preserves diagnostic history. Exam tasks expect previous log retrieval fluency specifically because crash evidence lives there.

Rotation removes older local log data as limits are reached. Export logs to a cluster-level logging backend when retention must outlast the node's local files.

### Events complement logs with cluster causality

Probe failures, pull errors, scheduling decisions, and eviction reasons live in events, while application behaviour lives in logs. Complete diagnosis reads both: events for platform actions, logs for application responses. The scenario timeline combines failed readiness events with application log errors to order cause. kubectl describe surfaces recent events per object conveniently. Stream evaluation competency means knowing which evidence source answers which question.

Logs explain application behaviour. Events explain platform actions. Read both.

Verification means reading cluster state back through a second command rather than remembering the apply you issued. For the vanishing crash evidence, describe the object with kubectl get and kubectl describe, then check the fields that grade the task: image, replicas, ready count, endpoints, bindings, or conditions. Watch rollout and readiness settle instead of assuming the API accepted equals the cluster converged, because controllers reconcile asynchronously and exam snapshots wait for ready state. Check neighbours too: a Service with the wrong selector, a PVC bound to the wrong PV, or a NetworkPolicy selecting the wrong pods all pass apply while failing behaviour. Record the exact kubectl output with timestamps in the ticket, since on a performance exam the controller-visible state is the only evidence that counts, and behaviour after your fix is what the grader simulates. Treat the vanishing crash evidence as a convergence problem rather than a single command: the API server accepting your manifest is the starting pistol, not the finish line, because controllers, kubelets, and cloud integrations each need their own reconciliation passes before the desired state becomes observable behaviour. Build second-source checks matched to the object type. Deployments converge through ReplicaSet counts and rollout status. Services prove themselves through DNS answers and endpoint slices, never through Service YAML alone. Storage claims prove themselves through Bound status and successful pod mounts in sequence. Nodes prove themselves through conditions returning to Ready with kubelet logs free of the original fault. When two sources disagree, the controller-visible runtime state wins over configuration intentions, and the fix belongs at the source layer feeding the mistaken view. Record command output with timestamps in the ticket, enrol a peer to reproduce your checks without your narration, and only then declare completion. That discipline converts lucky applies into defensible operations, and on a timed performance exam it also stops the most expensive failure mode of all: moving to the next task while the previous one quietly never converged. Under time pressure, run the fastest read-only proof first and the slowest convergence watch second, so partial progress is banked in evidence before the clock forces a decision about where attention earns the most marks.

## How it works in practice

Capture a crashing container evidence trail across restarts.

1. Read current logs with timestamps during a live fault.
2. Retrieve previous container logs after a crash restart.
3. Collect sidecar and application streams separately and in order.
4. Correlate log timestamps with pod events.
5. Identify the fatal error absent from current-container output.

```bash
kubectl logs pod/api-7d9 -c api --tail=100 --timestamps
kubectl logs pod/api-7d9 -c api --previous --tail=100
kubectl logs pod/api-7d9 -c proxy --tail=50
kubectl describe pod api-7d9 | grep -A12 Events
```

Timestamped current logs are examined first, then previous container logs reveal the fatal trail lost on restart. Sidecar proxy logs separate network faults from application faults. Describe events supply platform causality around probe failures and restarts. Combined streams reconstruct the crash sequence single views miss.

| Source | Survives restart | Best for |
|---|---|---|
| Current logs | No | Live fault following |
| Previous logs | One restart back | Crashloop causes |
| Sidecar logs | Per container stream | Proxy and mesh faults |
| Events | Object relevance windows | Platform action causality |

## Common pitfalls

- **Reading only current logs after crashes.** Fatal trails sit in previous logs. Fetch them first.
- **Single container tunnel vision.** Sidecars own half the faults. Read every stream.
- **Untimestamped incident logs.** Ordering becomes guesswork. Always use timestamps.
- **Waiting past rotation limits.** History evaporates silently. Capture early.
- **Logs without events correlation.** Application symptoms lack platform causes. Pair sources.

## Exam focus

- Read kubectl logs with tail, since, and timestamps.
- Retrieve previous logs for crashloop diagnosis.
- Collect multi-container streams in dependency order.
- Correlate logs with events for causality.

## Summary

- The vanishing crash evidence comes first: read current cluster state before changing anything.
- **kubectl logs reads container stdout and stderr**: Containers write logs to stdout and stderr captured by the runtime and surfaced through kubectl logs pod -c container.
- **Multi-container pods fragment the story**: Sidecars, proxies, and main containers each emit separate streams.
- **Log rotation and retention bound history**: Kubelet works with the container runtime to manage container log rotation. The retention limits are configurable and depend on the kubelet settings and runtime integration; do not assume one fixed size or file count across clusters.
- **Events complement logs with cluster causality**: Probe failures, pull errors, scheduling decisions, and eviction reasons live in events, while application behaviour lives in logs.
- Prove controller-visible state with describe output and ready counts, not apply success alone.
