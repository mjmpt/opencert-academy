---
id: ckad-l-3.4
exam: ckad
exam_version: CKAD curriculum v1.37; exam environment Kubernetes v1.37
objective_ids:
- ckad-3.4
lang: en
title: Following request failures through container logs
summary: Following request failures through container logs. Covers operational decisions,
  command use, verification, and common failure modes.
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/concepts/cluster-administration/logging/
  title: Kubernetes documentation
  checked: '2026-12-12'
  expect:
  - logs are particularly useful for debugging problems
- url: https://kubernetes.io/docs/reference/kubectl/generated/kubectl_logs/
  title: Kubernetes documentation
  checked: '2026-12-12'
  expect:
  - Print the logs for a container in a pod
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
A regional ticketing platform deploys a new payment adapter. One replica returns intermittent HTTP 500 responses, but the Deployment remains available because other replicas continue serving traffic. The incident responder needs the exact container output from the failing Pod, including the previous process instance after a restart, without confusing application logs with Kubernetes events.
:::

## What you need to know

### What kubectl logs reads
Container logs are the process output made available through the container runtime and node logging path. `kubectl logs` asks the API server for a Pod's container log stream. The basic form is `kubectl logs POD -n NAMESPACE`. For a Pod with multiple containers, specify `-c CONTAINER`; otherwise the client may require you to choose one. `kubectl logs deployment/NAME` can select a Pod through a workload resource, but for diagnosis you should identify the exact Pod and container when replicas differ.

A Pod is not a permanent log archive. When a container restarts, the current log stream normally refers to the current container instance. The `--previous` option requests logs from the previous terminated container instance when one is available. This is useful for a crash loop where the new instance has emitted only a few startup lines. If the Pod was replaced or the previous container log has already been rotated or removed, the prior output may no longer be available through the node. Cluster-wide retention, indexing, and long-term storage require a logging architecture outside this simple command.

## How it works in practice

### A targeted investigation
First locate the failing replica and verify its container names and restart count:

```sh
kubectl get pods -n payments -l app=payment-adapter -o wide
kubectl describe pod payment-adapter-6dcf8d7f58-z8n6h -n payments
```

Then select the exact application container:

```sh
kubectl logs payment-adapter-6dcf8d7f58-z8n6h -n payments -c adapter --since=20m --timestamps
```

`--since=20m` narrows the returned time window, and `--timestamps` makes each line's timestamp visible. If the container restarted and the current output only shows a new startup, request the previous instance:

```sh
kubectl logs payment-adapter-6dcf8d7f58-z8n6h -n payments -c adapter --previous --timestamps
```

Use `--tail=100` when only the most recent lines are relevant. Use `-f` to follow a live stream while reproducing a safe request or observing startup. A follow operation stays attached until interrupted, so it is usually a poor first command in a timed task if you have not yet scoped the Pod and container. Combine filters deliberately; a tiny tail can omit the exception that explains the failure.

If a Pod contains a sidecar, request its logs separately. For example, an adapter Pod may contain `adapter` and `proxy`. The application error may be in the first container, while a connection reset or TLS failure appears in the proxy output. Container names come from the Pod specification and can be checked with `kubectl get pod NAME -o jsonpath='{.spec.containers[*].name}'`. Do not assume the first listed container is the one named in the ticket.

### Distinguish logs from events and status
Logs answer what the process wrote to standard output or standard error. Events answer what Kubernetes components reported about scheduling, image pulls, probes, and object changes. Pod conditions summarize state. These sources complement each other. An `ImagePullBackOff` may produce no application logs because the image never started. A probe failure appears in Pod events, while the application may also log a slow health handler. A container exit code and restart count describe lifecycle behavior; the previous log may explain the process failure.

| Evidence source | Typical question answered | Example command |
|---|---|---|
| Current container logs | What is this running process reporting now? | `kubectl logs POD -c CONTAINER` |
| Previous container logs | What did the last terminated instance report? | `kubectl logs POD -c CONTAINER --previous` |
| Pod events | What did Kubernetes report during scheduling or lifecycle? | `kubectl describe pod POD` |
| Object status | Is the Pod ready and how many times has it restarted? | `kubectl get pod POD -o wide` |

### Multiple replicas and workload selectors
A Deployment can have several Pods with different outcomes. A command against the Deployment can retrieve logs from one matching Pod, which is convenient for a quick sample but may miss the failing replica. List the Pods first, identify the replica with restarts or failed readiness, and request its logs by name. When comparing replicas, keep the same namespace, container, and time window. Otherwise the apparent difference may come from mismatched selection rather than behavior.

Container logs may be written to stdout and stderr separately, but `kubectl logs` presents the container output stream together. If the application writes only to an internal file, Kubernetes does not automatically make that file appear in `kubectl logs`. A task may require `kubectl exec` to inspect a file, but that is a different operation and should be used only when permitted and necessary. The standard application pattern is to write operational output to the container streams so the runtime and cluster logging path can collect it.

### Output hygiene and safe handling
Logs can contain request data, identifiers, or accidental secrets. Limit the namespace, Pod, container, and time range to what the incident requires. Avoid copying entire logs into a ticket when a short error and timestamp are enough. Use `--prefix` when aggregating multiple Pod streams so each line identifies its source. Be careful when sharing terminal output outside the operational team.

A command that returns an empty result does not prove the application emitted nothing. Check that the selected Pod exists, the container name is correct, the namespace is correct, and the process has started. For `--previous`, confirm that a previous instance exists. For a terminated Pod that has already been removed, the ordinary Pod log endpoint may no longer exist. Centralized logging is required for durable access across Pod replacement and node loss.

### A practical sequence for a restart incident
A restart count that increases is a clue, not a diagnosis. Compare the Pod's start time, last termination reason, exit code, and recent events with the previous-instance output. If the process logged a configuration parse error just before exit, that points toward startup configuration. If output ends without an application error but the Pod records a probe failure, inspect the health endpoint and probe timing. If there are no logs because the image could not be pulled, events are the useful evidence.

A container can have several previous instances over time, but the basic previous-log request exposes the retained previous instance available to the node. It is not a query interface for every historical restart. For repeated failures, capture relevant output promptly or use the cluster's central log system. Do not promise that `--previous` can recover output after the Pod has been deleted or the node's local files have rotated.

A useful incident note includes the cluster context, namespace, Pod name, container name, retrieval time, and whether `--previous` was used. This small amount of context helps another engineer distinguish a log from a different replica or a newer process. Include a short relevant excerpt rather than a full stream when possible. Keep credentials and personal information out of shared notes, because application output can contain fields that were never intended for broad distribution.

If a log stream is too large, narrow by `--since`, `--since-time`, or `--tail`, while preserving the timestamp around the reported failure. When following output, wait only long enough to reproduce the symptom safely, then stop the stream. A long-running follow command is not evidence that no errors occurred. It simply has not printed new lines matching the selected container stream during that interval. Cross-check the window against the Pod restart and event timeline.

:::warning Common pitfalls
- Reading the current container output when the failure occurred in the previous instance. Use `--previous` after confirming a restart.
- Omitting `-c` in a multi-container Pod and inspecting the sidecar or the wrong container.
- Logging from a Deployment and assuming the selected replica is the failing one. Identify the Pod first.
- Using `kubectl logs` to find scheduling or image-pull events. Inspect Pod status and events for Kubernetes lifecycle messages.
- Expecting Kubernetes to retrieve an application's private log file automatically. The normal log path captures container output streams.
- Treating node-local logs as durable history after a Pod or node disappears. Use centralized logging for retention.
:::

:::exam-lens Exam focus
Select the correct Pod and container, then choose current output, previous output, a time window, timestamps, or follow mode based on the task. Use events for Kubernetes-reported lifecycle issues and logs for process output. Multi-container Pods and restarts are frequent sources of wrong-target diagnosis. Scope commands precisely and verify the evidence belongs to the failing replica.
:::

:::predict Pod `payment-adapter-6dcf8d7f58-z8n6h` has two restarts, current output is only a startup banner, and `lastState.terminated` records a nonzero exit; which log stream should the operator inspect next?
Request the retained previous instance for container `adapter` with timestamps, then correlate its final output with termination time and Pod events.
:::

```oca-lab
{
  "id": "ckad-34-restart-log-triage",
  "type": "branch",
  "title": "Triage a restarting payment adapter",
  "start": "evidence",
  "nodes": {
    "evidence": {"prompt": "Current adapter output is only a startup banner. The Pod reports two restarts and a prior nonzero exit. What do you inspect first?", "choices": [
      {"label": "Read the retained previous adapter log with timestamps and compare it with Pod events", "verdict": "best", "outcome": "You obtain process evidence from the terminated instance.", "explain": "The current process has not reproduced the failure. Previous output and correlated event times distinguish application exit from lifecycle or probe issues.", "next": "interpret"},
      {"label": "Delete the Pod to force a clean replacement", "verdict": "avoid", "outcome": "The same template may fail again and retained context can be lost.", "explain": "Deletion does not identify or correct the cause. Preserve status and available previous output first."}
    ]},
    "interpret": {"prompt": "Previous output ends with a config parse error. The volume mounted, and its key is `settings.yaml` while the process expects `config.yaml`. What should the ticket propose?", "choices": [
      {"label": "Increase the CPU limit because the container exited", "verdict": "avoid", "outcome": "The proposal does not address the observed parse failure.", "explain": "The final log line identifies a configuration path mismatch. No resource evidence supports changing CPU."},
      {"label": "Correct the key-to-path mapping or application path through normal change review, then verify rollout and logs", "verdict": "best", "outcome": "The proposed correction targets the mismatch and includes a recovery check.", "explain": "A successful mount rules out broad volume availability failure. Align the mounted filename with the process expectation and verify the resulting instance."}
    ]}
  }
}
```

## Summary

`kubectl logs` inspects container output for a Pod. Select the namespace, Pod, and container deliberately. Use `--previous` for a terminated instance, and time or tail options to narrow output. Logs complement Pod state and events, and node-local retrieval is not long-term retention.

- Use `kubectl logs` with explicit namespace, Pod, and container selection.
- Use `--previous` to inspect output from the retained prior container instance.
- Correlate timestamps and error output with Pod status, termination details, and events.
- Use selectors and controlled loops to inspect replicas without confusing their output.
- Avoid exposing credentials or collecting broad, unbounded logs during diagnosis.
