---
id: "kcn-l-deliv-2"
exam: "kcna"
exam_version: "Updated KCNA domains and competencies, effective no earlier than 2025-11-24"
objective_ids: ["kcn-deliv-2"]
lang: "en"
title: "Diagnosing Kubernetes Pod and container failures"
summary: "Use Pod state, events, logs, and probes to isolate scheduling, image, startup, and runtime faults."
origin: "ai-draft"
sources:
  - url: https://kubernetes.io/docs/tasks/debug/debug-application/debug-pods/
    title: "Debugging Pods"
    expect:
      - "kubectl describe pods"
      - "kubectl logs"
      - "pending"
    checked: 2026-12-12
  - url: https://kubernetes.io/docs/concepts/workloads/pods/pod-lifecycle/
    title: "Pod lifecycle"
    expect:
      - "restart policy"
      - "container states"
      - "phase"
    checked: 2026-12-12
review:
  expert:
    by: ""
    date: ""
  second:
    by: ""
    date: ""
status: draft
---

:::brief Scenario
A regional retailer reports that its order API has intermittent errors after a routine image update. The Deployment still shows the requested replica count, but one Pod has restarted several times and another is not Ready. The on-call engineer needs to distinguish scheduling, image, process, and health-check failures before choosing a corrective action.
:::

## What you need to know

### Start with the object and its current state

Kubernetes debugging is a process of narrowing the failure domain. Begin with the exact namespace and object named in the alert. A command run against the wrong namespace can produce an empty result that looks like a missing workload. Record the time, labels, and affected Pod names so later observations refer to the same objects.

A Pod is the unit Kubernetes schedules. It can contain one or more containers that share network identity and declared volumes. The Pod phase gives a broad summary, not a complete diagnosis. `Pending` means the Pod has not reached a running state. It may be waiting for scheduling, image retrieval, or another setup step. `Running` means at least one primary container is running or starting, but it does not mean the application is ready to serve. `Succeeded` and `Failed` describe terminal outcomes for Pods whose containers have finished.

Use `kubectl get pods` to establish a compact view, then `kubectl describe pod` for conditions, container states, and recent events. Events often expose a cause that is absent from application logs. A scheduling event can point to insufficient resources or an unsatisfied placement rule. An image event can identify a bad reference or inaccessible registry. A probe failure can explain why a process runs but remains unready.

### Separate scheduling, startup, and runtime failures

When a Pod remains Pending, check whether it has a node assignment. If it does not, inspect scheduling events and compare requests with available node capacity. Also check node selectors, affinity, taints, and tolerations when the event points to placement. If a node is assigned but startup does not progress, inspect image and volume events. The remedy differs, so do not treat every Pending Pod as a capacity problem.

A container waiting to start can show a reason such as an image retrieval failure. Verify the image name, tag or digest, registry reachability, and pull authorization. A retry loop does not repair an invalid reference. Check the event message and the effective Pod specification rather than guessing from the Deployment's source manifest, which may differ from the live object.

A container that repeatedly starts and exits is a runtime problem. Read its current logs and, when it has restarted, request the previous container instance's logs with `--previous`. The prior instance may contain the fatal error that is no longer visible in the current process. Inspect the termination reason and exit code alongside logs. A process can exit because of its own configuration, a missing dependency, a failed startup check, or resource pressure. A memory limit breach may result in termination even when the application log ends abruptly.

Do not infer the root cause from a status label alone. `CrashLoopBackOff` describes repeated restart behavior with a delay. It does not say why the process exits. `ImagePullBackOff` indicates repeated image retrieval failure. It does not say whether the name, credentials, or network path is wrong. Events and container state provide the next clues.

### Readiness and liveness answer different questions

A readiness probe controls whether a container is considered ready to receive traffic. A failing readiness probe normally removes that Pod from ready service endpoints while leaving the container running. This helps protect users during startup or dependency recovery. A readiness test should represent whether this instance can handle the intended requests, not merely whether its process exists.

A liveness probe determines whether Kubernetes should restart a container after the probe indicates an unrecoverable condition. A poor liveness check can create a restart loop during a temporary downstream outage. If every replica restarts because a shared database is briefly unavailable, a probe that couples liveness to that database can make recovery worse. Use readiness for temporary inability to serve, and reserve liveness for a process that cannot recover without restart.

A startup probe gives slow-starting applications time to initialize before liveness and readiness checks take effect. This avoids treating a legitimate initialization period as a hung process. Probe path, port, timing, and response semantics must match the application. Changing thresholds without understanding startup duration may hide a failure or increase recovery time.

### Logs, events, and the live specification complement each other

Container logs explain application behavior. Events explain actions and decisions reported by Kubernetes components. The live object shows the configuration actually submitted to the API server. These are complementary evidence sources. A useful incident note captures the command, namespace, timestamp, Pod name, relevant event, and log excerpt.

For a multi-container Pod, select the container explicitly with `-c`. Otherwise, a command may show the wrong process or require an interactive choice. Init containers have their own status and logs. A failure in an init container prevents application containers from starting, so inspect the init container when the Pod never reaches its main process.

`kubectl exec` can inspect a running container, but it is not the first tool for every failure. A container that exits immediately may not stay alive long enough for an exec session. Minimal images may not contain a shell or diagnostic utilities. Prefer logs, events, and declarative configuration first. If deeper inspection is needed, use an approved ephemeral debugging workflow and preserve the original container state for analysis.

### Compare common evidence sources

| Evidence | Best question it answers | Limitation |
|---|---|---|
| Pod phase and container state | Where has lifecycle progress stopped? | Summary fields do not explain the cause |
| Events from `describe` | What did scheduling, image, volume, or probe handling report? | Events are time limited and may aggregate repeats |
| Current container logs | What is the current process reporting? | The process may not have emitted useful output |
| Previous container logs | What did the last terminated instance report? | Only useful when a previous instance exists |
| Live Pod specification | What configuration is actually running? | It does not prove that the configuration is correct |

## How it works in practice

The API team sees restarts in namespace `shop`. First list Pods with labels used by the Deployment, then inspect one affected Pod. These commands are read-only and preserve the workload while evidence is collected.

```sh
kubectl get pods -n shop -l app=order-api -o wide
kubectl describe pod order-api-7c9f6b8d7f-k2m4p -n shop
kubectl logs order-api-7c9f6b8d7f-k2m4p -n shop -c api --previous
kubectl logs order-api-7c9f6b8d7f-k2m4p -n shop -c api
```

Suppose `describe` reports that the Pod was scheduled, but the container terminated with a nonzero exit code. The previous log ends with a configuration parse error. That evidence points to the new configuration or image, not node capacity. If instead events show that the image cannot be retrieved, check the exact image field and the service account or pull secret path. If events show a failed readiness probe while the process remains Running, test the configured health endpoint from an approved diagnostic context and compare it with the application's actual listening port.

A Deployment can create replacement Pods while the operator investigates. Avoid deleting Pods as a reflex. A controller will recreate them from the same desired template, which may reproduce the failure and erase useful local evidence. Capture the Pod description and logs first. Then decide whether to pause rollout, revert the template through the release process, or correct the underlying configuration. The diagnostic sequence should be recorded with the incident so another engineer can reproduce the reasoning.

For a startup failure that involves an init container, identify its name before reading logs:

```sh
kubectl get pod order-api-7c9f6b8d7f-k2m4p -n shop -o jsonpath='{.status.initContainerStatuses[*].name}'
kubectl logs order-api-7c9f6b8d7f-k2m4p -n shop -c wait-for-schema
```

The first command discovers the actual init container names in the live Pod. The second selects the relevant container directly. If the main container has not been created, application logs cannot answer why initialization stopped. A missing database migration, denied network connection, or incorrect command in the init container needs its own evidence and owner.

After identifying a likely cause, verify the expected behavior with a small, controlled observation. For example, when a readiness probe fails, compare the configured path and port in the Pod template with the application listener and response. Do not edit the live Pod by hand as a permanent repair. Change the version-controlled workload definition or approved deployment input, then observe the reconciled result. This keeps the repair reproducible and prevents the next rollout from restoring the faulty setting.

:::warning Common pitfalls
- Treating `Running` as equivalent to Ready. Check readiness conditions and endpoint membership before declaring a service healthy.
- Reading only current logs after a restart. Use `--previous` when the failed process has already terminated.
- Assuming a restart status reveals its cause. Correlate termination state, events, and logs.
- Restarting or deleting Pods before capturing evidence. Controllers may recreate the same failure and obscure useful details.
- Using liveness to test a shared dependency. A transient dependency outage can trigger unnecessary restarts across all replicas.
- Running commands without the namespace or container name. Confirm scope and select the intended container explicitly.
:::

:::predict The retailer’s order API has one Pod in ImagePullBackOff and another with three restarts. The Deployment reports two desired replicas, and the latest event for the first Pod says the image tag could not be retrieved. What should the on-call engineer investigate first, and does replica count prove the service is healthy?
Investigate the image reference and retrieval evidence for the Pod in ImagePullBackOff, then inspect the other Pod’s previous container logs and termination details separately. A desired replica count is controller intent, not proof that the replicas are ready or serving requests. The two symptoms can have different causes: an inaccessible or misspelled image reference explains the pull failure, while process exit, probe behavior, or resource pressure may explain repeated restarts. Keep the findings attached to each Pod instead of treating the Deployment summary as a root cause.
:::

```oca-lab
{
  "id": "kcna-deliv2-retail-pod-triage-branch",
  "type": "branch",
  "title": "Separate image retrieval from runtime failure",
  "prompt": "Use each Pod's own status and event evidence to choose the next diagnostic step.",
  "start": "pull",
  "nodes": {
    "pull": {
      "prompt": "One order API Pod is ImagePullBackOff and its latest event says the image tag could not be retrieved. What should the operator check first?",
      "choices": [
        {
          "label": "Verify the exact image name and tag, registry access, and the Pod event before changing the workload.",
          "next": "runtime",
          "verdict": "best",
          "outcome": "The retrieval failure is investigated at its boundary",
          "explain": "The event directly reports an image retrieval problem. Confirm the reference and access evidence before altering unrelated settings."
        },
        {
          "label": "Increase the Deployment replica count because the API is returning intermittent errors.",
          "verdict": "avoid",
          "outcome": "More replicas do not repair an unavailable image",
          "explain": "A new replica using the same inaccessible image can fail in the same way. First resolve the concrete retrieval evidence."
        }
      ]
    },
    "runtime": {
      "prompt": "A second Pod has restarted three times. Which evidence distinguishes a process failure from a probe or resource issue?",
      "choices": [
        {
          "label": "Inspect describe output, current and previous container logs, termination details, probe configuration, and relevant resource events.",
          "verdict": "best",
          "outcome": "The restart is investigated from its own lifecycle evidence",
          "explain": "Restart count signals repetition but not cause. Events, previous logs, termination state, probes, and resource evidence help separate plausible explanations."
        },
        {
          "label": "Assume the image registry caused both symptoms and replace the image tag without checking the restarted container.",
          "verdict": "avoid",
          "outcome": "A separate symptom is assigned an unsupported cause",
          "explain": "The restart may have a different cause from the image pull failure. Gather container-specific evidence before choosing a change."
        }
      ]
    }
  }
}
```

:::exam-lens Exam focus
- Distinguish Pod phase from container state and readiness.
- Select `describe`, current logs, or previous logs based on the observed failure.
- Interpret scheduling, image, volume, and probe events as different failure categories.
- Match readiness, liveness, and startup probes to the outcome they control.
:::

## Summary

- Begin with the affected namespace, Pod, and live state.
- Use events to understand Kubernetes actions and logs to understand process behavior.
- Inspect the previous container logs after a restart.
- A running process may still be unready and receive no Service traffic.
- Gather evidence before restarting or changing a controlled workload.
- Make lasting repairs through the source that declares desired state.
