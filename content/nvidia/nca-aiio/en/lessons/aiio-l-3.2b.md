---
id: aiio-l-3.2b
exam: nca-aiio
exam_version: "not stated on the page"
objective_ids: [aiio-3.2]
lang: en
title: "Orchestration in practice: containers, pods, and GPU allocation"
summary: "Operate GPU workloads through containers and Kubernetes: device requests, labels, probes, logs, and lifecycle troubleshooting."
origin: ai-draft
sources:
  - url: https://kubernetes.io/docs/concepts/workloads/pods/
    title: "Pods (Kubernetes Documentation)"
    checked: 2026-12-09
    expect: ["kubernetes", "gpu", "memory"]
  - url: https://kubernetes.io/docs/tasks/configure-pod-container/configure-liveness-readiness-startup-probes/
    title: "Configure Liveness, Readiness and Startup Probes (Kubernetes Documentation)"
    checked: 2026-12-09
    expect: ["kubernetes", "gpu", "memory"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A training pod stays pending with a GPU request while the node dashboard shows idle devices, and the replacement pod that finally runs cannot see the GPU it requested. The team toggles settings until one change appears to work. Your runbook must walk the allocation chain from pod specification to node plugin to container visibility, with the check that proves each link.

## What you need to know

### Core ideas for this decision


**Pod as the scheduling unit**: Kubernetes schedules pods, which group one or more containers sharing a network namespace and lifecycle on one node. GPU requests belong in the pod specification for the container that needs the device, and the scheduler binds the request to a node that advertises it. Request GPUs per container in the pod spec.

**Device plugin advertisement**: The NVIDIA device plugin discovers node GPUs and advertises them as an extended resource the scheduler can allocate. A healthy dashboard with pending GPU pods usually means the plugin stopped advertising, not that devices vanished. Check plugin health when GPU pods pend.

**Container visibility**: Inside the container the toolkit presents the allocated devices, and the application uses the same nvidia-smi checks as on a bare node. Testing visibility inside the container separates scheduling success from application failure. Test device visibility inside the workload.

| Link in chain | Check | Fault it reveals |
|---|---|---|
| Advertisement | Node GPU resource | Plugin silently down |
| Allocation | Pod events | Quota or placement failure |
| Inspection | Container device list | Toolkit injection failure |
| Runtime | Application logs | Model or code failure |

### How the pieces fit together

**Probes and lifecycle**: Readiness, liveness, and startup probes tell the orchestrator when a container may receive traffic, when it is stuck, and when slow starting inference needs patience. Probe settings borrowed from web services can kill slow loading models, so thresholds must match model startup behaviour. Tune probes to model startup time.

**Logs and events as evidence**: Pod events explain scheduling and lifecycle decisions, while container logs explain application behaviour after placement succeeds. Reading events before logs prevents debugging application code for a placement fault. Read events first, then container logs.

Start from the management plane the exam expects you to name correctly. Hardware, firmware, driver, container runtime, orchestrator, and application are related but they are not interchangeable, and each layer fails in its own way. When output disagrees, trust the layer closest to the symptom: check device state for a GPU symptom, check pod state for a scheduling symptom, and check fabric counters for a network symptom. Change one layer at a time, use the native tool for that layer, and avoid editing generated configuration directly when a command is provided to manage it.
A second habit protects the conclusion: separate what the tool measured from what the workload experienced. Device counters, pod states, and switch ports each describe one layer, and the user visible symptom lives at the join between layers. Writing the claim at the correct layer prevents the classic overstatement where a healthy link is reported as a healthy job, or a ready pod is reported as a serving model. Exam scenarios reward that precision because distractors routinely promote evidence from the wrong layer.

### Reading evidence and choosing safely

When you verify, look for three agreements: the submitted configuration says what you intended, the running system reports the same value, and the user visible behaviour matches the ticket. Many AI settings are read once at job start, so a correct file with a stale job looks broken until the job is resubmitted, while a running setting that was never saved looks fixed until the next allocation. Naming which of those three agreements failed tells you whether to edit, resubmit, or restart, instead of repeating the same command and hoping the output changes.
Documentation is part of the fix, not paperwork after it. The next engineer inherits the command, the before and after values, and the layer that moved, which is enough to reproduce the reasoning without repeating the incident. Keep screenshots out of the record when a field or a counter proves the point, and state the expected condition in advance so success is judged against a criterion rather than recognised by vibes after the fact.

A useful habit on a production estate is to print the current value before changing it and to keep that output with the ticket. Tools in this lesson are mostly read only while investigating, so a repeated check is cheap insurance. Where a command can modify state, state the target node, pod, device, or queue in full rather than relying on defaults, because schedulers, cron jobs, and rescue sessions often start somewhere unexpected. Prefer explicit names in scripts and job specifications, quote values that may contain spaces, and check the exit code of the previous command before chaining the next one. Those small habits prevent the classic accident where a relative assumption writes the fix to the wrong node or an untested setting reaches a healthy queue.

## How it works in practice

Replace the pod placeholder with the actual pod name. The three commands walk the chain in order: scheduling evidence, device visibility inside the workload, then application output.

```bash
kubectl describe pod -n training TRAINING_POD | tail -n 40
kubectl exec -n training TRAINING_POD -- nvidia-smi -L
kubectl logs -n training TRAINING_POD --tail=50
```

The pending pod and the blind container are opposite ends of the same chain, and guessing at settings treats neither end properly. Events show whether the scheduler ever placed the pod and why, the in container device list shows whether allocation delivered a visible GPU, and logs only become relevant after both links pass. Probes join the chain at runtime, because a correctly placed but slow loading model can be restarted by thresholds tuned for fast web services. Recording which link failed assigns the fix to plugin, toolkit, specification, or application without churn.

## Common pitfalls

- **Debugging app code for pending pods.** Scheduling evidence comes first.
- **Testing devices only on the host.** The workload sees what the container receives.
- **Borrowing web probe thresholds.** Model loading needs startup patience.
- **Restarting blindly.** Events explain restarts better than superstition.
- **Requesting GPUs at the wrong level.** The container that computes must carry the request.

## Exam focus

- For orchestration in practice: containers, pods, and gpu allocation, name the layer that owns the decision, such as hardware, driver, fabric, scheduler, or serving runtime, before choosing any tool or purchase.
- Distinguish what each metric proves on its own from the combination that supports the conclusion, and reject options that promote evidence from the wrong layer.
- Choose the mechanism that attacks the named bottleneck, whether that is device memory, fabric bandwidth, queueing, power, or model conversion, rather than the most powerful sounding option.
- State the verification command and the expected field or counter after the change, including the persistence or resubmission step where settings only apply to new work.
- Price decisions per useful outcome, such as per successful job, per served request, or per delivered training step, instead of per device or per port.

## Summary

- Pod as the scheduling unit: Request GPUs per container in the pod spec.
- Device plugin advertisement: Check plugin health when GPU pods pend.
- Container visibility: Test device visibility inside the workload.
- Probes and lifecycle: Tune probes to model startup time.
- Logs and events as evidence: Read events first, then container logs.
