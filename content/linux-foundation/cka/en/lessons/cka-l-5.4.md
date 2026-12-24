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
  - url: https://v1-37.docs.kubernetes.io/docs/reference/kubectl/generated/kubectl_logs/
    title: "kubectl logs (Kubernetes v1.37 CLI reference)"
    checked: 2026-12-23
    expect: ["--since-time", "--previous"]
  - url: https://v1-37.docs.kubernetes.io/docs/reference/kubectl/generated/kubectl_events/
    title: "kubectl events (Kubernetes v1.37 CLI reference)"
    checked: 2026-12-23
    expect: ["--for pod/web-pod-13je7", "--types"]
  - url: https://v1-37.docs.kubernetes.io/docs/concepts/cluster-administration/logging/
    title: "Logging Architecture (Kubernetes v1.37)"
    checked: 2026-12-23
    expect: ["latest log file", "Log rotation"]
  - url: https://v1-37.docs.kubernetes.io/docs/tasks/debug/debug-application/debug-running-pod/
    title: "Debug Running Pods (Kubernetes v1.37)"
    checked: 2026-12-23
    expect: ["previous container's crash log", "Examining pod logs"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief A restarted worker no longer shows the error it exited on
A queue consumer in the `reports` namespace restarted twice during a rollout. Its current log says it is waiting for work, while the application's sidecar shows healthy status. The incident record includes a restart timestamp. Determine which log stream to read, correlate it with the container state and Pod events, and save enough evidence to validate the repair.
:::

## Choose the container and the instance

A Pod can run an application and sidecar together. Read the Pod spec or describe output to identify container names and current and previous states. `kubectl logs` can select an individual container with `-c`. If you want the log of a container that previously terminated and was restarted within the same Pod, request `--previous`. That option applies to the selected container in the named Pod. It does not retrieve the log stream from a previous Pod created by a Deployment or restarted elsewhere under a different Pod identity.

Read the last termination reason and exit code before drawing conclusions. A container might fail before its application starts. A startup configuration error can appear on stderr in the previous container log, while the new instance records only its current status. An image pull failure occurs before an application container runs, so Pod events can explain the issue even when there are no application logs. A container whose entrypoint finishes successfully can also restart under a restart policy. Match the timestamp and instance to the observed behavior.

| Where to look | What you can learn | Limitation |
|---|---|---|
| Current application log | What the process emitted after the most recent start | A prior error may be missing |
| `kubectl logs --previous` | Output from the previous instance of the selected container, if available | Only applies within that Pod and retained data |
| Pod describe and container status | Last termination reason, exit details and restart counts | Does not contain all application log messages |
| Events for the Pod | Scheduler or kubelet observations such as failed mounts, probes or image pulls | Events can expire or be aggregated |
| Central logging system | Historical logs across restarts, Pod replacements and rotation when collected | Scope and retention depend on the installation |

:::predict The Pod has a worker and a proxy. The worker restarted but the proxy did not. Which command selects the worker's prior output without mixing in the proxy?
Use `kubectl -n reports logs report-worker-6f7d -c worker --previous`. `-c worker` selects the worker container. `--previous` displays its preceding instance’s logs when they are retained.
:::

## Capture a bounded time window

These commands adapt the [kubectl logs reference](https://v1-37.docs.kubernetes.io/docs/reference/kubectl/generated/kubectl_logs/#examples), the [earlier container example](https://v1-37.docs.kubernetes.io/docs/tasks/debug/debug-application/debug-running-pod/#examining-pod-logs), and the [events command's resource filter](https://v1-37.docs.kubernetes.io/docs/reference/kubectl/generated/kubectl_events/#examples). The Pod and names in the sample are from the reporting ticket. Use the same context and namespace for each query. The commands only read state.

```bash
kubectl -n reports describe pod report-worker-6f7d
kubectl -n reports logs report-worker-6f7d -c worker --previous --timestamps --tail=80
kubectl -n reports events --for pod/report-worker-6f7d
kubectl -n reports logs report-worker-6f7d -c worker --since=15m --timestamps
```

With a fixed handoff timestamp, use one of `--since` or `--since-time`. The latter accepts an RFC3339 timestamp and helps two responders collect the same interval. The output time and the time printed by the application may have different formatting or offsets. Use the command's timestamps as consistent markers and note the site and timezone in the ticket. `--tail` is useful when the immediate question is the last few messages. It can miss the first hint of a failed startup if the application emits a long series of retries. Use a central sink when investigating a longer window or a replaced Pod.

For live verification, the logs reference shows using `-f` to follow the selected stream. Use a small tail to put the live traffic in context, send the approved test request from another terminal, and stop following when your test window ends. Confirm separately whether the container restarted during the observation. A log stream can finish when the running instance terminates. Re-read the Pod status before deciding which instance to inspect next.

```bash
kubectl -n reports logs -f report-worker-6f7d -c worker --tail=20 --timestamps
```

During a rollout with multiple workers, first identify the Pod handling your request through the application's normal request or job identifier. The reference also shows aggregating logs across a selection. Use `--prefix` when the source Pod and container should be visible on each line. Keep discovery narrow enough that simultaneous retries do not obscure the specific request. A broad label can match Pods from both old and new ReplicaSets if the Deployment preserves that label. Read the Pod's owner and creation time before attributing an older replica's event to the current release.

If the log contains a real error and the related event appears later, record both times. The application error is evidence about the process. The event describes the kubelet's subsequent observation or action. The order can explain why a support alert fired after the exit. For a recurring problem, collect these details for a second restart and look for the same relationship.

## Inspect the right stream in a simulated rollout

```oca-lab
{
  "id":"cka-l-5-4-previous-logs",
  "type":"terminal",
  "title":"Find the earlier worker's error",
  "prompt":"Use the documented read-only kubectl commands to match the worker instance to its restart.",
  "promptText":"stage-admin$",
  "hostTitle":"Kubernetes logs and events lab",
  "envBadge":"Simulation",
  "welcome":"Read-only simulation. The receipts worker restarted inside report-worker-6f7d, which has a worker and a proxy container.",
  "trademark":"Browser simulation based on Kubernetes documentation. Kubernetes is a trademark of The Linux Foundation. OpenCert Academy is not affiliated with The Linux Foundation.",
  "tasks":[
    {
      "id":"previous",
      "prompt":"Read the last 80 lines of previous worker output with timestamps.",
      "hint":"Use kubectl -n reports logs report-worker-6f7d -c worker --previous --timestamps --tail=80.",
      "accept":["^kubectl -n reports logs report-worker-6f7d -c worker --previous --timestamps --tail=80$"]
    },
    {
      "id":"events",
      "prompt":"Show the events for this Pod in the reports namespace.",
      "hint":"Use kubectl -n reports events --for pod/report-worker-6f7d.",
      "accept":["^kubectl -n reports events --for pod/report-worker-6f7d$"]
    }
  ],
  "commands":{
    "kubectl -n reports logs report-worker-6f7d -c worker --previous --timestamps --tail=80":"2026-12-23T09:18:04Z ERROR worker startup: report template path /app/templates/receipts.yaml does not exist",
    "kubectl -n reports logs report-worker-6f7d -c worker":"worker ready; waiting for new reports",
    "kubectl -n reports events --for pod/report-worker-6f7d":"LAST SEEN   TYPE      REASON    OBJECT                   MESSAGE\n3m          Warning   BackOff   pod/report-worker-6f7d   Back-off restarting failed container worker"
  }
}
```

The previous log in this scenario points to a missing configuration path. The BackOff event confirms that the kubelet was retrying the container, but it does not on its own identify the missing path. Check which volume is supposed to mount the template and which name the application expects. Compare the prepared manifest with the admitted Pod. Confirm the application sees the expected file after the fix. Keep the validation at the object and application level. A Pod becoming Ready soon after a configuration change is a useful signal, and a successfully handled report proves the intended path.

## Know what is retained before relying on the result

Kubernetes' default container logging sends container standard output and standard error to the runtime's logging path. Applications that write only to internal file paths might need their own collection configuration. The [logging architecture reference](https://v1-37.docs.kubernetes.io/docs/concepts/cluster-administration/logging/#log-rotation) describes kubelet rotation and notes that `kubectl logs` returns the contents of the latest log file. It cannot by itself reconstruct every rotated file. A node failure, eviction, or Pod replacement can make local logs unavailable. If your installation sends logs to a central destination, use its query by namespace, Pod or container identity, and time window. Verify retention by retrieving a known earlier entry rather than relying on a configuration declaration alone.

For the incident report, save the Pod's name, UID when needed to distinguish replacements, namespace, container name, last termination reason, relevant event time and a short log excerpt. Strip unnecessary request data before sharing evidence. Brief diagnostic output helps a reviewer reproduce the investigation. It also distinguishes repeated BackOff messages for the same object from a fresh failure in a replacement Pod.

Confirm recovery by watching the restart count for the current Pod, checking its readiness and correlating a known application request with the right container output. Retain the prior excerpt while testing the new sample. The test should show what changed from the failing instance to the recovered one.

:::exam-lens Match the log to the failing instance
Use the explicit namespace, Pod and container. Select the previous instance when diagnosing the last restart, and read Pod events for failures outside the application process.
:::
